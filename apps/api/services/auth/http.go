package auth

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/Briyantama/POS-Stery/services/auth/application/commands"
	"github.com/Briyantama/POS-Stery/services/auth/domain"
	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/Briyantama/stery-kit/go/httpx"
	"github.com/Briyantama/stery-kit/go/session"
	"uuid"
)

const maxBody = 1 << 20

type loginer interface {
	Handle(ctx context.Context, cmd commands.LoginCommand) (*commands.LoginResult, error)
}

type logouter interface {
	Handle(ctx context.Context, token string) error
}

type logoutAller interface {
	Handle(ctx context.Context, tenantID, userID string) error
}

type sessionLister interface {
	Handle(ctx context.Context, tenantID, userID string) ([]session.Info, error)
}

type storeLister interface {
	ListByTenant(ctx context.Context, tenantID domain.TenantID) ([]*domain.Store, error)
}

// HTTPHandler serves the auth routes.
type HTTPHandler struct {
	login      loginer
	logout     logouter
	logoutAll  logoutAller
	sessions   sessionLister
	stores     storeLister
	verifier   authn.Verifier
	loginLimit func(http.Handler) http.Handler
	cookie     cookieSpec
}

// cookieSpec describes the stery_session cookie the API sets on login.
type cookieSpec struct {
	secure bool
	maxAge time.Duration
	domain string // empty = host-only; the suite's parent domain is open question OQ-3
}

func NewHTTPHandler(
	login loginer,
	logout logouter,
	logoutAll logoutAller,
	sessions sessionLister,
	stores storeLister,
	verifier authn.Verifier,
	loginLimit func(http.Handler) http.Handler,
	secureCookie bool,
	cookieMaxAge time.Duration,
	cookieDomain string,
) *HTTPHandler {
	return &HTTPHandler{login: login, logout: logout, logoutAll: logoutAll, sessions: sessions, stores: stores, verifier: verifier, loginLimit: loginLimit,
		cookie: cookieSpec{secure: secureCookie, maxAge: cookieMaxAge, domain: cookieDomain}}
}

// Register mounts the routes. Login is public (the credentials are in the body); it sets the session cookie.
func (h *HTTPHandler) Register(mux *http.ServeMux) {
	authenticated := func(fn http.HandlerFunc) http.Handler {
		return authn.Authenticate(h.verifier)(authn.WithRole("admin", "cashier")(fn))
	}

	var login http.Handler = http.HandlerFunc(h.handleLogin)
	if h.loginLimit != nil {
		login = h.loginLimit(login)
	}
	mux.Handle("POST /api/v1/login", login)
	mux.Handle("POST /api/v1/logout", authenticated(h.handleLogout))
	mux.Handle("POST /api/v1/auth/logout-all", authenticated(h.handleLogoutAll))
	mux.Handle("GET /api/v1/auth/sessions", authenticated(h.handleSessions))
	mux.Handle("GET /api/v1/stores", authn.Authenticate(h.verifier)(authn.WithRole("admin")(http.HandlerFunc(h.handleStores))))
}

type claimsResponse struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
	StoreID  string `json:"store_id"`
	Role     string `json:"role"`
	Email    string `json:"email"`
}

// sessionResponse is the login body: who the caller is. The session itself is only in the cookie.
type sessionResponse struct {
	Claims claimsResponse `json:"claims"`
}

func (h *HTTPHandler) setCookie(w http.ResponseWriter, value string, maxAge time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name: authn.SessionCookie, Value: value, Path: "/", Domain: h.cookie.domain,
		MaxAge: int(maxAge.Seconds()), HttpOnly: true, Secure: h.cookie.secure, SameSite: http.SameSiteLaxMode,
	})
}

func (h *HTTPHandler) handleLogin(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		StoreID  string `json:"store_id"`
	}
	if !httpx.DecodeJSON(w, r, &body, maxBody) {
		return
	}
	if body.Email == "" || body.Password == "" {
		httpx.WriteError(w, http.StatusUnprocessableEntity, "email and password are required")
		return
	}
	res, err := h.login.Handle(r.Context(), commands.LoginCommand{
		Email:     body.Email,
		Password:  body.Password,
		StoreID:   body.StoreID,
		UserAgent: r.UserAgent(),
		IPAddress: clientIP(r),
	})
	if err != nil {
		writeAuthError(w, r, err, "invalid credentials")
		return
	}
	h.setCookie(w, res.SessionToken, h.cookie.maxAge)
	id := res.Identity
	httpx.WriteSuccess(w, http.StatusOK, sessionResponse{Claims: claimsResponse{UserID: id.UserID, TenantID: id.TenantID, StoreID: id.StoreID, Role: id.Role, Email: id.Email}})
}

// handleLogout ends the presented session and clears the cookie.
func (h *HTTPHandler) handleLogout(w http.ResponseWriter, r *http.Request) {
	if err := h.logout.Handle(r.Context(), authn.Token(r)); err != nil {
		writeAuthError(w, r, err, "unauthorized")
		return
	}
	h.setCookie(w, "", -time.Second)
	httpx.WriteSuccess(w, http.StatusOK, map[string]bool{"logged_out": true})
}

func (h *HTTPHandler) handleLogoutAll(w http.ResponseWriter, r *http.Request) {
	c, _ := authn.FromContext(r.Context())
	if err := h.logoutAll.Handle(r.Context(), c.TenantID, c.UserID); err != nil {
		writeAuthError(w, r, err, "unauthorized")
		return
	}
	h.setCookie(w, "", -time.Second)
	httpx.WriteSuccess(w, http.StatusOK, map[string]bool{"logged_out": true})
}

func (h *HTTPHandler) handleSessions(w http.ResponseWriter, r *http.Request) {
	c, _ := authn.FromContext(r.Context())
	list, err := h.sessions.Handle(r.Context(), c.TenantID, c.UserID)
	if err != nil {
		writeAuthError(w, r, err, "unauthorized")
		return
	}
	type item struct {
		SessionID string    `json:"session_id"`
		IssuedAt  time.Time `json:"issued_at"`
		ExpiresAt time.Time `json:"expires_at"`
		UserAgent string    `json:"user_agent"`
		IPAddress string    `json:"ip_address"`
	}
	out := make([]item, len(list))
	for i, s := range list {
		out[i] = item{s.ID, s.CreatedAt, s.ExpiresAt, s.UserAgent, s.IP}
	}
	httpx.WriteSuccess(w, http.StatusOK, out)
}

// handleStores lists the stores of the token tenant (admin only).
func (h *HTTPHandler) handleStores(w http.ResponseWriter, r *http.Request) {
	c, ok := authn.FromContext(r.Context())
	tenant, err := uuid.Parse(c.TenantID)
	if !ok || err != nil {
		httpx.WriteError(w, http.StatusForbidden, "forbidden")
		return
	}
	stores, err := h.stores.ListByTenant(r.Context(), tenant)
	if err != nil {
		writeAuthError(w, r, err, "unauthorized")
		return
	}
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	items := make([]item, len(stores))
	for i, s := range stores {
		items[i] = item{s.ID.String(), s.Name}
	}
	httpx.WriteSuccess(w, http.StatusOK, map[string]any{"items": items})
}

// writeAuthError maps domain errors to a status and a fixed message; unauthenticatedMsg is the text
// for 401 so that login never says which credential was wrong.
func writeAuthError(w http.ResponseWriter, r *http.Request, err error, unauthenticatedMsg string) {
	switch {
	case errors.Is(err, domain.ErrStoreRequired):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "store_id is required for cashier login")
	case errors.Is(err, domain.ErrInvalidArgument):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid request")
	case errors.Is(err, domain.ErrUnauthenticated), errors.Is(err, domain.ErrNotFound):
		httpx.WriteError(w, http.StatusUnauthorized, unauthenticatedMsg)
	case errors.Is(err, domain.ErrPermissionDenied):
		httpx.WriteError(w, http.StatusForbidden, "forbidden")
	default:
		attrs := []any{"error", err, "request_id", httpx.RequestIDFrom(r.Context())}
		if c, ok := authn.FromContext(r.Context()); ok {
			attrs = append(attrs, "tenant_id", c.TenantID)
		}
		slog.ErrorContext(r.Context(), "auth request failed", attrs...)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}

// clientIP is r.RemoteAddr without the port; httpx.TrustedProxies has already resolved proxies.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
