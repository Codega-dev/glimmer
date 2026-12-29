package charts

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Scatter3D",
		Summary:     "Points in three dimensions — turn, pan and zoom them, read one out, select a box of them.",
		Category:    "charts",
		Constructor: "NewScatter3D",
		Qualifier:   "charts",
		DataShape:   catalog.DataShapeSeries,
		Fields: []catalog.FieldSpec{
			scatterText("Title", "Title", "Heading drawn above the plot.", func(s *Scatter3D) *string { return &s.Title }),
			scatterText("X", "X column", "Column of the first coordinate; empty takes the first numeric one.", func(s *Scatter3D) *string { return &s.X }),
			scatterText("Y", "Y column", "Column of the second coordinate; empty takes the next numeric one.", func(s *Scatter3D) *string { return &s.Y }),
			scatterText("Z", "Z column", "Column of the vertical coordinate; empty takes the next numeric one.", func(s *Scatter3D) *string { return &s.Z }),
			scatterText("ColorBy", "Colour by", "A text column colours by group and gets a legend; a numeric one colours by value.", func(s *Scatter3D) *string { return &s.ColorBy }),
			scatterText("SizeBy", "Size by", "Numeric column that scales each point's area.", func(s *Scatter3D) *string { return &s.SizeBy }),
			scatterText("LabelBy", "Label by", "Column that names a point in the read-out.", func(s *Scatter3D) *string { return &s.LabelBy }),
			scatterText("DetailBy", "Detail by", "Column shown as a text under the name in the read-out.", func(s *Scatter3D) *string { return &s.DetailBy }),
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Drag", Label: "Drag", Type: catalog.FieldEnum, Default: ScatterRotate,
				Doc: "What dragging does. Shift pans and Alt selects a box whatever it says.",
				Options: []catalog.FieldOption{
					{Value: ScatterRotate, Label: "Rotate"},
					{Value: ScatterPan, Label: "Pan"},
					{Value: ScatterSelect, Label: "Select a box"},
				},
				Get: func(w core.Widget) any { return scatterOf(w).Drag },
				Set: func(w core.Widget, v any) {
					if d, ok := v.(ScatterDrag); ok {
						scatterOf(w).Drag = d
					}
				},
			},
			scatterBool("EqualScale", "Equal scale", "One unit is as long on every axis, so distances between points compare.", false, func(s *Scatter3D) *bool { return &s.EqualScale }),
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Panel the plot sits on. Unset follows the theme.",
				Get: func(w core.Widget) any {
					if s := scatterOf(w); !s.Fill.IsZero() {
						return s.Fill
					}
					return theme.ColorValueForColor(chartSurfaceFill(theme.Active().Tokens))
				},
				Set: func(w core.Widget, v any) {
					scatterOf(w).Fill, _ = v.(theme.ColorValue)
					scatterOf(w).RepaintSelf()
				},
			},
			scatterBool("ShowAxes", "Axes", "Ruled back walls with tick labels and the columns' names, and coordinates in the read-out.", true, func(s *Scatter3D) *bool { return &s.ShowAxes }),
			scatterBool("ShowLegend", "Legend", "Key of the groups or of the colour ramp; a click hides a group, a double-click shows it alone.", true, func(s *Scatter3D) *bool { return &s.ShowLegend }),
			scatterBool("ShowTooltip", "Readout card", "", true, func(s *Scatter3D) *bool { return &s.ShowTooltip }),
			scatterSpace("PointRadiusMult", "Point radius", 0.625, func(s *Scatter3D) *float64 { return &s.PointRadiusMult }),
			scatterSpace("PlotInsetMult", "Plot inset", 3, func(s *Scatter3D) *float64 { return &s.PlotInsetMult }),
			scatterSpace("LegendGapMult", "Legend gap", 2, func(s *Scatter3D) *float64 { return &s.LegendGapMult }),
			scatterSpace("TooltipPadMult", "Tooltip padding", 2, func(s *Scatter3D) *float64 { return &s.TooltipPadMult }),
		},
		Signals: []catalog.SignalEntry{
			{Name: "SelectionChanged", ParamType: "[]int"},
			{Name: "PointClicked", ParamType: "ScatterPoint"},
		},
		Methods: []catalog.MethodEntry{
			{Name: "Refresh", Doc: "Read the bound source again.", File: "scatter3d.go"},
			{Name: "ResetView", Doc: "Fly back to the view the chart opened with.", File: "scatter3d.go"},
			{Name: "ClearSelection", Doc: "Select nothing.", File: "scatter3d.go"},
		},
		New: func(id string) core.Widget { return NewScatter3D(id) },
		Example: func(w core.Widget) {
			if s, ok := w.(*Scatter3D); ok {
				s.Preview()
			}
		},
	})

	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Scatter3D",
		Name:    "Axes",
		Summary: "Points in a ruled box, for reading three measures against one another.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "ShowAxes", Value: true},
			{Field: "EqualScale", Value: false},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Scatter3D",
		Name:    "Cloud",
		Summary: "Points alone at one scale, for a projection whose axes mean nothing but whose distances do.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "ShowAxes", Value: false},
			{Field: "EqualScale", Value: true},
		},
	})
}

// scatterOf returns w as a Scatter3D; a widget of another kind reads as a
// fresh one, so an accessor never fails.
func scatterOf(w core.Widget) *Scatter3D {
	if s, ok := w.(*Scatter3D); ok {
		return s
	}
	return NewScatter3D("")
}

func scatterText(name, label, doc string, at func(*Scatter3D) *string) catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: name, Label: label, Doc: doc, Type: catalog.FieldString, Default: "",
		Get: func(w core.Widget) any { return *at(scatterOf(w)) },
		Set: func(w core.Widget, v any) {
			s := scatterOf(w)
			*at(s), _ = v.(string)
			s.RepaintSelf()
		},
	}
}

func scatterBool(name, label, doc string, def bool, at func(*Scatter3D) *bool) catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: name, Label: label, Doc: doc, Type: catalog.FieldBool, Default: def,
		Get: func(w core.Widget) any { return *at(scatterOf(w)) },
		Set: func(w core.Widget, v any) {
			s := scatterOf(w)
			*at(s), _ = v.(bool)
			s.RepaintSelf()
		},
	}
}

func scatterSpace(name, label string, def float64, at func(*Scatter3D) *float64) catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: name, Label: label, Type: catalog.FieldFloat, Default: def,
		Get: func(w core.Widget) any { return *at(scatterOf(w)) },
		Set: func(w core.Widget, v any) {
			s := scatterOf(w)
			*at(s) = asFloat(v, def)
			s.RepaintSelf()
		},
	}
}
