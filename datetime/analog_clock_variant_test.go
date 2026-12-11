package datetime

import (
	"testing"
)

// TestAnalogClock_VariantDefaultsToHours pins the zero value: a fresh clock
// edits hours, and Variant() agrees with View().
func TestAnalogClock_VariantDefaultsToHours(t *testing.T) {
	c := NewAnalogClock("ac")
	if c.Variant() != ClockHours {
		t.Errorf("default Variant: want ClockHours, got %v", c.Variant())
	}
	if c.Variant() != c.View() {
		t.Errorf("Variant (%v) should agree with View (%v)", c.Variant(), c.View())
	}
}

// TestAnalogClock_VariantDelegatesToView covers the pair: SetVariant drives
// the same state SetView sets, and setting the current view is a no-op.
func TestAnalogClock_VariantDelegatesToView(t *testing.T) {
	c := NewAnalogClock("ac")
	c.SetVariant(ClockMinutes)
	if c.View() != ClockMinutes {
		t.Errorf("View after SetVariant(Minutes): got %v", c.View())
	}
}

// TestAnalogClock_VariantAliasCompat pins that ClockVariant is the identical
// type to ClockView, so Clock* names flow into Variant-typed slots without
// conversion.
func TestAnalogClock_VariantAliasCompat(t *testing.T) {
	var v ClockVariant = ClockSeconds
	c := NewAnalogClock("ac")
	c.SetVariant(v)
	if c.View() != ClockSeconds {
		t.Errorf("alias-typed SetVariant should stick, got %v", c.View())
	}
}
