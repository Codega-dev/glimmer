package theme

import "testing"

// TestSpaceUnitNamesMatchConstants checks every table entry's Units against
// the constant it names, with the expected grid-unit value spelled out — so
// a drift between a constant and its row (or a value change that was not
// meant to move the scale) fails here.
func TestSpaceUnitNamesMatchConstants(t *testing.T) {
	want := map[string]float64{
		"InsetUnitSm":       2,
		"InsetUnitMd":       3,
		"InsetUnitLg":       4,
		"InsetUnitXL":       6,
		"GapUnitTight":      1,
		"GapUnitDefault":    2,
		"GapUnitLoose":      3,
		"ScreenMarginUnits": 4,
		"IconUnitSm":        4,
		"IconUnitMd":        5,
		"IconUnitLg":        6,
		"IconUnitXL":        10,
		"RowUnitDefault":    10,
		"RowUnitDense":      7,
		"IndentUnitDefault": 4,
		"ScrollbarUnits":    2,
		"ScrollStepUnits":   8,
		"IconLabelGapUnits": 4,
	}
	if len(SpaceUnitNames) != len(want) {
		t.Fatalf("len(SpaceUnitNames) = %d, want %d", len(SpaceUnitNames), len(want))
	}
	for _, e := range SpaceUnitNames {
		w, ok := want[e.Name]
		if !ok {
			t.Errorf("SpaceUnitNames has unexpected entry %q", e.Name)
			continue
		}
		if e.Units != w {
			t.Errorf("%s: Units = %v, want %v", e.Name, e.Units, w)
		}
		if units, ok := SpaceUnitByName(e.Name); !ok || units != w {
			t.Errorf("SpaceUnitByName(%q) = (%v, %v), want (%v, true)", e.Name, units, ok, w)
		}
	}
	// Spot-check every role through its constant, so a rename that leaves
	// the table behind fails even where the map above still matches.
	roles := map[string]float64{
		"InsetUnitSm":       InsetUnitSm,
		"InsetUnitMd":       InsetUnitMd,
		"InsetUnitLg":       InsetUnitLg,
		"InsetUnitXL":       InsetUnitXL,
		"GapUnitTight":      GapUnitTight,
		"GapUnitDefault":    GapUnitDefault,
		"GapUnitLoose":      GapUnitLoose,
		"ScreenMarginUnits": ScreenMarginUnits,
	}
	for name, units := range roles {
		if got, ok := SpaceUnitByName(name); !ok || got != units {
			t.Errorf("role %s: SpaceUnitByName = (%v, %v), want (%v, true)", name, got, ok, units)
		}
	}
}

// TestSpaceRolesAreTheEightRoles checks that SpaceRoles() returns exactly the
// eight spacing role entries with non-empty Use fields and correct Units.
func TestSpaceRolesAreTheEightRoles(t *testing.T) {
	expectedRoles := []struct {
		name  string
		use   string
		units float64
	}{
		{"InsetUnitSm", "compact surfaces: popover and filter forms, menus, kanban lanes, pills, plain tooltip, chip content pad, toolbar outer pad", InsetUnitSm},
		{"InsetUnitMd", "panels, mid cards, field vertical padding, table cell padding", InsetUnitMd},
		{"InsetUnitLg", "default container padding: Container/Card, Notice, rich tooltip horizontal, field horizontal padding, accordion header horizontal", InsetUnitLg},
		{"InsetUnitXL", "dialog padding", InsetUnitXL},
		{"GapUnitTight", "dense stacks and inline items: chat messages and cards, notification stack, kanban tiles, inline chips, toolbar item gap, accordion panels, compact timeline", GapUnitTight},
		{"GapUnitDefault", "standard stack, form fields, action buttons (dialog action gap), card slots, kanban lanes, default timeline", GapUnitDefault},
		{"GapUnitLoose", "thread and column breathing room: discussion timeline, filter panel columns", GapUnitLoose},
		{"ScreenMarginUnits", "minimum distance from the screen edge", ScreenMarginUnits},
	}

	got := SpaceRoles()
	if len(got) != len(expectedRoles) {
		t.Fatalf("len(SpaceRoles()) = %d, want %d", len(got), len(expectedRoles))
	}

	// Verify we have exactly the eight roles and no others
	for _, r := range got {
		if r.Use == "" || r.Units == 0 {
			t.Errorf("role %q should have non-empty Use and Units > 0", r.Name)
		}
	}

	// Verify each role has the correct Use and Units
	for i, exp := range expectedRoles {
		if got[i].Name != exp.name {
			t.Errorf("role order: got %q, want %q", got[i].Name, exp.name)
		}
		if got[i].Use != exp.use {
			t.Errorf("role %q Use = %q, want %q", got[i].Name, got[i].Use, exp.use)
		}
		if got[i].Units != exp.units {
			t.Errorf("role %q Units = %v, want %v", got[i].Name, got[i].Units, exp.units)
		}
	}

	// Verify no other entries have Use set
	for _, e := range SpaceUnitNames {
		if !found(got, e.Name) && e.Use != "" {
			t.Errorf("entry %q has non-empty Use but is not in SpaceRoles()", e.Name)
		}
	}
}

func found(items []SpaceUnit, name string) bool {
	for _, i := range items {
		if i.Name == name {
			return true
		}
	}
	return false
}

// TestSpaceRolesIsACopy verifies that SpaceRoles() returns a copy so callers
// cannot mutate the registry through this function.
func TestSpaceRolesIsACopy(t *testing.T) {
	roles := SpaceRoles()
	if len(roles) == 0 {
		t.Fatal("SpaceRoles() returned no roles")
	}
	origUse, origUnits := roles[0].Use, roles[0].Units
	roles[0].Use = "mutated"
	roles[0].Units = 999

	got := SpaceRoles()
	if got[0].Use != origUse || got[0].Units != origUnits {
		t.Errorf("mutating SpaceRoles() result leaked: got Use=%q Units=%v, want Use=%q Units=%v", got[0].Use, got[0].Units, origUse, origUnits)
	}
	if SpaceUnitNames[0].Use != origUse || SpaceUnitNames[0].Units != origUnits {
		t.Errorf("mutating SpaceRoles() result edited the registry: Use=%q Units=%v", SpaceUnitNames[0].Use, SpaceUnitNames[0].Units)
	}
}

// TestSpaceUnitNamesUnique reports a duplicated table Name — two rows for one
// constant would make the designer's name lookup ambiguous.
func TestSpaceUnitNamesUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range SpaceUnitNames {
		if seen[e.Name] {
			t.Errorf("duplicate SpaceUnitNames entry %q", e.Name)
		}
		seen[e.Name] = true
	}
}
