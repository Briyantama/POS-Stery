package commands_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"uuid"

	"github.com/Briyantama/POS-Stery/services/sales/application/commands"
	"github.com/Briyantama/POS-Stery/services/sales/domain"
)

// ---- stubs ----

type stubInventory struct {
	deductErr    error
	restoreErr   error
	deductCalls  int
	restoreCalls int
}

func (s *stubInventory) DeductStock(_ context.Context, _, _, _ string, _ int64, _ string) error {
	s.deductCalls++
	return s.deductErr
}

func (s *stubInventory) RestoreStock(_ context.Context, _, _, _ string, _ int64, _ string) error {
	s.restoreCalls++
	return s.restoreErr
}

type stubSaleRepo struct {
	createErr error
	tax       domain.TaxSettings
	taxErr    error
	saved     *domain.Sale
	receipt   *domain.Receipt
}

func (s *stubSaleRepo) TaxSettings(_ context.Context, _ uuid.UUID) (domain.TaxSettings, error) {
	if s.tax.Mode == "" {
		return domain.TaxSettings{Mode: domain.TaxOff}, s.taxErr
	}
	return s.tax, s.taxErr
}

func (s *stubSaleRepo) Create(_ context.Context, sale *domain.Sale, _ []domain.SaleItem, r *domain.Receipt) error {
	s.saved, s.receipt = sale, r
	return s.createErr
}

func (s *stubSaleRepo) FindByID(_ context.Context, _, _, _ uuid.UUID) (*domain.Sale, []domain.SaleItem, *domain.Receipt, error) {
	return nil, nil, nil, nil
}

func (s *stubSaleRepo) GetReport(_ context.Context, _, _ *uuid.UUID, _ string) (*domain.SalesReport, error) {
	return nil, nil
}

// stubPrices charges every product 10.00 unless overridden.
type stubPrices struct{ price float64 }

func (s stubPrices) UnitPrice(_ context.Context, _, _ uuid.UUID) (float64, error) {
	if s.price == 0 {
		return 10, nil
	}
	return s.price, nil
}

type stubPublisher struct{ published bool }

func (s *stubPublisher) PublishSaleCompleted(_ context.Context, _ *domain.Sale) error {
	s.published = true
	return nil
}

// ---- helpers ----

func validCmd() commands.CreateSaleCommand {
	return commands.CreateSaleCommand{
		TenantID:  uuid.NewV7().String(),
		StoreID:   uuid.NewV7().String(),
		CashierID: uuid.NewV7().String(),
		Items: []commands.SaleItemInput{
			{ProductID: uuid.NewV7().String(), Quantity: 2},
		},
	}
}

func newHandler(inv *stubInventory, repo *stubSaleRepo, pub *stubPublisher) *commands.CreateSaleHandler {
	return commands.NewCreateSaleHandler(repo, inv, stubPrices{}, pub)
}

// ---- tests ----

func TestCreateSaleHandler_MissingTenantID(t *testing.T) {
	cmd := validCmd()
	cmd.TenantID = ""

	_, err := newHandler(&stubInventory{}, &stubSaleRepo{}, &stubPublisher{}).Handle(context.Background(), cmd)
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("want ErrInvalidArgument, got %v", err)
	}
}

func TestCreateSaleHandler_NoItems(t *testing.T) {
	cmd := validCmd()
	cmd.Items = nil

	_, err := newHandler(&stubInventory{}, &stubSaleRepo{}, &stubPublisher{}).Handle(context.Background(), cmd)
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("want ErrInvalidArgument, got %v", err)
	}
}

func TestCreateSaleHandler_NegativeQuantity(t *testing.T) {
	cmd := validCmd()
	cmd.Items[0].Quantity = -1

	_, err := newHandler(&stubInventory{}, &stubSaleRepo{}, &stubPublisher{}).Handle(context.Background(), cmd)
	if !errors.Is(err, domain.ErrInvalidArgument) {
		t.Fatalf("want ErrInvalidArgument, got %v", err)
	}
}

func TestCreateSaleHandler_StockShortage(t *testing.T) {
	cmd := validCmd()
	inv := &stubInventory{deductErr: domain.ErrStockWouldGoNegative}
	pub := &stubPublisher{}
	repo := &stubSaleRepo{}

	_, err := newHandler(inv, repo, pub).Handle(context.Background(), cmd)
	if !errors.Is(err, domain.ErrStockWouldGoNegative) {
		t.Fatalf("want ErrStockWouldGoNegative, got %v", err)
	}
	if pub.published {
		t.Error("event must not be published on stock failure")
	}
}

func TestCreateSaleHandler_DBFailureTriggersCompensation(t *testing.T) {
	cmd := validCmd()
	cmd.Items = append(cmd.Items, commands.SaleItemInput{
		ProductID: uuid.NewV7().String(), Quantity: 1,
	})

	inv := &stubInventory{}
	repo := &stubSaleRepo{createErr: errors.New("db down")}
	pub := &stubPublisher{}

	_, err := newHandler(inv, repo, pub).Handle(context.Background(), cmd)
	if err == nil {
		t.Fatal("want error on DB failure, got nil")
	}
	if inv.restoreCalls != len(cmd.Items) {
		t.Errorf("want %d compensation calls, got %d", len(cmd.Items), inv.restoreCalls)
	}
	if pub.published {
		t.Error("event must not be published after DB failure")
	}
}

func TestCreateSaleHandler_HappyPath(t *testing.T) {
	cmd := validCmd()
	cmd.Items = []commands.SaleItemInput{
		{ProductID: uuid.NewV7().String(), Quantity: 3, Discount: 1.0},
	}

	inv := &stubInventory{}
	repo := &stubSaleRepo{}
	pub := &stubPublisher{}

	res, err := newHandler(inv, repo, pub).Handle(context.Background(), cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Sale == nil || res.Receipt == nil {
		t.Fatal("expected sale and receipt in result")
	}
	if res.Sale.Status != "COMPLETED" {
		t.Errorf("want status=COMPLETED, got %q", res.Sale.Status)
	}
	// lineTotal = 3 * 10 - 1 = 29
	if res.Sale.Subtotal != 29.0 {
		t.Errorf("want subtotal=29, got %v", res.Sale.Subtotal)
	}
	if inv.deductCalls != 1 {
		t.Errorf("want 1 deduct call, got %d", inv.deductCalls)
	}
	if !pub.published {
		t.Error("event must be published on success")
	}
}

func TestCreateSaleHandler_ChargesProductPrice(t *testing.T) {
	// The client has no way to send a price; the product price (10) is what is charged.
	cmd := validCmd() // qty 2
	res, err := newHandler(&stubInventory{}, &stubSaleRepo{}, &stubPublisher{}).Handle(context.Background(), cmd)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := res.Sale.Items[0].UnitPrice; got != 10 {
		t.Errorf("want unit_price=10 from product, got %v", got)
	}
	if res.Sale.Total != 20 {
		t.Errorf("want total=20, got %v", res.Sale.Total)
	}
}

func TestCreateSaleHandler_InvalidDiscounts(t *testing.T) {
	for name, mutate := range map[string]func(*commands.CreateSaleCommand){
		"negative item discount":    func(c *commands.CreateSaleCommand) { c.Items[0].Discount = -1 },
		"item discount > line":      func(c *commands.CreateSaleCommand) { c.Items[0].Discount = 20.01 },
		"order discount > subtotal": func(c *commands.CreateSaleCommand) { c.DiscountAmount = 20.01 },
	} {
		cmd := validCmd() // line total 20
		mutate(&cmd)
		inv := &stubInventory{}
		_, err := newHandler(inv, &stubSaleRepo{}, &stubPublisher{}).Handle(context.Background(), cmd)
		if !errors.Is(err, domain.ErrInvalidArgument) {
			t.Errorf("%s: want ErrInvalidArgument, got %v", name, err)
		}
		if inv.deductCalls != 0 {
			t.Errorf("%s: stock must not be touched", name)
		}
	}
}

// PPN per tenant: OFF keeps today's totals, EXCLUSIVE adds PPN on the discounted subtotal, INCLUSIVE
// keeps the total and extracts PPN; the receipt snapshot carries the mode, rate and amount.
func TestCreateSaleHandler_PPN(t *testing.T) {
	tests := []struct {
		name               string
		tax                domain.TaxSettings
		wantTax, wantTotal float64
	}{
		{"off", domain.TaxSettings{Mode: domain.TaxOff}, 0, 18},
		{"exclusive", domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 11}, 1.98, 19.98},
		{"inclusive", domain.TaxSettings{Mode: domain.TaxInclusive, RatePercent: 11}, 1.78, 18},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := validCmd() // 2 x 10.00
			cmd.DiscountAmount = 2
			repo := &stubSaleRepo{tax: tc.tax}
			res, err := newHandler(&stubInventory{}, repo, &stubPublisher{}).Handle(context.Background(), cmd)
			if err != nil {
				t.Fatal(err)
			}
			s := res.Sale
			if s.Subtotal != 20 || s.TaxAmount != tc.wantTax || s.Total != tc.wantTotal || s.TaxMode != tc.tax.Mode || s.TaxRatePercent != tc.tax.RatePercent {
				t.Fatalf("sale = subtotal %v tax %v (%s %v%%) total %v; want tax %v total %v", s.Subtotal, s.TaxAmount, s.TaxMode, s.TaxRatePercent, s.Total, tc.wantTax, tc.wantTotal)
			}
			if repo.saved != s {
				t.Fatal("persisted sale differs from the returned one")
			}
			var snap struct {
				TaxMode        string  `json:"tax_mode"`
				TaxRatePercent float64 `json:"tax_rate_percent"`
				TaxAmount      float64 `json:"tax_amount"`
				Total          float64 `json:"total"`
			}
			if err := json.Unmarshal(res.Receipt.Snapshot, &snap); err != nil {
				t.Fatal(err)
			}
			if snap.TaxMode != string(tc.tax.Mode) || snap.TaxRatePercent != tc.tax.RatePercent || snap.TaxAmount != tc.wantTax || snap.Total != tc.wantTotal {
				t.Fatalf("receipt snapshot = %+v", snap)
			}
		})
	}
}

func TestCreateSaleHandler_TaxSettingsErrorStopsBeforeStock(t *testing.T) {
	inv := &stubInventory{}
	_, err := newHandler(inv, &stubSaleRepo{taxErr: errors.New("db down")}, &stubPublisher{}).Handle(context.Background(), validCmd())
	if err == nil || inv.deductCalls != 0 {
		t.Fatalf("err = %v, deduct calls = %d; want error and no stock change", err, inv.deductCalls)
	}
}
