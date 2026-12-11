package datetime

import (
	"testing"
)

// TestCalendar_VariantDefaultsToDay pins the zero value: a fresh Calendar
// shows the day grid, and Variant() agrees with View().
func TestCalendar_VariantDefaultsToDay(t *testing.T) {
	c := NewCalendar("c")
	if c.Variant() != ViewDay {
		t.Errorf("default Variant: want ViewDay, got %v", c.Variant())
	}
	if c.Variant() != c.View() {
		t.Errorf("Variant (%v) should agree with View (%v)", c.Variant(), c.View())
	}
}

// TestCalendar_VariantDelegatesToView covers the pair: SetVariant drives the
// same cross-fade SetView starts, and setting the current view is a no-op.
func TestCalendar_VariantDelegatesToView(t *testing.T) {
	c := NewCalendar("c")
	c.SetVariant(ViewMonth)
	if c.View() != ViewMonth {
		t.Errorf("View after SetVariant(Month): got %v", c.View())
	}
	if !c.animActive || c.animFromView != ViewDay {
		t.Errorf("SetVariant should start the cross-fade from Day, active=%v from=%v",
			c.animActive, c.animFromView)
	}
	c.animActive = false
	c.SetVariant(ViewMonth) // already current: no-op, no new animation
	if c.animActive {
		t.Errorf("SetVariant(current) should be a no-op")
	}
}

// TestCalendar_VariantAliasCompat pins that CalendarVariant is the identical
// type to CalendarView, so View* names flow into Variant-typed slots without
// conversion.
func TestCalendar_VariantAliasCompat(t *testing.T) {
	var v CalendarVariant = ViewYear
	c := NewCalendar("c")
	c.SetVariant(v)
	if c.View() != ViewYear {
		t.Errorf("alias-typed SetVariant should stick, got %v", c.View())
	}
}
