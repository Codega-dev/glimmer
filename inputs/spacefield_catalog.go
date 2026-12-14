package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	// The shared field specs write the rung combo's trigger (the visible
	// field): validation, label and helper state all live there. The sync
	// follows a chrome edit to the Custom NumberInput too, so the two fields
	// stay matched (Variant, Size, Enabled, ReadOnly).
	fields, features := FieldSpecs(
		func(w core.Widget) *TextInput { return w.(*SpaceField).combo.input },
		func(w core.Widget) { syncSpaceField(w.(*SpaceField)) },
	)
	// The Size entry reads and writes through the Size()/SetSize() pair, which
	// applies to both the rung ComboBox and the Custom NumberInput.
	for i, f := range features {
		if f.Name == "Size" {
			features[i].Get = func(w core.Widget) any { return w.(*SpaceField).Size() }
			features[i].Set = func(w core.Widget, v any) { w.(*SpaceField).SetSize(v.(theme.TextInputSize)) }
		}
	}
	catalog.Register(catalog.Widget{
		Name:         "SpaceField",
		Summary:      "Spacing input: a ComboBox of the theme's spacing rungs (×3 · 12dp) with a trailing Custom entry revealing a raw-pixel NumberInput. The host's spacing-property editor.",
		Category:     "inputs",
		Constructor:  "NewSpaceField",
		Qualifier:    "inputs",
		DisplayTypes: []string{"SpaceValue"},
		Signals:      []catalog.SignalEntry{{Name: "Changed", ParamType: "SpaceValue"}},
		Outputs: []catalog.BindOutput{{
			Field: "space", Type: "SpaceValue",
			Accessor: "SpaceValue", Subscribe: "SubscribeChanged", EventArg: "SpaceValue",
		}},
		New: func(id string) core.Widget { return NewSpaceField(id) },
		Fields: append(fields, catalog.FieldSpec{
			Name: "SpaceValue", Label: "Space value", Type: catalog.FieldString, Default: theme.UnitsSpace(3),
			Doc: "The picked spacing: a grid-unit multiple or raw pixels.",
			Get: func(w core.Widget) any { return w.(*SpaceField).SpaceValue() },
			Set: func(w core.Widget, v any) { w.(*SpaceField).SetSpaceValue(v.(theme.SpaceValue)) },
		}),
		Features: features,
	})
	// The shared field variant set (Outlined default, Filled, Bare), from the
	// init that registers the base so the order never depends on file names.
	catalog.RegisterEnumVariants("SpaceField", "Variant", FieldVariantPairs())
}

// syncSpaceField applies a chrome edit to both of the SpaceField's fields:
// the rung ComboBox and the Custom NumberInput keep the same variant, size,
// enabled and read-only state.
func syncSpaceField(f *SpaceField) {
	f.SetVariant(f.combo.Variant())
	f.SetSize(f.combo.Size())
	f.SetEnabled(f.combo.Enabled())
	f.SetReadOnly(f.combo.ReadOnly())
}
