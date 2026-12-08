# Tech Stack

Pinned versions read from manifests. Do not use a feature newer than the pin without proposing the upgrade. Target stack and deltas: [FSD 2.1](../FSD_POS.en.md).

## Backend (`apps/api`)

| Item | Pin | Source |
|---|---|---|
| Go | 1.27.3 (CI uses `go-version-file`) | `apps/api/go.mod` |
| Module | `github.com/Briyantama/POS-Stery` | `go.mod` |
| HTTP | stdlib `net/http` ServeMux, `log/slog` | `cmd/api/routes.go` |
| Postgres driver | `jackc/pgx/v5` v5.11.0 | `go.mod` |
| Redis client | `redis/go-redis/v9` v9.22.0 (Dragonfly) | `go.mod` |
| Migrations | `pressly/goose/v3` v3.26.0 (indirect, embedded) | `go.mod` |
| JWT | `golang-jwt/jwt/v5` v5.3.1 (RS256; replacement planned, S2.12) | `go.mod` |
| Crypto | `golang.org/x/crypto` v0.40.0 (bcrypt) | `go.mod` |
| Test | `alicebob/miniredis/v2` v2.39.0 | `go.mod` |
| Shared | `github.com/Briyantama/stery-kit/go`, `replace => ../../../stery-kit/go` | `go.mod` |
| Lint | golangci-lint v2.15.0 | `ci.yml` |
| sqlc | `services/auth` only | `services/auth/sqlc.yaml` |

## Data

| Item | Pin | Source |
|---|---|---|
| PostgreSQL | 18 (CI image `postgres:18.6`) | `ci.yml`, FSD 2.1 #5 |
| Dragonfly | image `docker.dragonflydb.io/dragonflydb/dragonfly:latest` (unpinned) | `deploy/docker-compose.yml` |

## Frontend (`apps/admin`, `apps/cashier`, `packages/ui`)

| Item | Pin | Source |
|---|---|---|
| Node | >= 20.19 (CI uses 22) | `package.json`, `ci.yml` |
| Svelte / SvelteKit | `^5.56.1` / `^2.63.0` | `apps/admin/package.json` |
| Vite / TypeScript | `^8.0.16` / `^6.0.3` | `package.json` |
| Adapter | `@sveltejs/adapter-node` `^5.5.8` | `package.json` |
| Lint | ESLint `^10.5.0`, Prettier `^3.8.4`, svelte-check `^4.6.0` | `package.json` |
| Shared | `@pos-stery/ui` (`file:../../packages/ui`), `@stery/kit` (`file:../../../stery-kit/web`) | `package.json` |
| Packaging | `svelte-package` (`@sveltejs/package` `^2.5.7`) | `packages/ui/package.json` |

## Tooling and ops

| Item | Detail | Source |
|---|---|---|
| Gate | `scripts/check.sh`, stages `go`, `web` (`CHECK_STAGES`) | `scripts/check.sh` |
| CI | GitHub Actions jobs `image`, `go`, `web` | `.github/workflows/ci.yml` |
| Container | `golang:1.27.3-alpine` build, `alpine:3.22` runtime | `apps/api/Dockerfile` |
| Dev | `Makefile` (`up down status build check`), PM2 `ecosystem.config.cjs` | repo |

## Deprecation notes

- Avoid new `golang-jwt` usage; sessions are moving to opaque (S2.12).
- Do not add NATS, gRPC, chi, zap, viper, golang-migrate: removed (ADR-0001/0002).
- Verify post-2025 APIs against official docs (`npx ctx7@latest`) before use.

## Proposed

- Pin the Dragonfly image to a version tag (currently `latest`).
