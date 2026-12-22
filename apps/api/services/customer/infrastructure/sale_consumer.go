package infrastructure

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/Briyantama/stery-kit/go/events"
	"uuid"
)

// SaleCompletedEventType is the stream type of the sales service's Sale.Completed event.
const SaleCompletedEventType = "Sale.Completed"

// LoyaltyConsumerName identifies this consumer in customer.processed_events and as the stream group.
const LoyaltyConsumerName = "customer-loyalty"

// spendPerPoint is the interim earning rule: one point per 10,000 of sale total, rounded down.
// ponytail: D-POS-05 (earn rate, redemption, expiry) is still tbd; replace with the decided rule/setting.
const spendPerPoint = 10000

// SaleAwarder awards points once per event (implemented by postgres.SaleAwarder).
type SaleAwarder interface {
	Award(ctx context.Context, consumer string, eventID, tenantID, customerID, saleID uuid.UUID, points int) (bool, error)
}

// LoyaltyHandler returns the Sale.Completed handler. An undecodable event or one without a customer is
// dropped (nil: retrying never helps); a database error is returned so the entry stays pending.
func LoyaltyHandler(awarder SaleAwarder) events.Handler {
	return func(ctx context.Context, env events.Envelope) error {
		var p struct {
			SaleID     string  `json:"sale_id"`
			CustomerID string  `json:"customer_id"`
			Total      float64 `json:"total"`
		}
		if err := json.Unmarshal(env.Payload, &p); err != nil || p.CustomerID == "" {
			return nil
		}
		eventID, e1 := uuid.Parse(env.EventID)
		tenantID, e2 := uuid.Parse(env.TenantID)
		customerID, e3 := uuid.Parse(p.CustomerID)
		saleID, e4 := uuid.Parse(p.SaleID)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			slog.WarnContext(ctx, "loyalty: malformed Sale.Completed, dropped", "event_id", env.EventID)
			return nil
		}
		points := int(p.Total) / spendPerPoint
		if points <= 0 {
			return nil
		}
		if _, err := awarder.Award(ctx, LoyaltyConsumerName, eventID, tenantID, customerID, saleID, points); err != nil {
			return fmt.Errorf("award loyalty for sale %s: %w", p.SaleID, err)
		}
		return nil
	}
}
