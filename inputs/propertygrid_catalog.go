package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "PropertyGrid",
		Summary:     "Name and value rows whose editor comes from each row's field type; rows nest, edits publish.",
		Category:    "inputs",
		Constructor: "NewPropertyGrid",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewPropertyGrid(id) },
		Signals: []catalog.SignalEntry{
			{Name: "Edited", ParamType: "PropertyEdited"},
			{Name: "Toggled", ParamType: "PropertyToggled"},
			{Name: "Action", ParamType: "PropertyActionEvent"},
			{Name: "Activated", ParamType: "PropertyActivated"},
		},
		Methods: []catalog.MethodEntry{
			{Name: "ExpandKey", ParamTypes: []string{"data.Key"}, Doc: "Expands the row with this key."},
		},
		Features: []catalog.FieldSpec{
			{Name: "Density", Label: "Density", Type: catalog.FieldEnum, Default: PropertyGridCompact,
				Options: []catalog.FieldOption{
					{Value: PropertyGridCompact, Label: "Compact"},
					{Value: PropertyGridStandard, Label: "Standard"},
				},
				Get: func(w core.Widget) any { return w.(*PropertyGrid).Density() },
				Set: func(w core.Widget, v any) { w.(*PropertyGrid).SetDensity(v.(PropertyGridDensity)) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "ValueWidthMult", Label: "Value width", Type: catalog.FieldFloat, Default: 32.0,
				Doc: "Value column width, as a spacing-grid multiple.",
				Get: func(w core.Widget) any { return w.(*PropertyGrid).ValueWidthMult },
				Set: func(w core.Widget, v any) { w.(*PropertyGrid).SetValueWidthMult(v.(float64)) }},
			{Name: "NameMinMult", Label: "Name minimum width", Type: catalog.FieldFloat, Default: 22.0,
				Doc: "Name column minimum width, as a spacing-grid multiple.",
				Get: func(w core.Widget) any { return w.(*PropertyGrid).NameMinMult },
				Set: func(w core.Widget, v any) { w.(*PropertyGrid).SetNameMinMult(v.(float64)) }},
		},
	})
	catalog.RegisterEnumVariants("PropertyGrid", "Density", []catalog.EnumVariant{
		{Name: "Compact", Value: PropertyGridCompact, Summary: "Dense rows and small editors (default): inspectors and side panels."},
		{Name: "Standard", Value: PropertyGridStandard, Summary: "Roomy rows for a settings page."},
	})
}
