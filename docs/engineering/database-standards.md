# Database Standards

PostgreSQL 18 (CI image `postgres:18.6`), pgx/v5 raw SQL, goose v3.26.0 embedded in `apps/api/internal/db/migrations`. Postgres runs outside compose ([deploy/docker-compose.yml](../../deploy/docker-compose.yml) has Dragonfly only).

## Migrations

| Rule | Source |
|---|---|
| One goose file per change, `NNNN_name.sql`, with `-- +goose Up` and `-- +goose Down` | CLAUDE.md |
| Numbered inside the module range: bootstrap 0001, auth 0011-0016, product 0021-0023, inventory 0031-0032, sales 0041-0042, supplier 0051-0052, customer 0061-0063, shared 0064-0065 | migrations dir |
| Never edit an applied migration; add a new one | CLAUDE.md |
| Versions unique, enforced by `TestMigrations_versionsAreUnique` | `internal/db/migrate_versions_test.go` |
| Run: `cd apps/api && go run ./cmd/migrate up` (or `down`), reads `DATABASE_URL` | CLAUDE.md |
| `0064_uuidv7_defaults`: new tables default ids to `uuidv7()` (PG18) | migrations |

## Schema

| Rule | Source |
|---|---|
| One Postgres schema per package: `auth`, `product`, `inventory`, `sales`, `supplier`, `customer` | CLAUDE.md |
| No cross-schema foreign keys; reference other domains by UUID | CLAUDE.md |
| Money `NUMERIC(12,2)`; integer rupiah in Go | FSD 2.7 |
| Stock never negative: `CHECK (quantity >= 0)` (0032) plus conditional UPDATE | FSD 03.2 |
| Index every FK (0023, 0042, 0052) and list-order queries (0065) | migrations |
| Idempotency by unique key (e.g. loyalty once per `sale_id`, 0062) | migrations |

## Tenant isolation

```mermaid
flowchart LR
  H[HTTP handler] --> C[command] --> R[repository]
  R --> T["WithTenantTx: set_config(app.tenant_id, app.store_id, local)"]
  T --> P[("Postgres RLS: tenant_isolation")]
```

| Rule | Source |
|---|---|
| Every tenant table: `ENABLE` + `FORCE` RLS, policy `tenant_isolation` with `USING` and `WITH CHECK` on `current_setting('app.tenant_id', true)::uuid` | FSD 2.1 #6 |
| Every tenant repository query runs inside `WithTenantTx` | CLAUDE.md |
| App connects as `pos_app` (RLS-bound); only migrations use `pos_admin` (BYPASSRLS) | CLAUDE.md |
| `auth.refresh_tokens` has no RLS; do not wrap in the tenant helper | CLAUDE.md |
| Store-scoped tables enforce `app.store_id` in RLS | FSD SEC.3 (target) |

## Queries

- Parameterized SQL only; never string-concatenate. LIKE input escaped (`internal/db/like.go`).
- Paginate every list (`LIMIT`/`OFFSET` from `page`, `per_page`, max 100).
- Multi-step writes (sale, PO receive) in one transaction; no compensating-call sagas for new code (FSD 7.1).
- Time zone: WIB day boundaries for reports (FSD 07.5).

## Redis / Dragonfly

Keys prefixed `pos:`; blacklist `pos:token:blacklist:<sha256(jti)>`; stream `pos:events` (`XADD ... MAXLEN ~ 100000`). Password required (`REDIS_PASSWORD`).

## Definition of Done

- [ ] New migration has Up and Down; version unused
- [ ] Applied migrations untouched
- [ ] Tenant table has RLS + `WITH CHECK` + cross-tenant test
- [ ] FKs and list queries indexed
- [ ] No cross-schema FK
- [ ] FSD section 5 updated if the model changed

## Proposed

- Automated migrate up -> down -> up test in CI (NFR-POS-07 requires it; not present).
