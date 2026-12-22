package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "Card",
		Summary:         "M3 card: media, headline, supporting text, and actions on a tonal surface.",
		Category:        "containers",
		Constructor:     "NewCard",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		New:             func(id string) core.Widget { return NewCard(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Headline", Label: "Headline", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Card).Headline() },
				Set: func(w core.Widget, v any) { w.(*Card).SetHeadline(v.(string)) },
			},
			{
				Name: "Supporting", Label: "Supporting text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Card).Supporting() },
				Set: func(w core.Widget, v any) { w.(*Card).SetSupporting(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "CardVariant", Label: "Variant", Type: catalog.FieldEnum,
				Default: CardElevated,
				Options: cardVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Card).CardVariant },
				Set:     func(w core.Widget, v any) { w.(*Card).SetCardVariant(v.(CardVariant)) },
			},
			{
				Name: "Selectable", Label: "Selectable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Card).Selectable },
				Set: func(w core.Widget, v any) { c := w.(*Card); c.Selectable = v.(bool); c.Repaint() },
			},
			{
				Name: "Selected", Label: "Selected", Type: catalog.FieldBool, Default: false,
				Doc: "Shows the selected ring; the owner of a group of cards sets it.",
				Get: func(w core.Widget) any { return w.(*Card).Selected() },
				Set: func(w core.Widget, v any) { w.(*Card).SetSelected(v.(bool)) },
			},
			{
				Name: "OverflowX", Label: "Overflow X", Type: catalog.FieldEnum, Default: OverflowDefault,
				Options: containerOverflowOptions,
				Doc:     "What happens to content wider than the card.",
				Get:     func(w core.Widget) any { return w.(*Card).OverflowX },
				Set:     func(w core.Widget, v any) { w.(*Card).OverflowX = v.(Overflow) },
			},
			{
				Name: "OverflowY", Label: "Overflow Y", Type: catalog.FieldEnum, Default: OverflowDefault,
				Options: containerOverflowOptions,
				Doc:     "What happens to content taller than the card.",
				Get:     func(w core.Widget) any { return w.(*Card).OverflowY },
				Set:     func(w core.Widget, v any) { w.(*Card).OverflowY = v.(Overflow) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "GapUnits", Label: "Slot gap (units)", Type: catalog.FieldFloat, Default: 2.0,
				Doc: "Gap between card slots, as a spacing-grid multiple.",
				Get: func(w core.Widget) any { return w.(*Card).GapUnits },
				Set: func(w core.Widget, v any) { c := w.(*Card); c.GapUnits = v.(float64); c.Repaint() },
			},
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Card).effFill() },
				Set: func(w core.Widget, v any) { c := w.(*Card); c.Fill = v.(theme.ColorValue); c.RepaintSelf() },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Card).effBorderColor() },
				Set: func(w core.Widget, v any) { c := w.(*Card); c.BorderColor = v.(theme.ColorValue); c.RepaintSelf() },
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Card).effBorderWidth() },
				Set: func(w core.Widget, v any) { c := w.(*Card); c.BorderWidth = v.(theme.DimValue); c.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Card).TextColor },
				Set: func(w core.Widget, v any) { x := w.(*Card); x.TextColor = v.(theme.ColorValue); x.Repaint() },
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Doc: "The surface elevation; the card derives it each frame from Rest elevation and Hover elevation.",
				Get: func(w core.Widget) any { return w.(*Card).Elevation },
				Set: func(w core.Widget, v any) { x := w.(*Card); x.Elevation = v.(theme.DimValue); x.Repaint() },
			},
			{
				Name: "RestElevation", Label: "Rest elevation", Type: catalog.FieldInt, Default: 0,
				Doc: "Material 3 elevation level at rest; 0 follows the variant.",
				Get: func(w core.Widget) any { return w.(*Card).RestElevation },
				Set: func(w core.Widget, v any) { x := w.(*Card); x.RestElevation = v.(int); x.Repaint() },
			},
			{
				Name: "HoverElevation", Label: "Hover elevation", Type: catalog.FieldInt, Default: 0,
				Doc: "Material 3 elevation level under the pointer; 0 follows the variant.",
				Get: func(w core.Widget) any { return w.(*Card).HoverElevation },
				Set: func(w core.Widget, v any) { x := w.(*Card); x.HoverElevation = v.(int); x.Repaint() },
			},
			{
				Name: "SelectedBorderUnits", Label: "Selected border (units)", Type: catalog.FieldFloat, Default: 0.5,
				Doc: "Width of the selected ring in grid units.",
				Get: func(w core.Widget) any { return w.(*Card).SelectedBorderUnits },
				Set: func(w core.Widget, v any) { x := w.(*Card); x.SelectedBorderUnits = v.(float64); x.Repaint() },
			},
		},
	})
	registerCardVariants()
}

// registerCardVariants registers Card's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerCardVariants() {
// registerCardVariants names the Card's shapes as enum pairs: Elevated (Material 3
// default: filled tone plus a shadow), Filled (flat, no shadow), Outlined
// (hairline, no shadow). Each fixes the CardVariant enum and leaves Headline,
// Supporting and the actions row to the instance.

	catalog.RegisterEnumVariants("Card", "CardVariant", []catalog.EnumVariant{
		{Name: "Elevated", Value: CardElevated, Summary: "M3 default: filled tone plus a shadow."},
		{Name: "Filled", Value: CardFilled, Summary: "Flat filled surface, no shadow."},
		{Name: "Outlined", Value: CardOutlined, Summary: "Flat surface with a hairline, no shadow."},
	})
}
