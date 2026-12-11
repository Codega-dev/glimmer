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
		},
	})
}
