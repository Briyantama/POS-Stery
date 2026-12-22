-- +goose Up
-- Idempotent consumers (ADR-0003): a consumer records each event id in the same transaction as its
-- side effect, so a redelivered event is recognised and skipped.
CREATE TABLE customer.processed_events (
    consumer     TEXT        NOT NULL,
    event_id     UUID        NOT NULL,
    tenant_id    UUID        NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (consumer, event_id)
);
ALTER TABLE customer.processed_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE customer.processed_events FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON customer.processed_events
    USING (tenant_id = current_setting('app.tenant_id', TRUE)::uuid)
    WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);
GRANT SELECT, INSERT, UPDATE, DELETE ON customer.processed_events TO pos_app;

-- +goose Down
DROP TABLE IF EXISTS customer.processed_events;
