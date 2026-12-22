-- +goose Up
-- PPN is a per-tenant setting (owner decision 2026-12-09): OFF by default so existing tenants keep
-- today's totals; the rate is a setting, never hardcoded. A tenant without a row is OFF.
CREATE TABLE sales.tenant_settings (
    tenant_id        UUID         PRIMARY KEY,
    tax_mode         TEXT         NOT NULL DEFAULT 'OFF' CHECK (tax_mode IN ('OFF', 'INCLUSIVE', 'EXCLUSIVE')),
    tax_rate_percent NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (tax_rate_percent >= 0 AND tax_rate_percent <= 100),
    updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    CHECK (tax_mode = 'OFF' OR tax_rate_percent > 0)
);

ALTER TABLE sales.tenant_settings ENABLE ROW LEVEL SECURITY;
ALTER TABLE sales.tenant_settings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON sales.tenant_settings
    USING (tenant_id = current_setting('app.tenant_id', TRUE)::uuid)
    WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);

GRANT SELECT, INSERT, UPDATE, DELETE ON sales.tenant_settings TO pos_app;

-- The sale keeps the mode, rate and PPN amount it was rung up with, so later setting changes never
-- rewrite history. Existing rows are OFF with no PPN.
ALTER TABLE sales.sales
    ADD COLUMN tax_mode         TEXT         NOT NULL DEFAULT 'OFF' CHECK (tax_mode IN ('OFF', 'INCLUSIVE', 'EXCLUSIVE')),
    ADD COLUMN tax_rate_percent NUMERIC(5,2) NOT NULL DEFAULT 0,
    ADD COLUMN tax_amount       NUMERIC(12,2) NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE sales.sales
    DROP COLUMN IF EXISTS tax_amount,
    DROP COLUMN IF EXISTS tax_rate_percent,
    DROP COLUMN IF EXISTS tax_mode;
DROP TABLE IF EXISTS sales.tenant_settings;
