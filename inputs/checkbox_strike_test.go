package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestCheckbox_StrikeOnComplete_Gating verifies the completed-task treatment
// applies only to checked options and only when the behavior is on.
func TestCheckbox_StrikeOnComplete_Gating(t *testing.T) {
	installSelectionTheme(t)
	c := NewCheckbox("c", []string{"done", "todo"})
	c.SetChecked(true) // option 0 checked, option 1 unchecked

	if c.optionStruck(0) {
		t.Error("StrikeOnComplete off: no option should be struck")
	}

	c.SetStrikeOnComplete(true)
	if !c.StrikeOnComplete {
		t.Fatal("SetStrikeOnComplete(true) did not set the field")
	}
	if !c.optionStruck(0) {
		t.Error("checked option should be struck when StrikeOnComplete is on")
	}
	if c.optionStruck(1) {
		t.Error("unchecked option must never be struck")
	}
}

// TestCheckboxTaskVariant_FlipsStrikeOnComplete verifies the shipped
// CheckboxTask variant applies its StrikeOnComplete behavior override.
func TestCheckboxTaskVariant_FlipsStrikeOnComplete(t *testing.T) {
	installSelectionTheme(t)
	c := NewCheckbox("v", []string{"Task"})
	if c.StrikeOnComplete {
		t.Fatal("fresh Checkbox should default StrikeOnComplete off")
	}
	if err := catalog.ApplyVariant(c, "Checkbox", "CheckboxTask"); err != nil {
		t.Fatalf("ApplyVariant(CheckboxTask): %v", err)
	}
	if !c.StrikeOnComplete {
		t.Error("CheckboxTask variant should flip StrikeOnComplete to true")
	}
}

// TestCheckboxVariants_BothFacesShipped verifies the inspector picker names
// both faces: the standard Checkbox (no completed-task treatment) and the
// CheckboxTask todo treatment. Both are built-ins, so the combo lists them
// as shipped rather than "(custom)".
func TestCheckboxVariants_BothFacesShipped(t *testing.T) {
	installSelectionTheme(t)
	infos := catalog.VariantsInfo("Checkbox")
	byName := map[string]catalog.VariantInfo{}
	for _, vi := range infos {
		byName[vi.Name] = vi
	}
	for _, want := range []string{"Checkbox", "CheckboxTask"} {
		vi, ok := byName[want]
		if !ok {
			t.Errorf("VariantsInfo(Checkbox) missing %q (got %v)", want, infos)
			continue
		}
		if !vi.BuiltIn {
			t.Errorf("variant %q should be BuiltIn (shipped), got %+v", want, vi)
		}
	}
	c := NewCheckbox("faces", []string{"Task"})
	if err := catalog.ApplyVariant(c, "Checkbox", "Checkbox"); err != nil {
		t.Fatalf("ApplyVariant(Checkbox): %v", err)
	}
	if c.StrikeOnComplete {
		t.Error("Checkbox variant should leave StrikeOnComplete off (standard face)")
	}
	if c.optionStruck(0) {
		t.Error("standard face must never strike")
	}
	if err := catalog.ApplyVariant(c, "Checkbox", "CheckboxTask"); err != nil {
		t.Fatalf("ApplyVariant(CheckboxTask): %v", err)
	}
	c.SetChecked(true)
	if !c.optionStruck(0) {
		t.Error("CheckboxTask + checked should strike (todo face)")
	}
}
