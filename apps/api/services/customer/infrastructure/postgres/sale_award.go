package postgres

import (
	"context"
	"fmt"

	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"
)

// SaleAwarder awards loyalty points for a completed sale, once per event and once per sale.
type SaleAwarder struct {
	pool *pgxpool.Pool
}

// NewSaleAwarder returns a SaleAwarder backed by pool.
func NewSaleAwarder(pool *pgxpool.Pool) *SaleAwarder { return &SaleAwarder{pool: pool} }

// Award records eventID as processed by consumer and, in the same transaction, inserts the points row.
// It returns true when points were added. A redelivered event, a sale that already has points
// (UNIQUE tenant_id, sale_id) and an unknown or inactive customer all commit the marker and return false.
func (a *SaleAwarder) Award(ctx context.Context, consumer string, eventID, tenantID, customerID, saleID uuid.UUID, points int) (awarded bool, err error) {
	err = pgtenant.WithTenantTx(ctx, a.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			INSERT INTO customer.processed_events (consumer, event_id, tenant_id)
			VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`, consumer, eventID, tenantID)
		if err != nil {
			return fmt.Errorf("record processed event: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return nil // already handled
		}
		tag, err = tx.Exec(ctx, `
			INSERT INTO customer.loyalty_points (id, tenant_id, customer_id, points, total_points, sale_id)
			SELECT uuidv7(), c.tenant_id, c.id, $3::int,
			       COALESCE((SELECT SUM(points) FROM customer.loyalty_points WHERE tenant_id = $1 AND customer_id = $2), 0) + $3::int,
			       $4
			FROM customer.customers c
			WHERE c.tenant_id = $1 AND c.id = $2 AND c.is_active AND c.deleted_at IS NULL
			ON CONFLICT (tenant_id, sale_id) DO NOTHING`, tenantID, customerID, points, saleID)
		if err != nil {
			return fmt.Errorf("insert loyalty points: %w", err)
		}
		awarded = tag.RowsAffected() == 1
		return nil
	})
	return awarded, err
}
