// Package conditionshots provides Condition shot factories: one leaf per
// value-editor shape (choice, number, set, text, date, flag, presence) plus
// the unset and invalid states from the rule-editor design's Anatomy board.
package conditionshots

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one Condition state.
type Shot struct {
	Name string
	W, H int
	Make func() core.Widget
	Desc string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

func schema() predicate.Schema {
	return predicate.SliceSchema{
		{Ref: "ticket.status", Label: "Status", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "open", Label: "Open"}, {Value: "review", Label: "Review"}}},
		{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
		{Ref: "title", Label: "Title", Kind: predicate.KindText},
		{Ref: "due", Label: "Due", Kind: predicate.KindDate},
		{Ref: "deadline", Label: "Deadline", Kind: predicate.KindDate},
		{Ref: "state.selected", Label: "Selected", Kind: predicate.KindFlag},
	}
}

func shot(name, desc string, n predicate.Node) Shot {
	return Shot{Name: name, W: 440, H: 64, Desc: desc, Make: func() core.Widget {
		return inputs.NewCondition("cond", schema(), n)
	}}
}

// variantShot applies a named catalog variant after construction — the
// designed-surface path — so the shot exercises the registered overrides, not
// code defaults.
func variantShot(name, variant, desc string, n predicate.Node) Shot {
	return Shot{Name: name, W: 440, H: 64, Desc: desc, Make: func() core.Widget {
		c := inputs.NewCondition("cond", schema(), n)
		if err := catalog.ApplyVariant(c, "Condition", variant); err != nil {
			panic("conditionshots: ApplyVariant Condition/" + variant + ": " + err.Error())
		}
		return c
	}}
}

// rowConditionsTable is the per-row half of field conditions: overdue rows
// filled ErrorContainer, open rows' text in Primary, closed rows hidden by
// RowVisible — three fields, one condition each, evaluated per row.
func rowConditionsTable() core.Widget {
	tt := inputs.NewTable("tickets")
	tt.SetColumns([]inputs.TreeColumn{{Title: "Ticket", Field: "ticket"}, {Title: "Status", Field: "status"}, {Title: "Amount", Field: "amount"}})
	rows := []inputs.Row{
		{Key: "a", Label: "AUTH-14", Record: map[string]any{"ticket": "AUTH-14", "status": "overdue", "amount": "1,240"}},
		{Key: "b", Label: "PAY-07", Record: map[string]any{"ticket": "PAY-07", "status": "open", "amount": "320"}},
		{Key: "c", Label: "API-22", Record: map[string]any{"ticket": "API-22", "status": "review", "amount": "2,900"}},
		{Key: "d", Label: "DOC-03", Record: map[string]any{"ticket": "DOC-03", "status": "closed", "amount": "80"}},
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{Items: rows, Key: func(r inputs.Row) inputs.RowKey { return r.Key }, Row: func(r inputs.Row) inputs.Row { return r }})
	is := func(v string) string { return predicate.Node{Op: predicate.OpEq, Ref: "status", Val: v}.Canonical() }
	tt.SetRowConditionals("RowFill", []catalog.Conditional{{When: is("overdue"), Value: theme.TokenColor(theme.ColorErrorContainer).String()}})
	tt.SetRowConditionals("RowTextColor", []catalog.Conditional{{When: is("open"), Value: theme.TokenColor(theme.ColorPrimary).String()}})
	tt.SetRowConditionals("RowVisible", []catalog.Conditional{{When: is("closed"), Value: "false"}})
	return tt
}

// All returns every Condition shot in stable order.
func All() []Shot {
	return []Shot{
		shot("condition-choice", "Choice field, is: closed autocomplete value.",
			predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"}),
		shot("condition-number", "Number field, >: NumberInput value.",
			predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "1000"}),
		shot("condition-set", "Choice field, is any of: chips from the closed list.",
			predicate.Node{Op: predicate.OpIn, Ref: "ticket.status", Val: []string{"open", "review"}}),
		shot("condition-text", "Text field, contains: plain text value.",
			predicate.Node{Op: predicate.OpContains, Ref: "title", Val: "auth"}),
		shot("condition-date", "Date field, before: the registered bare DateField.",
			predicate.Node{Op: predicate.OpBefore, Ref: "due", Val: "2026-10-02"}),
		shot("condition-field", "Date field, before: another date field as the value (ValRef).",
			predicate.Node{Op: predicate.OpBefore, Ref: "due", ValRef: "deadline"}),
		shot("condition-flag", "Flag field: value folded into the operator (is on), no value segment.",
			predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"}),
		shot("condition-isset", "is set: no value segment.",
			predicate.Node{Op: predicate.OpNotEmpty, Ref: "title"}),
		shot("condition-unset", "Unpicked: dashed shell, only the field segment.",
			predicate.Node{}),
		shot("condition-invalid-field", "Unknown ref: field segment in error, Error outline, caption.",
			predicate.Node{Op: predicate.OpNotEmpty, Ref: "ticket.ownr"}),
		shot("condition-invalid-value", "Number that isn't: value segment in error, caption.",
			predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "lots"}),
		variantShot("condition-filled", "Filled", "Filled variant: tonal fill, no outline.",
			predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"}),
		variantShot("condition-outlined-small", "Outlined Small", "Outlined Small: shorter shell, tighter segments.",
			predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "1000"}),
		variantShot("condition-filled-small", "Filled Small", "Filled Small: tonal, shorter, tighter.",
			predicate.Node{Op: predicate.OpGt, Ref: "amount", Val: "1000"}),
		variantShot("condition-filled-unset", "Filled", "Filled while unpicked: the dashed prompt outline still shows.",
			predicate.Node{}),
		{Name: "condition-row-conditions", W: 440, H: 200, Make: rowConditionsTable,
			Desc: "Per-row field conditions on a table: overdue filled, open text in Primary, closed hidden."},
	}
}
