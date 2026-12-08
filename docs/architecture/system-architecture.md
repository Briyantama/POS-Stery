# System Architecture

Sources: [README.md](../../README.md), [CLAUDE.md](../../CLAUDE.md), [FSD section 2](../FSD_POS.en.md), [ADR-0001](../adr/0001-single-module-go-api-on-sela-stack.md), [ADR-0002](../adr/0002-dragonfly-streams-replace-nats-jetstream.md). Pinned versions: [tech-stack.md](tech-stack.md).

## Runtime

```mermaid
flowchart TD
  U[Browser] --> AD["apps/admin :5173"]
  U --> CA["apps/cashier :5174 (PWA)"]
  AD -->|"server proxy /api/[...path]"| API
  CA -->|"server proxy /api/[...path]"| API
  subgraph API["apps/api :8000 (one Go process, net/http ServeMux)"]
    A[auth] 
    P[product]
    I[inventory]
    S[sales]
    SU[supplier]
    C[customer]
  end
  S -->|in-process| I
  SU -->|in-process| I
  API --> PG[("Postgres 18: schemas auth, product, inventory, sales, supplier, customer; RLS")]
  API --> DF[("Dragonfly: rate limits, jti blacklist, stream pos:events")]
  K["stery-kit (sibling repo): httpx, authn, pgtenant, events, ratelimit"] -.-> API
  K -.->|"@stery/kit"| AD
```

## Modules

| FSD | Package | Responsibility |
|---|---|---|
| 01 AUTH | `services/auth` | Tenants, stores, users, roles, login, refresh, tenant resolution |
| 02 PRD | `services/product` | Catalogue, SKU, categories |
| 03 INV | `services/inventory` | Stock, thresholds, `Product.LowStock` |
| 04 SAL | `services/sales` | Sales, receipts, deducts stock via inventory |
| 05 SUP | `services/supplier` | Suppliers, purchase orders, receiving |
| 06 CUS | `services/customer` | Customers, loyalty |
| 07 RPT | inside `sales` | Sales report (`GET /api/v1/sales/report`) |
| 08 NTF, 09 AI | none | Not started |

Package layout and rules: [coding-standards.md](../engineering/coding-standards.md).

## Request flow

```mermaid
sequenceDiagram
  participant B as Browser
  participant W as SvelteKit proxy
  participant A as apps/api
  participant D as Postgres
  B->>W: fetch /api/...
  W->>A: /api/v1/... + token from httpOnly cookie
  A->>A: rate limit, authn.Authenticate, WithRole
  A->>D: WithTenantTx (set_config tenant, store) then SQL under RLS
  A-->>W: envelope success, data, error
  A--)A: after commit publish to pos:events
```

## Data and tenancy

One Postgres, one schema per module, no cross-schema FKs, RLS `tenant_isolation` on tenant tables ([database-standards.md](../engineering/database-standards.md)). Roles `pos_admin` (migrations) and `pos_app` (runtime).

## Deployment

| Piece | Where |
|---|---|
| API image | `apps/api/Dockerfile`: build context is the parent dir so the `stery-kit` `replace` resolves; non-root uid 10001; exposes 8000; includes `migrate` binary |
| Dragonfly | `deploy/docker-compose.yml` (127.0.0.1:6379, password required) |
| Postgres | External to compose |
| Local dev | `make up|down|status`, or PM2 `ecosystem.config.cjs` (`pos-api-8000`, `pos-admin-5173`, `pos-cashier-5174`) |

## Target (FSD, not built)

Suite mode (`STERY_MODE=standalone|suite`) with six ports, opaque sessions, outbox, one `apps/web`. See FSD 2.3 and 2.7, [implementation-roadmap.md](../planning/implementation-roadmap.md).

## Non-goals today

No gateway tier, no gRPC, no NATS, no metrics/tracing (D11 open), no payment gateway (PRD section 4).
