package main

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Briyantama/POS-Stery/internal/config"
)

// TestRoutes is the S2.2 parity check: every module operation has a registered /api/v1 route (a missing
// one answers 404 or 405 instead of 401). It builds the real wiring (the pool never connects) and checks that the routes register
// without a pattern conflict, liveness is public and each service's routes require a token.
func TestRoutes(t *testing.T) {
	cfg := config.Config{SessionIdleTTL: time.Hour, SessionMaxAge: 24 * time.Hour, SecureCookie: true}

	pool, err := pgxpool.New(context.Background(), "postgres://nobody@127.0.0.1:1/none")
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})

	handlers, err := build(cfg, pool, rdb)
	if err != nil {
		t.Fatal(err)
	}
	mux := newMux(handlers...)

	rows := []struct {
		method, path string
		want         int
	}{
		{"GET", "/healthz", 200},
		{"POST", "/api/v1/logout", 401},
		{"POST", "/api/v1/auth/logout-all", 401},
		{"GET", "/api/v1/auth/sessions", 401},
		{"GET", "/api/v1/stores", 401},
		{"GET", "/api/v1/products", 401},
		{"GET", "/api/v1/products/1", 401},
		{"POST", "/api/v1/products", 401},
		{"PUT", "/api/v1/products/1", 401},
		{"GET", "/api/v1/categories", 401},
		{"POST", "/api/v1/categories", 401},
		{"PUT", "/api/v1/categories/1", 401},
		{"GET", "/api/v1/inventory", 401},
		{"POST", "/api/v1/inventory", 401},
		{"GET", "/api/v1/inventory/1", 401},
		{"PUT", "/api/v1/inventory/1/threshold", 401},
		{"PATCH", "/api/v1/inventory/1/stock", 401},
		{"GET", "/api/v1/inventory/1/movements", 401},
		{"POST", "/api/v1/sales", 401},
		{"GET", "/api/v1/sales/report", 401},
		{"GET", "/api/v1/sales/1", 401},
		{"GET", "/api/v1/suppliers", 401},
		{"POST", "/api/v1/suppliers", 401},
		{"GET", "/api/v1/purchase-orders", 401},
		{"POST", "/api/v1/purchase-orders", 401},
		{"GET", "/api/v1/purchase-orders/1", 401},
		{"POST", "/api/v1/purchase-orders/1/receive", 401},
		{"GET", "/api/v1/customers", 401},
		{"POST", "/api/v1/customers", 401},
		{"GET", "/api/v1/customers/1", 401},
		{"POST", "/api/v1/customers/1/loyalty", 401},
	}
	for _, r := range rows {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(r.method, r.path, nil))
		if rec.Code == 404 || rec.Code == 405 {
			t.Errorf("%s %s: route not registered (%d)", r.method, r.path, rec.Code)
		}
		if rec.Code != r.want {
			t.Errorf("%s %s: got %d want %d", r.method, r.path, rec.Code, r.want)
		}
	}
}
