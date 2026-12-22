package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	invdomain "github.com/Briyantama/POS-Stery/services/inventory/domain"
	invpg "github.com/Briyantama/POS-Stery/services/inventory/infrastructure/postgres"
	"github.com/Briyantama/POS-Stery/services/sales/domain"
	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"
)

// SaleRepository is the PostgreSQL implementation of domain.SaleRepository.
// All operations run inside pgtenant.WithTenantTx to activate RLS policies.
type SaleRepository struct {
	pool *pgxpool.Pool
}

// NewSaleRepository creates a SaleRepository backed by the given connection pool.
func NewSaleRepository(pool *pgxpool.Pool) *SaleRepository {
	return &SaleRepository{pool: pool}
}

// Create persists the sale, its line items and receipt and deducts stock for every item in one
// transaction: a failure anywhere (including insufficient stock) rolls everything back.
func (r *SaleRepository) Create(ctx context.Context, sale *domain.Sale, items []domain.SaleItem, receipt *domain.Receipt) error {
	storeID := sale.StoreID.String()
	return pgtenant.WithTenantTx(ctx, r.pool, sale.TenantID.String(), storeID, func(tx pgx.Tx) error {
		// Insert sale
		var customerID *string
		if sale.CustomerID != nil {
			s := sale.CustomerID.String()
			customerID = &s
		}

		_, err := tx.Exec(ctx,
			`INSERT INTO sales.sales
				(id, tenant_id, store_id, cashier_id, customer_id,
				 subtotal, discount_amount, tax_mode, tax_rate_percent, tax_amount, total, status, notes, completed_at, created_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`,
			sale.ID, sale.TenantID, sale.StoreID, sale.CashierID, customerID,
			sale.Subtotal, sale.DiscountAmount, string(sale.TaxMode), sale.TaxRatePercent, sale.TaxAmount, sale.Total, sale.Status, sale.Notes,
			sale.CompletedAt, time.Now().UTC(),
		)
		if err != nil {
			return fmt.Errorf("insert sale: %w", err)
		}

		// Insert line items and deduct their stock
		for _, item := range items {
			if _, err := invpg.ApplyDelta(ctx, tx, sale.TenantID, sale.StoreID, item.ProductID, -int64(item.Quantity), "SALE", sale.ID.String()); err != nil {
				switch {
				case errors.Is(err, invdomain.ErrStockWouldGoNegative):
					return fmt.Errorf("deduct stock for product %s: %w: %w", item.ProductID, domain.ErrStockWouldGoNegative, err)
				case errors.Is(err, invdomain.ErrNotFound):
					return fmt.Errorf("deduct stock for product %s: %w: %w", item.ProductID, domain.ErrNotFound, err)
				}
				return fmt.Errorf("deduct stock for product %s: %w", item.ProductID, err)
			}
			_, err := tx.Exec(ctx,
				`INSERT INTO sales.sale_items
					(id, tenant_id, sale_id, product_id, quantity, unit_price, discount, line_total)
				 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
				item.ID, item.TenantID, item.SaleID, item.ProductID,
				item.Quantity, item.UnitPrice, item.Discount, item.LineTotal,
			)
			if err != nil {
				return fmt.Errorf("insert sale_item product=%s: %w", item.ProductID, err)
			}
		}

		// Insert receipt
		_, err = tx.Exec(ctx,
			`INSERT INTO sales.receipts
				(id, tenant_id, store_id, sale_id, snapshot, issued_at)
			 VALUES ($1,$2,$3,$4,$5,$6)`,
			receipt.ID, receipt.TenantID, receipt.StoreID, receipt.SaleID,
			receipt.Snapshot, receipt.IssuedAt,
		)
		if err != nil {
			return fmt.Errorf("insert receipt: %w", err)
		}

		// Sale.Completed goes into the outbox in the same transaction (ADR-0003).
		eventID := uuid.NewV7()
		envelope, err := saleCompletedEnvelope(eventID, sale)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO sales.outbox (id, tenant_id, event_type, payload) VALUES ($1,$2,$3,$4)`,
			eventID, sale.TenantID, SaleCompletedEventType, envelope,
		); err != nil {
			return fmt.Errorf("insert outbox: %w", err)
		}
		return nil
	})
}

// FindByID retrieves a sale, its items, and its receipt.
// Returns ErrNotFound when the sale does not exist or belongs to a different tenant/store.
func (r *SaleRepository) FindByID(ctx context.Context, tenantID, storeID, saleID uuid.UUID) (*domain.Sale, []domain.SaleItem, *domain.Receipt, error) {
	var sale *domain.Sale
	var items []domain.SaleItem
	var receipt *domain.Receipt

	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), storeID.String(), func(tx pgx.Tx) error {
		// Fetch sale
		row := tx.QueryRow(ctx,
			`SELECT id, tenant_id, store_id, cashier_id, customer_id,
			        subtotal, discount_amount, tax_mode, tax_rate_percent, tax_amount, total, status, notes, completed_at
			 FROM sales.sales
			 WHERE id = $1 AND tenant_id = $2`,
			saleID, tenantID,
		)

		s := &domain.Sale{}
		var custID *uuid.UUID
		var taxMode string
		if err := row.Scan(
			&s.ID, &s.TenantID, &s.StoreID, &s.CashierID, &custID,
			&s.Subtotal, &s.DiscountAmount, &taxMode, &s.TaxRatePercent, &s.TaxAmount, &s.Total, &s.Status, &s.Notes, &s.CompletedAt,
		); err != nil {
			if err == pgx.ErrNoRows {
				return fmt.Errorf("%w: sale %s", domain.ErrNotFound, saleID)
			}
			return fmt.Errorf("scan sale: %w", err)
		}
		s.CustomerID = custID
		s.TaxMode = domain.TaxMode(taxMode)
		sale = s

		// Fetch line items
		rows, err := tx.Query(ctx,
			`SELECT id, tenant_id, sale_id, product_id, quantity, unit_price, discount, line_total
			 FROM sales.sale_items
			 WHERE sale_id = $1 AND tenant_id = $2`,
			saleID, tenantID,
		)
		if err != nil {
			return fmt.Errorf("query sale_items: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var item domain.SaleItem
			if err := rows.Scan(
				&item.ID, &item.TenantID, &item.SaleID, &item.ProductID,
				&item.Quantity, &item.UnitPrice, &item.Discount, &item.LineTotal,
			); err != nil {
				return fmt.Errorf("scan sale_item: %w", err)
			}
			items = append(items, item)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate sale_items: %w", err)
		}

		// Fetch receipt
		rRow := tx.QueryRow(ctx,
			`SELECT id, tenant_id, store_id, sale_id, snapshot, issued_at
			 FROM sales.receipts
			 WHERE sale_id = $1 AND tenant_id = $2`,
			saleID, tenantID,
		)
		rec := &domain.Receipt{}
		if err := rRow.Scan(&rec.ID, &rec.TenantID, &rec.StoreID, &rec.SaleID, &rec.Snapshot, &rec.IssuedAt); err != nil {
			if err == pgx.ErrNoRows {
				return fmt.Errorf("%w: receipt for sale %s", domain.ErrNotFound, saleID)
			}
			return fmt.Errorf("scan receipt: %w", err)
		}
		receipt = rec

		return nil
	})
	if err != nil {
		return nil, nil, nil, err
	}

	return sale, items, receipt, nil
}

// TaxSettings returns the tenant's PPN setting; a tenant without a row gets TaxOff, so existing
// tenants keep today's totals.
func (r *SaleRepository) TaxSettings(ctx context.Context, tenantID uuid.UUID) (domain.TaxSettings, error) {
	s := domain.TaxSettings{Mode: domain.TaxOff}
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		var mode string
		err := tx.QueryRow(ctx,
			`SELECT tax_mode, tax_rate_percent FROM sales.tenant_settings WHERE tenant_id = $1`,
			tenantID).Scan(&mode, &s.RatePercent)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("load tax settings: %w", err)
		}
		s.Mode = domain.TaxMode(mode)
		return nil
	})
	if err != nil {
		return domain.TaxSettings{}, err
	}
	return s, nil
}

// GetReport returns aggregated daily revenue for the given tenant/store/date.
// If storeID is nil, revenue across all stores in the tenant is returned.
func (r *SaleRepository) GetReport(ctx context.Context, tenantID, storeID *uuid.UUID, date string) (*domain.SalesReport, error) {
	if tenantID == nil {
		return nil, fmt.Errorf("%w: tenantID is required for report", domain.ErrInvalidArgument)
	}

	// Determine storeID string for tenant context (empty = tenant-level admin operation).
	storeCtx := ""
	if storeID != nil {
		storeCtx = storeID.String()
	}

	var report domain.SalesReport

	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), storeCtx, func(tx pgx.Tx) error {
		// The explicit ::timestamptz casts match what timestamptz-vs-date comparison does implicitly, but
		// let idx_sales_completed_at serve the range (the cross-type operators are not btree-indexable).
		row := tx.QueryRow(ctx,
			`SELECT COUNT(*),
			        COALESCE(SUM(total), 0)
			 FROM sales.sales
			 WHERE tenant_id = $1
			   AND ($2::uuid IS NULL OR store_id = $2::uuid)
			   AND completed_at >= $3::date::timestamptz AND completed_at < ($3::date + 1)::timestamptz`,
			tenantID, storeID, date,
		)

		if err := row.Scan(&report.TransactionCount, &report.TotalRevenue); err != nil {
			return fmt.Errorf("scan report: %w", err)
		}
		report.Date = date
		if storeID != nil {
			report.StoreID = storeID.String()
		}

		// Top products — aggregate from sale_items joined to sales.
		topRows, err := tx.Query(ctx,
			`SELECT si.product_id::text,
			        ''        AS product_name,
			        SUM(si.quantity)::int,
			        SUM(si.line_total)
			 FROM sales.sale_items si
			 JOIN sales.sales s ON s.id = si.sale_id
			 WHERE s.tenant_id = $1
			   AND ($2::uuid IS NULL OR s.store_id = $2::uuid)
			   AND s.completed_at >= $3::date::timestamptz AND s.completed_at < ($3::date + 1)::timestamptz
			 GROUP BY si.product_id
			 ORDER BY SUM(si.quantity) DESC
			 LIMIT 10`,
			tenantID, storeID, date,
		)
		if err != nil {
			return fmt.Errorf("query top products: %w", err)
		}
		defer topRows.Close()

		for topRows.Next() {
			var tp domain.TopProduct
			if err := topRows.Scan(&tp.ProductID, &tp.ProductName, &tp.UnitsSold, &tp.Revenue); err != nil {
				return fmt.Errorf("scan top product: %w", err)
			}
			report.TopProducts = append(report.TopProducts, tp)
		}
		return topRows.Err()
	})
	if err != nil {
		return nil, err
	}

	return &report, nil
}
