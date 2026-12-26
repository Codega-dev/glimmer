package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	// The shared field specs write the trigger frame directly; syncInert then
	// follows an Enabled / ReadOnly edit (collapse, typing seam) exactly as
	// the Go setters do.
	sharedFields, sharedFeatures := FieldSpecs(
		func(w core.Widget) *TextInput { return w.(*ComboBox).input },
		func(w core.Widget) { w.(*ComboBox).syncInert() },
	)
	shared := map[string]catalog.FieldSpec{}
	for _, f := range append(append([]catalog.FieldSpec{}, sharedFields...), sharedFeatures...) {
		shared[f.Name] = f
	}
	cf := comboFields(func(w core.Widget) *ComboBox { return w.(*ComboBox) }, NewComboBox("", nil))
	// The style fields forward to the trigger TextInput's fields of the same
	// names: the trigger draws the frame, so an authored value draws.
	catalog.Register(catalog.Widget{
		Name:         "ComboBox",
		Summary:      "Dropdown selection list (read-only Select, or editable Autocomplete / free-solo via Variant).",
		Category:     "inputs",
		Constructor:  "NewComboBox",
		Qualifier:    "inputs",
		DataShape:    catalog.DataShapeOptions,
		DisplayTypes: []string{"string"},
		// Bindable value output (folded from the former Autocomplete): the
		// committed selection / typed value, read via Value() and subscribed via
		// SubscribeChanged(ComboChangeEvent).
		Signals: []catalog.SignalEntry{{Name: "Changed", ParamType: "ComboChangeEvent"}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "string",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "ComboChangeEvent",
		}},
		// A record field selects the option whose value matches (SetValue) —
		// the enum / foreign-key half of a record-scoped detail form.
		Inputs: []catalog.BindInput{{
			Field: "value", Type: "string", Setter: "SetValue", Property: "Value",
		}},
		New: func(id string) core.Widget { return NewComboBox(id, nil) },
		Example: func(w core.Widget) {
			cb := w.(*ComboBox)
			if len(cb.Options()) > 0 {
				return
			}
			cb.SetOptions([]string{"Option one", "Option two", "Option three"})
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Value", Label: "Value", Type: catalog.FieldString, Default: "",
				Doc: "Committed selection — the bindable value.",
				Get: func(w core.Widget) any { return w.(*ComboBox).Value() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SetValue(v.(string)) },
			},
			{
				Name: "Options", Label: "Options", Type: catalog.FieldString, Default: []string(nil),
				Get: func(w core.Widget) any { return w.(*ComboBox).Options() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SetOptions(v.([]string)) },
			},
			{
				Name: "OptionValues", Label: "Option values", Type: catalog.FieldString, Default: []string(nil),
				Doc: "Machine value of each option, in order; empty means each option's label is its value. Set after Options.",
				Get: func(w core.Widget) any { return w.(*ComboBox).OptionValues() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SetOptionValues(v.([]string)) },
			},
			shared["Label"],
			{
				Name: "Placeholder", Label: "Placeholder", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*ComboBox).Trigger().Placeholder() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).Trigger().SetPlaceholder(v.(string)) },
			},
			shared["HelperText"],
			shared["ErrorText"],
			cf["Selected"],
			cf["Values"],
		},
		Features: []catalog.FieldSpec{
			{
				Name: "ComboVariant", Label: "Mode", Type: catalog.FieldEnum, Default: ComboSelect,
				Doc:     "Select (pick from the list), Autocomplete (type to filter the list), or Free solo (type any value, on or off the list).",
				Options: comboVariantOptions,
				Get:     func(w core.Widget) any { return w.(*ComboBox).ComboVariant() },
				Set:     func(w core.Widget, v any) { w.(*ComboBox).SetComboVariant(v.(ComboVariant)) },
			},
			{
				Name: "Multiple", Label: "Multiple", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*ComboBox).Multiple },
				Set: func(w core.Widget, v any) { w.(*ComboBox).Multiple = v.(bool) },
			},
			{
				Name: "Clearable", Label: "Clearable", Type: catalog.FieldBool, Default: false,
				Doc: "Show a clear (x) button before the chevron when there's a selection. Defaults on for Autocomplete / Free solo, off for Select.",
				Get: func(w core.Widget) any { return w.(*ComboBox).Clearable },
				Set: func(w core.Widget, v any) { w.(*ComboBox).Clearable = v.(bool) },
			},
			{
				Name: "SortOptions", Label: "Sort options", Type: catalog.FieldBool, Default: true,
				Doc: "List the options alphabetically by label instead of in the order they were supplied. On by default; turn it off when the supplied order carries meaning (severity, workflow steps).",
				Get: func(w core.Widget) any { return w.(*ComboBox).SortOptions },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SortOptions = v.(bool) },
			},
			shared["Variant"],
			shared["Size"],
			shared["Required"],
			shared["ValidationMessage"],
			shared["ValidateOn"],
			shared["Error"],
			shared["Enabled"],
			shared["ReadOnly"],
			cf["ChipDisplay"],
			cf["CreateNew"],
			cf["OpenAbove"],
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*ComboBox).Fill() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SetFill(v.(theme.ColorValue)) },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*ComboBox).TextColor() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SetTextColor(v.(theme.ColorValue)) },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*ComboBox).BorderColor() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SetBorderColor(v.(theme.ColorValue)) },
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*ComboBox).BorderWidth() },
				Set: func(w core.Widget, v any) { w.(*ComboBox).SetBorderWidth(v.(theme.DimValue)) },
			},
			cf["MinWidth"],
			cf["RowHeight"],
		},
	})
	registerComboBoxVariants()
}

// registerComboBoxVariants registers ComboBox's built-in variants: the shared
// field face set (ComboBox's "Variant" is the trigger text-field's style).
// Called from the init above, right after the base registers — base and
// variants in one init, so registration never depends on file-name order.
func registerComboBoxVariants() {
	// ComboBox's "Variant" is the trigger text-field's style.
	catalog.RegisterEnumVariants("ComboBox", "Variant", textInputVariantPairs())
}
