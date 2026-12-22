package customer

import (
	"context"
	"net/http"

	"github.com/Briyantama/POS-Stery/services/customer/application/commands"
	"github.com/Briyantama/POS-Stery/services/customer/infrastructure"
	"github.com/Briyantama/POS-Stery/services/customer/infrastructure/postgres"
	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/Briyantama/stery-kit/go/events"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Deps are the collaborators the customer service needs.
type Deps struct {
	Pool     *pgxpool.Pool
	Events   *events.Publisher
	Verifier authn.Verifier
	// RequireStore validates the store of the caller (auth.RequireStore).
	RequireStore func(http.Handler) http.Handler
}

// Build wires repositories and handlers into the HTTP handler.
func Build(d Deps) (*HTTPHandler, error) {
	customers := postgres.NewCustomerRepository(d.Pool)
	loyalty := postgres.NewLoyaltyRepository(d.Pool)
	return NewHTTPHandler(
		commands.NewCreateCustomerHandler(customers, infrastructure.NewEventPublisher(d.Events)),
		commands.NewAddLoyaltyPointsHandler(customers, loyalty),
		customers,
		loyalty,
		d.Verifier,
		d.RequireStore,
	), nil
}

// RunLoyaltyConsumer awards loyalty points from Sale.Completed events on stream until ctx ends.
func RunLoyaltyConsumer(ctx context.Context, rdb *redis.Client, pool *pgxpool.Pool, stream, consumerID string) error {
	handler := infrastructure.LoyaltyHandler(postgres.NewSaleAwarder(pool))
	return events.RunConsumer(ctx, rdb, stream, infrastructure.LoyaltyConsumerName, consumerID,
		map[string]events.Handler{infrastructure.SaleCompletedEventType: handler})
}
