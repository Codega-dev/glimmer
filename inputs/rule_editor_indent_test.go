package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// TestRuleEditor_IndentMultSeatsRowsAndAdders pins the indent wiring: in a
// Full-density editor with a nested group, the nested header's cell X minus
// the root header's cell X is exactly one indent step. The add actions sit
// in a bar above the rows, right-aligned like the Tree's own Add row.
func TestRuleEditor_IndentMultSeatsRowsAndAdders(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "auth"},
		{Op: predicate.OpOr, Args: []predicate.Node{
			{Op: predicate.OpGt, Ref: "amount", Val: "3"},
			{Op: predicate.OpEq, Ref: "title", Val: "other"},
		}},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	drawForTest(ed, 800)
	tt := ruleTreeOf(ed)
	if tt == nil {
		t.Fatal("no rule tree")
	}
	rootX, nestedX := -1, -1
	for _, node := range tt.visible {
		kind, _ := node.Record[ruleRowKindKey].(string)
		if kind != "ruleGroup" {
			continue
		}
		x := tt.cellFor(node, 0).Bounds().X
		if isRoot, _ := node.Record[ruleRowRootKey].(bool); isRoot {
			rootX = x
		} else if nestedX < 0 {
			nestedX = x
		}
	}
	if rootX < 0 || nestedX < 0 {
		t.Fatalf("want root and nested headers, got rootX=%d nestedX=%d", rootX, nestedX)
	}
	if want := theme.Active().Tokens.Space(ed.IndentMult); nestedX-rootX != want {
		t.Errorf("nested indent = %d, want Space(IndentMult) = %d", nestedX-rootX, want)
	}
	// The add actions sit above the rows, flush with the editor's right edge.
	add := findPanelButton(ed, "Add condition")
	grp := findPanelButton(ed, "Add group")
	if add == nil || grp == nil {
		t.Fatal("want Add condition and Add group actions")
	}
	if add.Bounds().Bottom() > tt.Bounds().Y {
		t.Errorf("Add condition bottom %d is below the rows' top %d, want the bar above them", add.Bounds().Bottom(), tt.Bounds().Y)
	}
	if got, want := grp.Bounds().Right(), ed.Bounds().Right(); got != want {
		t.Errorf("last action's right edge = %d, want the editor's right edge %d", got, want)
	}
	if add.Bounds().X >= grp.Bounds().X {
		t.Errorf("Add condition (x=%d) should precede Add group (x=%d)", add.Bounds().X, grp.Bounds().X)
	}
}
