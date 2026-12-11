// Package ruleeditorshots provides RuleEditor shot factories: the four
// densities (Collapsed / Inline / Panel / Full) over one shared schema,
// plus the unset (blank leaf) and invalid (unknown ref) states from the
// Anatomy's state row.
package ruleeditorshots

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/predicate"
)

// Shot describes one RuleEditor state. Make returns the configured
// widget as a core.Widget.
type Shot struct {
	Name string
	W, H int
	Make func() core.Widget
	Desc string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

func schema() predicate.Schema {
	return predicate.SliceSchema([]predicate.Field{
		{Ref: "ticket.status", Label: "Status", Kind: predicate.KindChoice, Options: []predicate.Option{{Value: "open", Label: "Open"}, {Value: "review", Label: "Review"}}},
		{Ref: "amount", Label: "Amount", Kind: predicate.KindNumber},
		{Ref: "title", Label: "Title", Kind: predicate.KindText},
	})
}

func twoLeaves() predicate.Node {
	return predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"},
		{Op: predicate.OpGt, Ref: "amount", Val: "1000"},
	}}
}

// All returns every RuleEditor shot in stable order: densities first,
// then the unset and invalid states. Each shot applies its density
// variant after construction — the designed-surface path — so the shots
// exercise the variant→descendant machinery, not just code defaults.
func All() []Shot {
	variant := func(ed *inputs.RuleEditor, name string) *inputs.RuleEditor {
		// Shots are fixtures, not persisted designs: a variant problem
		// must fail the shot loudly, never render half-styled.
		if err := catalog.ApplyVariant(ed, "RuleEditor", name); err != nil {
			panic("ruleeditorshots: ApplyVariant RuleEditor/" + name + ": " + err.Error())
		}
		return ed
	}
	return []Shot{
		{
			Name: "ruleeditor-collapsed", W: 560, H: 380,
			Desc: "Collapsed density: one DescribeAs statement line.",
			Make: func() core.Widget {
				return variant(inputs.NewRuleEditor("re", schema(), twoLeaves()).SetVariant(inputs.RuleCollapsed), "Collapsed")
			},
		},
		{
			Name: "ruleeditor-inline", W: 560, H: 380,
			Desc: "Inline density: single leaf, no rail, no combinator.",
			Make: func() core.Widget {
				return variant(inputs.NewRuleEditor("re", schema(), predicate.Node{Op: predicate.OpEq, Ref: "ticket.status", Val: "open"}).SetVariant(inputs.RuleInline), "Inline")
			},
		},
		{
			Name: "ruleeditor-panel", W: 560, H: 380,
			Desc: "Panel density: rail and All/Any/None combinator over two conditions.",
			Make: func() core.Widget {
				return variant(inputs.NewRuleEditor("re", schema(), twoLeaves()), "Panel")
			},
		},
		{
			Name: "ruleeditor-full", W: 560, H: 380,
			Desc: "Full density: grips, message field, group adders.",
			Make: func() core.Widget {
				n := twoLeaves()
				n.Args[0].Msg = "must be triaged"
				ed := inputs.NewRuleEditor("re", schema(), n).SetVariant(inputs.RuleFull)
				ed.SetAllowMsg(true)
				return variant(ed, "Full")
			},
		},
		{
			Name: "ruleeditor-unset", W: 560, H: 380,
			Desc: "Unset state: blank leaf awaiting a field pick.",
			Make: func() core.Widget {
				return variant(inputs.NewRuleEditor("re", schema(), predicate.Node{Op: predicate.OpEq}), "Panel")
			},
		},
		{
			Name: "ruleeditor-invalid", W: 560, H: 380,
			Desc: "Invalid state: unknown ref with no schema match.",
			Make: func() core.Widget {
				return variant(inputs.NewRuleEditor("re", schema(), predicate.Node{Op: predicate.OpEq, Ref: "ticket.ownr", Val: "x"}), "Panel")
			},
		},
	}
}
