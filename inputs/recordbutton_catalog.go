package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "RecordButton",
		Summary:     "Press-and-hold voice-command affordance — pure UI + signals; the consumer does the audio capture.",
		Category:    "inputs",
		Constructor: "NewRecordButton",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "RecordStart"},
			{Name: "RecordStop", ParamType: "time.Duration"},
			{Name: "RecordCancel"},
		},
		New: func(id string) core.Widget { return NewRecordButton(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "IconName", Label: "Start icon", Type: catalog.FieldIcon, Default: "mic",
				Doc: "Icon painted on the leading edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*RecordButton).IconName },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetIconName(v.(string)) },
			},
			{
				Name: "EndIconName", Label: "End icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the trailing edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*RecordButton).EndIconName },
				Set: func(w core.Widget, v any) { r := w.(*RecordButton); r.EndIconName = v.(string); r.Repaint() },
			},
			{
				Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*RecordButton).Text },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetText(v.(string)) },
			},
			{
				Name: "Tooltip", Label: "Tooltip", Type: catalog.FieldString, Default: "",
				Doc: "Hover text; set it on every icon-only button.",
				Get: func(w core.Widget) any { return w.(*RecordButton).Tooltip },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetTooltip(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Align", Label: "Alignment", Type: catalog.FieldEnum, Default: TextAlignCenter,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*RecordButton).Align },
				Set:     func(w core.Widget, v any) { w.(*RecordButton).Align = v.(TextAlign) },
			},
			{
				Name: "Checkable", Label: "Checkable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*RecordButton).Checkable },
				Set: func(w core.Widget, v any) { w.(*RecordButton).Checkable = v.(bool) },
			},
			{
				Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: false,
				Doc: "Enables in-place editing: double-click the label to edit its text.",
				Get: func(w core.Widget) any { return w.(*RecordButton).Editable },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetEditable(v.(bool)) },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*RecordButton).Enabled },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetEnabled(v.(bool)) },
			},
			{
				Name: "Flat", Label: "Flat", Type: catalog.FieldBool, Default: false,
				Doc: "Icon-button flat treatment: hover/press shift the icon tint only — no state-layer rect, no focus ring.",
				Get: func(w core.Widget) any { return w.(*RecordButton).Flat },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetFlat(v.(bool)) },
			},
			{
				Name: "FullWidth", Label: "Full width", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*RecordButton).FullWidth },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetFullWidth(v.(bool)) },
			},
			{
				Name: "IconAbove", Label: "Icon above", Type: catalog.FieldBool, Default: false,
				Doc: "Stacks the start icon above the text instead of beside it.",
				Get: func(w core.Widget) any { return w.(*RecordButton).IconAbove },
				Set: func(w core.Widget, v any) { r := w.(*RecordButton); r.IconAbove = v.(bool); r.Repaint() },
			},
			{
				Name: "Loading", Label: "Loading", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*RecordButton).Loading },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetLoading(v.(bool)) },
			},
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum, Default: theme.ButtonSizeMedium,
				Options: buttonSizeOptions,
				Get:     func(w core.Widget) any { return w.(*RecordButton).Size },
				Set:     func(w core.Widget, v any) { w.(*RecordButton).SetSize(v.(theme.ButtonSize)) },
			},
			{
				Name: "Truncate", Label: "Truncation", Type: catalog.FieldEnum, Default: TruncateEllipsis,
				Options: truncationOptions,
				Get:     func(w core.Widget) any { return w.(*RecordButton).Truncate },
				Set:     func(w core.Widget, v any) { w.(*RecordButton).Truncate = v.(TruncationMode) },
			},
			{
				Name: "Typography", Label: "Typography", Type: catalog.FieldEnum, Default: theme.UITextStyleButton,
				Options: typographyOptions,
				Get:     func(w core.Widget) any { return w.(*RecordButton).Typography },
				Set:     func(w core.Widget, v any) { w.(*RecordButton).Typography = v.(theme.UITextStyleVariant) },
			},
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: theme.ButtonIcon,
				Options: buttonVariantOptions,
				Get:     func(w core.Widget) any { return w.(*RecordButton).Variant },
				Set:     func(w core.Widget, v any) { w.(*RecordButton).SetVariant(v.(theme.ButtonVariant)) },
			},
			{
				Name: "Wrap", Label: "Wrap", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*RecordButton).Wrap },
				Set: func(w core.Widget, v any) { w.(*RecordButton).Wrap = v.(bool) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RecordButton).BorderColor },
				Set: func(w core.Widget, v any) {
					r := w.(*RecordButton)
					r.BorderColor = v.(theme.ColorValue)
					r.invalidateStyleCache()
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*RecordButton).BorderWidth },
				Set: func(w core.Widget, v any) {
					r := w.(*RecordButton)
					r.BorderWidth = v.(theme.DimValue)
					r.invalidateStyleCache()
				},
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*RecordButton).Elevation },
				Set: func(w core.Widget, v any) {
					r := w.(*RecordButton)
					r.Elevation = v.(theme.DimValue)
					r.invalidateStyleCache()
				},
			},
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RecordButton).Fill },
				Set: func(w core.Widget, v any) {
					r := w.(*RecordButton)
					r.Fill = v.(theme.ColorValue)
					r.invalidateStyleCache()
				},
			},
			{
				Name: "IconGap", Label: "Icon gap", Type: catalog.FieldInt, Default: 8,
				Doc: "Overrides the gap between the leading icon and the text; the constructor default is the 8dp grid step.",
				Get: func(w core.Widget) any { return w.(*RecordButton).IconGap },
				Set: func(w core.Widget, v any) { r := w.(*RecordButton); r.IconGap = v.(int); r.Repaint() },
			},
			{
				Name: "IconSize", Label: "Icon size", Type: catalog.FieldInt, Default: 0,
				Doc: "Overrides the rendered glyph size of an icon button in pixels; zero falls back to the variant's density-derived size.",
				Get: func(w core.Widget) any { return w.(*RecordButton).IconSize },
				Set: func(w core.Widget, v any) { w.(*RecordButton).SetIconSize(v.(int)) },
			},
			{
				Name: "IconTint", Label: "Icon tint", Type: catalog.FieldBool, Default: true,
				Doc: "Recolors the icon to the button's resolved text color instead of painting its raw white mask.",
				Get: func(w core.Widget) any { return w.(*RecordButton).IconTint },
				Set: func(w core.Widget, v any) { r := w.(*RecordButton); r.IconTint = v.(bool); r.Repaint() },
			},
			{
				Name: "SuppressTabIndicator", Label: "Suppress tab indicator", Type: catalog.FieldBool, Default: false,
				Doc: "With Variant Tab and a checked button, skips the self-painted 3dp Primary underline.",
				Get: func(w core.Widget) any { return w.(*RecordButton).SuppressTabIndicator },
				Set: func(w core.Widget, v any) { r := w.(*RecordButton); r.SuppressTabIndicator = v.(bool); r.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RecordButton).TextColor },
				Set: func(w core.Widget, v any) {
					r := w.(*RecordButton)
					r.TextColor = v.(theme.ColorValue)
					r.invalidateStyleCache()
				},
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "RecordButton",
		Name:            "Default",
		Summary:         "Circular press-and-hold microphone button; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
