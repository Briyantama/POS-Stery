# ADR-0003: Transactional outbox in front of the Dragonfly stream

**Status:** Proposed
**Date:** 2026-12-09
**Deciders:** Owner (pending review); builds on decision D3 and ADR-0002
**Supersedes:** none (refines the "publish after commit" rule of ADR-0002)

---

## Context

ADR-0002 publishes events to the Dragonfly stream `pos:events` after the database commit, best-effort. A crash or a Dragonfly outage between the commit and the `XADD` loses the event silently: a sale commits and `Sale.Completed` never appears. FSD 2.5 and flow 7.1 step 7 want the event written inside the business transaction (D6), and FR-POS-04.9 wants loyalty to consume `Sale.Completed`. Issue #3 (S2.11).

## Decision

1. **Outbox table** `sales.outbox` (one per producing schema; start with sales):
   `id UUID PK DEFAULT uuidv7()` (also the envelope `event_id`), `tenant_id`, `event_type`, `payload JSONB` (the full `events.Envelope`), `created_at`, `published_at TIMESTAMPTZ NULL`. RLS `ENABLE` + `FORCE`, policy with `USING` and `WITH CHECK` on `tenant_id`. Partial index on `(created_at) WHERE published_at IS NULL`.
2. **Write in the sale transaction.** `SaleRepository.Create` inserts the outbox row next to the sale, items, receipt (same `WithTenantTx`). The sale and its event commit or roll back together. `CreateSaleHandler` stops calling the publisher directly.
3. **Relay.** One in-process goroutine in `cmd/api` (ticker, for example 1 s) claims a batch with `SELECT ... WHERE published_at IS NULL ORDER BY created_at LIMIT 100 FOR UPDATE SKIP LOCKED`, calls the existing `events.Publisher.Publish` per row, sets `published_at = now()` for the rows that went out, commits. A failed `XADD` leaves the row for the next tick. Several API instances are safe because of `SKIP LOCKED`.
   The relay reads every tenant's rows, so it runs on a connection that bypasses RLS (`pos_admin` or a dedicated `pos_relay` role with `BYPASSRLS` on the outbox only). Choosing the role is part of the implementation task.
4. **Delivery is at least once.** A crash after `XADD` but before the commit republishes. Consumers therefore dedupe on `event_id`.
5. **Idempotent consumer.** Each consumer group keeps `processed_events (consumer TEXT, event_id UUID, processed_at, PRIMARY KEY (consumer, event_id))` and inserts into it in the same transaction as its side effect; a duplicate key means already handled and it acks. `events.RunConsumer` (stery-kit) already acks only after the handler returns nil and reclaims stale entries. The loyalty consumer additionally has `UNIQUE (tenant_id, sale_id)` (migration 0062).
6. **Retention.** A daily `DELETE FROM sales.outbox WHERE published_at < now() - interval '7 days'` keeps the table small.

## Consequences

- No lost `Sale.Completed` after a commit; the price is one extra insert per sale and a relay goroutine.
- Event latency becomes the relay tick (about 1 s) instead of immediate.
- Ordering is per `created_at` within one relay batch only; consumers must not rely on global order.
- `Product.LowStock`, `Inventory.Replenished`, `Customer.New` stay on publish-after-commit until each producer moves to an outbox the same way (one table per schema, same relay code).
- No new infrastructure. Nothing in `stery-kit` changes: the relay uses `events.Publisher` as is.

## Alternatives considered

- **Keep publish-after-commit (ADR-0002).** Simple but loses events on crash or Dragonfly outage; rejected for `Sale.Completed` because loyalty depends on it.
- **Postgres `LISTEN/NOTIFY` instead of a ticker.** Lower latency, but notifications are lost while no listener is connected, so a ticker is still needed. Can be added on top later.
- **One global `public.outbox` table.** Fewer tables, but crosses schema ownership (CLAUDE.md: no cross-schema coupling). Rejected.
- **Logical replication / CDC (Debezium).** New infrastructure for one event type. Rejected.

## Implementation estimate

About 1 to 1.5 days: migration (outbox + processed_events, with Down), `SaleRepository.Create` outbox insert, relay (claim, publish, mark) with a unit test on a fake publisher plus one real-PG test for `SKIP LOCKED` claiming, wiring and shutdown in `cmd/api`, a role decision for the relay connection, and removing the direct publish from `CreateSaleHandler`. The loyalty consumer is a separate task (FR-POS-04.9).
