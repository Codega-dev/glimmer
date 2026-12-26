package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Badge",
		Summary:     "Small indicator dot or numeric count overlay.",
		Category:    "display",
		Constructor: "NewBadge",
		Qualifier:   "inputs",
		DataShape:   catalog.DataShapeValue,
		New:         func(id string) core.Widget { return NewBadge(id) },
		Example: func(w core.Widget) {
			b := w.(*Badge)
			if b.Count == 0 {
				b.SetCount(3)
			}
		},
		Inputs: []catalog.BindInput{{
			Field: "count", Type: "int", Setter: "SetCount",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetDot", Doc: "Switches to the countless dot form."},
			{Name: "SetCount", ParamTypes: []string{"int"}, Doc: "Shows the count (0 hides the badge)."},
			{Name: "SetColor", ParamTypes: []string{"color.RGBA"}, Doc: "Overrides the badge's fill color."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Count", Label: "Count", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*Badge).Count },
				Set: func(w core.Widget, v any) { w.(*Badge).Count = v.(int) },
			},
			{
				Name: "Icon", Label: "Icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Semantic icon painted tinted with Fill instead of the dot / count shape. Give it conditions to swap shape per state alongside Fill.",
				Get: func(w core.Widget) any { return w.(*Badge).Icon },
				Set: func(w core.Widget, v any) { b := w.(*Badge); b.Icon = v.(string); b.RepaintSelf() },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: BadgeDot,
				Options: badgeVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Badge).Variant },
				Set:     func(w core.Widget, v any) { w.(*Badge).Variant = v.(BadgeVariant) },
			},
			{
				Name: "Max", Label: "Max", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*Badge).Max },
				Set: func(w core.Widget, v any) { w.(*Badge).Max = v.(int) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				// Zero follows the variant (Primary for a dot, Error for a
				// count); Get reports that derived token so the slot is visible
				// and editable before anything is overridden.
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Badge).effFill() },
				Set: func(w core.Widget, v any) { b := w.(*Badge); b.Fill = v.(theme.ColorValue); b.RepaintSelf() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Digits of the count pill (unset = OnError). Only the count variant paints text.",
				Get: func(w core.Widget) any { return w.(*Badge).effTextColor() },
				Set: func(w core.Widget, v any) { b := w.(*Badge); b.TextColor = v.(theme.ColorValue); b.RepaintSelf() },
			},
		},
	})
	registerBadgeVariants()
}

// registerBadgeVariants registers Badge's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerBadgeVariants() {
	catalog.RegisterEnumVariants("Badge", "Variant", []catalog.EnumVariant{})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Badge",
		Name:            "Dot",
		Summary:         "Small filled circle, no text.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: BadgeDot}},
		InspectorFields: []string{"Fill"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Badge",
		Name:            "Count",
		Summary:         "Pill with the count.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: BadgeCount}},
		InspectorFields: []string{"Fill", "TextColor"},
	})
}
