package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "TabView",
		Summary:         "Tab strip plus stacked content (Standard / FullWidth / Inline; overflow pans automatically).",
		Category:        "containers",
		Constructor:     "NewTabView",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		Signals:         []catalog.SignalEntry{{Name: "TabChanged", ParamType: "int"}, {Name: "TabClose", ParamType: "int"}},
		Methods:         []catalog.MethodEntry{{Name: "Select", ParamTypes: []string{"int"}, Doc: "Switches to the tab at the given index."}},
		New:             func(id string) core.Widget { return NewTabView(id) },
		Starter: catalog.Starter{Children: []catalog.StarterChild{
			{Widget: "Container"},
		}},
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
				Name: "Inline", Label: "Inline", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TabView).Inline },
				Set: func(w core.Widget, v any) {
					t := w.(*TabView)
					t.Inline = v.(bool)
					t.relayout()
					t.Repaint()
				},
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
	registerTabViewVariants()
}

// tabViewInspectorBase is the field allow-list every TabView variant
// surfaces: the strip's content fields plus the opted-in style slots.
// Vertical/IconOnly/NavRail/RailWidth are vertical-mode concerns but stay
// listed — they are the gateway to the rail shape, not dead weight.
// Centered is standard-only (ignored outside that branch) and joins the
// list on the Standard variant alone.
var tabViewInspectorBase = []string{
	"Vertical", "IconOnly", "NavRail", "RailWidth",
	"StripHeight", "Emphasis", "Closable", "ShowAddButton",
	"StripColor", "IndicatorColor", "SeparatorColor", "Fill", "BorderColor", "BorderWidth",
}

// registerTabViewBuiltinVariants names the TabView's strip shapes as full
// built-ins (not bare enum pairs) so each carries the property panel allow-list.
// Standard alone adds Centered — it is ignored outside the standard
// branch, where surfacing it would be a dead control. Overflow needs no
// variant: every shape pans with chevrons whenever its headers exceed the
// grant, so there is no Scrollable card.

// registerTabViewVariants registers TabView's built-in variants. Called from
// the init in tabview_catalog.go, right after the base registers — base and
// variants in one init, so registration never depends on file-name order.
func registerTabViewVariants() {

	standard := append(append([]string{}, tabViewInspectorBase[:5]...),
		append([]string{"Centered"}, tabViewInspectorBase[5:]...)...)
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "TabView",
		Name:            "Standard",
		Summary:         "Tabs sized to their natural label width (default).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TabVariantStandard}},
		InspectorFields: standard,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "TabView",
		Name:            "FullWidth",
		Summary:         "Each tab claims an equal share of the strip width while the labels fit; longer strips pan.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: TabVariantFullWidth}},
		InspectorFields: append([]string{}, tabViewInspectorBase...),
	})
	// Inline fixes the shape it is (Inline, horizontal) and lists none of the
	// surface fields: it paints no surface for them to colour.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "TabView",
		Name:    "Inline",
		Summary: "Tabs as a section of a page: no surface of their own, as tall as the open tab.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: TabVariantStandard},
			{Field: "Inline", Value: true},
		},
		InspectorFields: []string{
			"StripHeight", "Centered", "Emphasis", "Closable", "ShowAddButton",
			"IndicatorColor", "SeparatorColor",
		},
	})
	// Stepper is the Stepper.Vertical shape as a TabView: rail down the left
	// edge with host-drawn state dots + connectors, content filling the right
	// pane, linear gating off by default (NonLinear false). The variant fixes
	// what it decides (Vertical, Stepper, NonLinear) and leaves the rail and
	// content chrome to the instance; IconOnly / NavRail / Emphasis / Centered
	// / Variant are hidden because the stepper rail ignores them.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "TabView",
		Name:    "Stepper",
		Summary: "Step rail with state dots + connectors; content fills the right pane (linear).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Vertical", Value: true},
			{Field: "Stepper", Value: true},
			{Field: "NonLinear", Value: false},
		},
		InspectorFields: []string{
			"NonLinear", "RailWidth",
			"StripHeight", "Closable", "ShowAddButton",
			"StripColor", "Fill", "BorderColor", "BorderWidth",
		},
	})
}
