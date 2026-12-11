package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// leafConds returns each leaf row's Condition in visible order.
func leafConds(tt *Tree) []*Condition {
	var out []*Condition
	for _, node := range tt.visible {
		kind, _ := node.Record[ruleRowKindKey].(string)
		if kind != "ruleLeaf" {
			continue
		}
		for _, ch := range tt.cellFor(node, 0).Children() {
			if c, ok := ch.(*Condition); ok {
				out = append(out, c)
			}
		}
	}
	return out
}

// TestRuleEditor_RowPitchIsChipPlusGap pins the row pitch: a row hosting a
// valid leaf's chip sits exactly chip height + the editor's gap from the
// next, and a leaf with a visible validation caption grows by the caption.
func TestRuleEditor_RowPitchIsChipPlusGap(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "auth"},
		{Op: predicate.OpOr, Args: []predicate.Node{
			{Op: predicate.OpGt, Ref: "amount", Val: "3"},
			{Op: predicate.OpEq, Ref: "nope", Val: "x"},
		}},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	drawForTest(ed, 800)
	tt := ruleTreeOf(ed)
	if tt == nil {
		t.Fatal("no rule tree")
	}
	conds := leafConds(tt)
	if len(conds) != 3 {
		t.Fatalf("want 3 leaf conditions, got %d", len(conds))
	}
	if conds[2].Problem() == ConditionOK {
		t.Fatal("the unknown-field leaf must be invalid so its caption shows")
	}
	if !conds[2].caption.Base().IsVisible() {
		t.Fatal("the invalid leaf's caption must be visible")
	}
	chipH := conds[0].shell.Measure(render.Constraints{}).H
	gap := theme.Active().Tokens.Space(ed.GapMult)
	// Header rows host the All/Any/None combinator — a Small Segmented
	// ButtonGroup, taller than a chip — so the pitch out of a header row is
	// the group's height plus the gap.
	comboH := -1
	var findCombo func(w core.Widget)
	findCombo = func(w core.Widget) {
		if comboH >= 0 {
			return
		}
		if g, ok := w.(*ButtonGroup); ok && g.StyleRole == ruleRoleCombinator {
			comboH = g.Measure(render.Constraints{}).H
			return
		}
		for _, ch := range w.Children() {
			findCombo(ch)
		}
	}
	findCombo(ed)
	if comboH < 0 {
		t.Fatal("no combinator group found")
	}
	t.Logf("row box heights, condition natural heights and floors:")
	for i, node := range tt.visible {
		cell := tt.cellFor(node, 0)
		t.Logf("row %d: rowBoxH=%d boxNat=%v boxMin=%v", i, tt.rowBoxH(node),
			cell.Measure(render.Constraints{MaxW: 4096}).H, cell.Base().Hints.Min.H)
	}
	// Valid rows sit at chip height + the editor's gap.
	if got, want := tt.rowHOf(1), chipH+gap; got != want {
		t.Errorf("valid leaf row = %d, want chip %d + gap %d", got, chipH, gap)
	}
	for i := 0; i+1 < len(tt.visible)-1; i++ {
		want := chipH + gap
		if kind, _ := tt.visible[i].Record[ruleRowKindKey].(string); kind == "ruleGroup" {
			want = comboH + gap
		}
		if got := tt.rowYOf(i+1) - tt.rowYOf(i); got != want {
			t.Errorf("pitch at row %d = %d, want %d", i, got, want)
		}
	}
	// The invalid leaf's row grows by exactly what the caption adds to
	// the Condition.
	condValidH := conds[0].Measure(render.Constraints{}).H
	condInvalidH := conds[2].Measure(render.Constraints{}).H
	if got, want := tt.rowHOf(4)-tt.rowHOf(1), condInvalidH-condValidH; got != want {
		t.Errorf("caption growth = %d, want condition growth %d", got, want)
	}
}
