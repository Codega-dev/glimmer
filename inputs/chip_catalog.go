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
}
