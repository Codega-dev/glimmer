package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Separator",
		Summary:     "Line divider with optional label.",
		Category:    "display",
		Constructor: "NewSeparator",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewSeparator(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Text", Label: "Label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Separator).Text },
				Set: func(w core.Widget, v any) { w.(*Separator).Text = v.(string) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: DividerFullWidth,
				Options: dividerVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Separator).Variant },
				Set:     func(w core.Widget, v any) { w.(*Separator).Variant = v.(DividerVariant) },
			},
			{
				Name: "TextAlign", Label: "Text align", Type: catalog.FieldEnum, Default: TextAlignLeft,
				Options: textAlignOptions,
				Doc:     "Where the embedded label sits along the rule.",
				Get:     func(w core.Widget) any { return w.(*Separator).TextAlign },
				Set:     func(w core.Widget, v any) { x := w.(*Separator); x.TextAlign = v.(TextAlign); x.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				// Zero follows the theme's outline / on-surface-variant tones;
				// Get reports those so the slot is editable before it is set.
				Name: "Color", Label: "Line color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Separator).effColor() },
				Set: func(w core.Widget, v any) { s := w.(*Separator); s.Color = v.(theme.ColorValue); s.RepaintSelf() },
			},
			{
				Name: "TextColor", Label: "Label color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Separator).effTextColor() },
				Set: func(w core.Widget, v any) { s := w.(*Separator); s.TextColor = v.(theme.ColorValue); s.RepaintSelf() },
			},
			{
				Name: "Thickness", Label: "Thickness", Type: catalog.FieldInt, Default: 1,
				Doc: "Rule thickness in pixels.",
				Get: func(w core.Widget) any { return w.(*Separator).Thickness },
				Set: func(w core.Widget, v any) { x := w.(*Separator); x.Thickness = v.(int); x.Repaint() },
			},
		},
	})
	registerSeparatorVariants()
}

// registerSeparatorVariants registers Separator's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerSeparatorVariants() {
	catalog.RegisterEnumVariants("Separator", "Variant", []catalog.EnumVariant{
		{Name: "FullWidth", Value: DividerFullWidth, Summary: "Rule spans the full width."},
		{Name: "Middle", Value: DividerMiddle, Summary: "Inset from both ends."},
		{Name: "Inset", Value: DividerInset, Summary: "Inset from the leading edge."},
	})
}
