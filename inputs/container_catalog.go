package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// containerHost is what a *Container and every widget embedding one has: the
// unexported method is promoted through the embedding, so only a real
// Container can answer it.
type containerHost interface{ hostContainer() *Container }

func (c *Container) hostContainer() *Container { return c }

// asContainer recovers the Container behind a catalog accessor: w itself, or
// the one w embeds. A panel built on *Container styles its own root with
// catalog.ApplyVariant(panel, "Container", …), which reaches these accessors
// with the panel, not the Container.
func asContainer(w core.Widget) *Container { return w.(containerHost).hostContainer() }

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
		Example: func(w core.Widget) {
			c := asContainer(w)
			if len(c.Children()) > 0 {
				return
			}
			c.AddChild(NewLabel(c.ID()+"-label", "Hello"))
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: theme.ContainerFilled,
				Options: containerVariantOptions,
				Get:     func(w core.Widget) any { return asContainer(w).Variant() },
				Set:     func(w core.Widget, v any) { asContainer(w).SetVariant(v.(theme.ContainerVariant)) },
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
				Get:     func(w core.Widget) any { return asContainer(w).LayoutKind() },
				Set:     func(w core.Widget, v any) { asContainer(w).SetLayoutKind(v.(LayoutKind)) },
			},
			{
				// Get returns the raw field, so an axis left at Default reads
				// "Default"; the mode it runs in is EffectiveOverflowX.
				Name: "OverflowX", Label: "Overflow X", Type: catalog.FieldEnum,
				Default: OverflowDefault,
				Options: containerOverflowOptions,
				Get:     func(w core.Widget) any { return asContainer(w).OverflowX },
				Set:     func(w core.Widget, v any) { asContainer(w).OverflowX = v.(Overflow) },
			},
			{
				// Raw field, as OverflowX; the effective mode is EffectiveOverflowY.
				Name: "OverflowY", Label: "Overflow Y", Type: catalog.FieldEnum,
				Default: OverflowDefault,
				Options: containerOverflowOptions,
				Get:     func(w core.Widget) any { return asContainer(w).OverflowY },
				Set:     func(w core.Widget, v any) { asContainer(w).OverflowY = v.(Overflow) },
			},
			{
				Name: "FollowEnd", Label: "Follow end", Type: catalog.FieldBool, Default: false,
				Doc: "Keeps the view at the end while content grows, like a log or chat.",
				Get: func(w core.Widget) any { return asContainer(w).FollowEnd() },
				Set: func(w core.Widget, v any) { asContainer(w).SetFollowEnd(v.(bool)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return asContainer(w).effFill() },
				Set: func(w core.Widget, v any) { c := asContainer(w); c.Fill = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "FillGradient", Label: "Fill gradient", Type: catalog.FieldGradient, Default: theme.GradientValue{},
				Doc: "Token-bound linear gradient; two or more stops paint instead of Fill.",
				Get: func(w core.Widget) any { return asContainer(w).FillGradient },
				Set: func(w core.Widget, v any) { c := asContainer(w); c.FillGradient = v.(theme.GradientValue); c.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return asContainer(w).effText() },
				Set: func(w core.Widget, v any) { c := asContainer(w); c.TextColor = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return asContainer(w).effBorderColor() },
				Set: func(w core.Widget, v any) { c := asContainer(w); c.BorderColor = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return asContainer(w).effBorderWidth() },
				Set: func(w core.Widget, v any) { c := asContainer(w); c.BorderWidth = v.(theme.DimValue); c.Repaint() },
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return asContainer(w).effElevation() },
				Set: func(w core.Widget, v any) { c := asContainer(w); c.Elevation = v.(theme.DimValue); c.Repaint() },
			},
			{
				Name: "Frost", Label: "Frost", Type: catalog.FieldInt, Default: 0,
				Doc: "Backdrop blur, in grid units, over the image the container sits on (an Image sibling or a BackgroundImage); 0 is off. A translucent Fill tints it, an opaque Fill hides it.",
				Get: func(w core.Widget) any { return asContainer(w).Frost },
				Set: func(w core.Widget, v any) { c := asContainer(w); c.Frost = v.(int); c.Repaint() },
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
