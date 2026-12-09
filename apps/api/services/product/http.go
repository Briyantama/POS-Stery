package product

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/Briyantama/stery-kit/go/httpx"
	"uuid"

	"github.com/Briyantama/POS-Stery/services/product/application/commands"
	"github.com/Briyantama/POS-Stery/services/product/application/queries"
	"github.com/Briyantama/POS-Stery/services/product/domain"
)

const maxBody = 1 << 20

type creator interface {
	Handle(context.Context, commands.CreateProductCommand) (*domain.Product, error)
}
type updater interface {
	Handle(context.Context, commands.UpdateProductCommand) (*domain.Product, error)
}
type searcher interface {
	Handle(context.Context, queries.SearchProductsQuery) (*queries.SearchProductsResult, error)
}
type getter interface {
	FindByID(ctx context.Context, tenantID, id uuid.UUID) (*domain.Product, error)
}

type categoryService interface {
	Create(ctx context.Context, tenantID uuid.UUID, name string) (*domain.Category, error)
	Rename(ctx context.Context, tenantID, id uuid.UUID, name string) (*domain.Category, error)
	List(ctx context.Context, tenantID uuid.UUID, limit, offset int) ([]*domain.Category, int, error)
}

// HTTPHandler serves /api/v1/products and /api/v1/categories.
type HTTPHandler struct {
	create     creator
	update     updater
	search     searcher
	get        getter
	categories categoryService
	verifier   authn.Verifier
}

func NewHTTPHandler(c creator, u updater, s searcher, g getter, cat categoryService, v authn.Verifier) *HTTPHandler {
	return &HTTPHandler{create: c, update: u, search: s, get: g, categories: cat, verifier: v}
}

func (h *HTTPHandler) Register(mux *http.ServeMux) {
	auth := authn.Authenticate(h.verifier)
	read := authn.WithRole("admin", "cashier")
	write := authn.WithRole("admin")
	mux.Handle("GET /api/v1/products", auth(read(http.HandlerFunc(h.list))))
	mux.Handle("GET /api/v1/products/{id}", auth(read(http.HandlerFunc(h.getOne))))
	mux.Handle("POST /api/v1/products", auth(write(http.HandlerFunc(h.createProduct))))
	mux.Handle("PUT /api/v1/products/{id}", auth(write(http.HandlerFunc(h.updateProduct))))
	mux.Handle("GET /api/v1/categories", auth(read(http.HandlerFunc(h.listCategories))))
	mux.Handle("POST /api/v1/categories", auth(write(http.HandlerFunc(h.createCategory))))
	mux.Handle("PUT /api/v1/categories/{id}", auth(write(http.HandlerFunc(h.renameCategory))))
}

type productJSON struct {
	ID          uuid.UUID  `json:"id"`
	CategoryID  *uuid.UUID `json:"category_id"`
	Name        string     `json:"name"`
	SKU         string     `json:"sku"`
	Barcode     string     `json:"barcode"`
	BasePrice   float64    `json:"base_price"`
	SalePrice   *float64   `json:"sale_price"`
	Description string     `json:"description"`
	Unit        string     `json:"unit"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
}

func toJSON(p *domain.Product) productJSON {
	return productJSON{p.ID, p.CategoryID, p.Name, p.SKU, p.Barcode, p.BasePrice, p.SalePrice,
		p.Description, p.Unit, p.IsActive, p.CreatedAt.Format("2006-01-02T15:04:05Z07:00"), p.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")}
}

// tenant returns the tenant id from the token claims; writes 401 when absent.
func tenant(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	c, ok := authn.FromContext(r.Context())
	id, err := uuid.Parse(c.TenantID)
	if !ok || err != nil {
		httpx.WriteError(w, http.StatusUnauthorized, "unauthorized")
		return uuid.Nil(), false
	}
	return id, true
}

func fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidArgument):
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid product data")
	case errors.Is(err, domain.ErrAlreadyExists):
		httpx.WriteError(w, http.StatusConflict, "product sku already exists")
	case errors.Is(err, domain.ErrNotFound):
		httpx.WriteError(w, http.StatusNotFound, "product not found")
	default:
		slog.ErrorContext(r.Context(), "product request failed", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}

func (h *HTTPHandler) list(w http.ResponseWriter, r *http.Request) {
	tid, ok := tenant(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	category := q.Get("category_id")
	if category != "" {
		if _, err := uuid.Parse(category); err != nil {
			httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid category_id")
			return
		}
	}
	page, per := atoiOr(q.Get("page"), 1), atoiOr(q.Get("per_page"), 20)
	if page < 1 {
		page = 1
	}
	if per < 1 {
		per = 20
	}
	if per > 100 {
		per = 100
	}
	res, err := h.search.Handle(r.Context(), queries.SearchProductsQuery{
		TenantID: tid, Query: q.Get("q"), Category: category, Limit: per, Offset: (page - 1) * per,
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	items := make([]productJSON, 0, len(res.Products))
	for _, p := range res.Products {
		items = append(items, toJSON(p))
	}
	httpx.WriteSuccess(w, http.StatusOK, map[string]any{"items": items, "page": page, "per_page": per, "total": res.Total})
}

func atoiOr(s string, def int) int {
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return def
}

func (h *HTTPHandler) getOne(w http.ResponseWriter, r *http.Request) {
	tid, ok := tenant(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "product not found")
		return
	}
	p, err := h.get.FindByID(r.Context(), tid, id)
	if err != nil {
		fail(w, r, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, toJSON(p))
}

func (h *HTTPHandler) createProduct(w http.ResponseWriter, r *http.Request) {
	tid, ok := tenant(w, r)
	if !ok {
		return
	}
	var body struct {
		CategoryID  *uuid.UUID `json:"category_id"`
		Name        string     `json:"name"`
		SKU         string     `json:"sku"`
		Barcode     string     `json:"barcode"`
		BasePrice   float64    `json:"base_price"`
		Description string     `json:"description"`
		Unit        string     `json:"unit"`
	}
	if !httpx.DecodeJSON(w, r, &body, maxBody) {
		return
	}
	p, err := h.create.Handle(r.Context(), commands.CreateProductCommand{
		TenantID: tid, CategoryID: body.CategoryID, Name: body.Name, SKU: body.SKU,
		Barcode: body.Barcode, BasePrice: body.BasePrice, Description: body.Description, Unit: body.Unit,
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/products/"+p.ID.String())
	httpx.WriteSuccess(w, http.StatusCreated, toJSON(p))
}

func (h *HTTPHandler) updateProduct(w http.ResponseWriter, r *http.Request) {
	tid, ok := tenant(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "product not found")
		return
	}
	var body struct {
		CategoryID  *uuid.UUID `json:"category_id"`
		Name        string     `json:"name"`
		Barcode     string     `json:"barcode"`
		BasePrice   float64    `json:"base_price"`
		SalePrice   *float64   `json:"sale_price"`
		Description string     `json:"description"`
		IsActive    *bool      `json:"is_active"`
	}
	if !httpx.DecodeJSON(w, r, &body, maxBody) {
		return
	}
	p, err := h.update.Handle(r.Context(), commands.UpdateProductCommand{
		TenantID: tid, ProductID: id, CategoryID: body.CategoryID, Name: body.Name, Barcode: body.Barcode,
		BasePrice: body.BasePrice, SalePrice: body.SalePrice, Description: body.Description, IsActive: body.IsActive,
	})
	if err != nil {
		fail(w, r, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, toJSON(p))
}

type categoryJSON struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func toCategoryJSON(c *domain.Category) categoryJSON {
	return categoryJSON{c.ID, c.Name, c.CreatedAt}
}

func (h *HTTPHandler) listCategories(w http.ResponseWriter, r *http.Request) {
	tid, ok := tenant(w, r)
	if !ok {
		return
	}
	page, per, err := httpx.PageParams(r, 20, 100)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	list, total, err := h.categories.List(r.Context(), tid, per, (page-1)*per)
	if err != nil {
		fail(w, r, err)
		return
	}
	items := make([]categoryJSON, 0, len(list))
	for _, c := range list {
		items = append(items, toCategoryJSON(c))
	}
	httpx.WriteSuccess(w, http.StatusOK, map[string]any{"items": items, "page": page, "per_page": per, "total": total})
}

func (h *HTTPHandler) createCategory(w http.ResponseWriter, r *http.Request) {
	tid, ok := tenant(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !httpx.DecodeJSON(w, r, &body, maxBody) {
		return
	}
	c, err := h.categories.Create(r.Context(), tid, body.Name)
	if errors.Is(err, domain.ErrInvalidArgument) {
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid category name")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	w.Header().Set("Location", "/api/v1/categories/"+c.ID.String())
	httpx.WriteSuccess(w, http.StatusCreated, toCategoryJSON(c))
}

func (h *HTTPHandler) renameCategory(w http.ResponseWriter, r *http.Request) {
	tid, ok := tenant(w, r)
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, http.StatusNotFound, "category not found")
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if !httpx.DecodeJSON(w, r, &body, maxBody) {
		return
	}
	c, err := h.categories.Rename(r.Context(), tid, id, body.Name)
	if errors.Is(err, domain.ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "category not found")
		return
	}
	if errors.Is(err, domain.ErrInvalidArgument) {
		httpx.WriteError(w, http.StatusUnprocessableEntity, "invalid category name")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	httpx.WriteSuccess(w, http.StatusOK, toCategoryJSON(c))
}
