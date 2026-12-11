package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "ToolTip",
		Summary:     "Hover popup with MUI-style placement.",
		Category:    "display",
		Overlay:     true,
		Constructor: "NewToolTip",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewToolTip(id, "") },
		Fields: []catalog.FieldSpec{
			{
				Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*ToolTip).Text },
				Set: func(w core.Widget, v any) { w.(*ToolTip).Text = v.(string) },
			},
			{
				Name: "Subhead", Label: "Subhead", Type: catalog.FieldString, Default: "",
				Doc: "Rich tooltip's title line; ignored when the variant is Plain.",
				Get: func(w core.Widget) any { return w.(*ToolTip).Subhead },
				Set: func(w core.Widget, v any) { w.(*ToolTip).Subhead = v.(string) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: ToolTipPlain,
				Doc: "Plain is the one-line inverse-surface hint; Rich is the M3 card with a subhead and actions.",
				Options: []catalog.FieldOption{
					{Value: ToolTipPlain, Label: "Plain"},
					{Value: ToolTipRich, Label: "Rich"},
				},
				Get: func(w core.Widget) any { return w.(*ToolTip).Variant },
				Set: func(w core.Widget, v any) { w.(*ToolTip).Variant = v.(ToolTipVariant) },
			},
			{
				Name: "Placement", Label: "Placement", Type: catalog.FieldEnum, Default: PlacementBottom,
				Options: tooltipPlacementOptions,
				Get:     func(w core.Widget) any { return w.(*ToolTip).Placement },
				Set:     func(w core.Widget, v any) { w.(*ToolTip).Placement = v.(Placement) },
			},
			{
				Name: "Arrow", Label: "Arrow", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*ToolTip).Arrow },
				Set: func(w core.Widget, v any) { w.(*ToolTip).Arrow = v.(bool) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*ToolTip).effFill() },
				Set: func(w core.Widget, v any) {
					t := w.(*ToolTip)
					t.Fill = v.(theme.ColorValue)
					t.plainChrome, t.richChrome = toolTipChromeMemo{}, toolTipChromeMemo{}
				},
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*ToolTip).effText() },
				Set: func(w core.Widget, v any) {
					t := w.(*ToolTip)
					t.TextColor = v.(theme.ColorValue)
					t.plainChrome, t.richChrome = toolTipChromeMemo{}, toolTipChromeMemo{}
				},
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ToolTip",
		Name:            "Plain",
		Summary:         "Short inverse-surface hint, optionally with an arrow; pins Variant to Plain.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: ToolTipPlain}},
		InspectorFields: []string{"Placement", "Arrow", "Fill", "TextColor"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ToolTip",
		Name:            "Rich",
		Summary:         "M3 card with a supporting paragraph, an optional subhead and action buttons; pins Variant to Rich.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: ToolTipRich}},
		InspectorFields: []string{"Subhead", "Placement", "Fill", "TextColor"},
	})
}
