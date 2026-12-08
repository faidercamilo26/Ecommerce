# M01 — Go esencial (katas)

## 🎯 Objetivo
Dominar las 5 piezas de Go que vas a usar en **cada** archivo del proyecto: tipos y métodos, errores, interfaces, slices/maps y genéricos. Todo con un tema real de e-commerce: **dinero, SKUs, descuentos y carritos**.

📂 Código: `katas/` · ✅ Verificación: `make check-m01`

Recomendación: resuélvelos **en orden** (`money.go` → `errors.go` → `discount.go` → `generics.go`) y corre solo el test que estás atacando:
```bash
cd katas && go test -run TestNewMoney -v
```

---

## 1. Tipos, métodos e invariantes → `money.go`

### 🧠 Concepto: nunca uses `float64` para dinero
```go
fmt.Println(0.1 + 0.2) // 0.30000000000000004  😱
```
Los flotantes no representan exactamente decimales. En sistemas de pago se guarda la **unidad mínima** como entero (centavos): `$12.05` → `1205`. Stripe, PayU y Mercado Pago hacen esto.

### 🧠 Concepto: constructor que valida + campos privados
En Go, lo que empieza en minúscula es **privado al paquete**. Si los campos son privados y la única forma de crear el valor es un constructor que valida, ningún código fuera del paquete puede crear un valor inválido.

Ejemplo **parecido** (no es tu ejercicio): una temperatura que no puede bajar del cero absoluto.
```go
var ErrBelowAbsoluteZero = errors.New("below absolute zero")

type Celsius struct{ value float64 }

func NewCelsius(v float64) (Celsius, error) {
    if v < -273.15 {
        return Celsius{}, ErrBelowAbsoluteZero // valor cero + error
    }
    return Celsius{value: v}, nil
}

// Receptor por VALOR: trabaja sobre una copia; no puede modificar el original.
func (c Celsius) Warmer(delta float64) Celsius { return Celsius{c.value + delta} }

// Implementar String() hace que fmt.Println(c) se vea bonito (interfaz fmt.Stringer).
func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", c.value) }
```
- **¿Receptor por valor o por puntero?** Valor para tipos pequeños e inmutables (como `Money`). Puntero (`*T`) cuando el método debe modificar el receptor o el struct es grande.
- **Formato con ceros a la izquierda:** `fmt.Sprintf("%02d", 5)` → `"05"`. División entera: `1205 / 100 = 12`, módulo: `1205 % 100 = 5`.
- **Validar letras:** un `string` en Go es una secuencia de **bytes**. `s[i]` es un `byte`; puedes compararlo: `s[i] >= 'A' && s[i] <= 'Z'`. `len(s)` cuenta bytes, no caracteres (`len("Ñ") == 2`).

### 🛠️ TODOs: `M01.1` a `M01.4`

---

## 2. Errores → `errors.go`

### 🧠 Concepto: los errores son valores
Go no tiene excepciones. Una función que puede fallar devuelve `(resultado, error)` y quien llama **decide**.

Tres herramientas que vas a usar siempre:

```go
// 1) Error centinela: una variable que se compara por identidad.
var ErrOutOfStock = errors.New("out of stock")

// 2) Envolver (wrap) con %w: agrega contexto SIN perder el error original.
func reserve(sku string) error {
    return fmt.Errorf("reserve %q: %w", sku, ErrOutOfStock)
    // mensaje: `reserve "MUG-0001": out of stock`
}

err := reserve("MUG-0001")
errors.Is(err, ErrOutOfStock) // true — desenvuelve la cadena buscándolo
err == ErrOutOfStock          // false — ¡por eso NUNCA compares con == errores envueltos!

// 3) Error con datos: un tipo propio + errors.As para extraerlo.
type RateLimitError struct{ RetryAfter time.Duration }
func (e *RateLimitError) Error() string { return "rate limited, retry after " + e.RetryAfter.String() }

var rl *RateLimitError
if errors.As(err, &rl) {
    time.Sleep(rl.RetryAfter) // ¡tengo acceso a los campos!
}
```

> ⚠️ `%w` envuelve; `%v` solo copia el texto (se pierde `errors.Is`). Usa `%w` cuando quien llama pueda necesitar reaccionar a ese error.

### 🧠 Concepto: maps y el "comma ok"
```go
precios := map[string]int{"A": 1}
v, ok := precios["B"] // v = 0 (valor cero), ok = false
```
Leer de un map `nil` **no** hace panic (devuelve el valor cero); **escribir** en un map nil **sí**.

### 🛠️ TODOs: `M01.5` a `M01.7`

---

## 3. Interfaces → `discount.go`

### 🧠 Concepto: interfaces implícitas y pequeñas
Un tipo implementa una interfaz con solo tener los métodos. No hay `implements`. Eso permite que **quien usa** la interfaz la defina (lo vas a ver en M02 con los repositorios: el caso de uso define `Repository`, y Postgres/memoria la satisfacen).

Ejemplo parecido: estrategias de envío.
```go
type ShippingRule interface {
    Cost(weightGrams int) (int64, error)
    Name() string
}

type FlatRate struct{ Cents int64 }
func (f FlatRate) Cost(int) (int64, error) { return f.Cents, nil }
func (f FlatRate) Name() string            { return "flat" }

type PerKilo struct{ CentsPerKg int64 }
func (p PerKilo) Cost(w int) (int64, error) {
    if w < 0 { return 0, errors.New("negative weight") }
    kilos := (int64(w) + 999) / 1000 // redondeo hacia ARRIBA con enteros
    return kilos * p.CentsPerKg, nil
}
func (p PerKilo) Name() string { return fmt.Sprintf("%d/kg", p.CentsPerKg) }

// Función que acepta CUALQUIER regla — no sabe ni le importa cuál es.
func Cheapest(w int, rules ...ShippingRule) (ShippingRule, int64) { /* ... */ }
```
- **Variádicos** (`rules ...ShippingRule`): dentro de la función `rules` es un `[]ShippingRule`. Para pasar un slice existente: `Cheapest(w, misReglas...)`.
- `%%` en `Sprintf` imprime un `%` literal.
- `max(a, b)` es una función nativa desde Go 1.21.

### 🛠️ TODOs: `M01.8a` a `M01.8e`

---

## 4. Slices y genéricos → `generics.go`

### 🧠 Concepto: slices
Un slice es una "ventana" (puntero, largo, capacidad) sobre un arreglo. `append` puede reasignar memoria cuando se llena la capacidad.
```go
s := make([]string, 0, 10) // largo 0, capacidad 10: 10 appends sin re-asignar
var a []int                // nil: len 0, json → null
b := []int{}               // vacío no-nil: len 0, json → []
```

### 🧠 Concepto: genéricos
```go
// Contains funciona para cualquier tipo comparable con ==
func Contains[T comparable](items []T, target T) bool {
    for _, it := range items {
        if it == target { return true }
    }
    return false
}

Contains([]string{"a", "b"}, "b") // T se infiere como string
```
Restricciones comunes: `any` (cualquier tipo), `comparable` (soporta `==`, requisito para ser clave de map), `cmp.Ordered` (soporta `<`). La librería estándar ya trae muchas en los paquetes `slices` y `maps` — en código real úsalas; aquí las escribes para entender cómo funcionan.

### 🛠️ TODOs: `M01.9a` a `M01.10`

---

## ✅ Verificación
```bash
make check-m01      # vet + tests con -race. Debe terminar en "ok"
gofmt -l katas      # no debe listar nada
```

## 🤔 Preguntas (te las haré al revisar)
1. ¿Por qué `Money` tiene campos privados si eso obliga a escribir getters?
2. En `TestMoneyAdd`, ¿qué garantiza que `a.Add(b)` no modifique `a`? ¿Cambiaría algo si el receptor fuera `*Money`?
3. ¿Cuándo usarías un error centinela y cuándo un tipo de error propio?
4. `PercentageDiscount` redondea a favor de la tienda. ¿Qué problema aparece si aplicas 3 descuentos de 33% vs uno de 99%? (No hay que arreglarlo, solo pensarlo.)
5. ¿Por qué el test exige `[]T{}` en vez de `nil` en `Filter`?

## 📣 Cuando termines
Escríbeme *"terminé M01"*: reviso tu código (estilo idiomático, nombres, errores) y seguimos con M02.
