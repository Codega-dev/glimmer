package inputs

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// TestInputsRestCatalogFields pins the properties a saved page writes for the
// remaining inputs widgets as catalog fields under their Go names (see
// docs/kb/glimmer-files-and-catalog.md#how-a-catalog-field-is-saved), each
// with a Default of the property's Go type that a fresh widget reads back.
// Names a widget already lists under another name are in aliases instead.
func TestInputsRestCatalogFields(t *testing.T) {
	fields := []struct{ widget, name, goType string }{
		{"Accordion", "Compact", "bool"},
		{"Accordion", "DisableGutters", "bool"},
		{"BadgeOverlay", "Overlap", "int"},
		{"Card", "Elevation", "theme.DimValue"},
		{"Card", "HoverElevation", "int"},
		{"Card", "OverflowX", "inputs.Overflow"},
		{"Card", "OverflowY", "inputs.Overflow"},
		{"Card", "RestElevation", "int"},
		{"Card", "Selected", "bool"},
		{"Card", "SelectedBorderUnits", "float64"},
		{"Card", "TextColor", "theme.ColorValue"},
		{"ColorField", "Color", "color.RGBA"},
		{"ColorField", "ShowAlpha", "bool"},
		{"ColorWheel", "Color", "color.RGBA"},
		{"ColorWheelChooser", "Color", "color.RGBA"},
		{"ColorWheelChooser", "ShowAlpha", "bool"},
		{"Condition", "SegmentRoles", "inputs.ConditionSegmentRoles"},
		{"Container", "FollowEnd", "bool"},
		{"GradientEditor", "Gradient", "render.Gradient"},
		{"Image", "Loading", "bool"},
		{"Menu", "MenuBarTitle", "string"},
		{"NumberInput", "Currency", "string"},
		{"NumberInput", "Grouping", "bool"},
		{"ProgressBar", "BarHeight", "int"},
		{"ProgressBar", "Color", "color.RGBA"},
		{"RuleEditor", "ChipBorder", "theme.ColorValue"},
		{"RuleEditor", "ChipFill", "theme.ColorValue"},
		{"RuleEditor", "Fill", "theme.ColorValue"},
		{"RuleEditor", "GapMult", "float64"},
		{"RuleEditor", "MutedColor", "theme.ColorValue"},
		{"RuleEditor", "RailColor", "theme.ColorValue"},
		{"RuleEditor", "TextColor", "theme.ColorValue"},
		{"Separator", "TextAlign", "inputs.TextAlign"},
		{"Separator", "Thickness", "int"},
		{"Slider", "Value2", "float64"},
		{"SpaceField", "SpaceValue", "theme.SpaceValue"},
		{"Stepper", "ActiveStep", "int"},
		{"TextInput", "Columns", "int"},
		{"TextInput", "ContentInsetX", "int"},
		{"TextInput", "EndAdornmentFlush", "bool"},
		{"TextInput", "FloatLabel", "bool"},
		{"TextInput", "SquareCorners", "bool"},
		{"TextInput", "StartAdornmentFlush", "bool"},
		{"TextInput", "SubmitOnEnter", "bool"},
		{"ToolTip", "DisableFocusListener", "bool"},
		{"ToolTip", "HoverDelay", "int"},
		{"ToolTip", "LeaveDelay", "int"},
		{"ToolTip", "MaxWidth", "int"},
	}
	for _, f := range fields {
		t.Run(f.widget+"."+f.name, func(t *testing.T) {
			spec, ok := catalog.FieldSpecFor(f.widget, f.name)
			if !ok {
				t.Fatalf("catalog.FieldSpecFor(%q, %q) not found", f.widget, f.name)
			}
			if got := fmt.Sprintf("%T", spec.Default); got != f.goType {
				t.Errorf("Default type = %s, want %s", got, f.goType)
			}
			if spec.Label == "" {
				t.Error("empty Label")
			}
			if got := spec.Get(newCatalogWidget(t, f.widget)); !reflect.DeepEqual(got, spec.Default) {
				t.Errorf("fresh widget reads %#v, Default is %#v", got, spec.Default)
			}
		})
	}

	// aliases are the tables' names the widget already lists under another
	// catalog field reading and writing the same state; read is the Go
	// accessor the left-out name saves under.
	aliases := []struct {
		widget, name, existing string
		read                   func(core.Widget) any
	}{
		{"Image", "Variant", "Fit", func(w core.Widget) any { return w.(*Image).Variant() }},
		{"NotificationList", "ListLayout", "Layout", func(w core.Widget) any { return w.(*NotificationList).ListLayout }},
		{"Slider", "ValueLabelDisplay", "ValueLabel", func(w core.Widget) any { return w.(*Slider).ValueLabelDisplay }},
		{"Splitter", "Variant", "Orientation", func(w core.Widget) any { return w.(*Splitter).Variant() }},
		{"Stepper", "Variant", "Orientation", func(w core.Widget) any { return w.(*Stepper).Variant() }},
	}
	for _, a := range aliases {
		t.Run(a.widget+"."+a.name+"=alias", func(t *testing.T) {
			spec, ok := catalog.FieldSpecFor(a.widget, a.existing)
			if !ok {
				t.Fatalf("existing field %s.%s not found", a.widget, a.existing)
			}
			if _, dup := catalog.FieldSpecFor(a.widget, a.name); dup {
				t.Errorf("%s.%s is both an alias and a catalog field", a.widget, a.name)
			}
			w := newCatalogWidget(t, a.widget)
			cur := spec.Get(w)
			var next any
			for _, o := range spec.Options {
				if !reflect.DeepEqual(o.Value, cur) {
					next = o.Value
					break
				}
			}
			if next == nil {
				t.Fatalf("%s.%s has no option other than %v", a.widget, a.existing, cur)
			}
			spec.Set(w, next)
			if got := a.read(w); !reflect.DeepEqual(got, next) {
				t.Errorf("after %s.Set(%v), %s reads %v", a.existing, next, a.name, got)
			}
		})
	}
}

// newCatalogWidget builds a fresh widget through its catalog entry.
func newCatalogWidget(t *testing.T, name string) core.Widget {
	t.Helper()
	w, ok := catalog.Get(name)
	if !ok || w.New == nil {
		t.Fatalf("widget %q is not registered", name)
	}
	return w.New("p")
}
