-- +goose Up
-- Append-only stock ledger (FR-POS-03.3): one row per quantity change, written in the same
-- transaction as the change. pos_app may insert and read, never rewrite history.
CREATE TABLE inventory.stock_movements (
    id         UUID        PRIMARY KEY DEFAULT uuidv7(),
    tenant_id  UUID        NOT NULL,
    store_id   UUID        NOT NULL,
    product_id UUID        NOT NULL,
    delta      BIGINT      NOT NULL CHECK (delta <> 0),
    reason     TEXT        NOT NULL CHECK (reason IN ('SALE', 'RECEIPT', 'ADJUSTMENT')),
    ref_id     TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_stock_movements_product
    ON inventory.stock_movements (tenant_id, store_id, product_id, created_at DESC, id DESC);

ALTER TABLE inventory.stock_movements ENABLE ROW LEVEL SECURITY;
ALTER TABLE inventory.stock_movements FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON inventory.stock_movements
    USING (tenant_id = current_setting('app.tenant_id', TRUE)::uuid)
    WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);

REVOKE UPDATE, DELETE ON inventory.stock_movements FROM pos_app;

-- +goose Down
DROP TABLE IF EXISTS inventory.stock_movements;
