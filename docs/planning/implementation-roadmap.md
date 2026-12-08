# Implementation Roadmap

Order of work, not status. Status lives in GitHub ([github-workflow.md](../engineering/github-workflow.md)). Dates are not planned in the repo; none are given here. Task map: [epic-breakdown.md](epic-breakdown.md).

## Stages (suite-wide)

| Stage | Name | POS scope |
|---|---|---|
| S0 | Documents + SELA closed-beta closure | none in this repo's tasks |
| S1 | stery-kit extraction + platform IAM/ENT | `stery-kit` is the shared base POS imports |
| S2 | POS alignment | Epic `[S2]`, tasks S2.1-S2.21 |
| S3 | HRIS alignment | other repo |
| S4 | Suite-mode adapters + billing + console | Epic `[S4]`, task S4.2 |
| S5 | Cross-product integrations + onboarding | outside this repo's task list |

```mermaid
flowchart LR
  S1["S1 stery-kit + platform IAM/ENT"] --> S2["S2 POS alignment"] --> S4["S4 suite-mode adapters"] --> S5["S5 integrations"]
```

## S2 workstreams (FSD 2.7, in order)

| WS | Content | Gate item (BRD 12.1) | Tasks (Proposed mapping) |
|---|---|---|---|
| WS-1 | Security and hygiene fixes (can run earlier) | G5, G7, G8 partial | S2.5, S2.15, S2.17, S2.18, S2.19, S2.20, S2.21 |
| WS-2 | `apps/api` foundation and database (goose, PG18, tenantdb) | G4, G6 | S2.9, S2.13, S2.4, S2.6 |
| WS-3 | Move modules 01-03 and 05-07 | | S2.12, S2.7, S2.16 |
| WS-4 | Transactional sale and loyalty | G1 | S2.10, S2.11, S2.1 |
| WS-5 | Full REST surface | G2 | S2.2 |
| WS-6 | Single `apps/web` and offline | | S2.14 |
| WS-7 | CI `check.sh` | G3 | S2.3 |
| WS-8 | PPN/receipt decision | G8 | S2.8 |

```mermaid
flowchart LR
  WS1[WS-1] --> WS2[WS-2] --> WS3[WS-3] --> WS4[WS-4] --> WS5[WS-5] --> WS6[WS-6]
  WS2 --> WS7[WS-7]
  WS8[WS-8] --> WS4
```

WS order is from the FSD; the edges WS8 -> WS4 and WS2 -> WS7 are Proposed.

## Release gates

Gate items G1-G8 are defined in [BRD_POS.en.md](../BRD_POS.en.md) section 12.1 and referenced from the FSD. A stage closes when its tasks are Done and the gate items they cover are verified (see [github-workflow.md](../engineering/github-workflow.md) Definition of Done).

## Outside this repo's task list (FSD target, no task id yet)

| Item | FSD | Note |
|---|---|---|
| 08 NTF notification | 4.08 | Not started |
| 09 AI forecasting | 4.09 | Not started, PRD phase 2/3 |
| Offline cashier queue | 7.3, FR-POS-04.12 | No task in tracker |
| Audit trail, PII encryption | SEC.7, SEC.8 | Pending owner decisions |

New work: add an issue per [github-workflow.md](../engineering/github-workflow.md#5-adding-new-work), never edit `tracker.json`.
