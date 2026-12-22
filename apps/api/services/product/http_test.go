package product_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Briyantama/stery-kit/go/authn"
	"uuid"

	"github.com/Briyantama/POS-Stery/services/product"
	"github.com/Briyantama/POS-Stery/services/product/application/commands"
	"github.com/Briyantama/POS-Stery/services/product/application/queries"
	"github.com/Briyantama/POS-Stery/services/product/domain"
)

var tenantID = uuid.NewV7()

type verifier struct{}

func (verifier) Verify(_ context.Context, tok string) (authn.Claims, error) {
	switch tok {
	case "admin", "cashier":
		return authn.Claims{UserID: "u1", TenantID: tenantID.String(), Roles: []string{tok}}, nil
	}
	return authn.Claims{}, errors.New("bad token")
}

type stub struct {
	err    error
	gotTID uuid.UUID
}

func (s *stub) prod() *domain.Product {
	return &domain.Product{ID: uuid.NewV7(), Name: "w", SKU: "s", CreatedAt: time.Now(), UpdatedAt: time.Now()}
}
func (s *stub) Handle(_ context.Context, c commands.CreateProductCommand) (*domain.Product, error) {
	s.gotTID = c.TenantID
	return s.prod(), s.err
}

type upd struct{ *stub }

func (u upd) Handle(_ context.Context, c commands.UpdateProductCommand) (*domain.Product, error) {
	return u.prod(), u.err
}

type srch struct{ *stub }

func (u srch) Handle(context.Context, queries.SearchProductsQuery) (*queries.SearchProductsResult, error) {
	return &queries.SearchProductsResult{Products: []*domain.Product{u.prod()}, Total: 1}, u.err
}

type get struct{ *stub }

func (g get) FindByID(context.Context, uuid.UUID, uuid.UUID) (*domain.Product, error) {
	return g.prod(), g.err
}

type cats struct{ *stub }

func (c cats) Create(_ context.Context, tid uuid.UUID, name string) (*domain.Category, error) {
	c.gotTID = tid
	return &domain.Category{ID: uuid.NewV7(), TenantID: tid, Name: name}, c.err
}
func (c cats) Rename(_ context.Context, tid, id uuid.UUID, name string) (*domain.Category, error) {
	return &domain.Category{ID: id, TenantID: tid, Name: name}, c.err
}
func (c cats) List(context.Context, uuid.UUID, int, int) ([]*domain.Category, int, error) {
	return []*domain.Category{{ID: uuid.NewV7(), Name: "drinks"}}, 1, c.err
}

func serve(s *stub, method, path, token, body string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	product.NewHTTPHandler(s, upd{s}, srch{s}, get{s}, cats{s}, verifier{}).Register(mux)
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}

func TestStatuses(t *testing.T) {
	id := uuid.NewV7().String()
	ok := `{"name":"w","sku":"s"}`
	tests := []struct {
		name, method, path, token, body string
		err                             error
		want                            int
	}{
		{"list 200", "GET", "/api/v1/products", "cashier", "", nil, 200},
		{"list bad per_page", "GET", "/api/v1/products?per_page=101", "cashier", "", nil, 400},
		{"list bad page", "GET", "/api/v1/products?page=0", "cashier", "", nil, 400},
		{"get 200", "GET", "/api/v1/products/" + id, "cashier", "", nil, 200},
		{"create 201", "POST", "/api/v1/products", "admin", ok, nil, 201},
		{"update 200", "PUT", "/api/v1/products/" + id, "admin", `{"name":"w","is_active":true}`, nil, 200},
		{"bad json 400", "POST", "/api/v1/products", "admin", "{", nil, 400},
		{"no token 401", "GET", "/api/v1/products", "", "", nil, 401},
		{"wrong role 403", "POST", "/api/v1/products", "cashier", ok, nil, 403},
		{"missing 404", "GET", "/api/v1/products/" + id, "admin", "", domain.ErrNotFound, 404},
		{"duplicate 409", "POST", "/api/v1/products", "admin", ok, domain.ErrAlreadyExists, 409},
		{"invalid 422", "POST", "/api/v1/products", "admin", ok, domain.ErrInvalidArgument, 422},
		{"internal 500", "GET", "/api/v1/products", "admin", "", errors.New("db down"), 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := serve(&stub{err: tc.err}, tc.method, tc.path, tc.token, tc.body)
			if w.Code != tc.want {
				t.Fatalf("got %d want %d: %s", w.Code, tc.want, w.Body)
			}
		})
	}
}

func TestEnvelopeAndTenantFromClaim(t *testing.T) {
	// A body-supplied tenant_id is rejected (unknown field), so it can never override the claim.
	if w := serve(&stub{}, "POST", "/api/v1/products", "admin", `{"name":"w","sku":"s","tenant_id":"`+uuid.NewV7().String()+`"}`); w.Code != 400 {
		t.Fatalf("body tenant_id not rejected: %d", w.Code)
	}
	s := &stub{}
	w := serve(s, "POST", "/api/v1/products", "admin", `{"name":"w","sku":"s"}`)
	if s.gotTID != tenantID {
		t.Fatalf("tenant not from claim: %s", s.gotTID)
	}
	var env struct {
		Success bool            `json:"success"`
		Data    json.RawMessage `json:"data"`
		Error   *string         `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil || !env.Success || env.Error != nil || len(env.Data) == 0 {
		t.Fatalf("bad envelope: %s", w.Body)
	}
	if w.Header().Get("Location") == "" {
		t.Fatal("missing Location")
	}
}

func TestCategoryRoutes(t *testing.T) {
	id := "/api/v1/categories/" + uuid.NewV7().String()
	cases := []struct {
		name, method, path, token, body string
		err                             error
		want                            int
	}{
		{"list as cashier", "GET", "/api/v1/categories?page=1&per_page=5", "cashier", "", nil, 200},
		{"list bad per_page", "GET", "/api/v1/categories?per_page=101", "admin", "", nil, 400},
		{"list no token", "GET", "/api/v1/categories", "", "", nil, 401},
		{"create", "POST", "/api/v1/categories", "admin", `{"name":"drinks"}`, nil, 201},
		{"create as cashier", "POST", "/api/v1/categories", "cashier", `{"name":"drinks"}`, nil, 403},
		{"create body tenant_id", "POST", "/api/v1/categories", "admin", `{"name":"d","tenant_id":"x"}`, nil, 400},
		{"create invalid", "POST", "/api/v1/categories", "admin", `{"name":""}`, domain.ErrInvalidArgument, 422},
		{"rename", "PUT", id, "admin", `{"name":"food"}`, nil, 200},
		{"rename missing", "PUT", id, "admin", `{"name":"food"}`, domain.ErrNotFound, 404},
		{"rename bad id", "PUT", "/api/v1/categories/x", "admin", `{"name":"food"}`, nil, 404},
		{"internal", "POST", "/api/v1/categories", "admin", `{"name":"d"}`, errors.New("db secret"), 500},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := &stub{err: c.err}
			rec := serve(s, c.method, c.path, c.token, c.body)
			if rec.Code != c.want {
				t.Fatalf("want %d, got %d: %s", c.want, rec.Code, rec.Body)
			}
			if c.want == 201 && (rec.Header().Get("Location") == "" || s.gotTID != tenantID) {
				t.Fatalf("create: Location %q, tenant %s", rec.Header().Get("Location"), s.gotTID)
			}
			if c.want == 500 && strings.Contains(rec.Body.String(), "secret") {
				t.Fatal("internal error text leaked")
			}
			if c.want == 200 {
				var env struct {
					Success bool            `json:"success"`
					Data    json.RawMessage `json:"data"`
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || !env.Success || len(env.Data) == 0 {
					t.Fatalf("bad envelope %s", rec.Body)
				}
			}
		})
	}
}
