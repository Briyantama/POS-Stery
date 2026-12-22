package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/testdb"
	"github.com/Briyantama/POS-Stery/services/sales/domain"
	"github.com/Briyantama/POS-Stery/services/sales/infrastructure/postgres"
)

// As pos_app (RLS-bound): a tenant with no row is OFF, a tenant reads only its own setting, the DB
// rejects a mode that is on without a rate, and a sale keeps the PPN it was rung up with.
func TestTaxSettings_DefaultOffIsolatedAndPersistedOnSale(t *testing.T) {
	ctx := context.Background()
	dbURL := testdb.NewMigratedURL(t)
	admin, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	app, err := pgxpool.New(ctx, testdb.AsApp(t, dbURL))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	repo := postgres.NewSaleRepository(app)

	withRow, noRow := uuid.NewV7(), uuid.NewV7()
	if _, err := admin.Exec(ctx, `INSERT INTO sales.tenant_settings (tenant_id, tax_mode, tax_rate_percent) VALUES ($1, 'EXCLUSIVE', 11)`, withRow); err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, `INSERT INTO sales.tenant_settings (tenant_id, tax_mode, tax_rate_percent) VALUES ($1, 'INCLUSIVE', 0)`, uuid.NewV7()); err == nil {
		t.Fatal("INCLUSIVE with rate 0 was accepted; the CHECK must reject it")
	}

	if got, err := repo.TaxSettings(ctx, noRow); err != nil || got != (domain.TaxSettings{Mode: domain.TaxOff}) {
		t.Fatalf("tenant without a row = %+v, %v; want OFF", got, err)
	}
	if got, err := repo.TaxSettings(ctx, withRow); err != nil || got != (domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 11}) {
		t.Fatalf("tenant with a row = %+v, %v; want EXCLUSIVE 11", got, err)
	}

	store := uuid.NewV7()
	sale := &domain.Sale{
		ID: uuid.NewV7(), TenantID: withRow, StoreID: store, CashierID: uuid.NewV7(),
		Subtotal: 100, TaxMode: domain.TaxExclusive, TaxRatePercent: 11, TaxAmount: 11, Total: 111,
		Status: "COMPLETED", CompletedAt: time.Now().UTC(),
	}
	receipt := &domain.Receipt{ID: uuid.NewV7(), TenantID: withRow, StoreID: store, SaleID: sale.ID, Snapshot: []byte(`{}`), IssuedAt: time.Now().UTC()}
	if err := repo.Create(ctx, sale, nil, receipt); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, _, _, err := repo.FindByID(ctx, withRow, store, sale.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.TaxMode != domain.TaxExclusive || got.TaxRatePercent != 11 || got.TaxAmount != 11 || got.Total != 111 {
		t.Fatalf("round trip: mode %s rate %v tax %v total %v", got.TaxMode, got.TaxRatePercent, got.TaxAmount, got.Total)
	}
}
