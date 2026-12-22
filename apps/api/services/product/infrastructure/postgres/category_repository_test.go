package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/testdb"
	"github.com/Briyantama/POS-Stery/services/product/domain"
	"github.com/Briyantama/POS-Stery/services/product/infrastructure/postgres"
)

// As pos_app (RLS-bound): create and list work per tenant, rename of another tenant's category is ErrNotFound.
func TestCategoryRepository_RLS(t *testing.T) {
	ctx := context.Background()
	app, err := pgxpool.New(ctx, testdb.AsApp(t, testdb.NewMigratedURL(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)
	repo := postgres.NewCategoryRepository(app)

	tenantA, tenantB := uuid.NewV7(), uuid.NewV7()
	a := &domain.Category{ID: uuid.NewV7(), TenantID: tenantA, Name: "drinks"}
	if err := repo.Create(ctx, a); err != nil || a.CreatedAt.IsZero() {
		t.Fatalf("create: %v, created_at %v", err, a.CreatedAt)
	}
	if err := repo.Create(ctx, &domain.Category{ID: uuid.NewV7(), TenantID: tenantB, Name: "other"}); err != nil {
		t.Fatal(err)
	}

	if list, total, err := repo.List(ctx, tenantA, 10, 0); err != nil || total != 1 || len(list) != 1 || list[0].ID != a.ID {
		t.Fatalf("list as A: %v total %d err %v; want only A's category", list, total, err)
	}
	if _, err := repo.Rename(ctx, tenantB, a.ID, "hijack"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("rename as B: err = %v, want ErrNotFound", err)
	}
	got, err := repo.Rename(ctx, tenantA, a.ID, "food")
	if err != nil || got.Name != "food" {
		t.Fatalf("rename as A: %+v, %v", got, err)
	}
}
