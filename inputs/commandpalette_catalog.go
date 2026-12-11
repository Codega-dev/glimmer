package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "CommandPalette",
		Summary:     "Filter-as-you-type command picker: filter field over card rows, arrows + enter + escape.",
		Category:    "inputs",
		Constructor: "NewCommandPalette",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "Picked", ParamType: "string"},
			{Name: "Dismissed"},
		},
		Methods: []catalog.MethodEntry{
			{Name: "Pick", Doc: "Publishes the highlighted item's id."},
			{Name: "Dismiss", Doc: "Publishes the dismiss signal."},
		},
		New: func(id string) core.Widget { return NewCommandPalette(id) },
		Fields: []catalog.FieldSpec{
			{Name: "Filter", Label: "Filter", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*CommandPalette).filter.Text() },
				Set: func(w core.Widget, v any) { w.(*CommandPalette).SetFilter(v.(string)) }},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "CommandPalette",
		Name:            "Default",
		Summary:         "Filter field over a list of command cards; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
