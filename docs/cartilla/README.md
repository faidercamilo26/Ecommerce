# 📘 Cartilla interactiva — Órbita Market

## Cómo funciona

Cada módulo es un archivo `Mxx-*.md` con esta forma:

1. **🎯 Objetivo** — qué vas a saber hacer al terminar.
2. **🧠 Conceptos** — la teoría justa, con ejemplos de código **parecidos** (no la solución).
3. **🛠️ TODOs** — en el código hay comentarios `TODO(Mxx.y)`. Cada uno dice *qué* debe hacer la función, no *cómo*.
4. **✅ Verificación** — tests ya escritos. Tu trabajo es ponerlos en verde: `make check-m01`, `make check-m02`, …
5. **🤔 Preguntas** — para pensar (te las puedo preguntar después).
6. **📣 Cuando termines** — me escribes *"terminé M02"* y yo reviso tu código, te doy feedback y desbloqueo el siguiente módulo.

> 💡 Si te atascas: pídeme una **pista** (te doy una sin revelar la solución), luego una **pista fuerte**, y solo si me lo pides explícitamente, la solución.
>
> 🔎 Busca los TODOs pendientes con: `make todos`

## 🗺️ Mapa del proyecto

## 🐹🐍 Go + Python: quién hace qué

| Go 🐹 | Python 🐍 |
|---|---|
| `catalog`, `cart`, `order` (saga), `gateway` — alto tráfico, concurrencia, binarios pequeños | `identity`, `payment`, `notification`, `insights` — validación expresiva, `asyncio`, ecosistema de datos |

Se hablan **solo por contratos** (OpenAPI y eventos en Kafka). Ningún servicio sabe en qué lenguaje está escrito el otro: esa es la prueba de que el sistema está desacoplado. Aprendes Go primero (M01–M05) y Python después (M08), para no mezclar dos lenguajes nuevos a la vez.

### Fase 0 — Despegue
| # | Módulo | Qué construyes | Estado |
|---|---|---|---|
| M00 | [Entorno](M00-entorno.md) | Go, Git, Docker, editor, `make` | ✅ |

Lenguaje de cada pieza: 🐹 Go · 🐍 Python · 🅰️ Angular/TypeScript · ⚙️ infraestructura

### Fase 1 — Backend Go sólido
| # | Módulo | Qué construyes | Estado |
|---|---|---|---|
| M01 | 🐹 [Go esencial](M01-go-esencial.md) | Katas: dinero en centavos, errores, interfaces, genéricos | ⬜ |
| M02 | 🐹 [catalog-svc hexagonal](M02-catalog-hexagonal.md) | Dominio, casos de uso, repo en memoria, API REST con `net/http` | ⬜ |
| M03 | 🐹 Postgres | `pgx`, migraciones, repositorio SQL, transacciones | 🔒 |
| M04 | 🐹 Tests de verdad | testcontainers, tests de integración, cobertura, fuzzing | 🔒 |
| M05 | ⚙️ Docker | Dockerfile multi-stage, distroless, `docker compose` con Postgres | 🔒 |

### Fase 2 — Frontend, Python y AWS (floci)
| # | Módulo | Qué construyes | Estado |
|---|---|---|---|
| M06 | 🅰️ Angular 22 | Estructura, zoneless, signals, rutas lazy. *La UI viene hecha; tú conectas.* | 🔒 |
| M07 | 🅰️ Catálogo en el front | `httpResource`, servicios, búsqueda con debounce, paginación | 🔒 |
| M08 | 🐍 Python esencial | Katas con `uv`, type hints, `dataclass(frozen)`, `Decimal`, excepciones, `Protocol`, genéricos; `pytest`, `ruff`, `mypy` — comparando cada idea con su versión en Go | 🔒 |
| M09 | 🐍 identity-svc + auth | FastAPI hexagonal, Pydantic v2, SQLAlchemy 2 async + Alembic, argon2, JWT + refresh; interceptores y guards en Angular | 🔒 |
| M10 | 🐹 floci + cart-svc | Levantar floci, DynamoDB con SDK v2, TTL, store del carrito con signals | 🔒 |
| M11 | 🐹 S3 | Subida de imágenes con URLs prefirmadas desde Angular | 🔒 |

### Fase 3 — Asíncrono, desacoplado y políglota
| # | Módulo | Qué construyes | Estado |
|---|---|---|---|
| M12 | 🐹🐍 Concurrencia | goroutines, channels, `errgroup`, worker pools **vs** `asyncio`, `TaskGroup`, event loop. Mismo problema resuelto en ambos | 🔒 |
| M13 | ⚙️ Contratos | **Contract-first**: OpenAPI para REST, AsyncAPI + JSON Schema para eventos, cliente TS generado para Angular, tests de contrato Go ↔ Python | 🔒 |
| M14 | 🐹 Kafka + order-svc | Productores/consumidores, particiones, consumer groups, **outbox** | 🔒 |
| M15 | 🐍 payment-svc + saga | PSP simulado con `aiokafka`, idempotencia, compensaciones, reintentos, DLQ | 🔒 |
| M16 | 🐍 Tiempo real + notificaciones | SSE del pedido hacia Angular, `notification-svc` con SQS → SES (`boto3`), plantillas Jinja2 | 🔒 |
| M17 | 🐍 insights-svc | Consume eventos de pedidos: "más vendidos", "comprados juntos" con pandas; el front los muestra | 🔒 |
| M18 | 🐹 gateway | BFF, rate limiting, circuit breaker, gRPC interno | 🔒 |

### Fase 4 — Producción real (tu PC como servidor, 100% gratis)
| # | Módulo | Qué construyes | Estado |
|---|---|---|---|
| M19 | ⚙️ Terraform | Infraestructura de floci como código (el mismo código servirá para AWS real en M27) | 🔒 |
| M20 | ⚙️ Observabilidad | OpenTelemetry en Go **y** Python, Prometheus, Grafana, Jaeger: seguir un pedido a través de ambos lenguajes | 🔒 |
| M21 | ⚙️ CI con GitHub Actions | Monorepo políglota: detectar qué cambió, matriz Go/Python/Angular, lint, tests, Trivy, imágenes en **GHCR** | 🔒 |
| M22 | ⚙️ Kubernetes con k3s | Instalar **k3s en tu PC**; Deployments, Services, Ingress (Traefik), ConfigMaps, probes, HPA, límites de recursos | 🔒 |
| M23 | ⚙️ Helm + GitOps | Chart propio, **Argo CD** desplegando desde Git, namespaces `staging` y `prod`, **Sealed Secrets** | 🔒 |
| M24 | ⚙️ Jenkins | Jenkins dentro de k3s (agentes como pods), el mismo pipeline en `Jenkinsfile`, promoción a `prod` con aprobación manual | 🔒 |
| M25 | ⚙️ Salir a internet | **Cloudflare Tunnel** (sin abrir puertos), dominio + HTTPS, Angular en **Cloudflare Pages**, paneles admin protegidos con **Cloudflare Access** | 🔒 |
| M26 | ⚙️ Pruebas de carga y caos | k6 contra tu URL pública, matar pods en pleno checkout y ver que la saga se recupera | 🔒 |
| M27 | ⚙️ Graduación en AWS *(opcional)* | Mismo Terraform contra AWS real con créditos gratis, alertas de presupuesto y `terraform destroy` | 🔒 |

⬜ disponible · 🔒 lo desbloqueo cuando termines el anterior · ✅ terminado

## 🌍 Entornos

| Entorno | Dónde corre | Cómo se despliega | AWS |
|---|---|---|---|
| `local` | Docker Compose en tu PC | `docker compose up` | floci |
| `staging` | k3s en tu PC, namespace `staging` | Automático: cada merge a `main` → CI → GHCR → Argo CD | floci |
| `prod` | k3s en tu PC, namespace `prod` | Promoción con aprobación manual (tag `vX.Y.Z`) | floci |
| `aws` *(M27)* | AWS real, unos días | `terraform apply` / `destroy` | AWS de verdad |

```
git push ─► GitHub Actions (tests, build, Trivy) ─► GHCR ◄─ Argo CD (en k3s) ─► staging / prod
                                    │ webhook (vía tunnel)
                                    └─► Jenkins (en k3s): mismo pipeline, para comparar
Internet ─► Cloudflare (DNS + TLS + Access) ─► Cloudflare Tunnel ─► Traefik (k3s) ─► gateway
Angular  ─► Cloudflare Pages
```

**Implicaciones de usar tu PC como servidor** (las veremos con calma en M22 y M25):
- La app está en línea **solo mientras el PC esté prendido**. Para un proyecto de aprendizaje y portafolio está bien.
- **Cero puertos abiertos en el router**: el tunnel es una conexión de *salida* hacia Cloudflare. Jenkins, Argo CD y Grafana quedan detrás de Cloudflare Access (login), nunca expuestos sin protección.
- **Presupuesto de recursos**: k3s convive con Docker; a cada servicio le pondremos `requests`/`limits` para que el clúster no se coma la RAM de tu escritorio.
- **Repo público** (CI ilimitado en GitHub Actions) ⇒ **disciplina con secretos desde hoy**: nada de `.env` ni credenciales en Git. En el clúster se usan Sealed Secrets; en CI, GitHub Secrets.
- El único gasto posible es un dominio propio (~USD 10/año). Es opcional: se puede empezar con un subdominio gratuito.

## Por qué este orden

Primero dominas Go "a mano" con un solo servicio y sin infraestructura (rápido feedback). Luego lo vuelves real (Postgres, Docker), le pones cara (Angular), lo conectas a la "nube" (floci) y **solo entonces** lo partes en piezas asíncronas — porque Kafka, sagas y outbox solo tienen sentido cuando sientes el problema que resuelven. La fase 4 lo lleva a un entorno **real y público**: pipelines de verdad, GitOps, dos ambientes y una URL que puedes poner en tu CV.
