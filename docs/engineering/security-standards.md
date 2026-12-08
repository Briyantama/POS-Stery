# Security Standards

Sources: [CLAUDE.md](../../CLAUDE.md), [FSD section 8](../FSD_POS.en.md), FR-POS-SEC.1-10.

## Controls

| Area | Rule | Source |
|---|---|---|
| Tenant isolation | RLS `ENABLE` + `FORCE`, policy `tenant_isolation` with `USING` and `WITH CHECK` on every tenant table | FSD SEC.1, SEC.2 |
| Tenant context | Always `WithTenantTx` (`set_config('app.tenant_id'|'app.store_id', ..., true)`). Skipping returns zero rows silently | CLAUDE.md |
| DB roles | `pos_admin` (BYPASSRLS, migrations only); `pos_app` (RLS-bound, all app code) | CLAUDE.md |
| Identity | Tenant and actor ids from `authn.FromContext`, never request body | CLAUDE.md |
| Routes | Public only on purpose (`POST /api/v1/login`, `GET /healthz`); all others `authn.Authenticate`, roles `authn.WithRole` | CLAUDE.md |
| Tokens | Opaque 32-byte refresh, SHA-256 hash stored, `family_id` reuse revokes family; access TTL 10 min, refresh 30 days; jti blacklist `pos:token:blacklist:<sha256(jti)>` | CLAUDE.md |
| Refresh table | `auth.refresh_tokens` has no RLS; use `Rotate(ctx, oldID, newRT)`, never Create + Revoke | CLAUDE.md |
| Login | Email in two tenants fails closed (`auth.resolve_login_tenant` NULL); bcrypt | CLAUDE.md, FSD 2.7 |
| Rate limit | 300/min per IP global, 20/min on `POST /api/v1/login`; body max 4 MB | CLAUDE.md, FSD 01.7 |
| Responses | Authenticated GETs `Cache-Control: no-store`; 500 `internal error`, never `err.Error()`; 404 for cross-tenant | CLAUDE.md |
| Browser | Tokens only in httpOnly cookies via SvelteKit server proxy | CLAUDE.md, SEC.10 |
| Logging | Never log tokens, passwords, PII | CLAUDE.md |
| Secrets | `.env` as `${VAR}` references; `.env.example` placeholders only; `keys/` and `.env` git-ignored | CLAUDE.md, `.env.example` |
| Container | Runs as non-root uid 10001, static binary | `apps/api/Dockerfile` |
| Scanning | ggshield cache ignored (`.cache_ggshield`); alerts reviewed on GitGuardian | git log |

## Known gaps (tracked as tasks, see [epic-breakdown.md](../planning/epic-breakdown.md))

| Gap | Task |
|---|---|
| Policies without `WITH CHECK` | S2.4 |
| Committed secrets rotated and purged from history | S2.5 |
| Cross-tenant integration tests | S2.6 |
| JWT to opaque session | S2.12 |

## PII

Customer name, phone, email are plain text today. Encryption (`kit/piicrypt`) pends decision per UU PDP (FSD 8.2, SEC.8). Do not log or export them.

## Definition of Done

- [ ] New route is authenticated or listed as intentionally public
- [ ] Role enforced with `authn.WithRole`
- [ ] New tenant table: `ENABLE` + `FORCE` RLS, `tenant_isolation` policy with `WITH CHECK`, cross-tenant test
- [ ] No secret, token or PII in code, logs, fixtures, commit
- [ ] Input validated at the HTTP boundary (422) before reaching `domain/`
- [ ] New dependency justified in the PR

## Proposed

- Run `golang.org/x/vuln` `govulncheck` and `npm audit` in CI (neither is in `ci.yml` today).
- Dependabot for `gomod` and `npm` (no `.github/dependabot.yml` exists).
