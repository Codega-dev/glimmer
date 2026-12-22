package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// FieldVariantPairs is the one variant face set every field-like widget
// registers: Outlined (what a new field is), Filled, Bare. TextInput,
// ComboBox, NumberInput, ColorField, ChipInput and the date fields all pin
// these summaries through textInputVariantPairs, so the Variants tab reads
// the same everywhere.
func FieldVariantPairs() []catalog.EnumVariant {
	return []catalog.EnumVariant{
		{Name: "Outlined", Value: theme.TextInputOutlined, Summary: "Outlined box, the label in the notch (the default)."},
		{Name: "Filled", Value: theme.TextInputFilled, Summary: "Tinted fill with an underline, the label inside the fill."},
		{Name: "Bare", Value: theme.TextInputBare, Summary: "No decoration — inline editing."},
	}
}

// FieldSpecs returns the shared field specs one source of names, labels,
// docs and defaults for every field-like widget: Fields Label, HelperText,
// ErrorText and Features Variant, Size, Required, ValidationMessage, ValidateOn, Error, Enabled, ReadOnly,
// in that order. frame recovers the *TextInput behind a registered widget;
// Set calls the frame's setter, then sync(w) when non-nil. TextInput
// registers these now (gaining ReadOnly); fld-composites and fld-datetime
// register them for the other fields. Each widget keeps its other specs
// where they are.
func FieldSpecs(frame func(core.Widget) *TextInput, sync func(core.Widget)) (fields, features []catalog.FieldSpec) {
	after := func(w core.Widget) {
		if sync != nil {
			sync(w)
		}
	}
	fields = []catalog.FieldSpec{
		{
			Name: "Label", Label: "Label", Type: catalog.FieldString, Default: "",
			Get: func(w core.Widget) any { return frame(w).Label() },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetLabel(v.(string)); after(w) },
		},
		{
			Name: "HelperText", Label: "Helper text", Type: catalog.FieldString, Default: "",
			Get: func(w core.Widget) any { return frame(w).HelperText() },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetHelperText(v.(string)); after(w) },
		},
		{
			Name: "ErrorText", Label: "Error text", Type: catalog.FieldString, Default: "",
			Get: func(w core.Widget) any { return frame(w).ErrorText() },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetErrorText(v.(string)); after(w) },
		},
	}
	features = []catalog.FieldSpec{
		{
			Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
			Default: theme.TextInputOutlined,
			Options: textInputVariantOptions,
			Get:     func(w core.Widget) any { return frame(w).Variant() },
			Set:     func(w core.Widget, v any) { f := frame(w); f.SetVariant(v.(theme.TextInputVariant)); after(w) },
		},
		{
			Name: "Size", Label: "Size", Type: catalog.FieldEnum,
			Default: theme.TextInputSizeMedium,
			Options: textInputSizeOptions,
			Get:     func(w core.Widget) any { return frame(w).Size() },
			Set:     func(w core.Widget, v any) { f := frame(w); f.SetSize(v.(theme.TextInputSize)); after(w) },
		},
		{
			Name: "Required", Label: "Required", Type: catalog.FieldBool, Default: false,
			Get: func(w core.Widget) any { return frame(w).Required },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetRequired(v.(bool)); after(w) },
		},
		{
			Name: "ValidationMessage", Label: "Error message", Type: catalog.FieldString, Default: "",
			Doc: "Shown under the field when a check fails; empty uses the default message.",
			Get: func(w core.Widget) any { return frame(w).ValidationMessage() },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetValidationMessage(v.(string)); after(w) },
		},
		{
			Name: "ValidateOn", Label: "Validate on", Type: catalog.FieldEnum,
			Default: ValidateOnSave,
			Options: []catalog.FieldOption{
				{Value: ValidateOnSave, Label: "Save"},
				{Value: ValidateOnBlur, Label: "Blur and save"},
			},
			Get: func(w core.Widget) any { return frame(w).ValidateOn() },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetValidateOn(v.(ValidateTrigger)); after(w) },
		},
		{
			Name: "Error", Label: "Has error", Type: catalog.FieldBool, Default: false,
			Get: func(w core.Widget) any { return frame(w).Error() },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetError(v.(bool)); after(w) },
		},
		{
			Name: "Enabled", Label: "Enabled", Type: catalog.FieldBool, Default: true,
			Get: func(w core.Widget) any { return frame(w).Enabled },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetEnabled(v.(bool)); after(w) },
		},
		{
			Name: "ReadOnly", Label: "Read only", Type: catalog.FieldBool, Default: false,
			Doc: "No editing, value selectable, faint outline; distinct from Enabled.",
			Get: func(w core.Widget) any { return frame(w).ReadOnly },
			Set: func(w core.Widget, v any) { f := frame(w); f.SetReadOnly(v.(bool)); after(w) },
		},
	}
	return fields, features
}

// textInputVariantPairs is the shared TextInputVariant face set, used by both
// TextInput and ComboBox (whose trigger is a text field): the one set from
// FieldVariantPairs, so every field-like widget registers the identical set.
func textInputVariantPairs() []catalog.EnumVariant {
	return FieldVariantPairs()
}
