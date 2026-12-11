package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// TestRuleEditorDefaultGapIsTightAndOnGrid pins that the default gap is the
// named tight role and that the laid-out row gap and tree cell inset sit on
// the spacing grid.
func TestRuleEditorDefaultGapIsTightAndOnGrid(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re-gap", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "a"})
	if ed.GapMult != float64(theme.GapUnitTight) {
		t.Fatalf("GapMult = %v, want float64(theme.GapUnitTight) %v", ed.GapMult, float64(theme.GapUnitTight))
	}
	if got, want := theme.Active().Tokens.Space(ed.GapMult), theme.Active().Tokens.Space(float64(theme.GapUnitTight)); got != want {
		t.Fatalf("resolved gap = %d, want Space(GapUnitTight) %d", got, want)
	}
	gap := theme.Active().Tokens.Space(ed.GapMult)
	base := theme.Active().Tokens.SpacingBase
	if base == 0 {
		base = 4
	}
	if gap != base {
		t.Fatalf("resolved gap = %d, want base %d", gap, base)
	}
	if gap%base != 0 {
		t.Fatalf("resolved gap %d is not a whole multiple of base %d", gap, base)
	}
	vl, ok := ed.LayoutEngine().(*layout.VerticalLayout)
	if !ok {
		t.Fatalf("LayoutEngine is %T, want *layout.VerticalLayout", ed.LayoutEngine())
	}
	if vl.Spacing != gap {
		t.Fatalf("VerticalLayout Spacing = %d, want resolved gap %d", vl.Spacing, gap)
	}
	if ed.tree == nil {
		t.Fatal("rule tree is nil after constructor refresh")
	}
	if ed.tree.CellPad != gap {
		t.Fatalf("tree CellPad = %d, want resolved gap %d", ed.tree.CellPad, gap)
	}
}
