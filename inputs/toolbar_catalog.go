package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name: "Toolbar",
		Summary: "Single-row command bar of sections — ButtonGroups (each with " +
			"its own selection model), embedded field widgets, and dividers — " +
			"collapsing whole sections by priority when narrow (never wraps).",
		Category:    "inputs",
		Constructor: "NewToolbar",
		Qualifier:   "inputs",
		// A designed toolbar is populated by dropping groups, fields,
		// and dividers into it — the host gates that on this flag.
		// Section priorities and collapse modes are code-built (they
		// describe fold order, not look or content).
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewToolbar(id) },
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Toolbar).effFill() },
				Set: func(w core.Widget, v any) { t := w.(*Toolbar); t.Fill = v.(theme.ColorValue); t.Repaint() },
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Toolbar).effElevation() },
				Set: func(w core.Widget, v any) { t := w.(*Toolbar); t.Elevation = v.(theme.DimValue); t.Repaint() },
			},
			{
				Name: "GapMult", Label: "Gap", Type: catalog.FieldInt, Default: 0,
				Doc: "Inter-section gap as a Space multiple; 0 = 1.",
				Get: func(w core.Widget) any { return w.(*Toolbar).GapMult },
				Set: func(w core.Widget, v any) { w.(*Toolbar).SetGapMult(v.(int)) },
			},
			{
				Name: "PadMult", Label: "Padding", Type: catalog.FieldInt, Default: 0,
				Doc: "Outer horizontal padding as a Space multiple; 0 = 2.",
				Get: func(w core.Widget) any { return w.(*Toolbar).PadMult },
				Set: func(w core.Widget, v any) { w.(*Toolbar).SetPadMult(v.(int)) },
			},
		},
	})

	// Docked vs Floating pin only the elevation-driven Style slots — the
	// tonal fill follows Elevation via SurfaceAtElevation, so no Fill pin
	// is needed and theme edits keep cascading. Floating names the shape
	// (raised bar: lighter tone + discrete shadow), not a behavior flag.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Toolbar",
		Name:    "Docked",
		Summary: "Flat bar fused with its surface (Elevation 0).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Elevation", Value: theme.DimValue{}},
		},
		InspectorFields: []string{"GapMult", "PadMult", "Fill", "Elevation"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Toolbar",
		Name:    "Floating",
		Summary: "Raised bar: lighter tone plus a discrete shadow (Elevation 2).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Elevation", Value: theme.DimValue{Literal: 2}},
		},
		InspectorFields: []string{"GapMult", "PadMult", "Fill", "Elevation"},
	})
}
