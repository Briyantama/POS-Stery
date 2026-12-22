# ADR-0004: PPN as a per-tenant setting

**Status:** Accepted (owner decision, 2026-12-09); rate value and rounding rule still open
**Deciders:** Owner
**Closes:** D-POS-01, S2.8, gate G8 (PPN part)

## Decision

1. PPN is a per-tenant (merchant) setting `sales.tenant_settings`: `tax_mode` in `OFF | INCLUSIVE | EXCLUSIVE`, `tax_rate_percent`. Default OFF; a tenant without a row is OFF, so existing totals do not change.
2. INCLUSIVE: item prices already contain PPN, PPN is extracted. EXCLUSIVE: PPN is added on top.
3. The sale stores the mode, rate and amount it was rung up with (`sales.sales.tax_mode`, `tax_rate_percent`, `tax_amount`); later setting changes never rewrite history. The receipt shows them.
4. The rate is a setting, never hardcoded. Not per product or per store.

## Still open

- The rate value and the rounding rule (accountant). Interim: round to cents half away from zero over the whole sale (`domain/tax.go`, marked `ponytail:`).
- e-faktur obligation.
- PPN on SELA/HRIS invoices (OQ-F6) is out of scope here.

## Evidence

Migration `0043_sales_tax_settings.sql`; `apps/api/services/sales/domain/tax.go` and `tax_test.go`; `../docs/planning/risk-register.md` OQ-8.
