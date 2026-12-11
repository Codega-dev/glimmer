package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "Splitter",
		Summary:         "Draggable divider between two siblings.",
		Category:        "containers",
		Constructor:     "NewSplitter",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewSplitter(id, SplitterVertical) },
		Features: []catalog.FieldSpec{
			{
				Name: "Orientation", Label: "Orientation", Type: catalog.FieldEnum,
				Default: SplitterVertical,
				Options: splitterOrientationOptions,
				Get:     func(w core.Widget) any { return w.(*Splitter).Orientation },
				Set:     func(w core.Widget, v any) { w.(*Splitter).Orientation = v.(SplitterOrientation) },
			},
			{
				Name: "Ratio", Label: "Split ratio", Type: catalog.FieldFloat, Default: 0.5,
				Get: func(w core.Widget) any { return w.(*Splitter).Ratio },
				Set: func(w core.Widget, v any) { w.(*Splitter).Ratio = v.(float64) },
			},
			{
				Name: "MinPaneMult", Label: "Minimum pane", Type: catalog.FieldFloat, Default: 12.0,
				Doc: "Smallest a pane may be squeezed, as a multiple of the theme's spacing base unit; 12 is the 48dp touch minimum.",
				Get: func(w core.Widget) any { return w.(*Splitter).MinPaneMult },
				Set: func(w core.Widget, v any) { w.(*Splitter).MinPaneMult = v.(float64) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "HandleMult", Label: "Handle thickness", Type: catalog.FieldFloat, Default: 1.5,
				Doc: "Handle thickness as a multiple of the theme's spacing base unit; 1.5 is 6px at the default grid.",
				Get: func(w core.Widget) any { return w.(*Splitter).HandleMult },
				Set: func(w core.Widget, v any) { s := w.(*Splitter); s.HandleMult = v.(float64); s.Repaint() },
			},
			{
				Name: "HandleColor", Label: "Handle color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Splitter).effHandleColor() },
				Set: func(w core.Widget, v any) { w.(*Splitter).HandleColor = v.(theme.ColorValue) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Splitter",
		Name:            "Vertical",
		Summary:         "Panes sit left and right of a vertical handle; pins Orientation to Vertical.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Orientation", Value: SplitterVertical}},
		InspectorFields: []string{"Ratio", "MinPaneMult", "HandleMult", "HandleColor"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Splitter",
		Name:            "Horizontal",
		Summary:         "Panes stack above and below a horizontal handle; pins Orientation to Horizontal.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Orientation", Value: SplitterHorizontal}},
		InspectorFields: []string{"Ratio", "MinPaneMult", "HandleMult", "HandleColor"},
	})
}
