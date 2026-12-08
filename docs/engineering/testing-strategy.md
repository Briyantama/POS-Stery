# Testing Strategy

Gate: `bash scripts/check.sh` (`make check`). CI runs it as separate jobs ([`ci.yml`](../../.github/workflows/ci.yml)).

## Levels

| Level | Where | Run |
|---|---|---|
| Go unit | `services/<name>/{domain,application}`, `*_test.go` in external `_test` packages, table-driven or Arrange/Act/Assert | `cd apps/api && go test ./services/inventory/...` |
| Go HTTP | `services/<name>/http_test.go`, `cmd/api/routes_test.go` | `go test ./...` |
| Go DB integration | `infrastructure/postgres/*_test.go`, template-clone test DB (`internal/testdb`); skips when `TEST_DATABASE_URL` unset | `TEST_DATABASE_URL=... go test ./...` |
| Redis-protocol | miniredis (unit) and Dragonfly (`TEST_REDIS_ADDR`, `TEST_REDIS_PASSWORD`) | `scripts/check.sh` |
| Migrations | `internal/db/migrate_versions_test.go` (unique versions) | `go test ./internal/db/...` |
| Web type check | `npm run check` in `apps/admin`, `apps/cashier` | `scripts/check.sh` stage `web` |
| Web unit | `npm run test:unit` runs only if the app's `package.json` defines it | `scripts/check.sh` |

No `test:unit` script exists in `apps/admin` or `apps/cashier` today, and there is no e2e suite (FSD 2.1 #17). Adding one is a task, not an assumption.

## CI jobs (what `ci.yml` does)

| Job | Steps |
|---|---|
| `image` | `docker build -f POS-Stery/apps/api/Dockerfile -t pos-api:ci .` (needs `stery-kit` checkout) |
| `go` | postgres `18.6` service, Dragonfly via compose, `CHECK_STAGES=go`, `RACE=1`: gofmt, vet, golangci-lint, `go test -race ./... -cover` |
| `web` | Node 22, install `stery-kit/web`, `packages/ui` (build), both apps; `CHECK_STAGES=web` |

`go test -race` needs cgo: CI only. Locally run targeted packages, `npm run check`.

## Rules

| Rule | Source |
|---|---|
| TDD: RED test first, GREEN commit hash recorded on the task | tracker model, FSD 2.1 #18 |
| Cross-tenant test per module for tenant data (NFR-POS-05) | FSD 9 |
| Migration test up -> down -> up on a fresh DB (NFR-POS-07) | FSD 9 (target; not yet automated) |
| Tests assert behavior, not implementation; no `err.Error()` text coupling beyond fixed sentences | CLAUDE.md |
| Coverage floor: FSD target 80% (NFR-POS-06); CI reports `-cover` but enforces no floor today | FSD 9, `check.sh` |

## Definition of Done for tests

- [ ] New behavior has a failing test committed first (RED)
- [ ] Tenant-scoped code has a cross-tenant case (tenant B cannot read or write tenant A)
- [ ] DB tests run against real Postgres, not mocks, in CI
- [ ] `go` and `web` jobs green
- [ ] No `t.Skip` left except the documented `TEST_DATABASE_URL` skip

## Proposed

- Enforce an 80% Go coverage floor in `check.sh` once DB integration tests run (task S2.6).
- Vitest + Testing Library for `apps/*` and `packages/ui` (FSD 2.1 #15 target stack); Playwright e2e per FSD 2.1 #17.
