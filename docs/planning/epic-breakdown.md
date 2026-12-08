# Epic Breakdown

Work is tracked only on GitHub (Issues in this repo + Project #1 "Stery Suite"). This file defines the hierarchy and the map of stages, modules and tasks. It carries no status. Source: the frozen archive `docs/tracking/tracker.json` in the suite repo (rows with `product == "POS"`), migrated by `scripts/tracker_to_issues.py`. Workflow: [github-workflow.md](../engineering/github-workflow.md).

## Hierarchy

```mermaid
flowchart TD
  SUITE["stery-suite-saas: stage epic S2 / S4 (cross-repo)"] --> E2["Epic [S2] POS alignment"]
  SUITE --> E4["Epic [S4] Suite-mode adapters (POS part)"]
  E2 --> AUTH["Story [S2-POS-01] AUTH"]
  E2 --> PRD["Story [S2-POS-02] PRD"]
  E2 --> INV["Story [S2-POS-03] INV"]
  E2 --> SAL["Story [S2-POS-04] SAL"]
  E2 --> SUP["Story [S2-POS-05] SUP"]
  E2 --> CUS["Story [S2-POS-06] CUS"]
  E2 --> RPT["Story [S2-POS-07] RPT"]
  E2 --> SEC["Story [S2-POS-SEC] SEC"]
  E4 --> A4["Story [S4-POS-01] AUTH"]
  SAL --> T["Task [S2.10] ..."]
```

| Level | ID | Rule |
|---|---|---|
| Epic | `[S2]`, `[S4]` | Stage. Sub-issue of the suite-repo stage epic |
| Story | `[<stage>-POS-<module>]` | One FSD module per stage. Modules: 01 AUTH, 02 PRD, 03 INV, 04 SAL, 05 SUP, 06 CUS, 07 RPT, 08 NTF, 09 AI, SEC |
| Task | `[S2.n]` | Tracker id, one PR. Never reused or renumbered |

Placement rule: a task goes under the module of its **first FR** in the tracker; cross-module tasks list the other FRs. Stories exist only where tasks exist (08 NTF and 09 AI are Not started in the FSD and have no task).

## Stages

| Stage | Name (tracker milestone) | Epic |
|---|---|---|
| S2 | POS alignment | `[S2] POS alignment` |
| S4 | Suite-mode adapters + billing + console (POS part: adapters) | `[S4] POS suite-mode adapters` |

## Tasks per module (stage S2)

| Story | Task | Title | FRs |
|---|---|---|---|
| 01 AUTH | S2.12 | JWT replaced by opaque session | FR-POS-01.10, FR-SUI-01.4 |
| 01 AUTH | S2.14 | Admin and cashier merged into one web app | FR-POS-01.3, 01.11, 04.10 |
| 01 AUTH | S2.21 | HIGH: refresh rotation race and cashier sid | FR-POS-01.4, 01.2 |
| 02 PRD | S2.20 | HIGH: cross-tenant category_id | FR-POS-02.1 |
| 03 INV | S2.18 | HIGH: negative stock | FR-POS-03.2 |
| 04 SAL | S2.2 | REST parity with module operations | FR-POS-04.8, 05.4, 02.3, 02.6, 03.7 |
| 04 SAL | S2.8 | PPN and receipt decision recorded | FR-POS-04.5, 04.7 |
| 04 SAL | S2.10 | Sale saga becomes one DB transaction | FR-POS-04.2, 04.3 |
| 04 SAL | S2.11 | NATS to Dragonfly streams and outbox | FR-POS-04.9, 03.5, 05.7 |
| 04 SAL | S2.15 | HIGH: sales trusts client price | FR-POS-04.4, 04.1 |
| 05 SUP | S2.19 | HIGH: receive_stock non-atomic | FR-POS-05.5 |
| 06 CUS | S2.1 | Loyalty in-process after sale commit | FR-POS-06.3, 04.9 |
| 06 CUS | S2.17 | HIGH: cashier could mint loyalty points | FR-POS-06.3 |
| 07 RPT | S2.7 | Fake dashboard data removed | FR-POS-07.4, 07.3 |
| 07 RPT | S2.16 | HIGH: sales report GROUP BY and range | FR-POS-07.1, 07.2 |
| SEC | S2.3 | CI green with SELA check.sh pattern | FR-POS-SEC.4 |
| SEC | S2.4 | RLS WITH CHECK on every policy | FR-POS-SEC.2, SEC.1 |
| SEC | S2.5 | Committed secrets rotated and purged | FR-POS-SEC.6 |
| SEC | S2.6 | Postgres integration tests run | FR-POS-SEC.4 |
| SEC | S2.9 | One Go module for the API (delta 2.7.2) | FR-SUI-01.4 |
| SEC | S2.13 | golang-migrate to embedded goose | FR-POS-SEC.1 |

## Tasks per module (stage S4)

| Story | Task | Title | FRs |
|---|---|---|---|
| 01 AUTH | S4.2 | POS suite-mode adapters and tenants.org_id link | FR-SUI-08.1, 08.3, 02.6, 02.9 |

## Proposed

- S2.9 (no `FR-POS-*`) is placed under SEC; it is stack alignment (ADR-0001). Move if the owner prefers a dedicated story.
- S4.2 is placed under 01 AUTH (FSD 2.7 lists modules 01, 05, 08 for suite adapters).
- S2.2 under SAL by first-FR rule although it spans 02, 03, 04, 05.

## Definition of Done (epic)

See [github-workflow.md](../engineering/github-workflow.md#epic).
