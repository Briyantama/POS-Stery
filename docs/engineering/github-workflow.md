# GitHub Workflow

GitHub Issues in this repo and user Project #1 "Stery Suite" ([link](https://github.com/users/Briyantama/projects/1), shared by the five suite repos) are the only work tracker. Docs never carry work status. Epic map: [epic-breakdown.md](../planning/epic-breakdown.md).

Cross-repo rollup: `Briyantama/stery-suite-saas` holds stage epics S0-S5. This repo's epics are sub-issues of those.

Provenance: issues were created by the suite scripts `scripts/tracker_to_issues.py` and `scripts/split_issues_per_repo.py` from `docs/tracking/tracker.json` (suite repo), now a **frozen migration archive**. Do not edit it.

## 1. Hierarchy and IDs

```mermaid
flowchart TD
  E["Epic  [S2] POS alignment"] --> S["Story  [S2-POS-04]"] --> T["Task  [S2.11]"]
```

| Level | ID | Meaning |
|---|---|---|
| Epic | `[S2]`, `[S4]` | Stage, titled `[S2] POS alignment` |
| Story | `[S2-POS-04]` | FSD module in a stage. Codes from [FSD section 4](../FSD_POS.en.md): 01 AUTH, 02 PRD, 03 INV, 04 SAL, 05 SUP, 06 CUS, 07 RPT, 08 NTF, 09 AI, SEC (cross-module security) |
| Task | `[S2.11]` | Keeps the tracker id. One task = one PR |

- Native sub-issues: stories under epics, tasks under stories. Dependencies use "blocked by" links.
- Task ids are never reused or renumbered.

## 2. Types and labels

| Level | Issue type | Labels |
|---|---|---|
| Epic, Story | `Feature` | `type:epic` / `type:story`, `stage:<id>`, `product:POS` |
| Task | `Task` | `type:task`, `stage:<id>`, `product:POS` |
| Bug | `Bug` | `product:POS` |

Progress labels: `status:in-progress`, `status:pending-verification`.

## 3. Project Status

| Status | Meaning |
|---|---|
| Todo | Not started |
| In Progress | Branch or draft PR exists (`status:in-progress`) |
| Pending Verification | Implemented, a stated check is still open; issue stays open (`status:pending-verification`) |
| Done | Issue closed |

A task is Completed only with a GREEN commit hash, or `n/a (reason)` for non-code work.

## 4. Titles, branches, commits, PRs

- Title `[ID] Title`, verb-first for tasks.
- Branch `<type>/<issue>-<slug>`, e.g. `fix/142-sales-server-price`. Types: `feat fix docs refactor test chore perf build ci`.
- [Conventional Commits](https://www.conventionalcommits.org/): `fix(sales): price lines from catalogue`. FR ids go in the body so `git log --grep "FR-POS-04"` works.
- One task = one PR, body has `Closes #N`. Template: [.github/pull_request_template.md](../../.github/pull_request_template.md).
- Required CI jobs (from `.github/workflows/ci.yml`): `image`, `go`, `web`.

## Definition of Done

### Epic

- [ ] All child stories closed
- [ ] Every FR the epic owns is covered by a closed task (`git log --grep "FR-POS-"`)
- [ ] Acceptance demonstrated, evidence linked in the issue
- [ ] FSD, ADRs and standards affected by the epic updated
- [ ] No open decision left without a recorded ADR or FSD entry

### Story

- [ ] All child tasks closed
- [ ] Story acceptance criteria verified by the proof each names (test, migration, command output)
- [ ] Cross-tenant test exists for any new tenant data path ([testing-strategy.md](testing-strategy.md))
- [ ] Contract changes reflected in [FSD_POS.en.md](../FSD_POS.en.md) (PRD first if scope changes, per PRD section 20)
- [ ] Follow-ups filed as new issues, not left as TODOs in code

### Task

- [ ] PR merged via review, `Closes #N`
- [ ] RED test then GREEN commit; hash recorded in the issue (or `n/a (reason)`)
- [ ] `go` and `web` CI jobs green (gofmt, vet, golangci-lint, `go test -race -cover`, `npm run check`)
- [ ] Acceptance criteria met with the named proof
- [ ] No secrets in code, logs or fixtures ([security-standards.md](security-standards.md))
- [ ] Deliberate ceilings marked `ponytail:` with an issue for the upgrade
- [ ] Migration added (never edited) if schema changed ([database-standards.md](database-standards.md))

## 5. Adding new work

1. Search all issue states: `is:issue "[S2" in:title` plus keywords.
2. Pick the owning stage epic and FSD module story; if none fits, add a story first.
3. Next free ID: highest `[S2.n]` in the tracker/issues plus 1. Never reuse.
4. Create with title `[ID] Title`, labels, type, parent, blocked-by links, Project #1 Status Todo.
5. Body sections in order: Summary, Scope, Expected outcome, Requirements (FR ids), Acceptance criteria, Definition of Done, Dependencies.
6. Scope change: update `PRD.md` first, then FSD, then issues.
