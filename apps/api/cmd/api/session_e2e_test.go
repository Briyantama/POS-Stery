package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"uuid"

	"github.com/Briyantama/POS-Stery/internal/config"
	"github.com/Briyantama/POS-Stery/internal/testdb"
)

// S2.12 end to end on the real wiring, real Postgres and an in-memory Redis: login sets the opaque
// stery_session cookie, the cookie alone opens a protected route, a cross-site POST with it is refused,
// logout revokes it, and logout-all ends every session of the user.
func TestSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	url := testdb.NewMigratedURL(t)
	owner, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(owner.Close)
	pool, err := pgxpool.New(ctx, testdb.AsApp(t, url))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	tenant, user := uuid.NewV7(), uuid.NewV7()
	hash, _ := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO auth.tenants (id, name, slug) VALUES ($1, 't', $2)`, []any{tenant, tenant.String()}},
		{`INSERT INTO auth.users (id, tenant_id, name, email, password_hash) VALUES ($1, $2, 'Admin', 'admin@x.test', $3)`, []any{user, tenant, string(hash)}},
		{`INSERT INTO auth.user_roles (user_id, role_id, tenant_id) SELECT $1, id, $2 FROM auth.roles WHERE name = 'admin'`, []any{user, tenant}},
	} {
		if _, err := owner.Exec(ctx, q.sql, q.args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}

	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	cfg := config.Config{SessionIdleTTL: time.Hour, SessionMaxAge: 24 * time.Hour, SecureCookie: true}
	handlers, err := build(cfg, pool, rdb)
	if err != nil {
		t.Fatal(err)
	}
	mux := newMux(handlers...)

	call := func(method, path, body, cookie, origin string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://pos.test"+path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/json")
		}
		if cookie != "" {
			r.AddCookie(&http.Cookie{Name: "stery_session", Value: cookie})
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, r)
		return rec
	}
	login := func() string {
		t.Helper()
		rec := call("POST", "/api/v1/login", `{"email":"admin@x.test","password":"secret"}`, "", "")
		if rec.Code != 200 {
			t.Fatalf("login = %d %s", rec.Code, rec.Body)
		}
		for _, c := range rec.Result().Cookies() {
			if c.Name == "stery_session" && c.Value != "" {
				return c.Value
			}
		}
		t.Fatal("login set no stery_session cookie")
		return ""
	}

	a, b := login(), login()
	if rec := call("GET", "/api/v1/stores", "", a, ""); rec.Code != 200 {
		t.Fatalf("stores with session cookie = %d %s", rec.Code, rec.Body)
	}
	if rec := call("GET", "/api/v1/stores", "", "forged", ""); rec.Code != 401 {
		t.Errorf("forged cookie = %d, want 401", rec.Code)
	}
	if rec := call("POST", "/api/v1/logout", "", a, "http://evil.test"); rec.Code != 403 {
		t.Errorf("cross-site logout = %d, want 403", rec.Code)
	}
	if rec := call("GET", "/api/v1/stores", "", a, ""); rec.Code != 200 {
		t.Errorf("session died after a refused cross-site request: %d", rec.Code)
	}
	if rec := call("GET", "/api/v1/auth/sessions", "", a, ""); rec.Code != 200 || strings.Count(rec.Body.String(), "session_id") != 2 {
		t.Errorf("sessions = %d %s, want 2 sessions", rec.Code, rec.Body)
	}
	if rec := call("POST", "/api/v1/logout", "", a, "http://pos.test"); rec.Code != 200 {
		t.Fatalf("logout = %d %s", rec.Code, rec.Body)
	}
	if rec := call("GET", "/api/v1/stores", "", a, ""); rec.Code != 401 {
		t.Errorf("revoked session = %d, want 401", rec.Code)
	}
	if rec := call("GET", "/api/v1/stores", "", b, ""); rec.Code != 200 {
		t.Errorf("other session of the same user = %d, want 200", rec.Code)
	}
	c := login()
	if rec := call("POST", "/api/v1/auth/logout-all", "", c, ""); rec.Code != 200 {
		t.Fatalf("logout-all = %d %s", rec.Code, rec.Body)
	}
	for name, tok := range map[string]string{"b": b, "c": c} {
		if rec := call("GET", "/api/v1/stores", "", tok, ""); rec.Code != 401 {
			t.Errorf("session %s after logout-all = %d, want 401", name, rec.Code)
		}
	}
}
