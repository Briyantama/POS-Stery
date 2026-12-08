# POS-Stery Documentation

Multi-tenant POS SaaS (Go API + SvelteKit). Docs carry **no work status**: status lives in GitHub Issues and Project #1 "Stery Suite" ([workflow](engineering/github-workflow.md)).

## Reading order

1. [PRD](../PRD.md) (what), [PRODUCT](../PRODUCT.md), [DESIGN](../DESIGN.md)
2. [FSD](FSD_POS.en.md) (technical reference; FR ids)
3. [System architecture](architecture/system-architecture.md), [tech stack](architecture/tech-stack.md), [ADRs](architecture/adr/README.md)
4. [GitHub workflow](engineering/github-workflow.md), then the standards below
5. [Epic breakdown](planning/epic-breakdown.md), [roadmap](planning/implementation-roadmap.md)

## Index

| Area | Doc | Purpose |
|---|---|---|
| Existing | [BRD_POS.en.md](BRD_POS.en.md) / [id](BRD_POS.id.md) | Business requirements |
| Existing | [FSD_POS.en.md](FSD_POS.en.md) / [id](FSD_POS.id.md) | Functional spec. `scripts/build_tracker.py` (suite repo) parses the `.en.md`: never move or rename |
| Existing | [adr/](adr/0001-single-module-go-api-on-sela-stack.md) | The ADR files (0001, 0002), kept in place; indexed in [architecture/adr/README.md](architecture/adr/README.md) |
| Existing | [aidlc/](aidlc/README.md) | AI-DLC intents and audit |
| Existing | [security/grpc-transport-security.md](security/grpc-transport-security.md) | Superseded by ADR-0001 (gRPC removed) |
| Existing | [design-audit-2026-11-11.md](design-audit-2026-11-11.md), [rerun](design-audit-2026-11-11-rerun.md) | UI audit |
| Root | [PRD.md](../PRD.md), [PRODUCT.md](../PRODUCT.md), [DESIGN.md](../DESIGN.md), [CLAUDE.md](../CLAUDE.md), [README.md](../README.md) | Product spec, product/design context, agent guide, overview |
| Architecture | [system-architecture.md](architecture/system-architecture.md) | Runtime, modules, data flow |
| Architecture | [tech-stack.md](architecture/tech-stack.md) | Pinned versions with sources |
| Engineering | [github-workflow.md](engineering/github-workflow.md) | Tracker model, IDs, DoD, branches, PRs |
| Engineering | [coding-standards.md](engineering/coding-standards.md) | Go and Svelte rules |
| Engineering | [testing-strategy.md](engineering/testing-strategy.md) | Test levels and CI gates |
| Engineering | [security-standards.md](engineering/security-standards.md) | Auth, RLS, secrets, logging |
| Engineering | [api-standards.md](engineering/api-standards.md) | REST contract |
| Engineering | [database-standards.md](engineering/database-standards.md) | Migrations, RLS, queries |
| Engineering | [design-patterns.md](engineering/design-patterns.md) | Patterns in use and rejected |
| Engineering | [scalability-and-maintainability.md](engineering/scalability-and-maintainability.md) | Ceilings and seams |
| Planning | [epic-breakdown.md](planning/epic-breakdown.md) | Stage -> module -> task map |
| Planning | [implementation-roadmap.md](planning/implementation-roadmap.md) | Stage order |
| Planning | [dependencies.md](planning/dependencies.md) | Epic and external dependencies |
| Planning | [risk-register.md](planning/risk-register.md) | Risks and mitigations |
| GitHub | [.github/pull_request_template.md](../.github/pull_request_template.md), [ISSUE_TEMPLATE/](../.github/ISSUE_TEMPLATE/epic.md) | PR and issue templates |

## Not produced

| Doc | Reason |
|---|---|
| `planning/traceability.md` | Generated later |
| `design/ui-guidelines.md` | UI rules already live in [DESIGN.md](../DESIGN.md) and the design audits |
| Frontend/e2e test doc | No Playwright or Vitest setup in `apps/*/package.json`; covered in [testing-strategy.md](engineering/testing-strategy.md) |

Rule: a rule or number in these docs must trace to the Makefile, CI, `CLAUDE.md`, manifests, FSD/PRD/BRD, ADRs or source. Anything else is tagged `Proposed`.
