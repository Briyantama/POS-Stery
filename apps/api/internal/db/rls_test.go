package db_test

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/testdb"
)

// S2.4: every row-level-security policy states WITH CHECK, so no write can land in another tenant.
func TestPolicies_AllHaveWithCheck(t *testing.T) {
	conn := testdb.NewMigrated(t)
	rows, err := conn.Query(`SELECT schemaname || '.' || tablename || ' ' || policyname
		FROM pg_policies WHERE with_check IS NULL AND schemaname IN ('auth','product','inventory','sales','supplier','customer')`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var bad []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		bad = append(bad, s)
	}
	if len(bad) > 0 {
		t.Errorf("policies without WITH CHECK: %s", strings.Join(bad, ", "))
	}
}

// As pos_app, inserting a row for another tenant must fail with an RLS error, on tables whose policy
// 0066 made explicit and on the tables added for the outbox and idempotent consumers.
func TestCrossTenantInsert_FailsAsAppRole(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.AsApp(t, testdb.NewMigratedURL(t)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	mine, other := uuid.NewV7(), uuid.NewV7()
	for name, insert := range map[string]string{
		"sales.outbox":              `INSERT INTO sales.outbox (tenant_id, event_type, payload) VALUES ($1, 'x', '{}')`,
		"product.categories":        `INSERT INTO product.categories (tenant_id, name) VALUES ($1, 'c')`,
		"customer.processed_events": `INSERT INTO customer.processed_events (consumer, event_id, tenant_id) VALUES ('c', gen_random_uuid(), $1)`,
	} {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, mine.String()); err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(ctx, insert, mine); err != nil {
			t.Errorf("%s: own-tenant insert failed: %v", name, err)
		}
		if _, err = tx.Exec(ctx, insert, other); err == nil || !strings.Contains(err.Error(), "row-level security") {
			t.Errorf("%s: cross-tenant insert err = %v, want a row-level security violation", name, err)
		}
		_ = tx.Rollback(ctx)
	}
}

// The outbox relay reads every tenant's rows only while app.relay is on; a normal session sees its own.
func TestOutbox_RelayFlagWidensReads(t *testing.T) {
	ctx := context.Background()
	adminURL := testdb.NewMigratedURL(t)
	admin, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	app, err := pgxpool.New(ctx, testdb.AsApp(t, adminURL))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Close)

	mine, other := uuid.NewV7(), uuid.NewV7()
	for _, tenant := range []uuid.UUID{mine, other} {
		if _, err := admin.Exec(ctx, `INSERT INTO sales.outbox (tenant_id, event_type, payload) VALUES ($1, 'x', '{}')`, tenant); err != nil {
			t.Fatal(err)
		}
	}
	visible := func(relay string) (n int) {
		tx, err := app.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = tx.Rollback(ctx) }()
		if _, err := tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true), set_config('app.relay', $2, true)`, mine.String(), relay); err != nil {
			t.Fatal(err)
		}
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM sales.outbox`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := visible(""); n != 1 {
		t.Errorf("normal session sees %d outbox rows, want 1 (its own)", n)
	}
	if n := visible("on"); n != 2 {
		t.Errorf("relay session sees %d outbox rows, want 2", n)
	}
}
