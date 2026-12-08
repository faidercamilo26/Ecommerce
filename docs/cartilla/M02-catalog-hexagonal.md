# M02 — catalog-svc con arquitectura hexagonal

## 🎯 Objetivo
Construir tu primer microservicio "de verdad": API REST de productos con la librería estándar de Go, separado en capas que no se conocen entre sí. Al final podrás hacer `curl` a tu servicio y tendrás 28 tests en verde.

📂 Código: `services/catalog/` · ✅ Verificación: `make check-m02` · ▶️ Ejecutar: `make run-catalog`

## 🧠 Arquitectura hexagonal (puertos y adaptadores)

```
             ┌──────────────────────── services/catalog ────────────────────────┐
  HTTP  ───► │ adapters/httpapi ──► app (casos de uso) ──► domain (reglas puras) │
             │   (adaptador de          │                                        │
             │    ENTRADA)              │ usa el PUERTO app.Repository           │
             │                          ▼                                        │
             │                  adapters/memory   (hoy)                          │
             │                  adapters/postgres (M03)  ← adaptadores de SALIDA │
             └──────────────────────────────────────────────────────────────────┘
                     Las flechas de import SIEMPRE apuntan hacia el dominio.
```

| Paquete | Sabe de… | NO sabe de… |
|---|---|---|
| `domain` | reglas de negocio (qué es un producto válido, cómo se descuenta stock) | HTTP, JSON, SQL, Kafka |
| `app` | orquestar: validar → guardar → (más adelante) publicar eventos | si el repo es Postgres o memoria |
| `adapters/httpapi` | HTTP, JSON, códigos de estado | cómo se guardan los datos |
| `adapters/memory` | mapas y mutex | HTTP |
| `cmd/catalog` | **todo**: conecta las piezas (composition root) | — |

**¿Para qué tanto lío?** Porque en M03 cambias memoria → Postgres sin tocar `domain` ni `app`. En M12 agregas Kafka como otro adaptador de entrada. Y puedes testear cada capa aislada (fíjate que los tests del handler usan un `fakeService`).

> Regla práctica de Go: **"acepta interfaces, devuelve structs"**, y define la interfaz donde se USA, no donde se implementa. Mira `app.Repository` (definida en `app`, implementada en `memory`) y `httpapi.CatalogService` (definida en `httpapi`, implementada en `app`).

---

## Parte 1 — Dominio (`internal/domain`)

### 🛠️ `TODO(M02.1)` NewProduct · `TODO(M02.2)` DecreaseStock

Estudia primero `errors.go` (ya está hecho): `ValidationError` acumula errores por campo y tiene un método `Is` que hace que `errors.Is(err, ErrValidation)` funcione.

**Ejemplo parecido** — validar un cupón acumulando errores:
```go
func NewCoupon(code string, percent int) (Coupon, error) {
    v := &ValidationError{}
    code = strings.TrimSpace(code)
    if utf8.RuneCountInString(code) < 4 {
        v.Add("code", "must have at least 4 characters")
    }
    if percent < 1 || percent > 90 {
        v.Add("percent", "must be between 1 and 90")
    }
    if err := v.OrNil(); err != nil {
        return Coupon{}, err
    }
    return Coupon{Code: code, Percent: percent}, nil
}
```

### ⚠️ La trampa del nil tipado
¿Por qué existe `OrNil()` en vez de devolver directamente `v`?
```go
func validar() error {
    var v *ValidationError        // puntero nil
    return v                      // ¡NO es nil! Es una interfaz error con tipo *ValidationError y valor nil
}
fmt.Println(validar() == nil)     // false 😱
```
Una interfaz es `nil` solo si su **tipo y valor** son nil. Por eso, cuando no hay errores, se devuelve el literal `nil`.

### Tiempo
- Guarda siempre en **UTC** (`now.UTC()`), convierte a la zona del usuario solo al mostrar.
- Compara tiempos con `t1.Equal(t2)`, nunca con `==`.
- `now` se recibe como parámetro (no llames `time.Now()` dentro del dominio): así los tests son deterministas.

---

## Parte 2 — Casos de uso (`internal/app`)

### 🛠️ `TODO(M02.3)` CreateProduct · `TODO(M02.4)` GetProduct · `TODO(M02.5)` ListProducts

### 🧠 `context.Context`
Es el primer parámetro de toda función que hace I/O. Lleva **cancelación, deadlines y valores del request**. Si el usuario cierra el navegador, el contexto del request se cancela y la consulta a la DB puede abortarse en cadena. Regla: **recíbelo y pásalo**, nunca lo guardes en un struct.

### 🧠 ¿Por qué la unicidad del SKU la garantiza el repositorio y no el servicio?
Tentación:
```go
if _, err := repo.GetBySKU(ctx, sku); err == nil { return ErrSKUAlreadyExists } // 1. verificar
repo.Create(ctx, p)                                                            // 2. escribir
```
Entre 1 y 2 otro request puede crear el mismo SKU (**race condition "check-then-act"**). La operación debe ser **atómica**: en memoria, bajo el mismo lock; en Postgres (M03), con un `UNIQUE` constraint. El test `TestConcurrentCreate_SameSKU` lanza 50 goroutines para cazarte. 🪤

### 🧠 Envolver sin romper
Si envuelves (`fmt.Errorf("create product: %w", err)`), `errors.Is` y `errors.As` siguen funcionando a través de la cadena. El test lo verifica.

---

## Parte 3 — Repositorio en memoria (`internal/adapters/memory`)

### 🛠️ `TODO(M02.6a/b/c)`

### 🧠 `sync.RWMutex`
Cada request HTTP corre en su **propia goroutine**: tu repositorio es accedido concurrentemente. Los maps de Go **no** son seguros para concurrencia (escrituras simultáneas = `fatal error: concurrent map writes`).

Ejemplo parecido — un contador de visitas por página:
```go
type Visits struct {
    mu   sync.RWMutex
    hits map[string]int
}

func (v *Visits) Inc(page string) {
    v.mu.Lock()          // exclusivo: nadie más lee ni escribe
    defer v.mu.Unlock()  // defer garantiza el Unlock aunque haya return temprano o panic
    v.hits[page]++
}

func (v *Visits) Get(page string) int {
    v.mu.RLock()         // compartido: muchos lectores a la vez
    defer v.mu.RUnlock()
    return v.hits[page]
}
```
- Nunca copies un struct que contiene un mutex (por eso el receptor es `*Repository`).
- `go test -race` detecta accesos sin protección. `make check-m02` ya lo usa.

### 🧠 Paginación segura
`items[offset:offset+limit]` hace **panic** si te sales del rango. Calcula `end := min(offset+limit, total)` y maneja `offset >= total`.

### 🧠 Cuidado con devolver sub-slices
`match[a:b]` comparte memoria con `match`. Aquí `match` es local así que no pasa nada, pero si devolvieras un sub-slice de un slice interno del repo, el llamador podría modificar tus datos. `slices.Clone` existe para eso.

---

## Parte 4 — API HTTP (`internal/adapters/httpapi`)

### 🛠️ `TODO(M02.7)` fail · `TODO(M02.8)` decodeJSON · `TODO(M02.9–11)` handlers · `TODO(M02.12–13)` middlewares

### 🧠 El router estándar (Go 1.22+)
```go
mux.HandleFunc("GET /v1/coupons/{code}", func(w http.ResponseWriter, r *http.Request) {
    code := r.PathValue("code")
    // ...
})
```
Si llega un `DELETE` a una ruta que solo tiene `GET`, el mux responde **405** automáticamente.

### 🧠 Contrato de la API

| Método | Ruta | Éxito | Errores |
|---|---|---|---|
| `POST` | `/v1/products` | `201` + `Location` + producto | `400` body inválido · `409` SKU duplicado · `422` validación |
| `GET` | `/v1/products/{id}` | `200` + producto | `404` |
| `GET` | `/v1/products?q=&limit=&offset=` | `200` + `{items,total,limit,offset}` | `400` query inválida |

Todos los errores usan **RFC 9457 Problem Details** (`application/problem+json`). Angular tendrá un solo parser de errores para todos los servicios.

**400 vs 422:** `400` = no entiendo lo que mandaste (JSON roto). `422` = lo entiendo, pero viola las reglas de negocio.

### 🧠 Ejemplo parecido de handler (para un recurso "cupones")
```go
func (h *Handler) getCoupon(w http.ResponseWriter, r *http.Request) {
    c, err := h.svc.GetCoupon(r.Context(), r.PathValue("code"))
    if err != nil {
        h.fail(w, r, err)
        return                      // ← olvidar este return es EL bug clásico: escribes dos respuestas
    }
    writeJSON(w, http.StatusOK, toCouponResponse(c))
}
```

### 🧠 Decodificar JSON de forma estricta
```go
dec := json.NewDecoder(r.Body)
dec.DisallowUnknownFields()
err := dec.Decode(&v)
```
`json.Unmarshal(body, &v)` es más corto pero no permite limitar el tamaño leyendo en streaming ni detectar basura al final tan fácil.

### 🧠 Middlewares y "espiar" el ResponseWriter
`statusRecorder` **embebe** `http.ResponseWriter`: hereda todos sus métodos (`Header`, `Write`) y solo sobreescribe `WriteHeader`. Es composición, no herencia.

```go
// Ejemplo parecido: middleware que agrega un header de versión a TODAS las respuestas
func Version(v string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.Header().Set("X-API-Version", v) // ANTES de llamar al siguiente
            next.ServeHTTP(w, r)
            // DESPUÉS: aquí ya terminó el handler (útil para medir duración)
        })
    }
}
```

### 🧠 recover
`recover()` solo funciona **dentro de una función diferida** (`defer func() { if v := recover(); v != nil { ... } }()`) y solo atrapa panics de la misma goroutine.

---

## Parte 5 — Arrancar el servicio (`cmd/catalog/main.go`)

### 🛠️ `TODO(M02.14)` run + graceful shutdown

### 🧠 Graceful shutdown
Cuando Kubernetes (M20) quiere reemplazar tu pod, envía `SIGTERM` y espera (30 s por defecto) antes de matarlo. Si en ese momento estás procesando un pago… tienes que **terminar lo que está en curso** sin aceptar trabajo nuevo.

Ejemplo parecido — un worker que procesa algo cada segundo y se apaga limpiamente:
```go
func run() error {
    ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
    defer stop()

    errCh := make(chan error, 1) // buffer 1: la goroutine nunca se queda bloqueada enviando
    go func() {
        errCh <- worker.Start() // bloquea hasta que el worker termina o falla
    }()

    select {
    case err := <-errCh:
        return fmt.Errorf("worker failed: %w", err)
    case <-ctx.Done():
        slog.Info("shutdown signal received")
    }

    // Contexto NUEVO con límite: ctx ya está cancelado, no sirve para esperar.
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    return worker.Stop(shutdownCtx)
}
```

### ✅ Prueba manual
```bash
make run-catalog
# en otra terminal:
curl -i localhost:8081/healthz
curl -i -X POST localhost:8081/v1/products -H 'Content-Type: application/json' \
  -d '{"sku":"MUG-0001","name":"Taza Nebulosa","price":{"amount_cents":1500,"currency":"USD"},"stock":25}'
curl -s 'localhost:8081/v1/products?q=taza' | jq
# vuelve a la primera terminal y presiona Ctrl+C: debes ver el log del apagado ordenado
```
También tienes `services/catalog/api/catalog.http` para la extensión REST Client.

---

## ✅ Verificación final
```bash
make check-m02        # 28 tests en verde, con -race
gofmt -l services     # nada
make todos            # ya no deben aparecer TODO(M02.*)
```

## 🤔 Preguntas
1. ¿Por qué `CatalogService` se define en `httpapi` y no en `app`?
2. Si mañana agregas un endpoint `PATCH /v1/products/{id}/stock`, ¿en qué capas tocas código?
3. ¿Qué pasaría si `fail` respondiera `err.Error()` en los 500?
4. ¿Qué diferencia hay entre `ReadTimeout` y `ReadHeaderTimeout`?
5. El repo en memoria pierde todo al reiniciar. Además de eso, ¿qué pasaría si corres **2 réplicas** del servicio detrás de un balanceador? (Esto motiva M03.)

## 📣 Cuando termines
Escríbeme *"terminé M02"*. Reviso tu código y desbloqueamos **M03 — Postgres**.
