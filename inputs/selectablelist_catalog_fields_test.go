package inputs

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// TestOptionFamilyCatalogFields pins the properties a saved page writes on
// the option and selection widgets (Checkbox, RadioButton, SelectableList,
// ComboBox, FontPicker, ButtonGroup): each is a catalog field under its Go
// name, with a Default of the Go type the page saves and equal to what the
// widget's constructor produces. Names already in the catalog under another
// name are in aliases, with the field that addresses the same state.
func TestOptionFamilyCatalogFields(t *testing.T) {
	fields := []struct{ widget, name, goType string }{
		{"Checkbox", "ContentInsetX", "int"},
		{"Checkbox", "Descriptions", "[]string"},
		{"Checkbox", "Indicator", "inputs.SelectableIndicator"},
		{"Checkbox", "Mode", "selection.Mode"},
		{"Checkbox", "OptionIcons", "[]string"},
		{"Checkbox", "OptionSpacingMult", "float64"},
		{"Checkbox", "Orientation", "inputs.SelectableOrientation"},
		{"Checkbox", "RequireSelection", "bool"},
		{"Checkbox", "RowHeightMult", "float64"},
		{"Checkbox", "SelectedIndex", "int"},
		{"Checkbox", "Trailing", "[]string"},

		{"RadioButton", "ContentInsetX", "int"},
		{"RadioButton", "Enabled", "bool"},
		{"RadioButton", "Mode", "selection.Mode"},
		{"RadioButton", "OptionIcons", "[]string"},
		{"RadioButton", "OptionSpacingMult", "float64"},
		{"RadioButton", "Orientation", "inputs.SelectableOrientation"},
		{"RadioButton", "RequireSelection", "bool"},
		{"RadioButton", "RowHeightMult", "float64"},
		{"RadioButton", "SelectedIndex", "int"},
		{"RadioButton", "StrikeOnComplete", "bool"},

		{"SelectableList", "ContentInsetX", "int"},
		{"SelectableList", "Descriptions", "[]string"},
		{"SelectableList", "OptionIcons", "[]string"},
		{"SelectableList", "RequireSelection", "bool"},
		{"SelectableList", "SelectedIndex", "int"},
		{"SelectableList", "Trailing", "[]string"},

		{"ComboBox", "ChipDisplay", "bool"},
		{"ComboBox", "CreateNew", "bool"},
		{"ComboBox", "MinWidth", "int"},
		{"ComboBox", "OpenAbove", "bool"},
		{"ComboBox", "RowHeight", "int"},
		{"ComboBox", "Selected", "int"},
		{"ComboBox", "Values", "[]string"},

		{"FontPicker", "ChipDisplay", "bool"},
		{"FontPicker", "Clearable", "bool"},
		{"FontPicker", "CreateNew", "bool"},
		{"FontPicker", "MinWidth", "int"},
		{"FontPicker", "Multiple", "bool"},
		{"FontPicker", "OpenAbove", "bool"},
		{"FontPicker", "RowHeight", "int"},
		{"FontPicker", "Selected", "int"},
		{"FontPicker", "SortOptions", "bool"},

		{"ButtonGroup", "Active", "int"},
		{"ButtonGroup", "CheckedIndices", "[]int"},
	}
	for _, f := range fields {
		spec, ok := catalog.FieldSpecFor(f.widget, f.name)
		if !ok {
			t.Errorf("%s.%s: not a catalog field", f.widget, f.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != f.goType {
			t.Errorf("%s.%s: Default is %s, want %s", f.widget, f.name, got, f.goType)
		}
		if spec.Label == "" || spec.Get == nil || spec.Set == nil {
			t.Errorf("%s.%s: Label, Get and Set must all be set", f.widget, f.name)
			continue
		}
		// MinWidth's constructor value follows the active theme's spacing
		// grid; Default is its value on the default 4px grid, which the
		// test theme uses.
		reg, _ := catalog.Get(f.widget)
		if got := spec.Get(reg.New("p")); !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("%s.%s: fresh widget reads %#v, Default is %#v", f.widget, f.name, got, spec.Default)
		}
	}

	// aliases: a name the page saves that the catalog already lists under
	// another name. Setting the existing field must show through the Go
	// accessor of the saved name.
	aliases := []struct {
		widget, name, existing string
		build                  func() core.Widget
		value                  any
		read                   func(core.Widget) any
		want                   any // what read returns; nil means value
	}{
		{
			widget: "RadioButton", name: "Indicator", existing: "Variant",
			build: func() core.Widget { return NewRadioButton("p", nil) },
			value: RadioCard,
			read:  func(w core.Widget) any { return w.(*RadioButton).Indicator },
			want:  SelectableIndicatorCard,
		},
		{
			widget: "SelectableList", name: "Variant", existing: "Indicator",
			build: func() core.Widget { return NewSelectableList("p", nil) },
			value: SelectableIndicatorCard,
			read:  func(w core.Widget) any { return w.(*SelectableList).Variant() },
		},
		{
			widget: "ButtonGroup", name: "SwitchOn", existing: "Checked",
			build: func() core.Widget { return NewSwitchGroup("p", "Off", "On") },
			value: true,
			read:  func(w core.Widget) any { return w.(*ButtonGroup).SwitchOn() },
		},
	}
	for _, a := range aliases {
		spec, ok := catalog.FieldSpecFor(a.widget, a.existing)
		if !ok {
			t.Errorf("%s.%s: alias target %s is not a catalog field", a.widget, a.name, a.existing)
			continue
		}
		if _, dup := catalog.FieldSpecFor(a.widget, a.name); dup {
			t.Errorf("%s.%s: declared beside its alias %s", a.widget, a.name, a.existing)
		}
		w := a.build()
		spec.Set(w, a.value)
		want := a.want
		if want == nil {
			want = a.value
		}
		if got := a.read(w); !reflect.DeepEqual(got, want) {
			t.Errorf("%s.%s after %s.Set(%v) = %v, want %v", a.widget, a.name, a.existing, a.value, got, want)
		}
	}

	if n := len(fields) + len(aliases); n != 48 {
		t.Errorf("fields + aliases = %d, want the plan's 48", n)
	}
}
