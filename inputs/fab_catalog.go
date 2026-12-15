package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "FAB",
		Summary:     "Floating action button — circular or Extended (pill) primary-action affordance.",
		Category:    "inputs",
		Constructor: "NewFAB",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewFAB(id, "add") },
		Fields: []catalog.FieldSpec{
			{
				Name: "Label", Label: "Extended label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*FAB).ExtendedLabel() },
				Set: func(w core.Widget, v any) { w.(*FAB).SetLabel(v.(string)) },
			},
			{
				Name: "IconName", Label: "Start icon", Type: catalog.FieldIcon, Default: "add",
				Doc: "Icon painted on the leading edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*FAB).IconName },
				Set: func(w core.Widget, v any) { w.(*FAB).SetIconName(v.(string)) },
			},
			{
				Name: "EndIconName", Label: "End icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the trailing edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*FAB).EndIconName },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.EndIconName = v.(string); f.Repaint() },
			},
			{
				Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*FAB).Text },
				Set: func(w core.Widget, v any) { w.(*FAB).SetText(v.(string)) },
			},
			{
				Name: "Tooltip", Label: "Tooltip", Type: catalog.FieldString, Default: "",
				Doc: "Hover text; set it on every icon-only button.",
				Get: func(w core.Widget) any { return w.(*FAB).Tooltip },
				Set: func(w core.Widget, v any) { w.(*FAB).SetTooltip(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "FABVariant", Label: "Variant", Type: catalog.FieldEnum, Default: theme.FABSurface,
				Options: fabVariantOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).FABVariant },
				Set:     func(w core.Widget, v any) { w.(*FAB).SetFABVariant(v.(theme.FABVariant)) },
			},
			{
				Name: "FABSize", Label: "Size", Type: catalog.FieldEnum, Default: theme.FABSizeMedium,
				Options: fabSizeOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).FABSize },
				Set:     func(w core.Widget, v any) { w.(*FAB).SetFABSize(v.(theme.FABSize)) },
			},
			{
				Name: "Align", Label: "Alignment", Type: catalog.FieldEnum, Default: TextAlignCenter,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).Align },
				Set:     func(w core.Widget, v any) { w.(*FAB).Align = v.(TextAlign) },
			},
			{
				Name: "Checkable", Label: "Checkable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*FAB).Checkable },
				Set: func(w core.Widget, v any) { w.(*FAB).Checkable = v.(bool) },
			},
			{
				Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: false,
				Doc: "Enables in-place editing: double-click the label to edit its text.",
				Get: func(w core.Widget) any { return w.(*FAB).Editable },
				Set: func(w core.Widget, v any) { w.(*FAB).SetEditable(v.(bool)) },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*FAB).Enabled },
				Set: func(w core.Widget, v any) { w.(*FAB).SetEnabled(v.(bool)) },
			},
			{
				Name: "Flat", Label: "Flat", Type: catalog.FieldBool, Default: false,
				Doc: "Icon-button flat treatment: hover/press shift the icon tint only — no state-layer rect, no focus ring.",
				Get: func(w core.Widget) any { return w.(*FAB).Flat },
				Set: func(w core.Widget, v any) { w.(*FAB).SetFlat(v.(bool)) },
			},
			{
				Name: "FullWidth", Label: "Full width", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*FAB).FullWidth },
				Set: func(w core.Widget, v any) { w.(*FAB).SetFullWidth(v.(bool)) },
			},
			{
				Name: "IconAbove", Label: "Icon above", Type: catalog.FieldBool, Default: false,
				Doc: "Stacks the start icon above the text instead of beside it.",
				Get: func(w core.Widget) any { return w.(*FAB).IconAbove },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.IconAbove = v.(bool); f.Repaint() },
			},
			{
				Name: "Loading", Label: "Loading", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*FAB).Loading },
				Set: func(w core.Widget, v any) { w.(*FAB).SetLoading(v.(bool)) },
			},
			{
				Name: "Size", Label: "Button size", Type: catalog.FieldEnum, Default: theme.ButtonSizeMedium,
				Options: buttonSizeOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).Size },
				Set:     func(w core.Widget, v any) { w.(*FAB).SetSize(v.(theme.ButtonSize)) },
			},
			{
				Name: "Truncate", Label: "Truncation", Type: catalog.FieldEnum, Default: TruncateEllipsis,
				Options: truncationOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).Truncate },
				Set:     func(w core.Widget, v any) { w.(*FAB).Truncate = v.(TruncationMode) },
			},
			{
				Name: "Typography", Label: "Typography", Type: catalog.FieldEnum, Default: theme.UITextStyleButton,
				Options: typographyOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).Typography },
				Set:     func(w core.Widget, v any) { w.(*FAB).Typography = v.(theme.UITextStyleVariant) },
			},
			{
				Name: "Variant", Label: "Button variant", Type: catalog.FieldEnum, Default: theme.ButtonFilled,
				Options: buttonVariantOptions,
				Get:     func(w core.Widget) any { return w.(*FAB).Variant },
				Set:     func(w core.Widget, v any) { w.(*FAB).SetVariant(v.(theme.ButtonVariant)) },
			},
			{
				Name: "Wrap", Label: "Wrap", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*FAB).Wrap },
				Set: func(w core.Widget, v any) { w.(*FAB).Wrap = v.(bool) },
			},
			{
				Name: "IconGap", Label: "Icon gap", Type: catalog.FieldInt, Default: 8,
				Doc: "Overrides the gap between the leading icon and the text; the constructor default is the 8dp grid step.",
				Get: func(w core.Widget) any { return w.(*FAB).IconGap },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.IconGap = v.(int); f.Repaint() },
			},
			{
				Name: "IconSize", Label: "Icon size", Type: catalog.FieldInt, Default: 0,
				Doc: "Overrides the rendered glyph size of an icon button in pixels; zero falls back to the variant's density-derived size.",
				Get: func(w core.Widget) any { return w.(*FAB).IconSize },
				Set: func(w core.Widget, v any) { w.(*FAB).SetIconSize(v.(int)) },
			},
			{
				Name: "IconTint", Label: "Icon tint", Type: catalog.FieldBool, Default: false,
				Doc: "Recolors the icon to the button's resolved text color instead of painting its raw white mask.",
				Get: func(w core.Widget) any { return w.(*FAB).IconTint },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.IconTint = v.(bool); f.Repaint() },
			},
			{
				Name: "SuppressTabIndicator", Label: "Suppress tab indicator", Type: catalog.FieldBool, Default: false,
				Doc: "With Variant Tab and a checked button, skips the self-painted 3dp Primary underline.",
				Get: func(w core.Widget) any { return w.(*FAB).SuppressTabIndicator },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.SuppressTabIndicator = v.(bool); f.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*FAB).effFill() },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.Fill = v.(theme.ColorValue); f.invalidateStyleCache() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*FAB).effText() },
				Set: func(w core.Widget, v any) {
					f := w.(*FAB)
					f.TextColor = v.(theme.ColorValue)
					f.invalidateStyleCache()
				},
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*FAB).effElevation() },
				Set: func(w core.Widget, v any) { f := w.(*FAB); f.Elevation = v.(theme.DimValue); f.invalidateStyleCache() },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*FAB).BorderColor },
				Set: func(w core.Widget, v any) {
					f := w.(*FAB)
					f.BorderColor = v.(theme.ColorValue)
					f.invalidateStyleCache()
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*FAB).BorderWidth },
				Set: func(w core.Widget, v any) {
					f := w.(*FAB)
					f.BorderWidth = v.(theme.DimValue)
					f.invalidateStyleCache()
				},
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Small",
		Summary:         "Compact circular FAB for dense layouts; pins FABSize to Small.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeSmall}},
		InspectorFields: []string{"FABVariant", "Fill", "TextColor", "Elevation", "BorderColor", "BorderWidth"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Standard",
		Summary:         "Regular circular FAB, the primary-action default; pins FABSize to Medium.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeMedium}},
		InspectorFields: []string{"FABVariant", "Fill", "TextColor", "Elevation", "BorderColor", "BorderWidth"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Large",
		Summary:         "Prominent circular FAB for a lone hero action; pins FABSize to Large.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeLarge}},
		InspectorFields: []string{"FABVariant", "Fill", "TextColor", "Elevation", "BorderColor", "BorderWidth"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FAB",
		Name:            "Extended",
		Summary:         "Pill FAB with a text label beside the icon once Label is set; sits at the Medium size.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "FABSize", Value: theme.FABSizeMedium}},
		InspectorFields: []string{"Label", "FABVariant", "Fill", "TextColor", "Elevation", "BorderColor", "BorderWidth"},
	})
}
