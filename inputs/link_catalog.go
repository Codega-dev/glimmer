package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Link",
		Summary:     "Inline clickable text with hover underline + keyboard activation. MUI Link.",
		Category:    "display",
		Constructor: "NewLink",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "Clicked"},
			{Name: "Activated", ParamType: "core.LinkTarget"},
		},
		New: func(id string) core.Widget { return NewLink(id, "Link") },
		Fields: []catalog.FieldSpec{
			{Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "Link", Doc: "The link's words.",
				Get: func(w core.Widget) any { return w.(*Link).Text },
				Set: func(w core.Widget, v any) { w.(*Link).SetText(v.(string)) }},
			{Name: "Href", Label: "Link target", Type: catalog.FieldString, Default: "",
				Doc: "Navigation target: an http(s)/mailto URL (opens externally), a #anchor, or a relative path / custom scheme the app resolves.",
				Get: func(w core.Widget) any { return w.(*Link).Href() },
				Set: func(w core.Widget, v any) { w.(*Link).SetHref(v.(string)) }},
		},
		Features: []catalog.FieldSpec{
			{Name: "Underline", Label: "Underline", Type: catalog.FieldEnum, Default: LinkUnderlineHover,
				Options: linkUnderlineOptions,
				Get:     func(w core.Widget) any { return w.(*Link).Underline },
				Set:     func(w core.Widget, v any) { w.(*Link).Underline = v.(LinkUnderline); w.(*Link).RepaintSelf() }},
		},
		Style: []catalog.FieldSpec{
			{Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "The link and underline colour; zero follows the theme link tone.",
				Get: func(w core.Widget) any { return w.(*Link).effLinkTextColor() },
				Set: func(w core.Widget, v any) {
					l := w.(*Link)
					l.TextColor = v.(theme.ColorValue)
					l.syncLinkStyle()
					l.RepaintSelf()
				}},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Link",
		Name:            "Inline",
		Summary:         "Underlined at rest, for a link set inside running text; pins Underline to Always.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Underline", Value: LinkUnderlineAlways}},
		InspectorFields: []string{"Href", "TextColor"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Link",
		Name:            "Standalone",
		Summary:         "Plain until hovered, for a link on its own line or in a nav list; pins Underline to Hover.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Underline", Value: LinkUnderlineHover}},
		InspectorFields: []string{"Href", "TextColor"},
	})
}
