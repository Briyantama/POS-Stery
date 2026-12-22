package queries

import (
	"context"
	"fmt"

	"github.com/Briyantama/POS-Stery/services/inventory/domain"
	"uuid"
)

// ListMovementsQuery selects one product's stock ledger page.
type ListMovementsQuery struct {
	TenantID  uuid.UUID
	StoreID   uuid.UUID
	ProductID uuid.UUID
	Limit     int
	Offset    int
}

// ListMovementsResult holds the paged ledger rows.
type ListMovementsResult struct {
	Items []*domain.StockMovement
	Total int
}

// ListMovementsHandler processes ListMovementsQuery.
type ListMovementsHandler struct{ repo domain.MovementRepository }

func NewListMovementsHandler(repo domain.MovementRepository) *ListMovementsHandler {
	return &ListMovementsHandler{repo: repo}
}

func (h *ListMovementsHandler) Handle(ctx context.Context, q ListMovementsQuery) (ListMovementsResult, error) {
	if q.TenantID == uuid.Nil() || q.StoreID == uuid.Nil() || q.ProductID == uuid.Nil() {
		return ListMovementsResult{}, fmt.Errorf("tenantID, storeID and productID required: %w", domain.ErrInvalidArgument)
	}
	items, total, err := h.repo.ListMovements(ctx, q.TenantID, q.StoreID, q.ProductID, q.Limit, q.Offset)
	if err != nil {
		return ListMovementsResult{}, fmt.Errorf("list movements: %w", err)
	}
	return ListMovementsResult{Items: items, Total: total}, nil
}
