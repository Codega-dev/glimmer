package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// withLight activates a light theme with the SpacingBase 4 used by
// themes.Light (which this in-package test can't import: themes imports
// inputs), and restores the previous active theme on cleanup.
func withLight(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestSpaceField_SetGetRoundTrip(t *testing.T) {
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(nil) })

	f := NewSpaceField("sf")

	f.SetSpaceValue(theme.UnitsSpace(4))
	if got := f.SpaceValue(); got != theme.UnitsSpace(4) {
		t.Errorf("unit round-trip: got %+v want UnitsSpace(4)", got)
	}
	if f.num.Base().IsVisible() {
		t.Error("px input should be hidden for a unit value")
	}

	f.SetSpaceValue(theme.RawSpace(13))
	if got := f.SpaceValue(); got != theme.RawSpace(13) {
		t.Errorf("raw round-trip: got %+v want RawSpace(13)", got)
	}
	if !f.num.Base().IsVisible() {
		t.Error("px input should be visible in Custom (raw) mode")
	}
}

// TestSpaceField_SeedSelectsItsRung checks that seeding a theme-relative value
// selects the correct rung and that the trigger shows its label.
func TestSpaceField_SeedSelectsItsRung(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")

	// Seed 4 → index 4 in SpacingScale {0.5,1,2,3,4,6,8}.
	f.SetSpaceValue(theme.UnitsSpace(4))
	if f.SpaceValue() != theme.UnitsSpace(4) {
		t.Fatalf("value = %v, want UnitsSpace(4)", f.SpaceValue())
	}
	if f.combo.Selected != 4 {
		t.Errorf("combo selected = %d, want 4", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:4" {
		t.Errorf("selected option value = %q, want space:4", got)
	}
	want := "×4 · 16dp"
	if got := f.combo.triggerLabel(); got != want {
		t.Errorf("display label = %q, want %q", got, want)
	}

	// Seed 8 → index 6.
	f.SetSpaceValue(theme.UnitsSpace(8))
	if f.SpaceValue() != theme.UnitsSpace(8) {
		t.Fatalf("value = %v, want UnitsSpace(8)", f.SpaceValue())
	}
	if f.combo.Selected != 6 {
		t.Errorf("combo selected = %d, want 6", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:8" {
		t.Errorf("selected option value = %q, want space:8", got)
	}
	if got := f.combo.triggerLabel(); got != "×8 · 32dp" {
		t.Errorf("display label = %q, want ×8 · 32dp", got)
	}

	// Seed 0.5 → index 0.
	f.SetSpaceValue(theme.UnitsSpace(0.5))
	if f.combo.Selected != 0 {
		t.Errorf("combo selected = %d, want 0 (×0.5)", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:0.5" {
		t.Errorf("selected option value = %q, want space:0.5", got)
	}
	if got := f.combo.triggerLabel(); got != "×0.5 · 2dp" {
		t.Errorf("display label = %q, want ×0.5 · 2dp", got)
	}

	// Seed 3 → index 3.
	f.SetSpaceValue(theme.UnitsSpace(3))
	if f.combo.Selected != 3 {
		t.Errorf("combo selected = %d, want 3", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:3" {
		t.Errorf("selected option value = %q, want space:3", got)
	}
	if got := f.combo.triggerLabel(); got != "×3 · 12dp" {
		t.Errorf("display label = %q, want ×3 · 12dp", got)
	}

	// Seed 4 then 2 → index 2.
	f.SetSpaceValue(theme.UnitsSpace(4))
	f.SetSpaceValue(theme.UnitsSpace(2))
	if f.combo.Selected != 2 {
		t.Errorf("combo selected = %d, want 2", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:2" {
		t.Errorf("selected option value = %q, want space:2", got)
	}
	if got := f.combo.triggerLabel(); got != "×2 · 8dp" {
		t.Errorf("display label = %q, want ×2 · 8dp", got)
	}
}

// TestSpaceField_NamedValueSelectsItsRung checks that seeding a named spacing
// value finds the same rung as its equivalent unit value.
func TestSpaceField_NamedValueSelectsItsRung(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")

	// GapUnitLoose = 3 units → index 3.
	nv, ok := theme.NamedSpace("GapUnitLoose")
	if !ok {
		t.Fatal("NamedSpace(\"GapUnitLoose\") returned ok=false")
	}
	f.SetSpaceValue(nv)
	if f.SpaceValue().Name != "GapUnitLoose" {
		t.Fatalf("SpaceValue().Name = %q, want GapUnitLoose", f.SpaceValue().Name)
	}
	if f.combo.Selected != 3 {
		t.Errorf("selected = %d, want 3 (×3 rung)", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:3" {
		t.Errorf("selected option value = %q, want space:3", got)
	}
	if f.combo.triggerLabel() != "×3 · 12dp" {
		t.Errorf("display label = %q, want ×3 · 12dp", f.combo.triggerLabel())
	}
}

// TestSpaceField_OffScaleUnitsGetARung checks that an off-scale unit value gets
// its own rung, and that switching to a scale value drops it.
func TestSpaceField_OffScaleUnitsGetARung(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")

	// 55 is not on SpacingScale {0.5,1,2,3,4,6,8}.
	f.SetSpaceValue(theme.UnitsSpace(55))
	if got := f.SpaceValue(); got != theme.UnitsSpace(55) {
		t.Fatalf("value = %v, want UnitsSpace(55)", got)
	}
	// The temp rung should be at index 7 (after 7 scale rungs).
	if f.combo.Selected != 7 {
		t.Errorf("combo selected = %d, want 7 (temp rung)", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:55" {
		t.Errorf("selected option value = %q, want space:55", got)
	}
	want := "×55 · 220dp"
	if got := f.combo.triggerLabel(); got != want {
		t.Errorf("display label = %q, want %q", got, want)
	}

	// A theme change keeps the temp rung while the value is still 55.
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	if f.combo.Selected != 7 {
		t.Errorf("after theme change: selected = %d, want 7", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:55" {
		t.Errorf("after theme change: selected option value = %q, want space:55", got)
	}
	if got := f.combo.triggerLabel(); got != want {
		t.Errorf("after theme change: display label = %q, want %q", got, want)
	}

	// Switch to a scale value — temp rung should be dropped.
	f.SetSpaceValue(theme.UnitsSpace(4))
	if f.combo.Selected != 4 {
		t.Errorf("combo selected = %d, want 4", f.combo.Selected)
	}
	if got := f.combo.optionValueAt(f.combo.Selected); got != "space:4" {
		t.Errorf("selected option value = %q, want space:4", got)
	}
	if f.combo.triggerLabel() != "×4 · 16dp" {
		t.Errorf("display label = %q, want ×4 · 16dp", f.combo.triggerLabel())
	}
}

// TestSpaceField_PublishesUserPicksOnly checks that SubscribeChanged fires on
// user picks (rung click or Custom px edit) but not on SetSpaceValue or theme
// changes.
func TestSpaceField_PublishesUserPicksOnly(t *testing.T) {
	withLight(t)

	f := NewSpaceField("sf")

	var firedVals []theme.SpaceValue
	unsub := f.SubscribeChanged(func(v theme.SpaceValue) {
		firedVals = append(firedVals, v)
	})
	defer unsub()

	if len(firedVals) != 0 {
		t.Fatalf("no events expected at init, got %d", len(firedVals))
	}

	// Seeding should NOT publish.
	f.SetSpaceValue(theme.UnitsSpace(8))
	if len(firedVals) != 0 {
		t.Fatalf("no events expected on SetSpaceValue, got %d", len(firedVals))
	}

	// Simulate a user picking a rung via the commit path.
	f.onCombo("space:6")
	if len(firedVals) != 1 {
		t.Fatalf("expected 1 event after user pick, got %d", len(firedVals))
	}
	if firedVals[0] != theme.UnitsSpace(6) {
		t.Errorf("fired value = %v, want UnitsSpace(6)", firedVals[0])
	}

	// Another SetSpaceValue should NOT publish.
	f.SetSpaceValue(theme.UnitsSpace(3))
	if len(firedVals) != 1 {
		t.Fatalf("no new events expected on SetSpaceValue, got %d", len(firedVals))
	}

	// Seeding a Custom (raw) value should NOT publish and shows the px input.
	f.SetSpaceValue(theme.RawSpace(99))
	if len(firedVals) != 1 {
		t.Fatalf("no new events expected on seeding a raw value, got %d", len(firedVals))
	}
	if !f.num.Base().IsVisible() {
		t.Error("px input should be visible for Custom mode")
	}

	// A theme change should NOT publish.
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	if len(firedVals) != 1 {
		t.Fatalf("no new events expected on theme change, got %d", len(firedVals))
	}

	// A Custom px edit commits a raw value and publishes it exactly once.
	f.num.SetValue(17)
	if len(firedVals) != 2 {
		t.Fatalf("expected 1 event after Custom px edit, got %d", len(firedVals))
	}
	if firedVals[1] != theme.RawSpace(17) {
		t.Errorf("fired value = %v, want RawSpace(17)", firedVals[1])
	}
}

// TestSpaceFieldPxRange: the px NumberInput is bounded to 0..999 via its
// Min / Max fields (a NumberInput's range is active when Max > Min).
func TestSpaceFieldPxRange(t *testing.T) {
	f := NewSpaceField("sf")
	if f.num.Min != 0 {
		t.Errorf("px Min = %v, want 0", f.num.Min)
	}
	if f.num.Max != 999 {
		t.Errorf("px Max = %v, want 999", f.num.Max)
	}
}
