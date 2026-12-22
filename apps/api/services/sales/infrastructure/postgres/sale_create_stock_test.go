package postgres_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/testdb"
	"github.com/Briyantama/POS-Stery/services/sales/domain"
	"github.com/Briyantama/POS-Stery/services/sales/infrastructure/postgres"
)

// S2.10: the sale, its stock deduction and its ledger rows commit or roll back together. A second
// line without enough stock must leave the first line's stock, the sale and the movements untouched.
func TestCreate_StockShortageRollsBackWholeSale(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	tenant, store, p1, p2 := uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	for _, s := range []struct {
		p uuid.UUID
		q int
	}{{p1, 10}, {p2, 1}} {
		if _, err := pool.Exec(ctx, `INSERT INTO inventory.stock_items (tenant_id, store_id, product_id, quantity) VALUES ($1,$2,$3,$4)`, tenant, store, s.p, s.q); err != nil {
			t.Fatal(err)
		}
	}

	saleID := uuid.NewV7()
	sale := &domain.Sale{ID: saleID, TenantID: tenant, StoreID: store, CashierID: uuid.NewV7(), Subtotal: 20, Total: 20,
		TaxMode: domain.TaxOff, Status: "COMPLETED", CompletedAt: time.Now().UTC()}
	item := func(p uuid.UUID, q int) domain.SaleItem {
		return domain.SaleItem{ID: uuid.NewV7(), TenantID: tenant, SaleID: saleID, ProductID: p, Quantity: q, UnitPrice: 10, LineTotal: float64(q) * 10}
	}
	receipt := &domain.Receipt{ID: uuid.NewV7(), TenantID: tenant, StoreID: store, SaleID: saleID, Snapshot: []byte(`{}`), IssuedAt: time.Now().UTC()}

	err = postgres.NewSaleRepository(pool).Create(ctx, sale, []domain.SaleItem{item(p1, 3), item(p2, 2)}, receipt)
	if !errors.Is(err, domain.ErrStockWouldGoNegative) {
		t.Fatalf("want ErrStockWouldGoNegative, got %v", err)
	}

	var qty, sales, moves, outbox int
	if err := pool.QueryRow(ctx, `SELECT quantity FROM inventory.stock_items WHERE product_id=$1`, p1).Scan(&qty); err != nil {
		t.Fatal(err)
	}
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM sales.sales WHERE id=$1`, saleID).Scan(&sales)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM inventory.stock_movements WHERE tenant_id=$1`, tenant).Scan(&moves)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM sales.outbox WHERE tenant_id=$1`, tenant).Scan(&outbox)
	if qty != 10 || sales != 0 || moves != 0 || outbox != 0 {
		t.Errorf("rollback incomplete: stock=%d (want 10), sales=%d, movements=%d, outbox=%d (want 0)", qty, sales, moves, outbox)
	}

	// Enough stock: everything commits.
	err = postgres.NewSaleRepository(pool).Create(ctx, sale, []domain.SaleItem{item(p1, 3), item(p2, 1)}, receipt)
	if err != nil {
		t.Fatalf("happy path: %v", err)
	}
	_ = pool.QueryRow(ctx, `SELECT quantity FROM inventory.stock_items WHERE product_id=$1`, p1).Scan(&qty)
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM sales.outbox WHERE tenant_id=$1 AND event_type='Sale.Completed' AND published_at IS NULL`, tenant).Scan(&outbox)
	if qty != 7 || outbox != 1 {
		t.Errorf("stock = %d (want 7), outbox rows = %d (want 1)", qty, outbox)
	}
}
