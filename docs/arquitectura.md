# Arquitectura de Órbita Market

## Vista general

```mermaid
flowchart LR
    U[Angular 22<br/>web] -->|REST + SSE| GW[gateway / BFF<br/>Go]
    GW -->|REST → gRPC en M15| ID[identity-svc]
    GW --> CAT[catalog-svc]
    GW --> CART[cart-svc]
    GW --> ORD[order-svc]

    CAT --- PG1[(Postgres)]
    CAT --- S3[(S3 · floci<br/>imágenes)]
    ID --- PG2[(Postgres)]
    CART --- DDB[(DynamoDB · floci)]
    ORD --- PG3[(Postgres<br/>+ outbox)]

    ORD -- order.* --> K{{Kafka}}
    K -- order.created --> PAY[payment-svc<br/>PSP simulado]
    PAY -- payment.* --> K
    K -- payment.* --> ORD
    K -- order.created --> CAT
    CAT -- stock.* --> K
    K --> NOTIF[notification-svc]
    NOTIF --> SQS[(SQS · floci)] --> SES[(SES · floci)]
    K -- order.status --> GW
    GW -. SSE estado del pedido .-> U
```

## Servicios

| Servicio | Responsabilidad | Persistencia | Habla por |
|---|---|---|---|
| `gateway` | Punto de entrada único, valida JWT, rate limit, agrega respuestas, SSE hacia el navegador | — | HTTP, gRPC, Kafka (consume) |
| `identity` | Registro, login, JWT de acceso + refresh tokens | Postgres | HTTP |
| `catalog` | Productos, búsqueda, imágenes, **reservas de stock** | Postgres + S3 | HTTP, Kafka |
| `cart` | Carrito por usuario con TTL | DynamoDB | HTTP |
| `order` | Checkout, máquina de estados del pedido, **orquesta la saga** | Postgres (+ outbox) | HTTP, Kafka |
| `payment` | Pagos simulados (aprobado / rechazado / timeout), idempotencia, webhooks | Postgres | Kafka |
| `notification` | Correos de confirmación | SQS → SES | Kafka, SQS |

## Principios (las "buenas prácticas" que vamos a practicar)

1. **Arquitectura hexagonal** (puertos y adaptadores): el dominio no importa nada de HTTP, SQL ni Kafka.
2. **Database per service**: ningún servicio lee la base de otro.
3. **Asíncrono por defecto** entre servicios: eventos en Kafka; síncrono solo para lecturas que el usuario espera.
4. **Transactional Outbox**: nunca "guardo en DB y luego publico" sin garantías.
5. **Idempotencia** en consumidores y en pagos (`Idempotency-Key`).
6. **Saga** orquestada para el checkout (reservar stock → cobrar → confirmar / compensar).
7. **Context everywhere**: cancelación y timeouts con `context.Context`.
8. **Graceful shutdown**, health checks (`/healthz`, `/readyz`), config por variables de entorno (12-factor).
9. **Observabilidad**: logs estructurados (`slog`), métricas, trazas distribuidas.
10. **Tests** en pirámide: unitarios, de integración (testcontainers), contrato y e2e.

## Flujo del checkout (saga)

```mermaid
sequenceDiagram
    participant W as Angular
    participant O as order-svc
    participant K as Kafka
    participant C as catalog-svc
    participant P as payment-svc
    W->>O: POST /v1/orders (Idempotency-Key)
    O->>O: guarda pedido PENDING + evento en outbox (misma TX)
    O-->>W: 202 Accepted {orderId}
    W->>O: GET /v1/orders/{id}/events (SSE)
    O->>K: order.created (relay del outbox)
    K->>C: order.created
    C->>K: stock.reserved | stock.rejected
    K->>O: stock.reserved
    O->>K: payment.requested
    K->>P: payment.requested
    P->>K: payment.succeeded | payment.failed
    K->>O: payment.succeeded
    O->>K: order.confirmed  (o order.cancelled + stock.release como compensación)
    O-->>W: evento SSE: CONFIRMED
```

## Contrato de eventos

Todos los eventos usan un sobre estilo **CloudEvents** en JSON:

```json
{
  "id": "01JD…",
  "type": "order.created",
  "source": "order-svc",
  "time": "2026-12-08T15:04:05Z",
  "subject": "order/01JD…",
  "data": { "...": "..." }
}
```

Los esquemas concretos se definen en el módulo de Kafka (M11).

## Despliegue (fase 4): tu PC como servidor

```mermaid
flowchart LR
    DEV[git push] --> GH[GitHub repo público]
    GH --> GHA[GitHub Actions<br/>tests · build · Trivy]
    GHA --> GHCR[(GHCR<br/>imágenes)]
    GH -. webhook vía tunnel .-> JK[Jenkins]
    subgraph PC[Tu PC · k3s]
        ARGO[Argo CD] --> STG[ns staging]
        ARGO --> PRD[ns prod]
        JK
        TR[Traefik ingress]
        CFD[cloudflared]
    end
    GHCR --> ARGO
    GH -- manifiestos Helm --> ARGO
    USER[Usuario] --> CF[Cloudflare<br/>DNS · TLS · Access]
    CF --> PAGES[Cloudflare Pages<br/>Angular]
    CF <-- túnel de salida --> CFD --> TR --> PRD
```

- **Sin puertos abiertos en el router**: `cloudflared` abre una conexión de salida hacia Cloudflare; el tráfico entra por ahí.
- **GitOps**: nadie hace `kubectl apply` a mano en `prod`. El estado deseado vive en Git y Argo CD lo sincroniza.
- **Promoción**: `main` → `staging` automático; tag `vX.Y.Z` + aprobación → `prod`.
- **floci** también corre dentro de k3s en cada namespace, así que la "nube" del ambiente es reproducible y gratuita.
