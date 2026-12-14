package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

var conditionVariantOptions = []catalog.FieldOption{
	{Value: ConditionOutlined, Label: "Outlined"},
	{Value: ConditionFilled, Label: "Filled"},
}

// conditionMults is one size's geometry: shell height and per-segment inset,
// in Space units. Every named variant sets both, since ApplyVariant overlays
// rather than resets — switching from a Small variant back must restore them.
type conditionMults struct{ height, pad float64 }

var (
	conditionRegular = conditionMults{height: 7, pad: theme.InsetUnitSm}
	conditionSmall   = conditionMults{height: 6, pad: 1.5}
)

// Register Condition and its four built-in variants. The schema it edits
// against arrives from the host — SetSchema in code, or a data binding
// (DataShapeSchema) that emits it from a source's columns — so the host
// preview starts unpicked over a nil schema (any ref, typed).
func init() {
	catalog.Register(catalog.Widget{
		Name:        "Condition",
		Summary:     "One predicate comparison — field, operator, value — as a chip sentence.",
		Category:    "inputs",
		Constructor: "NewCondition",
		Qualifier:   "inputs",
		DataShape:   catalog.DataShapeSchema,
		Signals: []catalog.SignalEntry{{
			Name: "Changed", ParamType: "ConditionChangeEvent",
			Fields: []catalog.SignalField{
				{Name: "Value", Type: "string"},
				{Name: "Complete", Type: "bool"},
			},
		}},
		Outputs: []catalog.BindOutput{{
			Field: "value", Type: "string",
			Accessor: "Value", Subscribe: "SubscribeChanged", EventArg: "ConditionChangeEvent",
		}},
		Inputs: []catalog.BindInput{{
			Field: "value", Type: "string", Setter: "SetValue", Property: "Value",
		}},
		New: func(id string) core.Widget {
			return NewCondition(id, nil, predicate.Node{Op: predicate.OpEq})
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Value", Label: "Condition", Type: catalog.FieldString, Default: "",
				Doc: "The comparison as canonical predicate text — the bindable value. Empty until a field is picked.",
				Get: func(w core.Widget) any { return w.(*Condition).Value() },
				Set: func(w core.Widget, v any) { w.(*Condition).SetValue(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: ConditionOutlined,
				Doc:     "Outlined (hairline outline on the raised surface) or Filled (tonal fill, no outline).",
				Options: conditionVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Condition).Variant() },
				Set:     func(w core.Widget, v any) { w.(*Condition).SetVariant(v.(ConditionVariant)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Condition).effFill() },
				Set: func(w core.Widget, v any) { c := w.(*Condition); c.Fill = v.(theme.ColorValue); c.restyle() },
			},
			{
				Name: "BorderColor", Label: "Outline", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Setting it on a Filled condition adds an outline.",
				Get: func(w core.Widget) any { return w.(*Condition).effBorderColor() },
				Set: func(w core.Widget, v any) { c := w.(*Condition); c.BorderColor = v.(theme.ColorValue); c.restyle() },
			},
			{
				Name: "DividerColor", Label: "Dividers", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Condition).effDividerColor() },
				Set: func(w core.Widget, v any) { c := w.(*Condition); c.DividerColor = v.(theme.ColorValue); c.restyle() },
			},
			{
				Name: "HeightMult", Label: "Height", Type: catalog.FieldFloat, Default: conditionRegular.height,
				Get: func(w core.Widget) any { return w.(*Condition).HeightMult },
				Set: func(w core.Widget, v any) {
					if f, ok := v.(float64); ok {
						c := w.(*Condition)
						c.HeightMult = f
						c.restyle()
					}
				},
			},
			{
				Name: "PadMult", Label: "Segment padding", Type: catalog.FieldFloat, Default: conditionRegular.pad,
				Get: func(w core.Widget) any { return w.(*Condition).PadMult },
				Set: func(w core.Widget, v any) {
					if f, ok := v.(float64); ok {
						c := w.(*Condition)
						c.PadMult = f
						c.restyle()
					}
				},
			},
			{
				Name: "GlyphMult", Label: "Glyph size", Type: catalog.FieldFloat, Default: 3.0,
				Get: func(w core.Widget) any { return w.(*Condition).GlyphMult },
				Set: func(w core.Widget, v any) {
					if f, ok := v.(float64); ok {
						c := w.(*Condition)
						c.GlyphMult = f
						c.rebuild()
					}
				},
			},
			{
				Name: "SegmentRoles", Label: "Segment roles", Type: catalog.FieldString, Default: ConditionSegmentRoles{},
				Doc: "Style roles stamped on the field, operator and value segments.",
				Get: func(w core.Widget) any { return w.(*Condition).SegmentRoles },
				Set: func(w core.Widget, v any) { w.(*Condition).SetSegmentRoles(v.(ConditionSegmentRoles)) },
			},
		},
	})

	for _, v := range []struct {
		name, summary string
		look          ConditionVariant
		size          conditionMults
	}{
		{"Outlined", "Hairline outline on the raised surface — reads on any container.", ConditionOutlined, conditionRegular},
		{"Filled", "Tonal fill, no outline — quieter in a dense list of conditions.", ConditionFilled, conditionRegular},
		{"Outlined Small", "Outlined, shorter and tighter — for table cells and toolbars.", ConditionOutlined, conditionSmall},
		{"Filled Small", "Filled, shorter and tighter — for table cells and toolbars.", ConditionFilled, conditionSmall},
	} {
		catalog.RegisterBuiltinVariant(catalog.Variant{
			Base:    "Condition",
			Name:    v.name,
			Summary: v.summary,
			FieldOverrides: []catalog.FieldOverride{
				{Field: "Variant", Value: v.look},
				{Field: "HeightMult", Value: v.size.height},
				{Field: "PadMult", Value: v.size.pad},
			},
		})
	}
}
