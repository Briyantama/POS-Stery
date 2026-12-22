package sales

import (
	"net/http"

	prodpg "github.com/Briyantama/POS-Stery/services/product/infrastructure/postgres"
	"github.com/Briyantama/POS-Stery/services/sales/application/commands"
	"github.com/Briyantama/POS-Stery/services/sales/infrastructure"
	"github.com/Briyantama/POS-Stery/services/sales/infrastructure/postgres"
	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Deps are the collaborators the sales service needs from cmd/api.
type Deps struct {
	Pool         *pgxpool.Pool
	Verifier     authn.Verifier
	RequireStore func(http.Handler) http.Handler
}

// Build wires repository, saga handler and HTTP handler.
func Build(d Deps) (*HTTPHandler, error) {
	repo := postgres.NewSaleRepository(d.Pool)
	create := commands.NewCreateSaleHandler(
		repo,
		infrastructure.NewPricePort(prodpg.NewProductRepository(d.Pool)),
	)
	return NewHTTPHandler(create, repo, d.Verifier, d.RequireStore), nil
}
