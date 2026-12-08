# Design Patterns

Patterns already in the code, and ones deliberately not used. Repo conventions beat generic advice. No one-implementation interfaces except real boundaries.

## In use

| Pattern | Where | Why |
|---|---|---|
| Package-per-module (modular monolith) | `apps/api/services/{auth,product,inventory,sales,supplier,customer}` | One process, boundaries as Go packages ([ADR-0001](../adr/0001-single-module-go-api-on-sela-stack.md)) |
| Layered per module | `domain/` -> `application/{commands,queries}/` -> `infrastructure/`, `http.go` adapter | Business rules isolated from I/O ([coding-standards.md](coding-standards.md)) |
| CQRS-lite | `application/commands` vs `application/queries` | Separate write rules from reads; no bus, no separate stores |
| Repository | `infrastructure/postgres/*_repository.go` | Boundary to DB; tests hit real Postgres |
| Port (consumer-owned interface) | `services/sales/infrastructure/inventory_port.go`: sales calls inventory's `UpdateStockHandler` in-process | Real module boundary; replaces the old gRPC saga |
| Constructor injection | `deps.go` per package (`NewUpdateStockHandler(deps)`), wired in `cmd/api/routes.go` | No hidden globals |
| Registrar | `HTTPHandler.Register(mux)` collected in `routes.go` | Each module mounts its own routes |
| Template-clone test DB | `internal/testdb` | Isolated DB tests, fast |
| Event publisher (after commit) | `infrastructure/event_publisher.go` -> Dragonfly `pos:events` ([ADR-0002](../adr/0002-dragonfly-streams-replace-nats-jetstream.md)) | Decouple side effects; best-effort today |
| Server-side proxy (BFF) | `apps/*/src/routes/api/[...path]/+server.ts` | Tokens stay in httpOnly cookies |
| Tenant transaction wrapper | `WithTenantTx` | Sets RLS context per transaction |

## Planned (FSD, not built)

| Pattern | Target | Source |
|---|---|---|
| Transactional outbox + idempotent consumers | Replace best-effort publish; Postgres outbox, `FOR UPDATE SKIP LOCKED`, `processed_events` | FSD 2.5, S2.11 |
| Ports + two adapters (`standalone` / `suite`) | `Identity`, `Tenant`, `Entitlement`, `Notification`, `Audit`, `Events` selected by `STERY_MODE` | FSD 2.3, S4.2 |
| Idempotency key | `client_sale_id` unique per tenant+store | FSD 04.3 |
| Single DB transaction | Sale: stock deduct + sale + receipt (+ outbox) | FSD 7.1, S2.10 |

Introduce a port only when the second adapter is real (S4.2). Until then: concrete types.

## Not used (do not add without an ADR)

| Pattern | Reason |
|---|---|
| Generic repository interface per entity | One implementation, no boundary |
| Service bus / mediator | In-process calls suffice |
| gRPC between modules | Removed by ADR-0001 |
| Saga with compensating `+qty` | Replaced by one DB transaction (S2.10) |
| NATS / Kafka | Replaced by Dragonfly streams (ADR-0002) |
| ORM | Raw SQL with pgx/v5 |

## Choosing

- [ ] Does a second variant exist or is it requested? If no, no seam.
- [ ] Is it a real boundary (DB, Dragonfly, clock, other module)? If no, no interface.
- [ ] Is a decision worth keeping? Add an ADR ([adr/README.md](../architecture/adr/README.md)).
- [ ] Mark a deliberate ceiling `ponytail:`.
