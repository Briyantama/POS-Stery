# API Standards

REST `/api/v1` on stdlib `net/http` ServeMux in `apps/api`. Contract detail: [FSD section 6](../FSD_POS.en.md). Rules below are from [CLAUDE.md](../../CLAUDE.md) Conventions.

## Contract

| Item | Rule |
|---|---|
| Routes | Method patterns `"VERB /api/v1/..."`, registered by each `services/<name>/http.go`, mounted in `cmd/api/routes.go` (`newMux`) |
| Envelope | `{success, data, error}` via `httpx.WriteSuccess` / `httpx.WriteError` only |
| JSON fields | `snake_case` |
| Pagination | `?page=&per_page=`, default 20, max 100; response `{items, page, per_page, total}` |
| Errors | Short fixed sentence; unexpected -> 500 `internal error` |
| Auth | Public: `POST /api/v1/login`, `GET /healthz`. Others `authn.Authenticate`, roles `authn.WithRole` |
| Caching | Authenticated GETs `Cache-Control: no-store` |
| Tenancy | Tenant and actor from `authn.FromContext`; store scope from the session (admin: `X-Store-ID`, validated) |
| Body limit | 4 MB (FSD FR-POS-01.7) |

## Status codes

| Code | Use |
|---|---|
| 200 | Read, update, action |
| 201 | Create, with `Location` |
| 400 | Bad JSON |
| 422 | Validation |
| 409 | Conflict |
| 404 | Missing or cross-tenant (never 403 for another tenant's row) |
| 401 / 403 | Unauthenticated / role denied |
| 429 | Rate limited, with `Retry-After` |

## Events

Dragonfly stream `pos:events`, published after the DB commit ([ADR-0002](../adr/0002-dragonfly-streams-replace-nats-jetstream.md)). Types: `Product.LowStock`, `Sale.Completed`, `Inventory.Replenished`, `Customer.New`. No consumers yet. Target outbox in FSD 2.5.

## Frontend access

Browser calls the SvelteKit proxy `/api/[...path]`, which forwards to `${GATEWAY_URL}/api/v1/...` (default `http://localhost:8000`). The browser never sees tokens.

## Change process

| Change | Required |
|---|---|
| New or changed endpoint | FSD section 6 updated in the same PR; envelope, codes, pagination as above |
| Breaking change | New route version or task with migration plan; note in PR |
| Idempotent writes | `client_sale_id` for sales (FR-POS-04.3); target, not yet implemented |

## Definition of Done

- [ ] Uses `httpx` helpers, no hand-written JSON responses
- [ ] Status codes match the table
- [ ] List endpoint paginates with the default and max above
- [ ] HTTP test covers success, 401/403, 404 cross-tenant, 422
- [ ] FSD section 6 updated

## Proposed

- OpenAPI file generated from routes: none exists; FSD 6 is the contract until a task adds one.
