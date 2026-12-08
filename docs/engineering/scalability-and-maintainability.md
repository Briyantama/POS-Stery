# Scalability and Maintainability

All capacity and performance figures are `tbd` in the repo (FSD section 9: NFR-POS-01..03). This doc lists known ceilings and seams only; it invents no numbers.

## Current shape

```mermaid
flowchart LR
  B[Browser] --> W["SvelteKit admin :5173 / cashier :5174"] -->|"/api/v1"| A["apps/api :8000 (one process)"]
  A --> PG[("Postgres 18, RLS")]
  A --> DF[("Dragonfly")]
```

## Ceilings

| Area | Ceiling today | Upgrade path | Source |
|---|---|---|---|
| API | One stateless process; scales horizontally only if all state is in Postgres/Dragonfly (it is) | Run N replicas behind a reverse proxy | `routes.go`, FSD 2.1 |
| Rate limit | Dragonfly counters, shared across replicas | none needed | `stery-kit/go/ratelimit` |
| Events | Best-effort publish after commit, no consumers; loss possible on publish failure | Outbox + idempotent consumers (S2.11) | ADR-0002, FSD 2.5 |
| Sales write | Stock deduct then sale in one transaction with best-effort compensation | Single transaction, idempotency key (S2.10) | CLAUDE.md, FSD 7.1 |
| Reports | Query-time aggregation on `sales` | Indexes (0065) first; read model only on measured need | migrations |
| Tenant context | `set_config` per transaction adds a round trip | Accept; measure first (NFR-POS-01 `tbd`) | FSD 9 |
| Web | Two SSR apps | Merge to one app (S2.14) | FSD 2.7 |
| Offline cashier | PWA caches assets only; no queue | IndexedDB queue (FR-POS-04.12) | FSD 7.3 |
| Observability | `slog` + `/healthz` only | Metrics/tracing pending decision D11 | FSD 2.1 #11 |
| Deploy | PM2 for dev; Dockerfile for the API; Postgres outside compose | Per suite deploy plan | `ecosystem.config.cjs`, `Dockerfile` |

## Seams that keep change cheap

| Seam | Effect |
|---|---|
| Package per module | A module can become its own process later without touching callers' signatures (call through the port) |
| `application/commands` holds rules | Transport (HTTP, future gRPC) is replaceable |
| RLS in the DB | Tenant safety independent of app bugs |
| Embedded goose migrations | One artifact: binary + schema |
| `stery-kit` shared code | Cross-product fixes in one place |

## Maintainability rules

| Rule | Source |
|---|---|
| Update PRD first, then FSD, then code | CLAUDE.md, FSD 2.1 #18 |
| Docs carry no status; trackers do | [github-workflow.md](github-workflow.md) |
| Deliberate ceilings marked `ponytail:` | [coding-standards.md](coding-standards.md) |
| ADR for any decision that changes the stack or a boundary | [adr/README.md](../architecture/adr/README.md) |
| Keep files cohesive; split a package only when two reasons to change exist | Proposed |

## Definition of Done (performance-affecting change)

- [ ] Hot-path query uses an index (check the plan)
- [ ] No N+1 in lists; pagination capped at 100
- [ ] No per-request allocation or copy avoidable by a simple change
- [ ] Any new ceiling is marked `ponytail:` with an issue

## Proposed

- Set measurable targets for NFR-POS-01..03 once the owner decides (they are `tbd`); do not guess.
