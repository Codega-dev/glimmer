package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Button",
		Summary:     "M3 button with Filled / Outlined / Elevated / Text / Icon variants.",
		Category:    "inputs",
		Constructor: "NewButton",
		Qualifier:   "inputs",
		Signals:     []catalog.SignalEntry{{Name: "Clicked"}},
		New:         func(id string) core.Widget { return NewButton(id, "") },
		// A record field can drive the button label (SetText promotes from the
		// embedded Label).
		Inputs: []catalog.BindInput{{
			Field: "text", Type: "string", Setter: "SetText", Property: "Text",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetText", ParamTypes: []string{"string"}, Doc: "Replaces the button's label text."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Button).Text },
				Set: func(w core.Widget, v any) { w.(*Button).Text = v.(string) },
			},
			{
				// Named for the promoted Label.IconName / Label.EndIconName fields (not the
				// SetStartIcon / SetEndIcon setters) so gowrite emits them as plain field
				// assignments that round-trip — the same shape as Chip.Icon.
				Name: "IconName", Label: "Start icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*Button).Label.IconName },
				Set: func(w core.Widget, v any) { w.(*Button).SetStartIcon(v.(string)) },
			},
			{
				Name: "EndIconName", Label: "End icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*Button).Label.EndIconName },
				Set: func(w core.Widget, v any) { w.(*Button).SetEndIcon(v.(string)) },
			},
			{
				Name: "Tooltip", Label: "Tooltip", Type: catalog.FieldString, Default: "",
				Doc: "Hover text; set it on every icon-only button.",
				Get: func(w core.Widget) any { return w.(*Button).Tooltip },
				Set: func(w core.Widget, v any) { w.(*Button).SetTooltip(v.(string)) },
			},
			{
				Name: "Checked", Label: "Selected", Type: catalog.FieldBool, Default: false,
				Doc: "The checked state of a checkable button.",
				Get: func(w core.Widget) any { return w.(*Button).Checked() },
				Set: func(w core.Widget, v any) { w.(*Button).SetChecked(v.(bool)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: theme.ButtonText,
				Options: buttonVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Button).Variant },
				// Route through SetVariant (not a bare assign) so applying a variant —
				// e.g. the built-in "Icon"/"Nav" via ApplyVariant's FieldOverride — runs
				// the icon-above layout + icon-button sizing, not just the fill swap.
				Set: func(w core.Widget, v any) { w.(*Button).SetVariant(v.(theme.ButtonVariant)) },
			},
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum,
				Default: theme.ButtonSizeMedium,
				Options: buttonSizeOptions,
				Get:     func(w core.Widget) any { return w.(*Button).Size },
				// Route through SetSize (not a bare assign): it re-floors
				// Hints.Min to the density's height, without which Small
				// buttons keep the 40dp Medium floor and never shrink.
				Set: func(w core.Widget, v any) { w.(*Button).SetSize(v.(theme.ButtonSize)) },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Button).Enabled },
				Set: func(w core.Widget, v any) { w.(*Button).Enabled = v.(bool) },
			},
			{
				Name: "Checkable", Label: "Checkable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).Checkable },
				Set: func(w core.Widget, v any) { w.(*Button).Checkable = v.(bool) },
			},
			{
				Name: "FullWidth", Label: "Full width", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).FullWidth },
				Set: func(w core.Widget, v any) { w.(*Button).SetFullWidth(v.(bool)) },
			},
			{
				// Stacks the icon above the label (the Material 3 nav-destination
				// layout). With Checkable, the checked state paints a
				// SecondaryContainer indicator pill behind the icon — i.e. a
				// standalone nav-rail destination.
				Name: "IconAbove", Label: "Icon above", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).Label.IconAbove },
				Set: func(w core.Widget, v any) { w.(*Button).Label.IconAbove = v.(bool); w.(*Button).Repaint() },
			},
			{
				Name: "Loading", Label: "Loading", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).Loading },
				Set: func(w core.Widget, v any) { w.(*Button).SetLoading(v.(bool)) },
			},
			{
				Name: "Align", Label: "Alignment", Type: catalog.FieldEnum, Default: TextAlignCenter,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*Button).Align },
				Set:     func(w core.Widget, v any) { w.(*Button).Align = v.(TextAlign) },
			},
			{
				Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: false,
				Doc: "Enables in-place editing: double-click the label to edit its text.",
				Get: func(w core.Widget) any { return w.(*Button).Editable },
				Set: func(w core.Widget, v any) { w.(*Button).SetEditable(v.(bool)) },
			},
			{
				Name: "Flat", Label: "Flat", Type: catalog.FieldBool, Default: false,
				Doc: "Icon-button flat treatment: hover/press shift the icon tint only — no state-layer rect, no focus ring.",
				Get: func(w core.Widget) any { return w.(*Button).Flat },
				Set: func(w core.Widget, v any) { w.(*Button).SetFlat(v.(bool)) },
			},
			{
				Name: "Truncate", Label: "Truncation", Type: catalog.FieldEnum, Default: TruncateEllipsis,
				Options: truncationOptions,
				Get:     func(w core.Widget) any { return w.(*Button).Truncate },
				Set:     func(w core.Widget, v any) { w.(*Button).Truncate = v.(TruncationMode) },
			},
			{
				Name: "Typography", Label: "Typography", Type: catalog.FieldEnum, Default: theme.UITextStyleButton,
				Options: typographyOptions,
				Get:     func(w core.Widget) any { return w.(*Button).Typography },
				Set:     func(w core.Widget, v any) { w.(*Button).Typography = v.(theme.UITextStyleVariant) },
			},
			{
				Name: "Wrap", Label: "Wrap", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Button).Wrap },
				Set: func(w core.Widget, v any) { w.(*Button).Wrap = v.(bool) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Button).effFill() },
				Set: func(w core.Widget, v any) { b := w.(*Button); b.Fill = v.(theme.ColorValue); b.invalidateStyleCache() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Button).effText() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.TextColor = v.(theme.ColorValue)
					b.invalidateStyleCache()
				},
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Button).effBorderColor() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.BorderColor = v.(theme.ColorValue)
					b.invalidateStyleCache()
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Button).effBorderWidth() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.BorderWidth = v.(theme.DimValue)
					b.invalidateStyleCache()
				},
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Button).effElevation() },
				Set: func(w core.Widget, v any) {
					b := w.(*Button)
					b.Elevation = v.(theme.DimValue)
					b.invalidateStyleCache()
				},
			},
			{
				Name: "IconGap", Label: "Icon gap", Type: catalog.FieldInt, Default: 8,
				Doc: "Overrides the gap between the leading icon and the text; the constructor default is the 8dp grid step.",
				Get: func(w core.Widget) any { return w.(*Button).IconGap },
				Set: func(w core.Widget, v any) { b := w.(*Button); b.IconGap = v.(int); b.Repaint() },
			},
			{
				Name: "IconSize", Label: "Icon size", Type: catalog.FieldInt, Default: 0,
				Doc: "Overrides the rendered glyph size of an icon button in pixels; zero falls back to the variant's density-derived size.",
				Get: func(w core.Widget) any { return w.(*Button).IconSize },
				Set: func(w core.Widget, v any) { w.(*Button).SetIconSize(v.(int)) },
			},
			{
				Name: "IconTint", Label: "Icon tint", Type: catalog.FieldBool, Default: false,
				Doc: "Recolors the icon to the button's resolved text color instead of painting its raw white mask.",
				Get: func(w core.Widget) any { return w.(*Button).IconTint },
				Set: func(w core.Widget, v any) { b := w.(*Button); b.IconTint = v.(bool); b.Repaint() },
			},
			{
				Name: "SuppressTabIndicator", Label: "Suppress tab indicator", Type: catalog.FieldBool, Default: false,
				Doc: "With Variant Tab and a checked button, skips the self-painted 3dp Primary underline.",
				Get: func(w core.Widget) any { return w.(*Button).SuppressTabIndicator },
				Set: func(w core.Widget, v any) { b := w.(*Button); b.SuppressTabIndicator = v.(bool); b.Repaint() },
			},
		},
	})
	registerButtonVariants()
}

// registerButtonVariants registers Button's built-in variants. Called from the
// init above, right after the base registers — base and variants in one init,
// so registration never depends on file-name order.

func registerButtonVariants() {
	// Button migrated to the unified style-field model: its variants are enum
	// variants (the "Variant" FieldSpec selects the derived appearance), not theme
	// style-base variants. Nav additionally flips IconAbove (the Material 3 nav-rail
	// icon-above layout) — a variant covers style AND structure.
	for _, bv := range []struct {
		name    string
		value   theme.ButtonVariant
		summary string
	}{
		{"Filled", theme.ButtonFilled, "Highest emphasis: the one primary action of a region. At most one per container."},
		{"Outlined", theme.ButtonOutlined, "Medium emphasis: the alternative that matters beside a primary."},
		{"Elevated", theme.ButtonElevated, "Raised tonal surface: a button that floats over content."},
		{"Text", theme.ButtonText, "Lowest emphasis and the default: secondary actions, dismissals, labelled row actions."},
		{"Tab", theme.ButtonTab, "Rectangular tab-strip button."},
		{"Icon", theme.ButtonIcon, "Icon-only action for toolbars, headers and repeated rows when the glyph is universally recognised. Always set Tooltip."},
		{"Nav", theme.ButtonNav, "Navigation-rail cell (icon above label)."},
		{"Close", theme.ButtonClose, "Dense dismiss affordance (tab close, row remove)."},
	} {
		// SetVariant (driven by this "Variant" override) already applies the Nav
		// icon-above layout and the Icon/Close-button sizing, so no extra
		// structural override is needed.
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:           "Button",
			Name:           bv.name,
			Summary:        bv.summary,
			FieldOverrides: []catalog.FieldOverride{{Field: "Variant", Value: bv.value}},
		})
	}
}
