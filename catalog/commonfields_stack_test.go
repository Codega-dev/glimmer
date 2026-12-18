package catalog_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// TestCommonFieldsStackAlign: CommonFields lists Visible, StackAlignH and
// StackAlignV in that order; each alignment field is a FieldEnum over
// Stretch, Start, Center, End defaulting to core.StackAlignStretch, and
// Set-then-Get round-trips every option on a live inputs.Label.
func TestCommonFieldsStackAlign(t *testing.T) {
	fields := catalog.CommonFields()
	if len(fields) != 3 {
		t.Fatalf("CommonFields() returned %d fields, want 3: Visible, StackAlignH, StackAlignV", len(fields))
	}
	for i, name := range []string{"Visible", "StackAlignH", "StackAlignV"} {
		if fields[i].Name != name {
			t.Errorf("CommonFields()[%d].Name = %q, want %q", i, fields[i].Name, name)
		}
	}
	wantLabels := []string{"Stretch", "Start", "Center", "End"}
	for _, f := range fields[1:] {
		if f.Type != catalog.FieldEnum {
			t.Errorf("%s: Type = %v, want FieldEnum", f.Name, f.Type)
			continue
		}
		if f.Default != core.StackAlignStretch {
			t.Errorf("%s: Default = %v, want core.StackAlignStretch", f.Name, f.Default)
		}
		if len(f.Options) != len(wantLabels) {
			t.Errorf("%s: %d options, want %d", f.Name, len(f.Options), len(wantLabels))
			continue
		}
		for i, o := range f.Options {
			if o.Label != wantLabels[i] {
				t.Errorf("%s: Options[%d].Label = %q, want %q", f.Name, i, o.Label, wantLabels[i])
			}
			if o.Value != core.StackAlign(i) {
				t.Errorf("%s: Options[%d].Value = %v, want %v", f.Name, i, o.Value, core.StackAlign(i))
			}
		}
		w := inputs.NewLabel("stack-align", "label")
		for _, o := range f.Options {
			f.Set(w, o.Value)
			if got := f.Get(w); got != o.Value {
				t.Errorf("%s: after Set(%v), Get = %v", f.Name, o.Value, got)
			}
		}
	}
}
