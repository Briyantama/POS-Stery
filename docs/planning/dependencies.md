# Dependencies

Actual dependencies are `blocked by` links on GitHub. This file records the known structure. Edges tagged `FSD` come from the spec; the rest are `Proposed`.

## Stage level

```mermaid
flowchart LR
  KIT["stery-kit (sibling repo)"] --> S2["[S2] POS alignment"]
  S2 --> S4["[S4] suite-mode adapters"]
  PLAT["platform IAM/ENT (S1)"] --> S4
```

| From | To | Basis |
|---|---|---|
| `stery-kit` | all POS code | `replace ... => ../../../stery-kit/go`; CI checks it out (`ci.yml`) |
| S2 ports (local adapters) | S4.2 | FSD 2.7: "ports introduced in S2 with local adapters" (FSD) |
| Platform IAM/ENT | S4.2 | Entitlement `pos.stores.max`, `pos.devices.max` (FSD 2.3) |

## Task level

```mermaid
flowchart LR
  S29["S2.9 one module"] --> S213["S2.13 goose"] --> S24["S2.4 WITH CHECK"] --> S26["S2.6 PG integration tests"]
  S28["S2.8 PPN decision"] --> S210["S2.10 sale one tx"] --> S211["S2.11 outbox/streams"] --> S21["S2.1 loyalty in-process"]
  S210 --> S22["S2.2 REST parity"]
  S212["S2.12 opaque session"] --> S214["S2.14 one web app"]
  S212 --> S42["S4.2 suite adapters"]
```

| Edge | Basis |
|---|---|
| S2.10 -> S2.11 -> S2.1 | FSD 2.5/2.7: outbox row inside the sale transaction; loyalty consumes `sale.completed` after commit, idempotent per `sale_id` (FSD) |
| S2.8 -> S2.10 | Tax and receipt fields stored on the sale (FR-POS-04.5, 04.7); Proposed |
| S2.9 -> S2.13 -> S2.4 -> S2.6 | Foundation then policies then tests on real Postgres; Proposed |
| S2.12 -> S2.14 | Web app consumes the session model (FR-POS-01.10, 01.11); Proposed |
| S2.12 -> S4.2 | `suite` mode uses opaque session `stery_session` (D3) (FSD) |

## External

| Dependency | Used for | Risk handling |
|---|---|---|
| PostgreSQL 18 | Data, RLS | [risk-register.md](risk-register.md) |
| Dragonfly | Rate limit, blacklist, events | image unpinned |
| `stery-kit/go`, `@stery/kit` | httpx, authn, pgtenant, events, ratelimit, web proxy | read-only here; changes through that repo |
| GitHub Actions | `image`, `go`, `web` jobs | needs `Briyantama/stery-kit` checkout |

## Rules

- Cross-stage dependency: epic-level link. Story/task dependency: `blocked by` on the issue.
- Do not encode dependencies as prose in the issue; add the link.
- Add or remove an edge here only when the GitHub link changes meaning.
