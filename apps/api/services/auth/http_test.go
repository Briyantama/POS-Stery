package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Briyantama/POS-Stery/services/auth"
	"github.com/Briyantama/POS-Stery/services/auth/application/commands"
	"github.com/Briyantama/POS-Stery/services/auth/domain"
	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/Briyantama/stery-kit/go/session"
	"uuid"
)

type stubVerifier struct{}

func (stubVerifier) Verify(_ context.Context, token string) (authn.Claims, error) {
	switch token {
	case "admin":
		return authn.Claims{UserID: "u1", TenantID: "t1", Roles: []string{"admin"}}, nil
	case "stock":
		return authn.Claims{UserID: "u2", TenantID: "t1", Roles: []string{"stock_manager"}}, nil
	}
	return authn.Claims{}, errors.New("bad token")
}

type stub struct {
	loginErr error
	calls    int
}

func (s *stub) Handle(_ context.Context, _ commands.LoginCommand) (*commands.LoginResult, error) {
	s.calls++
	if s.loginErr != nil {
		return nil, s.loginErr
	}
	return &commands.LoginResult{SessionToken: "opaque", Identity: commands.Identity{UserID: "u1", TenantID: "t1", Role: "admin", Email: "a@x.io"}}, nil
}

type logoutStub struct{ token string }

func (l *logoutStub) Handle(_ context.Context, token string) error { l.token = token; return nil }

type logoutAllStub struct{ tenant, user string }

func (l *logoutAllStub) Handle(_ context.Context, tenant, user string) error {
	l.tenant, l.user = tenant, user
	return nil
}

type sessionsStub struct{}

func (sessionsStub) Handle(context.Context, string, string) ([]session.Info, error) {
	return []session.Info{{ID: "abc", UserAgent: "ua", IP: "1.2.3.xxx"}}, nil
}

type storesStub struct{}

func (storesStub) ListByTenant(context.Context, domain.TenantID) ([]*domain.Store, error) {
	return []*domain.Store{{ID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Name: "Main"}}, nil
}

func newMux(s *stub) *http.ServeMux {
	mux := http.NewServeMux()
	auth.NewHTTPHandler(s, &logoutStub{}, &logoutAllStub{}, sessionsStub{}, storesStub{}, stubVerifier{}, nil, true, 8*time.Hour, "").Register(mux)
	return mux
}

func TestStoresAdminOnly(t *testing.T) {
	mux := newMux(&stub{})
	for _, tc := range []struct {
		token string
		want  int
	}{{"", 401}, {"stock", 403}} {
		if got := do(mux, "GET", "/api/v1/stores", tc.token, "").Code; got != tc.want {
			t.Errorf("token %q: status = %d, want %d", tc.token, got, tc.want)
		}
	}
}

func TestStoresList(t *testing.T) {
	mux := http.NewServeMux()
	auth.NewHTTPHandler(&stub{}, &logoutStub{}, &logoutAllStub{}, sessionsStub{}, storesStub{}, tenantVerifier{}, nil, true, 8*time.Hour, "").Register(mux)
	rec := do(mux, "GET", "/api/v1/stores", "admin", "")
	want := `"data":{"items":[{"id":"11111111-1111-1111-1111-111111111111","name":"Main"}]}`
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
}

type tenantVerifier struct{}

func (tenantVerifier) Verify(context.Context, string) (authn.Claims, error) {
	return authn.Claims{UserID: "u1", TenantID: uuid.NewV7().String(), Roles: []string{"admin"}}, nil
}

func TestLoginStoreRequiredMessage(t *testing.T) {
	rec := do(newMux(&stub{loginErr: domain.ErrStoreRequired}), "POST", "/api/v1/login", "", `{"email":"a","password":"p"}`)
	if rec.Code != 422 || !strings.Contains(rec.Body.String(), "store_id is required for cashier login") {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
}

func do(mux *http.ServeMux, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

// Login answers who the caller is and sets the stery_session cookie; no token is in the body.
func TestLoginSetsSessionCookie(t *testing.T) {
	rec := do(newMux(&stub{}), "POST", "/api/v1/login", "", `{"email":"a@x.io","password":"p"}`)
	if rec.Code != 200 {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var env struct {
		Success bool           `json:"success"`
		Data    map[string]any `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	claims, _ := env.Data["claims"].(map[string]any)
	if !env.Success || claims["role"] != "admin" || strings.Contains(rec.Body.String(), "opaque") {
		t.Fatalf("unexpected body: %s", rec.Body)
	}
	var c *http.Cookie
	for _, x := range rec.Result().Cookies() {
		if x.Name == "stery_session" {
			c = x
		}
	}
	if c == nil || c.Value != "opaque" || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 8*3600 || c.Path != "/" {
		t.Fatalf("session cookie wrong: %+v", c)
	}
}

// Logout hands the session token (from the cookie) to the use case and expires the cookie.
func TestLogoutRevokesCookieSessionAndClearsIt(t *testing.T) {
	out := &logoutStub{}
	mux := http.NewServeMux()
	auth.NewHTTPHandler(&stub{}, out, &logoutAllStub{}, sessionsStub{}, storesStub{}, stubVerifier{}, nil, true, time.Hour, "").Register(mux)
	req := httptest.NewRequest("POST", "/api/v1/logout", nil)
	req.AddCookie(&http.Cookie{Name: "stery_session", Value: "admin"})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != 200 || out.token != "admin" {
		t.Fatalf("status = %d token = %q", rec.Code, out.token)
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "stery_session" && c.MaxAge < 0 && c.Value == "" {
			return
		}
	}
	t.Error("logout did not expire the cookie")
}

func TestLoginRejectsBodyTenantID(t *testing.T) {
	s := &stub{}
	rec := do(newMux(s), "POST", "/api/v1/login", "", `{"tenant_id":"other","email":"a@x.io","password":"p"}`)
	if rec.Code != 400 || s.calls != 0 {
		t.Fatalf("status = %d calls = %d, want 400 and no login call", rec.Code, s.calls)
	}
}

func TestAuthorization(t *testing.T) {
	mux := newMux(&stub{})
	for _, tc := range []struct {
		name, method, path, token string
		want                      int
	}{
		{"logout without token", "POST", "/api/v1/logout", "", 401},
		{"logout invalid token", "POST", "/api/v1/logout", "nope", 401},
		{"logout wrong role", "POST", "/api/v1/logout", "stock", 403},
		{"logout ok", "POST", "/api/v1/logout", "admin", 200},
		{"logout-all wrong role", "POST", "/api/v1/auth/logout-all", "stock", 403},
		{"logout-all ok", "POST", "/api/v1/auth/logout-all", "admin", 200},
		{"sessions without token", "GET", "/api/v1/auth/sessions", "", 401},
		{"sessions ok", "GET", "/api/v1/auth/sessions", "admin", 200},
		{"refresh is gone", "POST", "/api/v1/auth/refresh", "", 404},
	} {
		if got := do(mux, tc.method, tc.path, tc.token, "").Code; got != tc.want {
			t.Errorf("%s: status = %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestStatusCodes(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		body string
		want int
	}{
		{"ok", nil, `{"email":"a","password":"p"}`, 200},
		{"malformed json", nil, `{`, 400},
		{"missing password", nil, `{"email":"a"}`, 422},
		{"invalid argument", domain.ErrInvalidArgument, `{"email":"a","password":"p"}`, 422},
		{"bad credentials", domain.ErrUnauthenticated, `{"email":"a","password":"p"}`, 401},
		{"store not assigned", domain.ErrPermissionDenied, `{"email":"a","password":"p"}`, 403},
		{"infrastructure error", errors.New("pq: connection refused"), `{"email":"a","password":"p"}`, 500},
	} {
		rec := do(newMux(&stub{loginErr: tc.err}), "POST", "/api/v1/login", "", tc.body)
		if rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d (%s)", tc.name, rec.Code, tc.want, rec.Body)
		}
		if tc.want == 500 && strings.Contains(rec.Body.String(), "connection refused") {
			t.Errorf("%s: infrastructure error leaked: %s", tc.name, rec.Body)
		}
	}
}
