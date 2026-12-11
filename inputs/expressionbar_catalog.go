package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
)

// Register ExpressionBar: the typed twin of the RuleEditor. The schema it
// completes against arrives from the host — SetSchema in code, or a data
// binding (DataShapeSchema) that emits it from a source's columns — so the
// host preview starts blank over a nil schema (completion offers
// nothing, anything parses field-blind).
func init() {
	catalog.Register(catalog.Widget{
		Name:        "ExpressionBar",
		Summary:     "Typed predicate with field completion — the keyboard twin of RuleEditor chips.",
		Category:    "inputs",
		Constructor: "NewExpressionBar",
		Qualifier:   "inputs",
		DataShape:   catalog.DataShapeSchema,
		Signals: []catalog.SignalEntry{{
			Name: "Changed", ParamType: "ExprChangeEvent",
			Fields: []catalog.SignalField{
				{Name: "Text", Type: "string"},
				{Name: "Complete", Type: "bool"},
			},
		}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "string",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "ExprChangeEvent",
		}},
		Inputs: []catalog.BindInput{{
			Field: "value", Type: "string", Setter: "SetValue", Property: "Value",
		}},
		New: func(id string) core.Widget {
			return NewExpressionBar(id, nil, predicate.Node{Op: predicate.OpEq})
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Value", Label: "Expression", Type: catalog.FieldString, Default: "",
				Doc: "The raw typed text — the bindable value, tails included. Never normalized.",
				Get: func(w core.Widget) any { return w.(*ExpressionBar).Value() },
				Set: func(w core.Widget, v any) { w.(*ExpressionBar).SetValue(v.(string)) },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ExpressionBar",
		Name:            "Default",
		Summary:         "Typed predicate line with field completion; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
