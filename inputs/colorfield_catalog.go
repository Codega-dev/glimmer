package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	// The shared field specs: one name, label and default for the field state
	// every field-like widget carries. They write the inner frame directly.
	fields, features := FieldSpecs(
		func(w core.Widget) *TextInput { return w.(*ColorField).input },
		func(w core.Widget) { w.(*ColorField).syncFrameState() },
	)
	catalog.Register(catalog.Widget{
		Name:         "ColorField",
		Summary:      "Click-to-pick colour input: a leading swatch + hex value in an M3 text field that opens the colour picker dialog. The framework's color.RGBA property editor.",
		Category:     "inputs",
		Constructor:  "NewColorField",
		Qualifier:    "inputs",
		DisplayTypes: []string{"color.RGBA"},
		Signals:      []catalog.SignalEntry{{Name: "Changed", ParamType: "color.RGBA"}},
		Outputs: []catalog.BindOutput{{
			Field: "rgba", Type: "color.RGBA",
			Accessor: "Color", Subscribe: "SubscribeChanged", EventArg: "color.RGBA",
		}},
		New: func(id string) core.Widget { return NewColorField(id) },
		Fields: append(fields, catalog.FieldSpec{
			Name: "Color", Label: "Color", Type: catalog.FieldString, Default: initialPickerColor(),
			Doc: "The picked colour as a literal color.RGBA; setting it clears a token binding.",
			Get: func(w core.Widget) any { return w.(*ColorField).Color() },
			Set: func(w core.Widget, v any) { w.(*ColorField).SetColor(v.(color.RGBA)) },
		}),
		Features: append(features, catalog.FieldSpec{
			Name: "ShowAlpha", Label: "Show alpha", Type: catalog.FieldBool, Default: true,
			Doc: "The picker dialog offers an alpha track.",
			Get: func(w core.Widget) any { return w.(*ColorField).ShowAlpha },
			Set: func(w core.Widget, v any) { w.(*ColorField).ShowAlpha = v.(bool) },
		}),
	})
	// The shared field variant set (Outlined default, Filled, Bare), from the
	// init that registers the base so the order never depends on file names.
	catalog.RegisterEnumVariants("ColorField", "Variant", FieldVariantPairs())
}
