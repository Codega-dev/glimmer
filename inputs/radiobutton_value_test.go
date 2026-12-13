package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestRadioButtonValueField pins the catalog Value field: SetValue picks the
// option by text silently (Selected keeps mirroring SelectedIndex), a value
// that is not an option clears to what a fresh group shows, and Get mirrors
// Value().
func TestRadioButtonValueField(t *testing.T) {
	spec, ok := catalog.FieldSpecFor("RadioButton", "Value")
	if !ok {
		t.Fatal("RadioButton has no Value field")
	}
	r := NewRadioButton("rb", []string{"x", "y", "z"})
	fires := 0
	r.SubscribeChanged(func(RadioChangeEvent) { fires++ })
	spec.Set(r, "y")
	if r.SelectedIndex != 1 {
		t.Errorf("SelectedIndex = %d, want 1", r.SelectedIndex)
	}
	if r.Value() != "y" {
		t.Errorf("Value = %q, want y", r.Value())
	}
	if !r.Selected[1] {
		t.Error("Selected[1] must be true after picking y")
	}
	if fires != 0 {
		t.Errorf("SetValue published %d times, want 0", fires)
	}
	if got, _ := spec.Get(r).(string); got != "y" {
		t.Errorf("Get = %q, want y", got)
	}
	spec.Set(r, "nope")
	if r.SelectedIndex != radioNoSelection {
		t.Errorf("SelectedIndex = %d, want the fresh-group index", r.SelectedIndex)
	}
	if r.Value() != "" {
		t.Errorf("Value = %q, want empty", r.Value())
	}
	if got, _ := spec.Get(r).(string); got != r.Value() {
		t.Errorf("Get = %q, want %q", got, r.Value())
	}
}
