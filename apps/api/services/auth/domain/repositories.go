package domain

import "context"

type UserRepository interface {
	FindByEmail(ctx context.Context, tenantID TenantID, email string) (*User, error)
	FindByID(ctx context.Context, tenantID TenantID, id UserID) (*User, error)
	// ResolveTenantByEmail returns the tenant that owns the (globally unique)
	// email, for public login where tenant_id is unknown pre-auth. Returns
	// ErrNotFound when no single active user matches.
	ResolveTenantByEmail(ctx context.Context, email string) (TenantID, error)
}

type StoreRepository interface {
	FindByID(ctx context.Context, tenantID TenantID, id StoreID) (*Store, error)
	ExistsInTenant(ctx context.Context, tenantID TenantID, id StoreID) (bool, error)
	// ListByTenant returns the tenant's stores ordered by name.
	ListByTenant(ctx context.Context, tenantID TenantID) ([]*Store, error)
}
