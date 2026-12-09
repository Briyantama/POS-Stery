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
	"github.com/Briyantama/POS-Stery/services/customer/domain"
	"github.com/Briyantama/POS-Stery/services/customer/infrastructure/postgres"
)

// As pos_app (RLS-bound), tenant B can neither read tenant A's customer nor write a row for tenant A.
func TestCustomerRLS_CrossTenantIsolation(t *testing.T) {
	ctx := context.Background()
	app, err := pgxpool.New(ctx, testdb.AsApp(t, testdb.NewMigratedURL(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	repo := postgres.NewCustomerRepository(app)

	tenantA, tenantB := uuid.NewV7(), uuid.NewV7()
	c := &domain.Customer{ID: uuid.NewV7(), TenantID: tenantA, Name: "a", IsActive: true}
	if err := repo.Create(ctx, tenantA, c); err != nil {
		t.Fatalf("create as owner: %v", err)
	}

	if _, err := repo.FindByID(ctx, tenantB, c.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("FindByID as tenant B: err = %v, want ErrNotFound", err)
	}
	if list, total, err := repo.List(ctx, tenantB, "", 10, 0); err != nil || total != 0 || len(list) != 0 {
		t.Fatalf("List as tenant B: %d items, total %d, err %v; want none", len(list), total, err)
	}
	var n int
	if err := pgtenant.WithTenantTx(ctx, app, tenantB.String(), "", func(tx pgx.Tx) error {
		return tx.QueryRow(ctx, `SELECT count(*) FROM customer.customers`).Scan(&n)
	}); err != nil || n != 0 {
		t.Fatalf("raw count as tenant B = %d, err %v; want 0", n, err)
	}
	// WITH CHECK: tenant B context cannot insert a row owned by tenant A.
	forged := &domain.Customer{ID: uuid.NewV7(), TenantID: tenantA, Name: "x", IsActive: true}
	if err := repo.Create(ctx, tenantB, forged); err == nil {
		t.Fatal("insert of tenant A row under tenant B context succeeded")
	}
}
