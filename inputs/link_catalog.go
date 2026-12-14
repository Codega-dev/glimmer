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
			{Name: "IconName", Label: "Start icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the leading edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*Link).IconName },
				Set: func(w core.Widget, v any) { l := w.(*Link); l.IconName = v.(string); l.Repaint() }},
			{Name: "EndIconName", Label: "End icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the trailing edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*Link).EndIconName },
				Set: func(w core.Widget, v any) { l := w.(*Link); l.EndIconName = v.(string); l.Repaint() }},
		},
		Features: []catalog.FieldSpec{
			{Name: "Underline", Label: "Underline", Type: catalog.FieldEnum, Default: LinkUnderlineHover,
				Options: linkUnderlineOptions,
				Get:     func(w core.Widget) any { return w.(*Link).Underline },
				Set:     func(w core.Widget, v any) { w.(*Link).Underline = v.(LinkUnderline); w.(*Link).RepaintSelf() }},
			{Name: "Align", Label: "Alignment", Type: catalog.FieldEnum, Default: TextAlignLeft,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*Link).Align },
				Set:     func(w core.Widget, v any) { w.(*Link).Align = v.(TextAlign) }},
			{Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: false,
				Doc: "Enables in-place editing: double-click the link to edit its text.",
				Get: func(w core.Widget) any { return w.(*Link).Editable },
				Set: func(w core.Widget, v any) { w.(*Link).SetEditable(v.(bool)) }},
			{Name: "IconAbove", Label: "Icon above", Type: catalog.FieldBool, Default: false,
				Doc: "Stacks the start icon above the text instead of beside it.",
				Get: func(w core.Widget) any { return w.(*Link).IconAbove },
				Set: func(w core.Widget, v any) { l := w.(*Link); l.IconAbove = v.(bool); l.Repaint() }},
			{Name: "Truncate", Label: "Truncation", Type: catalog.FieldEnum, Default: TruncateNone,
				Options: truncationOptions,
				Get:     func(w core.Widget) any { return w.(*Link).Truncate },
				Set:     func(w core.Widget, v any) { w.(*Link).Truncate = v.(TruncationMode) }},
			{Name: "Typography", Label: "Typography", Type: catalog.FieldEnum, Default: theme.UITextStyleInherit,
				Options: typographyOptions,
				Get:     func(w core.Widget) any { return w.(*Link).Typography },
				Set:     func(w core.Widget, v any) { w.(*Link).Typography = v.(theme.UITextStyleVariant) }},
			{Name: "Wrap", Label: "Wrap", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Link).Wrap },
				Set: func(w core.Widget, v any) { w.(*Link).Wrap = v.(bool) }},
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
			{Name: "IconGap", Label: "Icon gap", Type: catalog.FieldInt, Default: 0,
				Doc: "Overrides the gap between the leading icon and the text.",
				Get: func(w core.Widget) any { return w.(*Link).IconGap },
				Set: func(w core.Widget, v any) { l := w.(*Link); l.IconGap = v.(int); l.Repaint() }},
			{Name: "IconSize", Label: "Icon size", Type: catalog.FieldInt, Default: 0,
				Doc: "Overrides the rendered icon size in pixels (square); zero uses the 24dp Material 3 default.",
				Get: func(w core.Widget) any { return w.(*Link).IconSize },
				Set: func(w core.Widget, v any) { l := w.(*Link); l.IconSize = v.(int); l.Repaint() }},
			{Name: "IconTint", Label: "Icon tint", Type: catalog.FieldBool, Default: false,
				Doc: "Recolors a supplied icon to the text color instead of painting its raw mask.",
				Get: func(w core.Widget) any { return w.(*Link).IconTint },
				Set: func(w core.Widget, v any) { l := w.(*Link); l.IconTint = v.(bool); l.Repaint() }},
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
