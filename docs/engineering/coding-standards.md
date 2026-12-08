# Coding Standards

Source of truth: [CLAUDE.md](../../CLAUDE.md) "Conventions" and "Invariants". Repo conventions beat generic advice. Tag `Proposed` = no repo source yet.

## Go (`apps/api`, Go 1.27.3)

| Rule | Source |
|---|---|
| One module `github.com/Briyantama/POS-Stery`; packages `services/<name>` with `domain/`, `application/{commands,queries}/`, `infrastructure/`, `http.go` | CLAUDE.md Layout |
| Business rules only in `domain/` and `application/commands/`; `infrastructure/` and `http.go` hold none | CLAUDE.md |
| Handlers respond only via `httpx.WriteSuccess` / `httpx.WriteError`; unexpected error -> 500 `internal error`, never `err.Error()` | CLAUDE.md |
| Tenant and actor ids from `authn.FromContext`, never from the body | CLAUDE.md |
| Wrap errors with `%w` | CLAUDE.md |
| Logging `log/slog` `InfoContext`/`ErrorContext`, add `tenant_id`; never log tokens, passwords, PII | CLAUDE.md |
| Config: `config.Load(getenv)`, fail fast, secrets redacted | `internal/config`, FSD 2.1 #12 |
| `gofmt -l .` empty, `go vet ./...`, `golangci-lint run` clean (v2.15.0 in CI) | `scripts/check.sh`, `ci.yml` |
| Money: integer rupiah units in Go, `NUMERIC(12,2)` in DB. No `float64` | FSD 2.7 (target) |
| Routes registered per package via `HTTPHandler.Register(mux)` as `"VERB /api/v1/..."` | CLAUDE.md |

Pinned APIs: `net/http` ServeMux method patterns, pgx/v5 raw SQL, go-redis/v9, goose v3.26.0 ([tech-stack.md](../architecture/tech-stack.md)). sqlc exists only in `services/auth` (`sqlc.yaml`); do not extend it (Proposed: FSD 2.7 plans raw SQL).

## Shared code

`stery-kit` is read-only from this repo. Need a change there: open an issue in that repo. Do not copy its code here.

## SvelteKit (`apps/admin`, `apps/cashier`, `packages/ui`)

| Rule | Source |
|---|---|
| Svelte 5, SvelteKit 2, TypeScript 6, Vite 8, Node >= 20.19 | `package.json` |
| Browser reaches the API only through the SvelteKit server proxy `/api/[...path]` | CLAUDE.md |
| Tokens only in server-side httpOnly cookies; never `localStorage` | CLAUDE.md, FSD SEC.10 |
| `npm run check` (svelte-kit sync + svelte-check) clean | `scripts/check.sh` |
| `npm run lint` = prettier + eslint | `package.json` |
| Shared components in `packages/ui`; it publishes types from `dist/` (built, gitignored) | `ci.yml` |
| Design tokens and UI rules follow [DESIGN.md](../../DESIGN.md) | repo |

## Design rules

- Small interfaces owned by the caller; compose, do not inherit.
- No interface with one implementation unless it is a real boundary (DB, Dragonfly, clock, other module port).
- Duplicate twice, abstract on the third.
- Deliberate ceiling: comment `// ponytail: <ceiling>, <upgrade path>` and file an issue.

## Review checklist

- [ ] Tenant helper (`WithTenantTx`) used in every tenant repository
- [ ] No business logic in `http.go` / `infrastructure/`
- [ ] Error text is a fixed short sentence
- [ ] No new dependency without a PR justification
- [ ] Commit body names FR ids ([github-workflow.md](github-workflow.md))
- [ ] Tests accompany behavior ([testing-strategy.md](testing-strategy.md))
