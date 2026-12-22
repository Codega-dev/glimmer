package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:         "Chip",
		Summary:      "Compact pill label with optional icon and delete affordance. MUI Chip.",
		Category:     "inputs",
		Constructor:  "NewChip",
		Qualifier:    "inputs",
		DisplayTypes: []string{"string"},
		Signals: []catalog.SignalEntry{
			{Name: "Clicked"},
			{Name: "Deleted"},
		},
		New: func(id string) core.Widget { return NewChip(id, "Chip") },
		// A record field drives the chip's label (SetText promotes through the
		// embedded Button → Label). Common for status/tag cells.
		// A bool field drives a selectable chip's selected state; a click
		// toggles it before Clicked publishes, so a wire reads Checked().
		Inputs: []catalog.BindInput{
			{Field: "text", Type: "string", Setter: "SetText", Property: "Label"},
			{Field: "checked", Type: "bool", Setter: "SetChecked", Property: "Checked"},
		},
		Methods: []catalog.MethodEntry{
			{Name: "SetText", ParamTypes: []string{"string"}, Doc: "Replaces the chip's label text."},
			{Name: "SetChecked", ParamTypes: []string{"bool"}, Doc: "Selects or deselects a selectable chip."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Label", Label: "Label", Type: catalog.FieldString, Default: "Chip",
				Get: func(w core.Widget) any { return w.(*Chip).Button.Label.Text },
				Set: func(w core.Widget, v any) { w.(*Chip).Button.Label.Text = v.(string) },
			},
			{
				Name: "Icon", Label: "Icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*Chip).Icon },
				Set: func(w core.Widget, v any) { w.(*Chip).Icon = v.(string) },
			},
			{
				Name: "Checked", Label: "Selected", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Chip).Checked() },
				Set: func(w core.Widget, v any) { w.(*Chip).SetChecked(v.(bool)) },
			},
			{
				Name: "IconName", Label: "Start icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the leading edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*Chip).IconName },
				Set: func(w core.Widget, v any) { w.(*Chip).SetIconName(v.(string)) },
			},
			{
				Name: "EndIconName", Label: "End icon", Type: catalog.FieldIcon, Default: "",
				Doc: "Icon painted on the trailing edge, by semantic name.",
				Get: func(w core.Widget) any { return w.(*Chip).EndIconName },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.EndIconName = v.(string); c.Repaint() },
			},
			{
				Name: "Tooltip", Label: "Tooltip", Type: catalog.FieldString, Default: "",
				Doc: "Hover text; set it on every icon-only button.",
				Get: func(w core.Widget) any { return w.(*Chip).Tooltip },
				Set: func(w core.Widget, v any) { w.(*Chip).SetTooltip(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "ChipVariant", Label: "Variant", Type: catalog.FieldEnum, Default: ChipFilled,
				Options: chipVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).ChipVariant },
				Set:     func(w core.Widget, v any) { w.(*Chip).SetChipVariant(v.(ChipVariant)) },
			},
			{
				Name: "ChipSize", Label: "Size", Type: catalog.FieldEnum, Default: ChipSizeMedium,
				Options: chipSizeOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).ChipSize },
				Set:     func(w core.Widget, v any) { w.(*Chip).SetChipSize(v.(ChipSize)) },
			},
			{
				Name: "Color", Label: "Color", Type: catalog.FieldEnum, Default: WidgetColorDefault,
				Options: widgetColorOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).Color },
				Set:     func(w core.Widget, v any) { w.(*Chip).Color = v.(WidgetColor) },
			},
			{
				Name: "Slot", Label: "Palette slot", Type: catalog.FieldInt, Default: 0,
				Doc: "0-9: which palette hue a Label chip wears",
				Get: func(w core.Widget) any { return w.(*Chip).Slot },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.Slot = v.(int); c.RepaintSelf() },
			},
			{
				Name: "Clickable", Label: "Clickable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Chip).Clickable },
				Set: func(w core.Widget, v any) { w.(*Chip).Clickable = v.(bool) },
			},
			{
				Name: "Checkable", Label: "Selectable", Type: catalog.FieldBool, Default: false,
				Doc: "Clicking toggles the chip's selected state; a selected chip is filled with a leading check.",
				Get: func(w core.Widget) any { return w.(*Chip).Checkable },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.Checkable = v.(bool); c.Repaint() },
			},
			{
				Name: "Deletable", Label: "Deletable", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Chip).Deletable },
				Set: func(w core.Widget, v any) { w.(*Chip).Deletable = v.(bool) },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Chip).Enabled },
				Set: func(w core.Widget, v any) { w.(*Chip).SetEnabled(v.(bool)) },
			},
			{
				Name: "Align", Label: "Alignment", Type: catalog.FieldEnum, Default: TextAlignCenter,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).Align },
				Set:     func(w core.Widget, v any) { w.(*Chip).Align = v.(TextAlign) },
			},
			{
				Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: false,
				Doc: "Enables in-place editing: double-click the label to edit its text.",
				Get: func(w core.Widget) any { return w.(*Chip).Editable },
				Set: func(w core.Widget, v any) { w.(*Chip).SetEditable(v.(bool)) },
			},
			{
				Name: "Flat", Label: "Flat", Type: catalog.FieldBool, Default: false,
				Doc: "Icon-button flat treatment: hover/press shift the icon tint only — no state-layer rect, no focus ring.",
				Get: func(w core.Widget) any { return w.(*Chip).Flat },
				Set: func(w core.Widget, v any) { w.(*Chip).SetFlat(v.(bool)) },
			},
			{
				Name: "FullWidth", Label: "Full width", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Chip).FullWidth },
				Set: func(w core.Widget, v any) { w.(*Chip).SetFullWidth(v.(bool)) },
			},
			{
				Name: "IconAbove", Label: "Icon above", Type: catalog.FieldBool, Default: false,
				Doc: "Stacks the start icon above the text instead of beside it.",
				Get: func(w core.Widget) any { return w.(*Chip).IconAbove },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.IconAbove = v.(bool); c.Repaint() },
			},
			{
				Name: "Loading", Label: "Loading", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Chip).Loading },
				Set: func(w core.Widget, v any) { w.(*Chip).SetLoading(v.(bool)) },
			},
			{
				Name: "Size", Label: "Button size", Type: catalog.FieldEnum, Default: theme.ButtonSizeMedium,
				Options: buttonSizeOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).Size },
				Set:     func(w core.Widget, v any) { w.(*Chip).SetSize(v.(theme.ButtonSize)) },
			},
			{
				Name: "Truncate", Label: "Truncation", Type: catalog.FieldEnum, Default: TruncateEllipsis,
				Options: truncationOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).Truncate },
				Set:     func(w core.Widget, v any) { w.(*Chip).Truncate = v.(TruncationMode) },
			},
			{
				Name: "Typography", Label: "Typography", Type: catalog.FieldEnum, Default: theme.UITextStyleButton,
				Options: typographyOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).Typography },
				Set:     func(w core.Widget, v any) { w.(*Chip).Typography = v.(theme.UITextStyleVariant) },
			},
			{
				Name: "Variant", Label: "Button variant", Type: catalog.FieldEnum, Default: theme.ButtonText,
				Options: buttonVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Chip).Variant },
				Set:     func(w core.Widget, v any) { w.(*Chip).SetVariant(v.(theme.ButtonVariant)) },
			},
			{
				Name: "Wrap", Label: "Wrap", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Chip).Wrap },
				Set: func(w core.Widget, v any) { w.(*Chip).Wrap = v.(bool) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "HeightUnits", Label: "Height units", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Chip).HeightUnits },
				Set: func(w core.Widget, v any) { w.(*Chip).HeightUnits = v.(float64); w.(*Chip).Repaint() },
			},
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Chip).effFill() },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.Fill = v.(theme.ColorValue); c.RepaintSelf() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Chip).effTextColor() },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.TextColor = v.(theme.ColorValue); c.RepaintSelf() },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Chip).effBorderColor() },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.BorderColor = v.(theme.ColorValue); c.RepaintSelf() },
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Chip).BorderWidth },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.BorderWidth = v.(theme.DimValue); c.RepaintSelf() },
			},
			{
				Name: "Elevation", Label: "Elevation", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Chip).Elevation },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.Elevation = v.(theme.DimValue); c.RepaintSelf() },
			},
			{
				Name: "IconGap", Label: "Icon gap", Type: catalog.FieldInt, Default: 8,
				Doc: "Overrides the gap between the leading icon and the text; the constructor default is the 8dp grid step.",
				Get: func(w core.Widget) any { return w.(*Chip).IconGap },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.IconGap = v.(int); c.Repaint() },
			},
			{
				Name: "IconSize", Label: "Icon size", Type: catalog.FieldInt, Default: 0,
				Doc: "Overrides the rendered glyph size of an icon button in pixels; zero falls back to the variant's density-derived size.",
				Get: func(w core.Widget) any { return w.(*Chip).IconSize },
				Set: func(w core.Widget, v any) { w.(*Chip).SetIconSize(v.(int)) },
			},
			{
				Name: "IconTint", Label: "Icon tint", Type: catalog.FieldBool, Default: false,
				Doc: "Recolors the icon to the button's resolved text color instead of painting its raw white mask.",
				Get: func(w core.Widget) any { return w.(*Chip).IconTint },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.IconTint = v.(bool); c.Repaint() },
			},
			{
				Name: "SuppressTabIndicator", Label: "Suppress tab indicator", Type: catalog.FieldBool, Default: false,
				Doc: "With Variant Tab and a checked button, skips the self-painted 3dp Primary underline.",
				Get: func(w core.Widget) any { return w.(*Chip).SuppressTabIndicator },
				Set: func(w core.Widget, v any) { c := w.(*Chip); c.SuppressTabIndicator = v.(bool); c.Repaint() },
			},
		},
	})
	// Filter is the Material 3 filter chip: an Outlined, Clickable, Checkable
	// chip, outlined at rest and filled with a leading check once selected.
	// Registered here, after its base, so the base resolves (see contributing
	// "init order").
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Chip",
		Name:    "Filter",
		Summary: "Selectable filter chip: outlined at rest, filled with a leading check when selected (Material 3 filter chip).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "ChipVariant", Value: ChipOutlined},
			{Field: "Checkable", Value: true},
			{Field: "Clickable", Value: true},
		},
		InspectorFields: []string{"Label", "Icon", "Checked", "Color", "ChipSize"},
	})
	registerChipVariants()
}

// registerChipVariants registers Chip's built-in variants. Called from the
// init above, right after the base registers (its Filter variant already is);
// base and variants in one init, so registration never depends on file-name
// order.
func registerChipVariants() {
	catalog.RegisterEnumVariants("Chip", "ChipVariant", []catalog.EnumVariant{
		{Name: "Filled", Value: ChipFilled, Summary: "Solid filled pill (MUI filled chip)."},
		{Name: "Outlined", Value: ChipOutlined, Summary: "Border-only, transparent fill."},
		{Name: "Soft", Value: ChipSoft, Summary: "Pale status fill with dark ink: the status chip for tables."},
	})

	// Label is a tag: it pins the variant and narrows the inspector to what a
	// tag is authored from (its text, palette slot and size; Color is ignored).
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Chip",
		Name:            "Label",
		Summary:         "A tag: one palette hue, pale fill, dark ink. Set the slot.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "ChipVariant", Value: ChipLabel}},
		InspectorFields: []string{"Label", "Slot", "ChipSize"},
	})
}
