## Summary

<!-- What and why, one or two sentences. -->

## What changed

-

## How verified

<!-- Exact commands and results; CI run links. RED test and GREEN commit hash. Screenshots for UI changes. -->

## Required checks

Must be green before merge (jobs in `.github/workflows/ci.yml`; see `docs/engineering/github-workflow.md`):

- [ ] `image` (docker build of `apps/api/Dockerfile`)
- [ ] `go` (gofmt, vet, golangci-lint, `go test -race ./... -cover` on postgres 18.6 + Dragonfly)
- [ ] `web` (`npm run check` in `apps/admin` and `apps/cashier`; `test:unit` where defined)

## Definition of Done

- [ ] Reviewed PR that references the issue
- [ ] RED test then GREEN commit; hash in the issue (or `n/a (reason)`)
- [ ] Tenant-scoped change has a cross-tenant test
- [ ] Acceptance criteria met, with the named proof included
- [ ] No secrets, tokens or PII in code, logs or fixtures; new dependencies justified here
- [ ] Migration added (applied ones untouched) with Up and Down if schema changed
- [ ] Deliberate ceilings marked `ponytail:` with an issue for the upgrade
- [ ] `docs/FSD_POS.en.md` / ADR updated if behavior, contract or schema changed
- [ ] Commit body lists FR ids (e.g. `FR-POS-04.2`)

Closes #
