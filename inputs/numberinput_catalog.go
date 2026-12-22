package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	// The shared field specs (Label, HelperText, ErrorText, Variant, Size,
	// Required, Error, Enabled, ReadOnly) write the embedded frame and then
	// re-run syncFrameState, so the derived range error and the steppers
	// follow a designer's edit exactly as they follow the Go setters.
	sharedFields, sharedFeatures := FieldSpecs(
		func(w core.Widget) *TextInput { return w.(*NumberInput).input },
		func(w core.Widget) { w.(*NumberInput).syncFrameState() },
	)
	shared := map[string]catalog.FieldSpec{}
	for _, f := range append(append([]catalog.FieldSpec{}, sharedFields...), sharedFeatures...) {
		shared[f.Name] = f
	}
	catalog.Register(catalog.Widget{
		Name:         "NumberInput",
		Summary:      "Numeric input with optional spinner controls.",
		Category:     "inputs",
		Constructor:  "NewNumberInput",
		Qualifier:    "inputs",
		DisplayTypes: []string{"int", "int64", "float64"},
		Signals:      []catalog.SignalEntry{{Name: "Changed", ParamType: "float64"}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "float64",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "float64",
		}},
		// A record field populates the numeric value — the numeric half of a
		// record-scoped detail form (TextInput covers text, Checkbox bool).
		Inputs: []catalog.BindInput{{
			Field: "value", Type: "float64", Setter: "SetValue", Property: "Value",
		}},
		New: func(id string) core.Widget { return NewNumberInput(id) },
		// Defaults MUST mirror NewNumberInput's constructor: the host's
		// per-variant field filter hides any field whose effective value differs
		// from the FieldSpec Default, so a mismatch would drop a field it should
		// show (e.g. Align defaults to Right, Step to 1, Digits to 3).
		Fields: []catalog.FieldSpec{
			shared["Label"],
			{
				Name: "Value", Label: "Value", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*NumberInput).Value() },
				Set: func(w core.Widget, v any) { w.(*NumberInput).SetValue(v.(float64)) },
			},
			{
				Name: "Placeholder", Label: "Placeholder", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*NumberInput).Placeholder() },
				Set: func(w core.Widget, v any) { w.(*NumberInput).SetPlaceholder(v.(string)) },
			},
			{
				// Prefix/Suffix are the unit adornments ("$", "s", "px"). A
				// unit label is per-instance content — like Label and
				// Placeholder — so these are Fields (data): bindable, and
				// never variant-pinnable (see TestNumberInputUnitsAreData).
				Name: "Prefix", Label: "Prefix", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*NumberInput).Prefix() },
				Set: func(w core.Widget, v any) { w.(*NumberInput).SetPrefix(v.(string)) },
			},
			{
				Name: "Suffix", Label: "Suffix", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*NumberInput).Suffix() },
				Set: func(w core.Widget, v any) { w.(*NumberInput).SetSuffix(v.(string)) },
			},
			shared["HelperText"],
			shared["ErrorText"],
		},
		Features: []catalog.FieldSpec{
			// The MUI variant of the embedded field's chrome. This is the
			// axis catalog variants enumerate (see registerNumberInputVariants),
			// so it mirrors TextInput / ComboBox; SpinnerStyle below is the
			// separate stepper-layout axis.
			shared["Variant"],
			shared["Size"],
			{
				Name: "SpinnerStyle", Label: "Stepper", Type: catalog.FieldEnum,
				Default: NumberInputPlain,
				Doc:     "Plain numeric field, flanking −/+ Spinner buttons, or +/- Adornment stacked inside the field's right edge (MUI NumberField).",
				Options: numberInputStyleOptions,
				Get:     func(w core.Widget) any { return w.(*NumberInput).SpinnerStyle },
				Set:     func(w core.Widget, v any) { w.(*NumberInput).SetSpinnerStyle(v.(NumberInputStyle)) },
			},
			{
				Name: "Min", Label: "Min", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*NumberInput).Min },
				Set: func(w core.Widget, v any) { w.(*NumberInput).SetRange(v.(float64), w.(*NumberInput).Max) },
			},
			{
				Name: "Max", Label: "Max", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*NumberInput).Max },
				Set: func(w core.Widget, v any) { w.(*NumberInput).SetRange(w.(*NumberInput).Min, v.(float64)) },
			},
			{
				Name: "Step", Label: "Step", Type: catalog.FieldFloat, Default: 1.0,
				Get: func(w core.Widget) any { return w.(*NumberInput).Step },
				Set: func(w core.Widget, v any) { w.(*NumberInput).Step = v.(float64) },
			},
			{
				Name: "Decimals", Label: "Decimals", Type: catalog.FieldInt, Default: -1,
				Doc: "Fractional digits shown; -1 renders the value as an integer.",
				Get: func(w core.Widget) any { return w.(*NumberInput).Decimals },
				Set: func(w core.Widget, v any) { n := w.(*NumberInput); n.Decimals = v.(int); n.SetValue(n.Value()) },
			},
			{
				Name: "Digits", Label: "Digits", Type: catalog.FieldInt, Default: 3,
				Doc: "Preferred digit capacity — sizes the field's intrinsic width.",
				Get: func(w core.Widget) any { return w.(*NumberInput).Digits },
				Set: func(w core.Widget, v any) { n := w.(*NumberInput); n.Digits = v.(int); n.Repaint() },
			},
			{
				Name: "Align", Label: "Text align", Type: catalog.FieldEnum, Default: TextAlignRight,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*NumberInput).Align() },
				Set:     func(w core.Widget, v any) { w.(*NumberInput).SetAlign(v.(TextAlign)) },
			},
			shared["Required"],
			shared["ValidationMessage"],
			shared["ValidateOn"],
			shared["Error"],
			shared["Enabled"],
			shared["ReadOnly"],
			{
				Name: "Currency", Label: "Currency", Type: catalog.FieldString, Default: "",
				Doc: "ISO 4217 code (USD, JPY) that sets the displayed precision; empty for none.",
				Get: func(w core.Widget) any { return w.(*NumberInput).Currency },
				Set: func(w core.Widget, v any) { x := w.(*NumberInput); x.Currency = v.(string); x.Repaint() },
			},
			{
				Name: "Grouping", Label: "Grouping", Type: catalog.FieldBool, Default: false,
				Doc: "Shows thousands separators in the displayed text.",
				Get: func(w core.Widget) any { return w.(*NumberInput).Grouping },
				Set: func(w core.Widget, v any) { x := w.(*NumberInput); x.Grouping = v.(bool); x.Repaint() },
			},
		},
	})
	registerNumberInputVariants()
}

// registerNumberInputVariants registers NumberInput's built-in variants: the
// shared field face set (its "Variant" is the embedded field's chrome, like
// ComboBox; the stepper layout is a separate SpinnerStyle field, not the
// variant axis). Called from the init above, right after the base registers —
// base and variants in one init, so registration never depends on file-name
// order.
func registerNumberInputVariants() {
	catalog.RegisterEnumVariants("NumberInput", "Variant", textInputVariantPairs())
}
