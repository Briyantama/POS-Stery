package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/Briyantama/POS-Stery/services/product/domain"
	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"
)

// CategoryRepository is the PostgreSQL implementation of domain.CategoryRepository.
type CategoryRepository struct{ pool *pgxpool.Pool }

func NewCategoryRepository(pool *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{pool: pool}
}

func (r *CategoryRepository) Create(ctx context.Context, c *domain.Category) error {
	return pgtenant.WithTenantTx(ctx, r.pool, c.TenantID.String(), "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO product.categories (id, tenant_id, name) VALUES ($1, $2, $3) RETURNING created_at`,
			c.ID, c.TenantID, c.Name).Scan(&c.CreatedAt); err != nil {
			return fmt.Errorf("insert category: %w", err)
		}
		return nil
	})
}

func (r *CategoryRepository) Rename(ctx context.Context, tenantID, id uuid.UUID, name string) (*domain.Category, error) {
	c := &domain.Category{ID: id, TenantID: tenantID, Name: name}
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`UPDATE product.categories SET name = $1 WHERE id = $2 AND tenant_id = $3 RETURNING created_at`,
			name, id, tenantID).Scan(&c.CreatedAt)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("update category: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *CategoryRepository) List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*domain.Category, int, error) {
	var out []*domain.Category
	var total int
	err := pgtenant.WithTenantTx(ctx, r.pool, tenantID.String(), "", func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM product.categories WHERE tenant_id = $1`, tenantID).Scan(&total); err != nil {
			return fmt.Errorf("count categories: %w", err)
		}
		rows, err := tx.Query(ctx,
			`SELECT id, tenant_id, name, created_at FROM product.categories WHERE tenant_id = $1 ORDER BY name, id LIMIT $2 OFFSET $3`,
			tenantID, limit, offset)
		if err != nil {
			return fmt.Errorf("query categories: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			c := &domain.Category{}
			if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.CreatedAt); err != nil {
				return fmt.Errorf("scan category: %w", err)
			}
			out = append(out, c)
		}
		return rows.Err()
	})
	return out, total, err
}
