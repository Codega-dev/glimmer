package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	sharedFields, sharedFeatures := FieldSpecs(
		func(w core.Widget) *TextInput { return w.(*TextInput) },
		func(w core.Widget) { w.(*TextInput).Repaint() },
	)
	shared := map[string]catalog.FieldSpec{}
	for _, f := range append(append([]catalog.FieldSpec{}, sharedFields...), sharedFeatures...) {
		shared[f.Name] = f
	}
	catalog.Register(catalog.Widget{
		Name:         "TextInput",
		Summary:      "Single- or multi-line text input with Filled / Outlined variants.",
		Category:     "inputs",
		Constructor:  "NewTextInput",
		Qualifier:    "inputs",
		DisplayTypes: []string{"string"},
		Signals: []catalog.SignalEntry{
			{Name: "Changed", ParamType: "string"},
			{Name: "Submitted"},
		},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "string",
			Accessor: "Text", Subscribe: "SubscribeChanged", EventArg: "string",
		}},
		// A record field populates the input's text — the editable half of a
		// record-scoped detail form (Label covers the read-only half).
		Inputs: []catalog.BindInput{{
			Field: "text", Type: "string", Setter: "SetText", Property: "Text",
		}},
		New: func(id string) core.Widget { return NewTextInput(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Text", Label: "Text", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*TextInput).Text() },
				Set: func(w core.Widget, v any) { w.(*TextInput).SetText(v.(string)) },
			},
			{
				Name: "Placeholder", Label: "Placeholder", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*TextInput).Placeholder() },
				Set: func(w core.Widget, v any) { w.(*TextInput).SetPlaceholder(v.(string)) },
			},
			shared["Label"],
			shared["HelperText"],
			{
				Name: "LeadingIcon", Label: "Leading icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*TextInput).LeadingIcon() },
				Set: func(w core.Widget, v any) { w.(*TextInput).SetLeadingIcon(v.(string)) },
			},
			{
				Name: "TrailingIcon", Label: "Trailing icon", Type: catalog.FieldIcon, Default: "",
				Get: func(w core.Widget) any { return w.(*TextInput).TrailingIcon() },
				Set: func(w core.Widget, v any) { w.(*TextInput).SetTrailingIcon(v.(string)) },
			},
			shared["ErrorText"],
		},
		Features: []catalog.FieldSpec{
			shared["Variant"],
			{
				Name: "Align", Label: "Text align", Type: catalog.FieldEnum, Default: TextAlignLeft,
				Options: textAlignOptions,
				Get:     func(w core.Widget) any { return w.(*TextInput).Align },
				Set:     func(w core.Widget, v any) { w.(*TextInput).Align = v.(TextAlign) },
			},
			shared["Size"],
			{
				Name: "Type", Label: "Input type", Type: catalog.FieldEnum,
				Default: theme.TextInputTypeText,
				Options: textInputTypeOptions,
				Get:     func(w core.Widget) any { return w.(*TextInput).Type },
				Set:     func(w core.Widget, v any) { w.(*TextInput).SetType(v.(theme.TextInputType)) },
			},
			{
				Name: "RevealToggle", Label: "Reveal toggle", Type: catalog.FieldBool, Default: false,
				Doc: "On a Password field, show an eye button that peeks at the text. Hidden while the field is empty. Pinned by the Password variant.",
				Get: func(w core.Widget) any { return w.(*TextInput).RevealToggle },
				Set: func(w core.Widget, v any) { w.(*TextInput).SetRevealToggle(v.(bool)) },
			},
			{
				Name: "Multiline", Label: "Multiline", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TextInput).Multiline },
				Set: func(w core.Widget, v any) { w.(*TextInput).Multiline = v.(bool) },
			},
			shared["Enabled"],
			shared["Required"],
			shared["ValidationMessage"],
			shared["ValidateOn"],
			shared["Error"],
			shared["ReadOnly"],
			{
				Name: "MaxLength", Label: "Max length", Type: catalog.FieldInt, Default: 0,
				Doc: "Rejects typing that would pass this many characters; 0 is unbounded.",
				Get: func(w core.Widget) any { return w.(*TextInput).MaxLength },
				Set: func(w core.Widget, v any) { t := w.(*TextInput); t.MaxLength = v.(int); t.Repaint() },
			},
			{
				Name: "ShowCounter", Label: "Show counter", Type: catalog.FieldBool, Default: false,
				Doc: "Shows the typed length over MaxLength beneath the field; needs MaxLength above 0.",
				Get: func(w core.Widget) any { return w.(*TextInput).ShowCounter },
				Set: func(w core.Widget, v any) { t := w.(*TextInput); t.ShowCounter = v.(bool); t.Repaint() },
			},
			{
				Name: "MinRows", Label: "Min rows", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*TextInput).MinRows },
				Set: func(w core.Widget, v any) { w.(*TextInput).MinRows = v.(int) },
			},
			{
				Name: "MaxRows", Label: "Max rows", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*TextInput).MaxRows },
				Set: func(w core.Widget, v any) { w.(*TextInput).MaxRows = v.(int) },
			},
			{
				Name: "Columns", Label: "Columns", Type: catalog.FieldInt, Default: 0,
				Doc: "Natural width in characters; 0 uses the default width.",
				Get: func(w core.Widget) any { return w.(*TextInput).Columns },
				Set: func(w core.Widget, v any) { x := w.(*TextInput); x.Columns = v.(int); x.Repaint() },
			},
			{
				Name: "SubmitOnEnter", Label: "Submit on Enter", Type: catalog.FieldBool, Default: false,
				Doc: "Multiline: Enter submits and Shift+Enter inserts a newline.",
				Get: func(w core.Widget) any { return w.(*TextInput).SubmitOnEnter },
				Set: func(w core.Widget, v any) { x := w.(*TextInput); x.SubmitOnEnter = v.(bool); x.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TextInput).effFill() },
				Set: func(w core.Widget, v any) { t := w.(*TextInput); t.Fill = v.(theme.ColorValue); t.chromeStyle = nil },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TextInput).effText() },
				Set: func(w core.Widget, v any) {
					t := w.(*TextInput)
					t.TextColor = v.(theme.ColorValue)
					t.chromeStyle = nil
				},
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*TextInput).effBorderColor() },
				Set: func(w core.Widget, v any) {
					t := w.(*TextInput)
					t.BorderColor = v.(theme.ColorValue)
					t.chromeStyle = nil
				},
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*TextInput).effBorderWidth() },
				Set: func(w core.Widget, v any) {
					t := w.(*TextInput)
					t.BorderWidth = v.(theme.DimValue)
					t.chromeStyle = nil
				},
			},
			{
				Name: "ContentInsetX", Label: "Content inset X", Type: catalog.FieldInt, Default: 0,
				Doc: "Extra horizontal text inset in pixels, on top of the variant padding.",
				Get: func(w core.Widget) any { return w.(*TextInput).ContentInsetX },
				Set: func(w core.Widget, v any) { x := w.(*TextInput); x.SetContentInsetX(v.(int)); x.Repaint() },
			},
			{
				Name: "FloatLabel", Label: "Float label", Type: catalog.FieldBool, Default: false,
				Doc: "Keeps the label floated into the outline whatever the value.",
				Get: func(w core.Widget) any { return w.(*TextInput).FloatLabel },
				Set: func(w core.Widget, v any) { x := w.(*TextInput); x.FloatLabel = v.(bool); x.Repaint() },
			},
			{
				Name: "SquareCorners", Label: "Square corners", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*TextInput).SquareCorners },
				Set: func(w core.Widget, v any) { x := w.(*TextInput); x.SquareCorners = v.(bool); x.Repaint() },
			},
			{
				Name: "StartAdornmentFlush", Label: "Start adornment flush", Type: catalog.FieldBool, Default: false,
				Doc: "Butts the text against the start adornment with no gap.",
				Get: func(w core.Widget) any { return w.(*TextInput).StartAdornmentFlush },
				Set: func(w core.Widget, v any) { x := w.(*TextInput); x.StartAdornmentFlush = v.(bool); x.Repaint() },
			},
			{
				Name: "EndAdornmentFlush", Label: "End adornment flush", Type: catalog.FieldBool, Default: false,
				Doc: "Puts the end adornment flush with the right outline at full height.",
				Get: func(w core.Widget) any { return w.(*TextInput).EndAdornmentFlush },
				Set: func(w core.Widget, v any) { x := w.(*TextInput); x.EndAdornmentFlush = v.(bool); x.Repaint() },
			},
		},
	})
	registerTextInputVariants()
}

// registerTextInputVariants registers TextInput's built-in variants: the
// shared field face set and the Password shape. Called from the init above,
// right after the base registers — base and variants in one init, so
// registration never depends on file-name order.
func registerTextInputVariants() {
	catalog.RegisterEnumVariants("TextInput", "Variant", textInputVariantPairs())
	// Password is a shape, not a look (the CheckboxTask ruling): it pins the
	// Features fields Type and RevealToggle because a password field is a
	// masked entry with a peek toggle. Multiline is hidden along with Type
	// since a password is never multiline.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "TextInput",
		Name:    "Password",
		Summary: "Password field: text masked as bullets with a trailing eye toggle that reveals it. Pins Type and RevealToggle because it names a shape (a secret-entry field), not a look.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Type", Value: theme.TextInputTypePassword},
			{Field: "RevealToggle", Value: true},
		},
		InspectorFields: []string{"Text", "Placeholder", "Label", "LeadingIcon", "HelperText", "ErrorText", "Variant", "Size", "Enabled", "Required", "Error"},
	})
}
