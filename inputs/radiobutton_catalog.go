package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	ol := optionListFields(func(w core.Widget) *SelectableList { return w.(*RadioButton).SelectableList }, NewRadioButton("", nil).SelectableList)
	catalog.Register(catalog.Widget{
		Name:        "RadioButton",
		Summary:     "Single-select radio group.",
		Category:    "inputs",
		Constructor: "NewRadioButton",
		Qualifier:   "inputs",
		// Card variant only: each option owns an "open" content container
		// (OptionContainer) that hosts dropped widgets — the host treats the
		// group as a managed container whose slots are those per-option
		// containers, like a TabView's pages.
		AcceptsChildren: true,
		Signals:         []catalog.SignalEntry{{Name: "Changed", ParamType: "RadioChangeEvent"}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "string",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "RadioChangeEvent",
		}},
		New: func(id string) core.Widget { return NewRadioButton(id, nil) },
		Starter: catalog.Starter{Fields: []catalog.FieldOverride{
			{Field: "Options", Value: []string{"Option one", "Option two", "Option three"}},
		}},
		Fields: []catalog.FieldSpec{
			{
				Name: "Options", Label: "Options", Type: catalog.FieldString, Default: []string(nil),
				Get: func(w core.Widget) any { return w.(*RadioButton).Options },
				Set: func(w core.Widget, v any) { w.(*RadioButton).Options = v.([]string) },
			},
			{
				Name: "Descriptions", Label: "Descriptions", Type: catalog.FieldString, Default: []string(nil),
				Get: func(w core.Widget) any { return w.(*RadioButton).Descriptions },
				Set: func(w core.Widget, v any) { w.(*RadioButton).Descriptions = v.([]string) },
			},
			{
				Name: "Trailing", Label: "Trailing", Type: catalog.FieldString, Default: []string(nil),
				Get: func(w core.Widget) any { return w.(*RadioButton).Trailing },
				Set: func(w core.Widget, v any) { w.(*RadioButton).Trailing = v.([]string) },
			},
			{
				Name: "Value", Label: "Selected", Type: catalog.FieldString, Default: "",
				Doc: "The selected option's text; a value that is not an option selects nothing. Bind after Options.",
				Get: func(w core.Widget) any { return w.(*RadioButton).Value() },
				Set: func(w core.Widget, v any) { w.(*RadioButton).SetValue(v.(string)) },
			},
			ol["OptionIcons"],
			ol["SelectedIndex"],
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: RadioRing,
				Options: radioVariantOptions,
				Get:     func(w core.Widget) any { return w.(*RadioButton).Variant() },
				Set:     func(w core.Widget, v any) { w.(*RadioButton).SetVariant(v.(RadioVariant)) },
			},
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum, Default: SelectableSizeMedium,
				Options: radioSizeOptions,
				Get:     func(w core.Widget) any { return w.(*RadioButton).Size },
				Set:     func(w core.Widget, v any) { w.(*RadioButton).Size = v.(SelectableSize) },
			},
			{
				Name: "Color", Label: "Color", Type: catalog.FieldEnum, Default: WidgetColorPrimary,
				Options: widgetColorOptions,
				Get:     func(w core.Widget) any { return w.(*RadioButton).Color },
				Set:     func(w core.Widget, v any) { w.(*RadioButton).Color = v.(WidgetColor) },
			},
			ol["Mode"],
			ol["Orientation"],
			ol["RequireSelection"],
			ol["ContentInsetX"],
			ol["Enabled"],
			ol["StrikeOnComplete"],
		},
		Style: []catalog.FieldSpec{
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RadioButton).effTextColor() },
				Set: func(w core.Widget, v any) { w.(*RadioButton).TextColor = v.(theme.ColorValue) },
			},
			ol["RowHeightMult"],
			ol["OptionSpacingMult"],
		},
	})
	registerRadioButtonVariants()
}

// registerRadioButtonVariants registers RadioButton's built-in variants. Called
// from the init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerRadioButtonVariants() {
	catalog.RegisterEnumVariants("RadioButton", "Variant", []catalog.EnumVariant{
		{Name: "Ring", Value: RadioRing, Summary: "Ring + dot rows (MUI radio group)."},
		{Name: "Card", Value: RadioCard, Summary: "Outlined radio-card tiles."},
	})
}
