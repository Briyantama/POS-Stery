package postgres

import (
	"context"
	"fmt"

	"github.com/Briyantama/POS-Stery/services/inventory/domain"
	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"
)

// MovementRepository implements domain.MovementRepository using PostgreSQL.
type MovementRepository struct{ pool *pgxpool.Pool }

func NewMovementRepository(pool *pgxpool.Pool) *MovementRepository {
	return &MovementRepository{pool: pool}
}

// ListMovements returns a page of one product's ledger rows, newest first, and the total count.
func (r *MovementRepository) ListMovements(ctx context.Context, tenantID, storeID, productID uuid.UUID, limit, offset int) ([]*domain.StockMovement, int, error) {
	var out []*domain.StockMovement
	var total int
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), storeID.String(), func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `
			SELECT count(*) FROM inventory.stock_movements
			WHERE tenant_id = $1 AND store_id = $2 AND product_id = $3
		`, tenantID, storeID, productID).Scan(&total); err != nil {
			return fmt.Errorf("count stock movements: %w", err)
		}
		rows, err := tx.Query(ctx, `
			SELECT id, product_id, delta, reason, ref_id, created_at
			FROM inventory.stock_movements
			WHERE tenant_id = $1 AND store_id = $2 AND product_id = $3
			ORDER BY created_at DESC, id DESC
			LIMIT $4 OFFSET $5
		`, tenantID, storeID, productID, limit, offset)
		if err != nil {
			return fmt.Errorf("query stock movements: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			m := &domain.StockMovement{}
			if err := rows.Scan(&m.ID, &m.ProductID, &m.Delta, &m.Reason, &m.RefID, &m.CreatedAt); err != nil {
				return fmt.Errorf("scan stock movement: %w", err)
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	return out, total, err
}
