package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "Container",
		Summary:         "Theme-styled background host (Filled / Outlined / Plain).",
		Category:        "containers",
		Constructor:     "NewContainer",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		// A Container binds rows and stamps one template instance per row. It
		// declares the shape so the binding wizard accepts it, but a consumer
		// may still choose not to offer it a gear — a layout primitive with a
		// permanent data affordance would be noise.
		DataShape: catalog.DataShapeRows,
		New:       func(id string) core.Widget { return NewContainer(id) },
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: theme.ContainerFilled,
				Options: containerVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Container).Variant() },
				Set:     func(w core.Widget, v any) { w.(*Container).SetVariant(v.(theme.ContainerVariant)) },
			},
			{
				// Surfaces the layout-engine kind as a property panel dropdown. The name
				// matches the method-backed "LayoutKind" field genwidgetschema derives
				// from LayoutKind()/SetLayoutKind() (so the enum options resolve), and
				// is the node.Props key the layout-host round-trip reads (sourcetrip).
				// The coupled spacing/cols/cross-align stay separate props the round-
				// trip owns, so this field is skipped in the generic apply/emit paths.
				Name: "LayoutKind", Label: "Layout", Type: catalog.FieldEnum,
				Default: LayoutNone,
				Options: layoutKindOptions,
				Get:     func(w core.Widget) any { return w.(*Container).LayoutKind() },
				Set:     func(w core.Widget, v any) { w.(*Container).SetLayoutKind(v.(LayoutKind)) },
			},
			{
				// Get returns the raw field, so an axis left at Default reads
				// "Default"; the mode it runs in is EffectiveOverflowX.
				Name: "OverflowX", Label: "Overflow X", Type: catalog.FieldEnum,
				Default: OverflowDefault,
				Options: containerOverflowOptions,
				Get:     func(w core.Widget) any { return w.(*Container).OverflowX },
				Set:     func(w core.Widget, v any) { w.(*Container).OverflowX = v.(Overflow) },
			},
			{
				// Raw field, as OverflowX; the effective mode is EffectiveOverflowY.
				Name: "OverflowY", Label: "Overflow Y", Type: catalog.FieldEnum,
				Default: OverflowDefault,
				Options: containerOverflowOptions,
				Get:     func(w core.Widget) any { return w.(*Container).OverflowY },
				Set:     func(w core.Widget, v any) { w.(*Container).OverflowY = v.(Overflow) },
			},
			{
				Name: "FollowEnd", Label: "Follow end", Type: catalog.FieldBool, Default: false,
				Doc: "Keeps the view at the end while content grows, like a log or chat.",
				Get: func(w core.Widget) any { return w.(*Container).FollowEnd() },
				Set: func(w core.Widget, v any) { w.(*Container).SetFollowEnd(v.(bool)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Container).effFill() },
				Set: func(w core.Widget, v any) { c := w.(*Container); c.Fill = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "FillGradient", Label: "Fill gradient", Type: catalog.FieldGradient, Default: theme.GradientValue{},
				Doc: "Token-bound linear gradient; two or more stops paint instead of Fill.",
				Get: func(w core.Widget) any { return w.(*Container).FillGradient },
				Set: func(w core.Widget, v any) { c := w.(*Container); c.FillGradient = v.(theme.GradientValue); c.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Container).effText() },
				Set: func(w core.Widget, v any) { c := w.(*Container); c.TextColor = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Container).effBorderColor() },
				Set: func(w core.Widget, v any) { c := w.(*Container); c.BorderColor = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Container).effBorderWidth() },
				Set: func(w core.Widget, v any) { c := w.(*Container); c.BorderWidth = v.(theme.DimValue); c.Repaint() },
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Container).effElevation() },
				Set: func(w core.Widget, v any) { c := w.(*Container); c.Elevation = v.(theme.DimValue); c.Repaint() },
			},
			{
				Name: "Frost", Label: "Frost", Type: catalog.FieldInt, Default: 0,
				Doc: "Backdrop blur, in grid units, over the image the container sits on (an Image sibling or a BackgroundImage); 0 is off. A translucent Fill tints it, an opaque Fill hides it.",
				Get: func(w core.Widget) any { return w.(*Container).Frost },
				Set: func(w core.Widget, v any) { c := w.(*Container); c.Frost = v.(int); c.Repaint() },
			},
		},
	})
	registerContainerVariants()
}

// registerContainerVariants registers Container's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerContainerVariants() {
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Container",
		Name:            "Filled",
		Summary:         "Surface card; Elevation drives fill tone and shadow (flat at 0).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ContainerFilled}},
		InspectorFields: []string{"Elevation", "Fill", "FillGradient", "Frost"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Container",
		Name:            "Outlined",
		Summary:         "Flat surface with a hairline outline, no elevation.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: theme.ContainerOutlined}},
		InspectorFields: []string{"BorderWidth", "BorderColor", "Fill", "FillGradient", "Elevation"},
	})
	// Plain carries no property panel fields, so it stays an enum-pair variant (the
	// chrome-free host needs nothing to configure).
	catalog.RegisterEnumVariants("Container", "Variant", []catalog.EnumVariant{
		{Name: "Plain", Value: theme.ContainerPlain, Summary: "Chrome-free layout host (no fill / border / padding)."},
	})
}
