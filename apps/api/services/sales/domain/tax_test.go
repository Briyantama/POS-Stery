package domain_test

import (
	"testing"

	"github.com/Briyantama/POS-Stery/services/sales/domain"
)

func TestApplyTax(t *testing.T) {
	tests := []struct {
		name      string
		base      float64
		settings  domain.TaxSettings
		wantTax   float64
		wantTotal float64
	}{
		{"off ignores rate", 100, domain.TaxSettings{Mode: domain.TaxOff, RatePercent: 11}, 0, 100},
		{"zero value is off", 100, domain.TaxSettings{}, 0, 100},
		{"exclusive adds tax on top", 100, domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 11}, 11, 111},
		{"exclusive rounds to cents", 33.33, domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 11}, 3.67, 37},
		{"inclusive keeps total, extracts tax", 111, domain.TaxSettings{Mode: domain.TaxInclusive, RatePercent: 11}, 11, 111},
		{"inclusive rounds to cents", 22, domain.TaxSettings{Mode: domain.TaxInclusive, RatePercent: 11}, 2.18, 22},
		{"rate is a setting, not a constant", 100, domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 5}, 5, 105},
		{"exclusive on zero base", 0, domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 11}, 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tax, total := domain.ApplyTax(tc.base, tc.settings)
			if tax != tc.wantTax || total != tc.wantTotal {
				t.Fatalf("ApplyTax(%v, %+v) = tax %v total %v; want tax %v total %v", tc.base, tc.settings, tax, total, tc.wantTax, tc.wantTotal)
			}
		})
	}
}

func TestTaxSettingsValid(t *testing.T) {
	for _, tc := range []struct {
		s    domain.TaxSettings
		want bool
	}{
		{domain.TaxSettings{Mode: domain.TaxOff}, true},
		{domain.TaxSettings{Mode: domain.TaxInclusive, RatePercent: 11}, true},
		{domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 0}, false}, // on without a rate
		{domain.TaxSettings{Mode: domain.TaxExclusive, RatePercent: 100.01}, false},
		{domain.TaxSettings{Mode: "BOGUS", RatePercent: 5}, false},
		{domain.TaxSettings{}, false},
	} {
		if got := tc.s.Valid(); got != tc.want {
			t.Errorf("%+v.Valid() = %v, want %v", tc.s, got, tc.want)
		}
	}
}
