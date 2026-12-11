package inputs

import (
	"strings"
	"testing"
)

// CurrencySymbol maps an ISO 4217 code to its display symbol for use as
// a NumberInput Prefix. Unknown or empty codes return "" so callers can
// fall back to the code itself or a locale-specific label.
func CurrencySymbol(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "USD":
		return "$"
	case "EUR":
		return "€"
	case "GBP":
		return "£"
	case "JPY", "CNY":
		return "¥"
	case "CHF":
		return "CHF "
	case "CAD", "AUD", "NZD", "MXN", "SGD", "HKD":
		return "$"
	default:
		return ""
	}
}

// TestNumberInput_MoneyDisplay is the codega MONEY-1 pressure vector:
// a USD invoice total must display with grouping and cent precision
// once the caller pins the currency adornment, code, precision, and
// grouping — all variant-level fields, no new widget.
func TestNumberInput_MoneyDisplay(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.SetPrefix(CurrencySymbol("USD"))
	n.Currency = "USD"
	n.Decimals = 2
	n.Grouping = true
	n.SetValue(1234567.891)

	if got := n.input.Text(); got != "1,234,567.89" {
		t.Errorf("grouped USD text = %q, want %q", got, "1,234,567.89")
	}
	if got := n.Prefix(); got != "$" {
		t.Errorf("USD prefix = %q, want %q", got, "$")
	}
}

// TestNumberInput_HalfUpTie pins half-away rounding on an exactly
// representable tie: 0.125 at 2 decimals must render "0.13".
func TestNumberInput_HalfUpTie(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.Decimals = 2
	n.SetValue(0.125)
	if got := n.input.Text(); got != "0.13" {
		t.Errorf("tie text = %q, want %q (half away from zero)", got, "0.13")
	}
}

// TestNumberInput_CurrencyPrecisionDefaults pins the ISO-driven display
// precision: an explicit Decimals always wins, otherwise the currency
// code decides, otherwise the historic integer default holds.
func TestNumberInput_CurrencyPrecisionDefaults(t *testing.T) {
	installNumberTheme(t)

	jpy := NewNumberInput("jpy")
	jpy.Currency = "JPY"
	jpy.SetValue(1234.5)
	if got := jpy.input.Text(); got != "1235" {
		t.Errorf("JPY text = %q, want %q (integer rounding)", got, "1235")
	}

	explicit := NewNumberInput("explicit")
	explicit.Currency = "JPY"
	explicit.Decimals = 2
	explicit.SetValue(1234.5)
	if got := explicit.input.Text(); got != "1234.50" {
		t.Errorf("explicit Decimals=2 over JPY = %q, want %q", got, "1234.50")
	}

	plain := NewNumberInput("plain")
	plain.SetValue(1234.5)
	if got := plain.input.Text(); got != "1235" {
		t.Errorf("default text = %q, want %q (unchanged integer default)", got, "1235")
	}
}

// TestNumberInput_GroupingOffByDefault guards byte-identical rendering
// for every existing field: without Grouping the text never gains
// separators. Note this pins the *double's* rounding (1234567.895 is
// not representable in binary float; the nearest double rounds up
// here) — exact cent arithmetic belongs in project models (int64
// minor units), the widget guarantees exact display text.
func TestNumberInput_GroupingOffByDefault(t *testing.T) {
	installNumberTheme(t)
	n := NewNumberInput("n")
	n.Decimals = 2
	n.SetValue(1234567.895)
	if got := n.input.Text(); got != "1234567.90" {
		t.Errorf("ungrouped text = %q, want %q (no separators)", got, "1234567.90")
	}
}

// TestNumberInput_CurrencyPrecisionTable pins the minor-unit mapping,
// including the zero- and three-decimal families.
func TestNumberInput_CurrencyPrecisionTable(t *testing.T) {
	cases := map[string]int{
		"USD": 2, "EUR": 2, "XXX": 2, "": 2,
		"JPY": 0, "KRW": 0, "VND": 0,
		"BHD": 3, "KWD": 3, "OMR": 3,
		"usd": 2, " jpy ": 0,
	}
	for code, want := range cases {
		if got := CurrencyPrecision(code); got != want {
			t.Errorf("CurrencyPrecision(%q) = %d, want %d", code, got, want)
		}
	}
}
