package domain

import "math"

// TaxMode is the tenant's PPN setting: whether catalogue prices already include PPN.
type TaxMode string

const (
	TaxOff       TaxMode = "OFF"       // no PPN (default; also used when a tenant has no setting row)
	TaxInclusive TaxMode = "INCLUSIVE" // prices include PPN: total unchanged, PPN extracted for the receipt
	TaxExclusive TaxMode = "EXCLUSIVE" // prices exclude PPN: PPN added on top of the discounted subtotal
)

// TaxSettings is one tenant's PPN configuration. The rate is a tenant setting, never a constant.
type TaxSettings struct {
	Mode        TaxMode
	RatePercent float64
}

// Valid reports whether the settings are usable: OFF, or INCLUSIVE/EXCLUSIVE with 0 < rate <= 100.
func (s TaxSettings) Valid() bool {
	switch s.Mode {
	case TaxOff:
		return true
	case TaxInclusive, TaxExclusive:
		return s.RatePercent > 0 && s.RatePercent <= 100
	}
	return false
}

// ApplyTax returns the PPN amount and the amount payable for base (the subtotal after discounts).
// Any mode other than INCLUSIVE or EXCLUSIVE is treated as OFF.
//
// ponytail: rounds to cents half away from zero on the whole sale because the rounding rule is not
// decided yet (owner, 2026-12-09); per-line rounding or a fixed-point money type replaces this later.
func ApplyTax(base float64, s TaxSettings) (tax, total float64) {
	r := s.RatePercent / 100
	switch s.Mode {
	case TaxExclusive:
		tax = cents(base * r)
		return tax, cents(base + tax)
	case TaxInclusive:
		return cents(base - base/(1+r)), base
	}
	return 0, base
}

func cents(v float64) float64 { return math.Round(v*100) / 100 }
