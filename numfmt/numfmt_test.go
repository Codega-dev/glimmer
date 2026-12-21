package numfmt

import (
	"math"
	"testing"
)

func TestFormatFull(t *testing.T) {
	tests := []struct {
		name string
		f    Format
		v    float64
		want string
	}{
		{"number", Format{Kind: KindNumber}, 12500, "12,500"},
		{"currency", Format{Kind: KindCurrency}, 950, "$950"},
		{"currency decimals", Format{Kind: KindCurrency, Decimals: 2}, 12.5, "$12.50"},
		{"number decimals", Format{Kind: KindNumber, Decimals: 1}, 1234.5, "1,234.5"},
		{"percent from fraction", Format{Kind: KindPercent, FromFraction: true}, 0.95, "95%"},
		{"currency negative", Format{Kind: KindCurrency}, -45, "-$45"},
		{"currency grouped", Format{Kind: KindCurrency}, 12500, "$12,500"},
		{"zero decimals", Format{Kind: KindNumber, Decimals: 2}, 0, "0.00"},
		{"NaN", Format{Kind: KindNumber}, math.NaN(), "—"},
		{"exponent", Format{Kind: KindNumber}, 1e15, "1.0e+15"},
		{"percent exponent", Format{Kind: KindPercent, FromFraction: true}, 2e13, "2.0e+15%"},
		{"negative zero decimals", Format{Kind: KindNumber, Decimals: 2}, -0.0004, "0.00"},
		{"currency negative zero", Format{Kind: KindCurrency}, -0.4, "$0"},
		{"negative zero", Format{Kind: KindNumber}, math.Copysign(0, -1), "0"},
		{"auto", Format{Kind: KindAuto}, 1234567, "1,234,567"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.f.Full(tt.v); got != tt.want {
				t.Errorf("Full(%v) = %q, want %q", tt.v, got, tt.want)
			}
		})
	}
}

func TestFormatCompact(t *testing.T) {
	tests := []struct {
		name string
		f    Format
		v    float64
		want string
	}{
		{"currency thousands", Format{Kind: KindCurrency}, 12500, "$12.5k"},
		{"number millions", Format{Kind: KindNumber}, 1234567, "1.2M"},
		{"percent from fraction", Format{Kind: KindPercent, FromFraction: true}, 0.95, "95%"},
		{"currency negative", Format{Kind: KindCurrency}, -12500, "-$12.5k"},
		{"suffix after rounding", Format{Kind: KindNumber}, 999950, "1M"},
		{"below thousand", Format{Kind: KindNumber}, 950, "950"},
		{"rounds to thousand", Format{Kind: KindNumber}, 999.6, "1k"},
		{"fraction", Format{Kind: KindNumber, Decimals: 1}, 0.5, "0.5"},
		{"trillions overflow", Format{Kind: KindNumber}, 999.95e12, "1.0e+15"},
		{"infinity", Format{Kind: KindNumber}, math.Inf(1), "—"},
		{"thousand", Format{Kind: KindNumber}, 1000, "1k"},
		{"same label after rounding", Format{Kind: KindNumber}, 1050, "1.1k"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.f.Compact(tt.v); got != tt.want {
				t.Errorf("Compact(%v) = %q, want %q", tt.v, got, tt.want)
			}
		})
	}
}

func TestKindRoundTrip(t *testing.T) {
	for _, k := range []Kind{KindAuto, KindNumber, KindCurrency, KindPercent} {
		if got := ParseKind(k.String()); got != k {
			t.Errorf("ParseKind(%q) = %v, want %v", k.String(), got, k)
		}
	}
	if got := ParseKind("bogus"); got != KindAuto {
		t.Errorf("ParseKind(\"bogus\") = %v, want KindAuto", got)
	}
}
