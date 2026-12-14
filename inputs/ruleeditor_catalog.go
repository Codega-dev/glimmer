package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// Register RuleEditor and its four density variants. Variants, not
// separate widgets: Collapsed / Inline / Panel / Full.
func init() {
	catalog.Register(catalog.Widget{
		Name:        "RuleEditor",
		Summary:     "Chip-sentence predicate editor with All/Any/None groups. One widget, four densities.",
		Category:    "inputs",
		Constructor: "NewRuleEditor",
		Qualifier:   "inputs",
		Signals:     []catalog.SignalEntry{{Name: "Changed", ParamType: "predicate.Node"}},
		New: func(id string) core.Widget {
			return NewRuleEditor(id, nil, predicate.Node{Op: predicate.OpEq})
		},
		Fields: []catalog.FieldSpec{
			{
				Name: "Density", Label: "Density", Type: catalog.FieldString, Default: "Panel",
				Get: func(w core.Widget) any { return w.(*RuleEditor).densityName() },
				Set: func(w core.Widget, v any) { w.(*RuleEditor).setDensityName(v.(string)) },
			},
			{
				Name: "PredicateText", Label: "Rule", Type: catalog.FieldString, Default: "",
				Doc: "The rule as canonical predicate text; text that does not parse seeds a blank rule.",
				Get: func(w core.Widget) any { return w.(*RuleEditor).PredicateText() },
				Set: func(w core.Widget, v any) { w.(*RuleEditor).SetPredicateText(v.(string)) },
			},
			{
				Name: "SchemaName", Label: "Schema", Type: catalog.FieldString, Default: "",
				Doc: "Name of a registered predicate schema (predicate.RegisterSchema) the rule's fields come from.",
				Get: func(w core.Widget) any { return w.(*RuleEditor).SchemaName() },
				Set: func(w core.Widget, v any) { w.(*RuleEditor).SetSchemaName(v.(string)) },
			},
		},
		// ChildRoles mirrors the StyleRoles leafCell/headerCell tag (see
		// RuleEditor doc): the roles a variant's Descendants list may
		// name. Conditional roles (rule-message needs allowMsg) are
		// listed anyway — an unmatched role skips silently.
		ChildRoles: []catalog.ChildRole{
			{Name: "rule-field", Summary: "Field picker chip in each leaf."},
			{Name: "rule-operator", Summary: "Operator picker chip in each leaf."},
			{Name: "rule-value", Summary: "Value editor chip in each leaf (combo, text, or number)."},
			{Name: "rule-message", Summary: "Denial-message box (Full density with allowMsg)."},
			{Name: "rule-adder", Summary: "Add actions: the bar above the rows (a ButtonGroup) and the Inline + (an icon-only Button)."},
			{Name: "rule-combinator", Summary: "All/Any/None switch on group headers."},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "IndentMult", Label: "Nesting indent", Type: catalog.FieldFloat, Default: 3.0,
				Doc: "Per-level nesting indent in Space units, wired to the rule tree.",
				Get: func(w core.Widget) any { return w.(*RuleEditor).IndentMult },
				Set: func(w core.Widget, v any) {
					if f, ok := v.(float64); ok {
						ed := w.(*RuleEditor)
						ed.IndentMult = f
						ed.refresh()
					}
				},
			},
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RuleEditor).Fill },
				Set: func(w core.Widget, v any) { x := w.(*RuleEditor); x.Fill = v.(theme.ColorValue); x.Repaint() },
			},
			{
				Name: "ChipFill", Label: "Chip fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RuleEditor).ChipFill },
				Set: func(w core.Widget, v any) { x := w.(*RuleEditor); x.ChipFill = v.(theme.ColorValue); x.Repaint() },
			},
			{
				Name: "ChipBorder", Label: "Chip border", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RuleEditor).ChipBorder },
				Set: func(w core.Widget, v any) { x := w.(*RuleEditor); x.ChipBorder = v.(theme.ColorValue); x.Repaint() },
			},
			{
				Name: "RailColor", Label: "Rail color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RuleEditor).RailColor },
				Set: func(w core.Widget, v any) { x := w.(*RuleEditor); x.RailColor = v.(theme.ColorValue); x.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*RuleEditor).TextColor },
				Set: func(w core.Widget, v any) { x := w.(*RuleEditor); x.TextColor = v.(theme.ColorValue); x.Repaint() },
			},
			{
				Name: "MutedColor", Label: "Muted color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Tone of secondary text such as messages and the otherwise row.",
				Get: func(w core.Widget) any { return w.(*RuleEditor).MutedColor },
				Set: func(w core.Widget, v any) { x := w.(*RuleEditor); x.MutedColor = v.(theme.ColorValue); x.Repaint() },
			},
			{
				Name: "GapMult", Label: "Gap (units)", Type: catalog.FieldFloat, Default: float64(theme.GapUnitTight),
				Doc: "Space between rows and the grip-to-content inset, in grid units.",
				Get: func(w core.Widget) any { return w.(*RuleEditor).GapMult },
				Set: func(w core.Widget, v any) { x := w.(*RuleEditor); x.GapMult = v.(float64); x.Repaint() },
			},
		},
	})
	for _, v := range []catalog.Variant{
		{Base: "RuleEditor", Name: "Collapsed", Summary: "One-line DescribeAs reading with chevron."},
		{Base: "RuleEditor", Name: "Inline", Summary: "Single leaf, no rail, no combinator."},
		{Base: "RuleEditor", Name: "Panel", Summary: "Rail and combinator once 2+ conditions."},
		{
			Base: "RuleEditor", Name: "Full", Summary: "Grips, messages, group adders.",
			// The mockup look, as data: outlined Small chips, a boxed
			// message, a Small Text adder bar, a Small combinator. Roles
			// are the ones leafCell/headerCell tag (see RuleEditor doc);
			// editing these overrides re-skins every Full editor on
			// the next ApplyVariant, no code touched.
			Descendants: []catalog.DescendantRule{
				{Role: "rule-field", Base: "ComboBox", Overrides: []catalog.FieldOverride{
					{Field: "Variant", Value: theme.TextInputOutlined},
				}},
				{Role: "rule-operator", Base: "ComboBox", Overrides: []catalog.FieldOverride{
					{Field: "Variant", Value: theme.TextInputOutlined},
				}},
				{Role: "rule-value", Base: "ComboBox", Overrides: []catalog.FieldOverride{
					{Field: "Variant", Value: theme.TextInputOutlined},
				}},
				{Role: "rule-value", Base: "TextInput", Overrides: []catalog.FieldOverride{
					{Field: "Variant", Value: theme.TextInputOutlined},
					{Field: "Size", Value: theme.TextInputSizeSmall},
				}},
				{Role: "rule-value", Base: "NumberInput", Overrides: []catalog.FieldOverride{
					{Field: "Variant", Value: theme.TextInputOutlined},
					{Field: "Size", Value: theme.TextInputSizeSmall},
				}},
				{Role: "rule-message", Base: "TextInput", Overrides: []catalog.FieldOverride{
					{Field: "Variant", Value: theme.TextInputOutlined},
					{Field: "Size", Value: theme.TextInputSizeSmall},
				}},
				{Role: "rule-adder", Base: "ButtonGroup", Overrides: []catalog.FieldOverride{
					{Field: "Size", Value: theme.ButtonSizeSmall},
				}},
				{Role: "rule-combinator", Base: "ButtonGroup", Overrides: []catalog.FieldOverride{
					{Field: "Size", Value: theme.ButtonSizeSmall},
				}},
			},
		},
	} {
		catalog.RegisterBuiltinVariant(v)
	}
}
