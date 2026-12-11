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
		},
	})
}
