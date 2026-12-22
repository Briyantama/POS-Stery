package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/testdb"
	"github.com/Briyantama/POS-Stery/services/inventory/domain"
	"github.com/Briyantama/POS-Stery/services/inventory/infrastructure/postgres"
)

// As pos_app (RLS-bound), tenant B can neither read, adjust nor forge tenant A's stock.
func TestStockRLS_CrossTenantIsolation(t *testing.T) {
	ctx := context.Background()
	app, err := pgxpool.New(ctx, testdb.AsApp(t, testdb.NewMigratedURL(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	repo := postgres.NewStockRepository(app)

	tenantA, tenantB, store, product := uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	if err := repo.AddItem(ctx, &domain.StockItem{TenantID: tenantA, StoreID: store, ProductID: product, Quantity: 5}); err != nil {
		t.Fatalf("add as owner: %v", err)
	}

	if _, err := repo.GetItem(ctx, tenantB, store, product); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetItem as tenant B: err = %v, want ErrNotFound", err)
	}
	if _, err := repo.UpdateStock(ctx, tenantB, store, product, -1, "SALE", ""); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("UpdateStock as tenant B: err = %v, want ErrNotFound", err)
	}
	if items, total, err := repo.ListItems(ctx, tenantB, store, false, 10, 0); err != nil || total != 0 || len(items) != 0 {
		t.Fatalf("ListItems as tenant B: %d items, total %d, err %v; want none", len(items), total, err)
	}
	var n int
	if err := pgtenant.WithTenantTx(ctx, app, tenantB.String(), store.String(), func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM inventory.stock_items`).Scan(&n)
	}); err != nil || n != 0 {
		t.Fatalf("raw count as tenant B = %d, err %v; want 0", n, err)
	}
	// WITH CHECK: tenant B context cannot insert a row owned by tenant A.
	if err := pgtenant.WithTenantTx(ctx, app, tenantB.String(), store.String(), func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO inventory.stock_items (tenant_id, store_id, product_id) VALUES ($1, $2, $3)`, tenantA, store, uuid.NewV7())
		return err
	}); err == nil {
		t.Fatal("insert of tenant A row under tenant B context succeeded")
	}

	item, err := repo.GetItem(ctx, tenantA, store, product)
	if err != nil || item.Quantity != 5 {
		t.Fatalf("owner view after tenant B attempts: %+v, %v; want quantity 5", item, err)
	}
}

// The ledger row commits with the quantity change, a rejected change leaves none, pos_app cannot
// rewrite history, and another tenant sees nothing.
func TestStockMovements_LedgerAppendOnlyAndIsolated(t *testing.T) {
	ctx := context.Background()
	app, err := pgxpool.New(ctx, testdb.AsApp(t, testdb.NewMigratedURL(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	stock, moves := postgres.NewStockRepository(app), postgres.NewMovementRepository(app)

	tenantA, tenantB, store, product := uuid.NewV7(), uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	if err := stock.AddItem(ctx, &domain.StockItem{TenantID: tenantA, StoreID: store, ProductID: product, Quantity: 5}); err != nil {
		t.Fatal(err)
	}
	if _, err := stock.UpdateStock(ctx, tenantA, store, product, -2, "SALE", "sale-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := stock.UpdateStock(ctx, tenantA, store, product, -99, "SALE", "sale-2"); !errors.Is(err, domain.ErrStockWouldGoNegative) {
		t.Fatalf("overdraw: err = %v, want ErrStockWouldGoNegative", err)
	}

	list, total, err := moves.ListMovements(ctx, tenantA, store, product, 10, 0)
	if err != nil || total != 2 || len(list) != 2 {
		t.Fatalf("ledger: %d rows, total %d, err %v; want 2 (initial + sale, none for the rejected change)", len(list), total, err)
	}
	if got := list[0]; got.Delta != -2 || got.Reason != domain.ReasonSale || got.RefID != "sale-1" {
		t.Errorf("newest row = %+v, want delta -2 SALE sale-1", got)
	}
	if got := list[1]; got.Delta != 5 || got.Reason != domain.ReasonAdjustment {
		t.Errorf("oldest row = %+v, want delta 5 ADJUSTMENT", got)
	}

	if other, n, err := moves.ListMovements(ctx, tenantB, store, product, 10, 0); err != nil || n != 0 || len(other) != 0 {
		t.Fatalf("as tenant B: %d rows, total %d, err %v; want none", len(other), n, err)
	}
	for _, stmt := range []string{`UPDATE inventory.stock_movements SET delta = 1`, `DELETE FROM inventory.stock_movements`} {
		if err := pgtenant.WithTenantTx(ctx, app, tenantA.String(), store.String(), func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, stmt)
			return err
		}); err == nil {
			t.Fatalf("%q succeeded as pos_app; the ledger must be append-only", stmt)
		}
	}
}
