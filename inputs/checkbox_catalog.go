package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	ol := optionListFields(func(w core.Widget) *SelectableList { return w.(*Checkbox).SelectableList }, NewCheckbox("", nil).SelectableList)
	catalog.Register(catalog.Widget{
		Name:         "Checkbox",
		Summary:      "Multi-option checkbox group.",
		Category:     "inputs",
		Constructor:  "NewCheckbox",
		Qualifier:    "inputs",
		DisplayTypes: []string{"bool"},
		Signals:      []catalog.SignalEntry{{Name: "Changed", ParamType: "[]int"}},
		Outputs: []catalog.BindOutput{{
			Field: "checked", Type: "bool",
			Accessor: "Checked", Subscribe: "SubscribeChanged", EventArg: "[]int",
		}},
		New: func(id string) core.Widget { return NewCheckbox(id, nil) },
		Starter: catalog.Starter{Fields: []catalog.FieldOverride{
			{Field: "Options", Value: []string{"Option one", "Option two", "Option three"}},
		}},
		// A bool record field drives the first option's checked state.
		Inputs: []catalog.BindInput{{
			Field: "checked", Type: "bool", Setter: "SetChecked", Property: "Checked",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetChecked", ParamTypes: []string{"bool"}, Doc: "Checks or unchecks the first option."},
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Checked", Label: "Checked", Type: catalog.FieldBool, Default: false,
				Doc: "First option's checked state — the bindable checkedness.",
				Get: func(w core.Widget) any { return w.(*Checkbox).Checked() },
				Set: func(w core.Widget, v any) { w.(*Checkbox).SetChecked(v.(bool)) },
			},
			{
				Name: "Options", Label: "Options", Type: catalog.FieldString, Default: []string(nil),
				Get: func(w core.Widget) any { return w.(*Checkbox).Options },
				Set: func(w core.Widget, v any) { w.(*Checkbox).Options = v.([]string) },
			},
			ol["Descriptions"],
			ol["Trailing"],
			ol["OptionIcons"],
			ol["SelectedIndex"],
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Size", Label: "Size", Type: catalog.FieldEnum, Default: SelectableSizeMedium,
				Options: checkboxSizeOptions,
				Get:     func(w core.Widget) any { return w.(*Checkbox).Size },
				Set:     func(w core.Widget, v any) { w.(*Checkbox).Size = v.(SelectableSize) },
			},
			{
				Name: "Color", Label: "Color", Type: catalog.FieldEnum, Default: WidgetColorPrimary,
				Options: widgetColorOptions,
				Get:     func(w core.Widget) any { return w.(*Checkbox).Color },
				Set:     func(w core.Widget, v any) { w.(*Checkbox).Color = v.(WidgetColor) },
			},
			{
				Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Checkbox).Enabled },
				Set: func(w core.Widget, v any) { w.(*Checkbox).Enabled = v.(bool) },
			},
			{
				Name: "StrikeOnComplete", Label: "Strike when checked", Type: catalog.FieldBool, Default: false,
				Doc: "Render a checked option's label struck-through and dimmed (the completed-task treatment). Flipped by the CheckboxTask variant.",
				Get: func(w core.Widget) any { return w.(*Checkbox).StrikeOnComplete },
				Set: func(w core.Widget, v any) { w.(*Checkbox).SetStrikeOnComplete(v.(bool)) },
			},
			ol["Indicator"],
			ol["Mode"],
			ol["Orientation"],
			ol["RequireSelection"],
			ol["ContentInsetX"],
		},
		Style: []catalog.FieldSpec{
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Checkbox).effTextColor() },
				Set: func(w core.Widget, v any) { w.(*Checkbox).TextColor = v.(theme.ColorValue) },
			},
			ol["RowHeightMult"],
			ol["OptionSpacingMult"],
		},
	})
	registerCheckboxVariants()
}

// registerCheckboxVariants registers Checkbox's built-in variants. Called from
// the init above, right after the base registers — base and variants in one
// init, so registration never depends on file-name order.
func registerCheckboxVariants() {
	// Checkbox ships two built-ins so the property panel picker names both faces:
	// Checkbox is the standard face (no completed-task treatment — it pins
	// the constructor default, so a fresh drop reads as variant-pinned
	// rather than variant-less, like Alert/Info); CheckboxTask flips
	// StrikeOnComplete so a checked option's label reads as a completed task —
	// struck through and dimmed. The task behaviour lives only in the
	// variant, per the "variant covers style AND behavior" rule.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:           "Checkbox",
		Name:           "Checkbox",
		Summary:        "Standard checkbox: plain label, no completed-task treatment.",
		FieldOverrides: []catalog.FieldOverride{{Field: "StrikeOnComplete", Value: false}},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:           "Checkbox",
		Name:           "CheckboxTask",
		Summary:        "Task checkbox: checked labels render struck-through and dimmed.",
		FieldOverrides: []catalog.FieldOverride{{Field: "StrikeOnComplete", Value: true}},
	})
}
