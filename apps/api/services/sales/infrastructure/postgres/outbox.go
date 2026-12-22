package postgres

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/Briyantama/POS-Stery/services/sales/domain"
	"github.com/Briyantama/stery-kit/go/events"
	"uuid"
)

// SaleCompletedEventType is the stream `type` of the Sale.Completed event.
const SaleCompletedEventType = "Sale.Completed"

// saleCompletedEnvelope builds the Sale.Completed envelope stored in sales.outbox; its event_id is the
// outbox row id, so consumers can dedupe on it (ADR-0003).
func saleCompletedEnvelope(eventID uuid.UUID, sale *domain.Sale) ([]byte, error) {
	customerID := ""
	if sale.CustomerID != nil {
		customerID = sale.CustomerID.String()
	}
	payload, err := json.Marshal(struct {
		SaleID     string  `json:"sale_id"`
		StoreID    string  `json:"store_id"`
		CashierID  string  `json:"cashier_id"`
		CustomerID string  `json:"customer_id,omitempty"`
		Total      float64 `json:"total"`
		Status     string  `json:"status"`
	}{sale.ID.String(), sale.StoreID.String(), sale.CashierID.String(), customerID, sale.Total, sale.Status})
	if err != nil {
		return nil, fmt.Errorf("marshal Sale.Completed payload: %w", err)
	}
	return json.Marshal(events.Envelope{
		EventID:       eventID.String(),
		EventType:     SaleCompletedEventType,
		SchemaVersion: 1,
		TenantID:      sale.TenantID.String(),
		ActorID:       sale.CashierID.String(),
		OccurredAt:    time.Now().UTC(),
		Payload:       payload,
	})
}
