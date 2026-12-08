# Risk Register

Risks from the FSD (sections 1.4, 2, 8, 9) and the repo. Likelihood/impact ratings are not assigned in the repo: tagged `Proposed`. No status here; closure is tracked on the linked task.

| ID | Risk | Source | Mitigation | Task | Rating (Proposed) |
|---|---|---|---|---|---|
| R1 | Secrets committed in tracked files (`ecosystem.config.cjs`, `0001_bootstrap.sql`) and git history | FSD 2.7, SEC.6 | Rotate, purge history, `.env` + `.env.example` only; ggshield cache ignored | S2.5 | High |
| R2 | RLS policies without `WITH CHECK` allow cross-tenant writes | FSD 2.1 #6, SEC.2 | Add `WITH CHECK` to every policy | S2.4 | High |
| R3 | Tenant context unproven on real PostgreSQL; zero rows silently if `WithTenantTx` skipped | CLAUDE.md, SEC.4 | Cross-tenant integration tests in CI | S2.6 | High |
| R4 | Sales trust client price; negative or manipulated totals | FSD 04.4 | Server-side pricing, discount limits | S2.15 | High |
| R5 | Non-atomic sale/receive; double stock or lost stock on failure | FSD 7.1, 7.2 | One DB transaction, idempotency key | S2.10, S2.19 | High |
| R6 | Events lost or double-processed (best-effort publish, no consumers) | ADR-0002, FSD 2.5 | Outbox + idempotent consumers | S2.11 | Medium |
| R7 | Loyalty points minted by wrong role or twice | FSD 06.3 | Admin-only, unique per `sale_id` (0062) | S2.17, S2.1 | Medium |
| R8 | Refresh rotation race / token reuse | CLAUDE.md invariants | `Rotate`, family revocation; move to opaque session | S2.21, S2.12 | Medium |
| R9 | Build depends on sibling `stery-kit` checkout; breakage upstream blocks CI | `go.mod` replace, `ci.yml` | Pin via checkout ref (none today); coordinate changes in that repo | | Medium |
| R10 | Dragonfly image `latest` (unpinned) changes behavior | `deploy/docker-compose.yml` | Pin a tag | | Low |
| R11 | Customer PII in plain text (UU PDP) | FSD 8.2, SEC.8 | Decision then encryption + blind index | | Medium |
| R12 | NFR targets `tbd` (performance, availability, RPO/RTO) | FSD 9 | Owner decision before commitments | | Medium |
| R13 | No offline queue; cashier blocked when offline | FSD 7.3, NFR-POS-10 | IndexedDB queue | | Medium |
| R14 | No coverage floor, no frontend unit/e2e tests | `check.sh`, `package.json` | See [testing-strategy.md](../engineering/testing-strategy.md) Proposed | S2.3 | Medium |
| R15 | Two SSR web apps diverge from the target single app | FSD 2.7 | Merge | S2.14 | Low |

## Process

- [ ] New risk: add a row with source and mitigation; link the task if one exists
- [ ] Risk accepted or closed: record the outcome in the linked issue, then remove the row in a docs PR
- [ ] Security-relevant risks reviewed before each stage closes
