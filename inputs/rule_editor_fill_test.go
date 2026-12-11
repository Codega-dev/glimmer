package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/theme"
)

// leafRowWidths reports each leaf row's box, Condition and message widths.
func leafRowWidths(tt *Tree) (boxW, condW, msgW []int) {
	for _, node := range tt.visible {
		kind, _ := node.Record[ruleRowKindKey].(string)
		if kind != "ruleLeaf" {
			continue
		}
		cell := tt.cellFor(node, 0)
		boxW = append(boxW, cell.Bounds().W)
		cw, mw := -1, -1
		for _, ch := range cell.Children() {
			switch w := ch.(type) {
			case *Condition:
				cw = w.Bounds().W
			case *TextInput:
				mw = w.Bounds().W
			}
		}
		condW = append(condW, cw)
		msgW = append(msgW, mw)
	}
	return boxW, condW, msgW
}

// TestRuleEditor_LeafRowsFillColumn pins the row sizing: the leaf row is
// floored at its content (the equalised Condition plus the fixed-width
// message field) and the Condition keeps its width at any size. The message
// field keeps one fixed width, empty or filled, at both sizes; at 400px the
// Tree overflows horizontally instead of crushing the boxes, while at 800px
// nothing scrolls.
func TestRuleEditor_LeafRowsFillColumn(t *testing.T) {
	installCardTheme(t)
	n := predicate.Node{Op: predicate.OpAnd, Args: []predicate.Node{
		{Op: predicate.OpEq, Ref: "title", Val: "auth"},
		{Op: predicate.OpGt, Ref: "amount", Val: "3"},
	}}
	ed := NewRuleEditor("re", ruleTestSchema(), n).SetVariant(RuleFull)
	ed.SetAllowMsg(true)

	// Two frames per size: cells (and the column floor derived from them)
	// materialise on draw, so the first frame resolves the column before
	// the floor exists; the second lays out against it.
	drawForTest(ed, 400)
	drawForTest(ed, 400)
	tt := ruleTreeOf(ed)
	if tt == nil {
		t.Fatal("no rule tree")
	}
	box400, cond400, msg400 := leafRowWidths(tt)
	if got := tt.TotalColumnsWidth(); got <= tt.Bounds().W {
		t.Errorf("at 400px: TotalColumnsWidth = %d, bounds W = %d: want horizontal overflow, not a crushed row", got, tt.Bounds().W)
	}

	drawForTest(ed, 800)
	drawForTest(ed, 800)
	box800, cond800, msg800 := leafRowWidths(tt)

	if len(cond400) == 0 {
		t.Fatal("no leaf rows found")
	}
	wantMsg := theme.Active().Tokens.Space(ruleMessageUnits)
	for i := range cond400 {
		if cond400[i] != cond800[i] {
			t.Errorf("leaf %d: Condition width %d at 400px, %d at 800px — the sentence must keep its width",
				i, cond400[i], cond800[i])
		}
		if msg400[i] < 0 || msg800[i] < 0 {
			t.Errorf("leaf %d: no message field found", i)
			continue
		}
		if msg800[i] != wantMsg {
			t.Errorf("leaf %d: message %dpx at 800px, want fixed %dpx — it must not hug its text",
				i, msg800[i], wantMsg)
		}
		if msg400[i] != wantMsg {
			t.Errorf("leaf %d: message %dpx at 400px, want fixed %dpx — a short row must not shrink it",
				i, msg400[i], wantMsg)
		}
		if box400[i] < cond400[i]+msg400[i] {
			t.Errorf("leaf %d: row %dpx narrower than condition %dpx + message %dpx — the row must not crush its boxes",
				i, box400[i], cond400[i], msg400[i])
		}
	}
	// The leaf row fills its (floored) column: it grows with the host once
	// the floor fits, and never shrinks below its content.
	if len(box400) > 0 && box800[0] < box400[0] {
		t.Errorf("leaf box shrank %d from 400px to 800px, want growth — the row must fill its column",
			box400[0]-box800[0])
	}
	if tt.ScrollX != 0 {
		t.Errorf("ScrollX = %d at 800px, want no horizontal scroll", tt.ScrollX)
	}
	if tt.showHBar {
		t.Error("horizontal scrollbar shows at 800px, want none")
	}
}

