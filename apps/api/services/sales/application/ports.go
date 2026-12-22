package application

import (
	"context"

	"uuid"
)

// PriceReader is the outbound port for the authoritative selling price of a product.
type PriceReader interface {
	// UnitPrice returns the current price of an active product.
	// Returns ErrNotFound for unknown products and ErrInvalidArgument for inactive ones.
	UnitPrice(ctx context.Context, tenantID, productID uuid.UUID) (float64, error)
}
