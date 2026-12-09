# Architecture Decision Records

ADR files live in [../../adr/](../../adr/0001-single-module-go-api-on-sela-stack.md) and stay there (referenced by the FSD and `CLAUDE.md`). This is the index. Do not renumber or rewrite ADRs; supersede with a new one.

| ADR | Title | Date | Summary |
|---|---|---|---|
| [0001](../../adr/0001-single-module-go-api-on-sela-stack.md) | Single-module Go API on the SELA stack | 2026-11-08 | Eight Go processes (chi gateway + six gRPC services, `go.work`) collapse into one module `apps/api` on stdlib ServeMux, goose, `log/slog`, shared `stery-kit`. Supersedes [grpc-transport-security.md](../../security/grpc-transport-security.md) |
| [0002](../../adr/0002-dragonfly-streams-replace-nats-jetstream.md) | Dragonfly streams replace NATS JetStream | 2026-11-08 | Events go to Dragonfly stream `pos:events` after commit; NATS `POS_EVENTS` removed |
| [0003](../../adr/0003-transactional-outbox-to-dragonfly-stream.md) | Transactional outbox in front of the Dragonfly stream | 2026-12-09 | `sales.outbox` row written in the sale transaction, `SKIP LOCKED` relay publishes to `pos:events`, consumers dedupe on `event_id` via `processed_events` |

0001 and 0002 are `Accepted` in their own headers; 0003 is `Proposed`.

## When to write one

Stack or version change, module boundary, auth/tenancy/payment path, new infrastructure component, cross-repo contract. See [design-patterns.md](../../engineering/design-patterns.md).

## Format (from the existing ADRs)

Header: `Status`, `Date`, `Deciders`, optional `Supersedes`. Sections: Context, Decision, Consequences, Alternatives considered.

## Process

- [ ] Next free number, file `docs/adr/NNNN-slug.md`
- [ ] Add a row above
- [ ] Link from the task that implements it
- [ ] Supersede by a new ADR, never by editing

## Pending decisions (in the FSD, not yet ADRs)

PPN and receipt (task S2.8, D-POS-01), opaque session (S2.12), outbox (S2.11 follow-up), observability D11. File an ADR when decided.
