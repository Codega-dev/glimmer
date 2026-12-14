package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	cf := comboFields(func(w core.Widget) *ComboBox { return w.(*FontPicker).ComboBox }, NewFontPicker("").ComboBox)
	catalog.Register(catalog.Widget{
		Name:         "FontPicker",
		Summary:      "Font-family selector with live typeface previews. Self-contained over the three bundled families; SetQuerySource swaps in a catalog-backed QuerySource for full Google-Fonts search.",
		Category:     "inputs",
		Constructor:  "NewFontPicker",
		Qualifier:    "inputs",
		DisplayTypes: []string{"string"},
		Signals:      []catalog.SignalEntry{{Name: "Changed", ParamType: "string"}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "string",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "string",
		}},
		New: func(id string) core.Widget { return NewFontPicker(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Label", Label: "Label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*FontPicker).Label() },
				Set: func(w core.Widget, v any) { w.(*FontPicker).SetLabel(v.(string)) },
			},
			{
				Name: "Placeholder", Label: "Placeholder", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*FontPicker).Placeholder() },
				Set: func(w core.Widget, v any) { w.(*FontPicker).SetPlaceholder(v.(string)) },
			},
			cf["Selected"],
		},
		Features: []catalog.FieldSpec{
			{
				Name: "FreeSolo", Label: "Allow custom name", Type: catalog.FieldBool, Default: false,
				Doc: "Accept a typed family name that isn't in the offered list (e.g. a Google font you'll wire up yourself).",
				// FontPicker is a ComboBox; "allow custom name" is the editable
				// FreeSolo variant vs the list-only Autocomplete variant.
				Get: func(w core.Widget) any { return w.(*FontPicker).ComboVariant() == ComboFreeSolo },
				Set: func(w core.Widget, v any) {
					if v.(bool) {
						w.(*FontPicker).SetComboVariant(ComboFreeSolo)
					} else {
						w.(*FontPicker).SetComboVariant(ComboAutocomplete)
					}
				},
			},
			cf["Multiple"],
			cf["Clearable"],
			cf["SortOptions"],
			cf["ChipDisplay"],
			cf["CreateNew"],
			cf["OpenAbove"],
		},
		Style: []catalog.FieldSpec{
			cf["MinWidth"],
			cf["RowHeight"],
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FontPicker",
		Name:            "Default",
		Summary:         "Font-family field with live typeface previews; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
