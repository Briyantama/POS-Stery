-- +goose Up
-- Postgres reuses USING as the check when WITH CHECK is omitted; state it on every tenant_isolation policy.
ALTER POLICY tenant_isolation ON product.categories WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);
ALTER POLICY tenant_isolation ON inventory.stock_thresholds WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);
ALTER POLICY tenant_isolation ON sales.sale_items WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);
ALTER POLICY tenant_isolation ON sales.receipts WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);
ALTER POLICY tenant_isolation ON supplier.purchase_orders WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);
ALTER POLICY tenant_isolation ON supplier.purchase_order_items WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);
ALTER POLICY tenant_isolation ON customer.loyalty_points WITH CHECK (tenant_id = current_setting('app.tenant_id', TRUE)::uuid);

-- +goose Down
-- Behavior-neutral: the implicit check equals USING, so there is nothing to revert.
SELECT 1;
