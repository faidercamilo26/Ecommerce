# 🪐 Órbita Market

E-commerce **event-driven** construido como **cartilla interactiva** para aprender, haciendo, todo el stack moderno:

| Capa | Tecnología |
|---|---|
| Frontend | Angular 22 (zoneless, signals, `httpResource`, SSE) + TypeScript |
| Backend | **Go** (catalog, cart, order, gateway) + **Python** con FastAPI (identity, payment, notification, insights) — microservicios hexagonales unidos por contratos |
| Mensajería | Apache Kafka (KRaft) + SQS/SNS |
| "Nube" | AWS emulado con **floci** (S3, DynamoDB, SQS, SNS, SES, Secrets Manager) |
| Datos | PostgreSQL, DynamoDB, Redis/Valkey |
| Infra como código | Terraform contra floci |
| Contenedores | Docker, Docker Compose |
| Orquestación | Kubernetes (k3s en tu PC) + Helm + Argo CD (GitOps) |
| CI/CD | GitHub Actions **y** Jenkins, imágenes en GHCR |
| Exposición pública | Cloudflare Tunnel + Cloudflare Pages (gratis, sin abrir puertos) |
| Observabilidad | OpenTelemetry, Prometheus, Grafana, Jaeger |

> **Regla de oro:** tú escribes toda la lógica. La cartilla te explica, te da ejemplos *parecidos* (nunca la solución) y deja `TODO(Mxx.y)` con tests que se ponen en verde cuando lo haces bien. La parte visual (HTML/CSS) ya viene hecha.

👉 **Empieza aquí:** [`docs/cartilla/README.md`](docs/cartilla/README.md)

## Estructura

```
.
├── docs/
│   ├── arquitectura.md        # visión global, servicios, eventos
│   └── cartilla/              # un archivo por módulo (M00, M01, ...)
├── katas/                     # ejercicios cortos de Go (M01)
├── services/                  # microservicios Go y Python (uno por carpeta)
│   └── catalog/
├── web/                       # Angular (llega en M06)
├── deploy/                    # compose, k8s, helm, terraform (llegan después)
├── go.work                    # workspace de Go: une todos los módulos
└── Makefile                   # atajos: make check-m01, make check-m02, ...
```
