// Package auth is the POS identity service: login (opaque session cookie), logout, sessions and store validation.
package auth

import (
	"log/slog"
	"net/http"

	"github.com/Briyantama/POS-Stery/services/auth/application/commands"
	"github.com/Briyantama/POS-Stery/services/auth/infrastructure/postgres"
	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/Briyantama/stery-kit/go/httpx"
	"github.com/Briyantama/stery-kit/go/session"
	"uuid"
)

// SessionKeyPrefix namespaces POS sessions in Dragonfly.
const SessionKeyPrefix = "pos:session:"

// Build wires the repositories, command handlers and HTTP handler.
func Build(d Deps) (*HTTPHandler, error) {
	sessions := session.NewStore(d.Redis, SessionKeyPrefix, d.Config.SessionIdleTTL, d.Config.SessionMaxAge)
	users := postgres.NewUserRepository(d.Pool)
	stores := postgres.NewStoreRepository(d.Pool)

	return NewHTTPHandler(
		commands.NewLoginHandler(users, stores, sessions),
		commands.NewLogout(sessions),
		commands.NewLogoutAll(sessions),
		commands.NewListSessions(sessions),
		stores,
		sessions,
		d.LoginLimit,
		d.Config.SecureCookie,
		d.Config.SessionIdleTTL,
		d.Config.CookieDomain,
	), nil
}

// RequireStore resolves the store of an authenticated request and puts it in the claims.
// Cashier tokens carry their store; otherwise the X-Store-ID header is used and must belong to
// the caller's tenant. It must run after authn.Authenticate.
func RequireStore(d Deps) func(http.Handler) http.Handler {
	stores := postgres.NewStoreRepository(d.Pool)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := authn.FromContext(r.Context())
			if !ok {
				httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
				return
			}
			if claims.StoreID == "" {
				storeID := r.Header.Get("X-Store-ID")
				if storeID == "" {
					httpx.WriteError(w, http.StatusBadRequest, "store id required")
					return
				}
				tid, terr := uuid.Parse(claims.TenantID)
				sid, serr := uuid.Parse(storeID)
				if terr != nil || serr != nil {
					httpx.WriteError(w, http.StatusBadRequest, "invalid store id")
					return
				}
				owns, err := stores.ExistsInTenant(r.Context(), tid, sid)
				if err != nil {
					slog.ErrorContext(r.Context(), "validate store", "error", err, "tenant_id", claims.TenantID)
					httpx.WriteError(w, http.StatusInternalServerError, "internal error")
					return
				}
				if !owns {
					httpx.WriteError(w, http.StatusForbidden, "forbidden")
					return
				}
				claims.StoreID = storeID
			}
			next.ServeHTTP(w, r.WithContext(authn.WithClaims(r.Context(), claims)))
		})
	}
}
