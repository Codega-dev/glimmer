package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "TabView",
		Summary:         "Tab strip plus stacked content (Standard / FullWidth; overflow pans automatically).",
		Category:        "containers",
		Constructor:     "NewTabView",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		Signals:         []catalog.SignalEntry{{Name: "TabChanged", ParamType: "int"}, {Name: "TabClose", ParamType: "int"}},
		Methods:         []catalog.MethodEntry{{Name: "Select", ParamTypes: []string{"int"}, Doc: "Switches to the tab at the given index."}},
		New:             func(id string) core.Widget { return NewTabView(id) },
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: TabVariantStandard,
				Options: tabVariantOptions,
				Get:     func(w core.Widget) any { return w.(*TabView).Variant() },
				Set:     func(w core.Widget, v any) { w.(*TabView).SetVariant(v.(TabVariant)) },
			},
			{
				Name: "Vertical", Label: "Vertical", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).Vertical },
				Set: func(w core.Widget, v any) { w.(*TabView).Vertical = v.(bool) },
			},
			{
				Name: "IconOnly", Label: "Icon only", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).IconOnly },
				Set: func(w core.Widget, v any) { w.(*TabView).IconOnly = v.(bool) },
			},
			{
				Name: "NavRail", Label: "Nav rail", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).NavRail },
				Set: func(w core.Widget, v any) { w.(*TabView).NavRail = v.(bool) },
			},
			{
				Name: "Stepper", Label: "Stepper", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).Stepper },
				Set: func(w core.Widget, v any) { w.(*TabView).SetStepper(v.(bool)) },
			},
			{
				Name: "NonLinear", Label: "Non-linear", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*TabView).Steps().NonLinear },
				Set: func(w core.Widget, v any) { w.(*TabView).Steps().SetNonLinear(v.(bool)) },
			},
			{
				Name: "Closable", Label: "Closable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).Closable },
				Set: func(w core.Widget, v any) { w.(*TabView).Closable = v.(bool) },
			},
			{
				Name: "ShowAddButton", Label: "Show add button", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).ShowAddButton },
				Set: func(w core.Widget, v any) { w.(*TabView).ShowAddButton = v.(bool) },
			},
			{
				Name: "Centered", Label: "Centered", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).Centered },
				Set: func(w core.Widget, v any) { w.(*TabView).Centered = v.(bool) },
			},
			{
				Name: "Emphasis", Label: "Emphasis", Type: catalog.FieldEnum,
				Default: TabSecondary,
				Options: tabEmphasisOptions,
				Get:     func(w core.Widget) any { return w.(*TabView).Emphasis },
				Set:     func(w core.Widget, v any) { w.(*TabView).Emphasis = v.(TabEmphasis) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "StripHeight", Label: "Strip height", Type: catalog.FieldInt, Default: 32,
				Get: func(w core.Widget) any { return w.(*TabView).StripHeight },
				Set: func(w core.Widget, v any) { w.(*TabView).StripHeight = v.(int) },
			},
			{
				Name: "RailWidth", Label: "Rail width", Type: catalog.FieldInt, Default: 160,
				Get: func(w core.Widget) any { return w.(*TabView).RailWidth },
				Set: func(w core.Widget, v any) { w.(*TabView).RailWidth = v.(int) },
			},
			{
				Name: "StripColor", Label: "Strip color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TabView).effStripColor() },
				Set: func(w core.Widget, v any) { t := w.(*TabView); t.StripColor = v.(theme.ColorValue); t.stripStyle = nil },
			},
			{
				Name: "IndicatorColor", Label: "Indicator color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TabView).effIndicatorColor() },
				Set: func(w core.Widget, v any) { t := w.(*TabView); t.IndicatorColor = v.(theme.ColorValue); t.Repaint() },
			},
			{
				Name: "SeparatorColor", Label: "Separator color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TabView).effSeparatorColor() },
				Set: func(w core.Widget, v any) { t := w.(*TabView); t.SeparatorColor = v.(theme.ColorValue); t.Repaint() },
			},
			{
				Name: "Fill", Label: "Content fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TabView).effFill() },
				Set: func(w core.Widget, v any) { t := w.(*TabView); t.Fill = v.(theme.ColorValue); t.contentStyle = nil },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TabView).effBorderColor() },
				Set: func(w core.Widget, v any) {
					t := w.(*TabView)
					t.BorderColor = v.(theme.ColorValue)
					t.contentStyle = nil
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*TabView).effBorderWidth() },
				Set: func(w core.Widget, v any) {
					t := w.(*TabView)
					t.BorderWidth = v.(theme.DimValue)
					t.contentStyle = nil
				},
			},
		},
	})
}
