package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "FilterEditor",
		Summary:     "Operator + value editor for one column filter: an operator picker beside (Inline) or above (Stacked) a value field. Hosts set the column's operators and values with SetOperands.",
		Category:    "inputs",
		Constructor: "NewFilterEditor",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewFilterEditor(id, nil, nil, ColumnFilter{}) },
		Features: []catalog.FieldSpec{
			{
				Name:    "Variant",
				Label:   "Variant",
				Type:    catalog.FieldEnum,
				Default: FilterEditorStacked,
				Options: []catalog.FieldOption{
					{Value: FilterEditorStacked, Label: "Stacked"},
					{Value: FilterEditorInline, Label: "Inline"},
				},
				Get: func(w core.Widget) any { return w.(*FilterEditor).Variant() },
				Set: func(w core.Widget, v any) { w.(*FilterEditor).SetVariant(v.(FilterEditorLayout)) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FilterEditor",
		Name:            "Stacked",
		Summary:         "Operator set as a radio list with the value field beneath it.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: FilterEditorStacked}},
		InspectorFields: []string{},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "FilterEditor",
		Name:            "Inline",
		Summary:         "Operator as a compact dropdown beside the value field.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: FilterEditorInline}},
		InspectorFields: []string{},
	})
}
