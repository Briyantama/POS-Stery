-- +goose Up
-- Transactional outbox (ADR-0003): Sale.Completed is written in the sale's transaction and relayed to
-- the Dragonfly stream after commit. The relay reads every tenant's rows, so the policy also admits a
-- session that sets app.relay = 'on' (only internal/outbox does).
-- ponytail: a GUC, not a dedicated BYPASSRLS role; any pos_app session could set it, so move the relay to
-- its own role if the app role is ever exposed to untrusted SQL.
CREATE TABLE sales.outbox (
    id           UUID        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id    UUID        NOT NULL,
    event_type   TEXT        NOT NULL,
    payload      JSONB       NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ
);
CREATE INDEX idx_outbox_unpublished ON sales.outbox (created_at) WHERE published_at IS NULL;
ALTER TABLE sales.outbox ENABLE ROW LEVEL SECURITY;
ALTER TABLE sales.outbox FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.outbox
    USING (tenant_id = current_setting('app.tenant_id', TRUE)::uuid OR current_setting('app.relay', TRUE) = 'on')
    WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid OR current_setting('app.relay', TRUE) = 'on');
GRANT SELECT, INSERT, UPDATE, DELETE ON sales.outbox TO pos_app;

-- +goose Down
DROP TABLE IF EXISTS sales.outbox;
