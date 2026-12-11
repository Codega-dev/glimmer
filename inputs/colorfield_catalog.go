package inputs

import (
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
		New:      func(id string) core.Widget { return NewColorField(id) },
		Fields:   fields,
		Features: features,
	})
	// The shared field variant set (Outlined default, Filled, Bare), from the
	// init that registers the base so the order never depends on file names.
	catalog.RegisterEnumVariants("ColorField", "Variant", FieldVariantPairs())
}
