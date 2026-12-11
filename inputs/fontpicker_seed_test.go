package inputs

import "testing"

// TestFontPickerSetSelectedShowsName guards the restart regression: re-seeding a
// FontPicker (an autocomplete ComboBox) with a saved family via SetSelected must
// show that family in the trigger, not blank. Before the fix SetSelected updated
// only c.Selected, leaving the editable trigger's text empty — so on restart the
// font family looked "no longer selected" even though it was.
func TestFontPickerSetSelectedShowsName(t *testing.T) {
	fp := NewFontPicker("fp")
	fp.SetOptions([]string{"Geist", "Roboto Serif", "Geist Mono"})

	fp.SetSelected(1, true)

	if got := fp.Trigger().Text(); got != "Roboto Serif" {
		t.Errorf("trigger text after SetSelected = %q, want %q", got, "Roboto Serif")
	}
}
