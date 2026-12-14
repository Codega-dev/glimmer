package inputs

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/theme"
)

// labelFieldCase is one row of the plan's field table: a widget, the name the
// plan gives the property, and the Go type of the value its catalog field
// carries.
type labelFieldCase struct {
	widget string
	name   string
	goType string
}

// labelFamilyFields is every field the Label family declares for this plan, in
// the plan's table order: per widget, alphabetical by name. Chip.Text is
// absent on purpose — it is an alias of the existing Chip.Label field (see
// labelFieldAliases). FAB.Text is declared because FAB.Label addresses a
// different property (the extended label), not the same state.
var labelFamilyFields = []labelFieldCase{
	{"Label", "Editable", "bool"},
	{"Label", "IconGap", "int"},
	{"Label", "IconSize", "int"},
	{"Label", "IconTint", "bool"},
	{"Label", "Truncate", "inputs.TruncationMode"},
	{"Link", "Align", "inputs.TextAlign"},
	{"Link", "Editable", "bool"},
	{"Link", "EndIconName", "string"},
	{"Link", "IconAbove", "bool"},
	{"Link", "IconGap", "int"},
	{"Link", "IconName", "string"},
	{"Link", "IconSize", "int"},
	{"Link", "IconTint", "bool"},
	{"Link", "Truncate", "inputs.TruncationMode"},
	{"Link", "Typography", "theme.UITextStyleVariant"},
	{"Link", "Wrap", "bool"},
	{"Button", "Align", "inputs.TextAlign"},
	{"Button", "Checked", "bool"},
	{"Button", "Editable", "bool"},
	{"Button", "Flat", "bool"},
	{"Button", "IconGap", "int"},
	{"Button", "IconSize", "int"},
	{"Button", "IconTint", "bool"},
	{"Button", "SuppressTabIndicator", "bool"},
	{"Button", "Truncate", "inputs.TruncationMode"},
	{"Button", "Typography", "theme.UITextStyleVariant"},
	{"Button", "Wrap", "bool"},
	{"Chip", "Align", "inputs.TextAlign"},
	{"Chip", "BorderWidth", "theme.DimValue"},
	{"Chip", "Editable", "bool"},
	{"Chip", "Elevation", "theme.DimValue"},
	{"Chip", "EndIconName", "string"},
	{"Chip", "Flat", "bool"},
	{"Chip", "FullWidth", "bool"},
	{"Chip", "IconAbove", "bool"},
	{"Chip", "IconGap", "int"},
	{"Chip", "IconName", "string"},
	{"Chip", "IconSize", "int"},
	{"Chip", "IconTint", "bool"},
	{"Chip", "Loading", "bool"},
	{"Chip", "Size", "theme.ButtonSize"},
	{"Chip", "SuppressTabIndicator", "bool"},
	{"Chip", "Tooltip", "string"},
	{"Chip", "Truncate", "inputs.TruncationMode"},
	{"Chip", "Typography", "theme.UITextStyleVariant"},
	{"Chip", "Variant", "theme.ButtonVariant"},
	{"Chip", "Wrap", "bool"},
	{"FAB", "Align", "inputs.TextAlign"},
	{"FAB", "BorderColor", "theme.ColorValue"},
	{"FAB", "BorderWidth", "theme.DimValue"},
	{"FAB", "Checkable", "bool"},
	{"FAB", "Editable", "bool"},
	{"FAB", "Enabled", "bool"},
	{"FAB", "EndIconName", "string"},
	{"FAB", "Flat", "bool"},
	{"FAB", "FullWidth", "bool"},
	{"FAB", "IconAbove", "bool"},
	{"FAB", "IconGap", "int"},
	{"FAB", "IconName", "string"},
	{"FAB", "IconSize", "int"},
	{"FAB", "IconTint", "bool"},
	{"FAB", "Loading", "bool"},
	{"FAB", "Size", "theme.ButtonSize"},
	{"FAB", "SuppressTabIndicator", "bool"},
	{"FAB", "Text", "string"},
	{"FAB", "Tooltip", "string"},
	{"FAB", "Truncate", "inputs.TruncationMode"},
	{"FAB", "Typography", "theme.UITextStyleVariant"},
	{"FAB", "Variant", "theme.ButtonVariant"},
	{"FAB", "Wrap", "bool"},
	{"RecordButton", "Align", "inputs.TextAlign"},
	{"RecordButton", "BorderColor", "theme.ColorValue"},
	{"RecordButton", "BorderWidth", "theme.DimValue"},
	{"RecordButton", "Checkable", "bool"},
	{"RecordButton", "Editable", "bool"},
	{"RecordButton", "Elevation", "theme.DimValue"},
	{"RecordButton", "Enabled", "bool"},
	{"RecordButton", "EndIconName", "string"},
	{"RecordButton", "Fill", "theme.ColorValue"},
	{"RecordButton", "Flat", "bool"},
	{"RecordButton", "FullWidth", "bool"},
	{"RecordButton", "IconAbove", "bool"},
	{"RecordButton", "IconGap", "int"},
	{"RecordButton", "IconName", "string"},
	{"RecordButton", "IconSize", "int"},
	{"RecordButton", "IconTint", "bool"},
	{"RecordButton", "Loading", "bool"},
	{"RecordButton", "Size", "theme.ButtonSize"},
	{"RecordButton", "SuppressTabIndicator", "bool"},
	{"RecordButton", "Text", "string"},
	{"RecordButton", "TextColor", "theme.ColorValue"},
	{"RecordButton", "Tooltip", "string"},
	{"RecordButton", "Truncate", "inputs.TruncationMode"},
	{"RecordButton", "Typography", "theme.UITextStyleVariant"},
	{"RecordButton", "Variant", "theme.ButtonVariant"},
	{"RecordButton", "Wrap", "bool"},
}

// labelFieldAlias is a plan name left out of the catalog because an existing
// field already carries it: the two address the same state.
type labelFieldAlias struct {
	widget string
	left   string // the plan's name
	exists string // the existing catalog field that carries it
}

var labelFieldAliases = []labelFieldAlias{
	{"Chip", "Text", "Label"},
}

func TestLabelFamilyCatalogFields(t *testing.T) {
	// A fresh empty theme keeps the constructor defaults deterministic:
	// Space() falls back to the 4px grid unit, so the Button family's
	// IconGap default is 8 regardless of the ambient theme.
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{})
	t.Cleanup(func() { theme.SetTheme(prev) })

	for _, c := range labelFamilyFields {
		spec, ok := catalog.FieldSpecFor(c.widget, c.name)
		if !ok {
			t.Errorf("%s: no catalog field %q", c.widget, c.name)
			continue
		}
		if got := fmt.Sprintf("%T", spec.Default); got != c.goType {
			t.Errorf("%s.%s: Default is %s, want %s", c.widget, c.name, got, c.goType)
		}
		w, ok := catalog.Get(c.widget)
		if !ok {
			t.Errorf("%s is not registered", c.widget)
			continue
		}
		if got := spec.Get(w.New("p")); !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("%s.%s: a fresh widget reads %v (%T), want the declared default %v",
				c.widget, c.name, got, got, spec.Default)
		}
	}

	for _, a := range labelFieldAliases {
		spec, ok := catalog.FieldSpecFor(a.widget, a.exists)
		if !ok {
			t.Errorf("%s: no catalog field %q carrying the %q alias", a.widget, a.exists, a.left)
			continue
		}
		w, ok := catalog.Get(a.widget)
		if !ok {
			t.Errorf("%s is not registered", a.widget)
			continue
		}
		widget := w.New("p")
		spec.Set(widget, "alias-probe")
		field := reflect.ValueOf(widget).Elem().FieldByName(a.left)
		if !field.IsValid() {
			t.Errorf("%s: no Go field %q on the widget", a.widget, a.left)
			continue
		}
		if field.String() != "alias-probe" {
			t.Errorf("%s.%s: after Set, the %s accessor reads %q, want %q",
				a.widget, a.exists, a.left, field.String(), "alias-probe")
		}
	}
}
