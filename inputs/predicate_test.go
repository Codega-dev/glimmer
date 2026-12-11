package inputs

import (
	"encoding/json"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The flat bridge tests are gone with the bridge: one Node model, one
// RuleEditor, the ColumnRule shim. Operator vocabulary per kind is pinned
// by TestOpsForMatchesLegacyFilterOpsFor in the predicate package.

// Empty trees, blank leaves, and uncompilable trees never reach the frame
// loop.
func TestCompileCondRulesDropsEmpties(t *testing.T) {
	for _, n := range []predicate.Node{
		{},
		{Op: predicate.OpEq, Ref: "", Val: "   "},
		{Op: predicate.OpIn, Ref: "", Val: []any{}},
		{Op: predicate.OpAnd, Args: []predicate.Node{{Op: predicate.OpEq, Ref: "", Val: ""}}},
		{Op: predicate.OpRegex, Ref: "", Val: "(["},
	} {
		if got := compileCondRules([]CondRule{{Column: 1, When: n}}); len(got) != 0 {
			t.Errorf("compiled half-built rule %+v", n)
		}
	}
	if got := compileCondRules([]CondRule{{Column: 1, When: predicate.Node{Op: predicate.OpEq, Ref: "", Val: "x"}}}); len(got) != 1 {
		t.Error("a complete leaf must compile")
	}
}

// Rules evaluate in order with first match winning; empties never paint.
func TestCondRulesFirstMatchWins(t *testing.T) {
	gridTheme(t)
	tt := chromeTree()
	under := color.RGBA{R: 0xf0, A: 0xff}
	over := color.RGBA{R: 0x0f, A: 0xff}
	tt.SetCondRules([]CondRule{
		{Column: 1, When: predicate.Node{Op: predicate.OpLt, Val: "30"}, Style: TreeCellStyle{Fill: under}},
		{Column: 1, When: predicate.Node{Op: predicate.OpGt, Val: "0.5"}, Style: TreeCellStyle{Fill: over}},
		{Column: 1, When: predicate.Node{Op: predicate.OpEq, Val: "   "}, Style: TreeCellStyle{Fill: over}},
	})
	node := tt.visible[0] // Texts {"r0", "1"}: matches LT 30 AND GT 0.5
	if got := tt.cellStyle(node, 1); got.Fill != under {
		t.Errorf("cell fill = %#v, want first-match under wash %#v", got.Fill, under)
	}
	if got := tt.cellStyle(node, 0); got.Fill.A != 0 {
		t.Errorf("unruled column fill = %#v, want none", got.Fill)
	}
	if got := len(tt.CondRules()); got != 3 {
		t.Errorf("CondRules() = %d rules, want 3 (empties kept as data, dropped at compile)", got)
	}
	tt.SetCondRules(nil)
	if got := tt.cellStyle(node, 1); got.Fill.A != 0 {
		t.Errorf("after clear fill = %#v, want none", got.Fill)
	}
}

// The hook overlays the rules per slot: a hook fill wins, a hook border
// joins a rule fill, and a hook with no opinion keeps the rule's style.
func TestCondRulesHookOverlaysPerSlot(t *testing.T) {
	gridTheme(t)
	ruleFill := color.RGBA{R: 0xf0, A: 0xff}
	hookFill := color.RGBA{R: 0x00, G: 0x00, B: 0xff, A: 0xff}
	hookInk := color.RGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff}
	tt := chromeTree()
	tt.SetCondRules([]CondRule{
		{Column: 1, When: predicate.Node{Op: predicate.OpEq, Val: "1"}, Style: TreeCellStyle{Fill: ruleFill}},
	})
	node := tt.visible[0]

	tt.CellStyleFor = func(n *TreeNode, col int) TreeCellStyle { return TreeCellStyle{} }
	if got := tt.cellStyle(node, 1); got.Fill != ruleFill {
		t.Errorf("no-opinion hook fill = %#v, want rule fill %#v", got.Fill, ruleFill)
	}
	tt.CellStyleFor = func(n *TreeNode, col int) TreeCellStyle {
		return TreeCellStyle{Border: hookInk}
	}
	if got := tt.cellStyle(node, 1); got.Fill != ruleFill || got.Border != hookInk {
		t.Errorf("border hook = %#v, want rule fill + hook ink", got)
	}
	tt.CellStyleFor = func(n *TreeNode, col int) TreeCellStyle {
		return TreeCellStyle{Fill: hookFill}
	}
	if got := tt.cellStyle(node, 1); got.Fill != hookFill {
		t.Errorf("fill hook = %#v, want hook fill %#v", got.Fill, hookFill)
	}
}

// CondRules() copies: mutating the result never touches the tree.
func TestCondRulesCopyIsolation(t *testing.T) {
	gridTheme(t)
	tt := chromeTree()
	tt.SetCondRules([]CondRule{
		{Column: 1, When: predicate.Node{Op: predicate.OpEq, Val: "1"}},
	})
	got := tt.CondRules()
	got[0].Column = 9
	if tt.CondRules()[0].Column != 1 {
		t.Errorf("CondRules() aliases the tree's rule set")
	}
}

// State refs AND with the predicate: a states-only rule matches whenever
// its states hold; unknown refs read the rule column's text and never
// match a state word, so they stay dropped in effect.
func TestCondRulesStates(t *testing.T) {
	gridTheme(t)
	selFill := color.RGBA{R: 0x01, A: 0xff}
	hotFill := color.RGBA{R: 0x02, A: 0xff}
	disFill := color.RGBA{R: 0x03, A: 0xff}
	tt := chromeTree()
	tt.SetCondRules([]CondRule{
		{Column: 1, When: predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"}, Style: TreeCellStyle{Fill: selFill}},
		{Column: 1, When: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
			{Op: predicate.OpEq, Val: "1"},
			{Op: predicate.OpEq, Ref: "state.hovered", Val: "true"},
		}}, Style: TreeCellStyle{Fill: hotFill}},
		{Column: 1, When: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
			{Op: predicate.OpEq, Val: "nope"},
			{Op: predicate.OpEq, Ref: "state.disabled", Val: "true"},
		}}, Style: TreeCellStyle{Fill: disFill}},
		{Column: 1, When: predicate.Node{Op: predicate.OpEq, Ref: "focused", Val: "true"}, Style: TreeCellStyle{Fill: disFill}},
	})
	node := tt.visible[0] // Texts {"r0", "1"}
	if got := tt.cellStyle(node, 1); got.Fill.A != 0 {
		t.Errorf("resting cell fill = %#v, want none", got.Fill)
	}
	tt.SetSelected(node, true)
	if got := tt.cellStyle(node, 1); got.Fill != selFill {
		t.Errorf("selected cell fill = %#v, want %#v", got.Fill, selFill)
	}
	tt.hot = node
	if got := tt.cellStyle(node, 1); got.Fill != selFill {
		t.Errorf("selected+hot cell fill = %#v, want first-match selected %#v", got.Fill, selFill)
	}
	tt.SetSelected(node, false)
	if got := tt.cellStyle(node, 1); got.Fill != hotFill {
		t.Errorf("hot cell fill = %#v, want %#v", got.Fill, hotFill)
	}
	tt.hot = nil
	node.Disabled = true
	if got := tt.cellStyle(node, 1); got.Fill.A != 0 {
		t.Errorf("disabled cell with non-matching pred fill = %#v, want none (AND semantics)", got.Fill)
	}
	// Unknown state words never match — the "focused" rule above drops at
	// compile even with every observable state forced on: first match is
	// still the selected rule, never the dropped one. (SetSelected skips
	// disabled nodes, so re-enable before selecting.)
	node.Disabled = false
	tt.SetSelected(node, true)
	tt.hot = node
	if got := tt.cellStyle(node, 1); got.Fill != selFill {
		t.Errorf("all-states-on fill = %#v, want selected %#v (unknown-word rule must stay dropped)", got.Fill, selFill)
	}
}

// Every operator has a canonical word that parses back — the persistence
// contract variant-declared rules rely on.
func TestFilterOpWordsRoundTrip(t *testing.T) {
	seen := map[string]FilterOp{}
	for _, op := range []FilterOp{FilterContains, FilterEquals, FilterStartsWith, FilterGreaterThan, FilterLessThan, FilterIsOneOf, FilterIsNotOneOf, FilterNotEquals} {
		w := op.String()
		if w == "" {
			t.Fatalf("op %d has no word", int(op))
		}
		if prev, dup := seen[w]; dup {
			t.Fatalf("word %q shared by %v and %v", w, prev, op)
		}
		seen[w] = op
		if back, ok := ParseFilterOp(w); !ok || back != op {
			t.Errorf("ParseFilterOp(%q) = %v,%v, want %v,true", w, back, ok, op)
		}
	}
	if _, ok := ParseFilterOp("between"); ok {
		t.Errorf("ParseFilterOp accepted an unknown word")
	}
}

// Variant-declared rules convert to paint rules: palette tags never
// auto-evaluate, unknown operators and empty operands are reported, and
// token fills resolve with their wash opacity.
func TestChildRulesFromCatalog(t *testing.T) {
	chromeTheme(t, theme.Tokens{ErrorContainer: color.RGBA{R: 0xf0, A: 0xff}})
	wash := color.RGBA{R: 0xf0, A: 0xff}
	rules := []catalog.CondRule{
		{Column: 1, Op: "less_than", Value: "30", Fill: theme.ColorValue{Token: theme.ColorErrorContainer}},
		{Tag: "under", Fill: theme.ColorValue{Token: theme.ColorErrorContainer}, Opacity: 0.5},
		{Column: 2, Op: "between", Value: "1..9"},
		{Column: 3, Op: "equals", Value: "   "},
	}
	got, dropped := ChildRulesFromCatalog(rules, theme.Active().Tokens)
	if len(got) != 1 {
		t.Fatalf("converted %d rules, want 1", len(got))
	}
	if got[0].Column != 1 || got[0].When.Op != "lt" || got[0].When.Ref != "" {
		t.Errorf("converted rule = %+v, want lt leaf on the rule column", got[0])
	}
	if v, _ := got[0].When.Val.(string); v != "30" {
		t.Errorf("converted value = %v, want 30", got[0].When.Val)
	}
	if got[0].Style.Fill != wash {
		t.Errorf("converted fill = %#v, want resolved token %#v", got[0].Style.Fill, wash)
	}
	if len(dropped) != 2 || dropped[0] != 2 || dropped[1] != 3 {
		t.Errorf("dropped = %v, want [2 3] (palette tag is skipped, not dropped)", dropped)
	}
}

// Catalog-declared states upgrade to state.* leaves; unknown state words
// drop the rule with its index reported.
func TestChildRulesFromCatalogStates(t *testing.T) {
	gridTheme(t)
	rules := []catalog.CondRule{
		{Column: 1, States: []string{"selected"}, Fill: theme.ColorValue{Literal: color.RGBA{R: 0x01, A: 0xff}}},
		{Column: 1, Op: "equals", Value: "1", States: []string{"focused"}},
	}
	got, dropped := ChildRulesFromCatalog(rules, theme.Active().Tokens)
	if len(got) != 1 {
		t.Fatalf("converted %d rules, want 1", len(got))
	}
	leaf := got[0].When
	if leaf.Op != "eq" || leaf.Ref != "state.selected" {
		t.Fatalf("converted = %+v, want the states-only rule as a state leaf", got[0])
	}
	if len(dropped) != 1 || dropped[0] != 1 {
		t.Errorf("dropped = %v, want [1] (unknown state word)", dropped)
	}
	// End to end: a variant-declared selected-state rule paints selected cells.
	tt := chromeTree()
	v := catalog.Variant{Base: "Tree", Name: "Sel", ChildRules: []catalog.CondRule{
		{Column: 1, States: []string{"selected"}, Fill: theme.ColorValue{Literal: color.RGBA{R: 0x09, A: 0xff}}},
	}}
	if err := tt.ApplyVariantRules(v); err != nil {
		t.Fatalf("ApplyVariantRules: %v", err)
	}
	node := tt.visible[0]
	if got := tt.cellStyle(node, 1); got.Fill.A != 0 {
		t.Fatalf("unselected fill = %#v, want none", got.Fill)
	}
	tt.SetSelected(node, true)
	if got := tt.cellStyle(node, 1); got.Fill != (color.RGBA{R: 0x09, A: 0xff}) {
		t.Errorf("selected fill = %#v, want rule fill", got.Fill)
	}
}

// TestLegacyStatesUpgradeToPredicate pins the legacy file upgrade: rules
// decoded from a saved file (not constructed in code) paint identically
// to the equivalent new-shape rules.
func TestLegacyStatesUpgradeToPredicate(t *testing.T) {
	gridTheme(t)
	raw, err := os.ReadFile(filepath.Join("testdata", "condrules_legacy.json"))
	if err != nil {
		t.Fatalf("fixture: %v", err)
	}
	var saved []catalog.CondRule
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatalf("fixture decode: %v", err)
	}
	upgraded, dropped := ChildRulesFromCatalog(saved, theme.Active().Tokens)
	if len(dropped) != 0 {
		t.Fatalf("dropped = %v, want none", dropped)
	}
	equivalent := []CondRule{
		{Column: 1, When: predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
			{Op: predicate.OpEq, Val: "1"},
			{Op: predicate.OpEq, Ref: "state.selected", Val: "true"},
		}}},
		{Column: 1, When: predicate.Node{Op: predicate.OpEq, Ref: "state.hovered", Val: "true"}},
	}
	ttOld := chromeTree()
	ttOld.SetCondRules(upgraded)
	ttNew := chromeTree()
	ttNew.SetCondRules(equivalent)
	for _, tc := range []struct {
		sel, hot bool
	}{
		{false, false},
		{true, false},
		{false, true},
		{true, true},
	} {
		ttOld.SetSelected(ttOld.visible[0], tc.sel)
		ttOld.hot = map[bool]*TreeNode{true: ttOld.visible[0]}[tc.hot]
		ttNew.SetSelected(ttNew.visible[0], tc.sel)
		ttNew.hot = map[bool]*TreeNode{true: ttNew.visible[0]}[tc.hot]
		a := ttOld.cellStyle(ttOld.visible[0], 1)
		b := ttNew.cellStyle(ttNew.visible[0], 1)
		if a != b {
			t.Errorf("sel=%v hot=%v: upgraded=%#v equivalent=%#v", tc.sel, tc.hot, a, b)
		}
	}
}
func TestApplyVariantRules(t *testing.T) {
	gridTheme(t)
	tt := chromeTree()
	lit := color.RGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff}
	v := catalog.Variant{Base: "Tree", Name: "Banded", ChildRules: []catalog.CondRule{
		{Column: 1, Op: "equals", Value: "1", Fill: theme.ColorValue{Literal: lit}},
	}}
	if err := tt.ApplyVariantRules(v); err != nil {
		t.Fatalf("ApplyVariantRules: %v", err)
	}
	node := tt.visible[0]
	if got := tt.cellStyle(node, 1); got.Fill != lit {
		t.Errorf("cell fill = %#v, want rule fill %#v", got.Fill, lit)
	}
	bad := catalog.Variant{Base: "Tree", Name: "Bad", ChildRules: []catalog.CondRule{
		{Column: 1, Op: "equals", Value: "1", Fill: theme.ColorValue{Literal: lit}},
		{Column: 2, Op: "between", Value: "x"},
	}}
	if err := tt.ApplyVariantRules(bad); err == nil {
		t.Errorf("ApplyVariantRules accepted an unknown operator without error")
	}
	if got := tt.cellStyle(node, 1); got.Fill != lit {
		t.Errorf("convertible prefix = %#v, want it painted despite the drop", got.Fill)
	}
}

// Palette entries resolve live against active tokens with their wash, so
// theme edits cascade with no re-apply; unknown tags miss.
func TestChildRuleStylePalette(t *testing.T) {
	lit := color.RGBA{R: 0x01, G: 0x02, B: 0x03, A: 0xff}
	rules := []catalog.CondRule{
		{Tag: "under", Fill: theme.ColorValue{Literal: lit}},
		{Tag: "wash", Fill: theme.ColorValue{Literal: lit}, Opacity: 0.5},
	}
	gridTheme(t)
	got, ok := ChildRuleStyle(rules, "under")
	if !ok || got.Fill != lit {
		t.Errorf("palette under = %#v,%v, want %#v,true", got.Fill, ok, lit)
	}
	got, ok = ChildRuleStyle(rules, "wash")
	if !ok || got.Fill != render.WithOpacity(lit, 0.5) {
		t.Errorf("palette wash = %#v,%v, want opacity-applied fill", got.Fill, ok)
	}
	if _, ok := ChildRuleStyle(rules, "over"); ok {
		t.Errorf("palette hit an undeclared tag")
	}
}

// TestPredicateToNode is gone with the Predicate lift: Nodes are
// constructed directly, and lowering back to flat filters is pinned by
// TestColumnRuleRoundTrip.
