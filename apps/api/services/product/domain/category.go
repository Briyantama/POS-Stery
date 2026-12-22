package domain

import (
	"context"
	"time"

	"uuid"
)

// Category groups products within one tenant.
type Category struct {
	ID        uuid.UUID
	TenantID  uuid.UUID
	Name      string
	CreatedAt time.Time
}

// CategoryRepository persists categories. Implementations must use pgtenant.WithTenantTx.
type CategoryRepository interface {
	Create(ctx context.Context, c *Category) error
	// Rename returns ErrNotFound when the category is absent or belongs to another tenant.
	Rename(ctx context.Context, tenantID, id uuid.UUID, name string) (*Category, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*Category, int, error)
}
