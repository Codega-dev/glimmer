// Package propertygridshots provides PropertyGrid shot factories for the
// widget-shots binary: the inspector shape (a section header, a text field, an
// enum dropdown, a checkbox, a nested conditional colour field, an icon picker
// and a dimension field, with add actions trailing two rows), the variants
// shape (a toggle column, row actions and a note row), and the Standard
// density over the inspector's first rows.
package propertygridshots

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one PropertyGrid screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// variantField is Button's Variant enum field spec, from the catalog.
func variantField() catalog.FieldSpec {
	fs, ok := catalog.FieldSpecFor("Button", "Variant")
	if !ok {
		panic("propertygridshots: catalog has no Button Variant field")
	}
	return fs
}

// primary is the colour the inspector's Fill rows carry.
func primary() theme.ColorValue { return theme.TokenColor(theme.ColorPrimary) }

// colourField is the FieldColor spec the Fill rows share.
func colourField() catalog.FieldSpec {
	return catalog.FieldSpec{Name: "Fill", Type: catalog.FieldColor}
}

// inspectorRows are the inspector scene's top-level rows, in order.
func inspectorRows() []inputs.PropertyRow {
	return []inputs.PropertyRow{
		{Key: "hdr", Kind: inputs.PropertySection, Label: "Content"},
		{Key: "f:Text", Label: "Text",
			Field:   catalog.FieldSpec{Name: "Text", Type: catalog.FieldString},
			Value:   "Save",
			Actions: []string{"add"}},
		{Key: "f:Variant", Label: "Variant",
			Field: variantField(),
			Value: theme.ButtonFilled},
		{Key: "f:Disabled", Label: "Disabled",
			Field: catalog.FieldSpec{Name: "Disabled", Type: catalog.FieldBool},
			Value: false},
		{Key: "f:Fill", Label: "Fill",
			Field:   colourField(),
			Value:   primary(),
			HasKids: true},
		{Key: "f:Icon", Label: "Icon",
			Field:   catalog.FieldSpec{Name: "Icon", Type: catalog.FieldIcon},
			Value:   "save",
			Actions: []string{"add"}},
		{Key: "f:Width", Label: "Width",
			Field: catalog.FieldSpec{Name: "Width", Type: catalog.FieldDim},
			Value: theme.DimValue{Literal: 120}},
	}
}

// inspector is the Compact inspector scene: the inspector rows with the Fill
// row expanded over its condition kids.
func inspector() core.Widget {
	g := inputs.NewPropertyGrid("pg-inspector")
	g.SetDensity(inputs.PropertyGridCompact)
	g.SetActions([]inputs.PropertyAction{
		{Name: "add", Icon: theme.IconAdd, Tooltip: "Add condition"},
	})
	src := inputs.NewPropertySliceSource(inspectorRows()...)
	src.SetKids("f:Fill", []inputs.PropertyRow{
		{Key: "f:Fill/c0", Kind: inputs.PropertyCommand, Label: "when", Muted: true,
			Note: "row is selected", HasKids: true},
		{Key: "f:Fill/otherwise", Label: "otherwise", Muted: true,
			Field: colourField(), Value: primary()},
	})
	src.SetKids("f:Fill/c0", []inputs.PropertyRow{
		{Key: "f:Fill/c0/use", Label: "use", Muted: true,
			Field: colourField(), Value: primary()},
	})
	g.SetSource(src)
	g.ExpandKey("f:Fill")
	g.ExpandKey("f:Fill/c0")
	return g
}

// variants is the toggle-column scene: a "Show" checkbox column whose third
// checkbox is locked, three value editors, an action cluster on the first row
// and a note row.
func variants() core.Widget {
	g := inputs.NewPropertyGrid("pg-variants")
	g.SetToggleTitle("Show")
	g.SetActions([]inputs.PropertyAction{
		{Name: "up", Icon: theme.IconArrowUp, Tooltip: "Move up"},
		{Name: "down", Icon: theme.IconArrowDown, Tooltip: "Move down"},
		{Name: "delete", Icon: theme.IconDelete, Tooltip: "Delete"},
	})
	g.SetSource(inputs.NewPropertySliceSource(
		inputs.PropertyRow{Key: "v:name", Label: "Name",
			Field:   catalog.FieldSpec{Name: "Name", Type: catalog.FieldString},
			Value:   "Visible",
			Toggle:  inputs.ToggleOn,
			Actions: []string{"up", "down", "delete"}},
		inputs.PropertyRow{Key: "v:enabled", Label: "Enabled",
			Field:  catalog.FieldSpec{Name: "Enabled", Type: catalog.FieldBool},
			Value:  false,
			Toggle: inputs.ToggleOff},
		inputs.PropertyRow{Key: "v:variant", Label: "Variant",
			Field:        variantField(),
			Value:        theme.ButtonFilled,
			Toggle:       inputs.ToggleOn,
			ToggleLocked: true},
		inputs.PropertyRow{Key: "v:note", Kind: inputs.PropertyNote, Label: "Conditions", Note: "2 conditions"},
	))
	return g
}

// standard is the Standard-density scene over the inspector's first four rows.
func standard() core.Widget {
	g := inputs.NewPropertyGrid("pg-standard")
	g.SetDensity(inputs.PropertyGridStandard)
	g.SetSource(inputs.NewPropertySliceSource(inspectorRows()[:4]...))
	return g
}

// All returns the PropertyGrid shots.
func All() []Shot {
	return []Shot{
		{Name: "propertygrid-inspector", W: 560, H: 360, Make: inspector,
			Desc:   "PropertyGrid Compact inspector: section, text, enum, bool, nested colour conditions, icon and dimension rows.",
			Expect: "A two-column property grid: an overline 'CONTENT' header, then Text with a text field 'Save', Variant with a dropdown 'Filled', Disabled with an empty checkbox, Fill with a colour swatch field and three indented muted rows under it (when / use / otherwise), Icon with an icon picker 'save', Width with '120'; a small + button trails the Text and Icon rows."},
		{Name: "propertygrid-variants", W: 560, H: 300, Make: variants,
			Desc:   "PropertyGrid with a Show toggle column, locked toggle, row actions and a note row.",
			Expect: "A grid with a 'Show' checkbox column, names, value editors and a trailing action cluster on one row; the third checkbox is dimmed."},
		{Name: "propertygrid-standard", W: 560, H: 240, Make: standard,
			Desc:   "PropertyGrid Standard density over the inspector's first rows.",
			Expect: "The same rows with roomier spacing and medium editors."},
	}
}
