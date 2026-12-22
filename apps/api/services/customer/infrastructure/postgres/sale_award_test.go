package postgres_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/testdb"
	"github.com/Briyantama/POS-Stery/services/customer/infrastructure/postgres"
)

// Redelivering an event, or a second event for the same sale, adds no points; an inactive customer
// gets none; the running total accumulates across sales.
func TestSaleAwarder_ExactlyOncePerEventAndSale(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	tenant, cust, inactive := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	for _, c := range []struct {
		id     uuid.UUID
		active bool
	}{{cust, true}, {inactive, false}} {
		if _, err := pool.Exec(ctx, `INSERT INTO customer.customers (id, tenant_id, name, is_active) VALUES ($1,$2,'x',$3)`, c.id, tenant, c.active); err != nil {
			t.Fatal(err)
		}
	}
	a := postgres.NewSaleAwarder(pool)
	award := func(event, customer, sale uuid.UUID, pts int) bool {
		t.Helper()
		ok, err := a.Award(ctx, "test", event, tenant, customer, sale, pts)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}

	e1, s1, s2 := uuid.NewV7(), uuid.NewV7(), uuid.NewV7()
	if !award(e1, cust, s1, 3) {
		t.Fatal("first delivery must award")
	}
	if award(e1, cust, s1, 3) {
		t.Error("redelivered event must not award")
	}
	if award(uuid.NewV7(), cust, s1, 3) {
		t.Error("second event for the same sale must not award")
	}
	if award(uuid.NewV7(), inactive, uuid.NewV7(), 5) {
		t.Error("inactive customer must not earn")
	}
	if !award(uuid.NewV7(), cust, s2, 4) {
		t.Fatal("new sale must award")
	}
	var rows, total int
	_ = pool.QueryRow(ctx, `SELECT count(*), COALESCE(max(total_points),0) FROM customer.loyalty_points WHERE customer_id=$1`, cust).Scan(&rows, &total)
	if rows != 2 || total != 7 {
		t.Errorf("rows=%d total_points=%d, want 2 and 7", rows, total)
	}
}
