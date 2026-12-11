package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// geometryTree builds a nested Multi tree with carets and indent guides in
// the given style, laid out at a fixed size.
func geometryTree(style SelectionStyle) *Tree {
	tt := NewTree("geo")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Size"}})
	tt.HideRoot = true
	tt.IndentGuides = true
	tt.Selection = SelectionMulti
	tt.SelectionStyle = style
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "src", Expanded: true, Texts: []string{"-"}, Children: []*TreeNode{
			{Label: "main.go", Texts: []string{"4 KB"}},
			{Label: "pkg", Expanded: true, Texts: []string{"-"}, Children: []*TreeNode{
				{Label: "a long file name that wraps or not.go", Texts: []string{"9 KB"}},
			}},
		}},
		{Label: "README", Texts: []string{"1 KB"}},
	}})
	tt.Measure(render.Constraints{MaxW: 360, MaxH: 320})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 320})
	return tt
}

// The on-hover style reserves the slot exactly as Checkbox does: cell
// rects, header title start, carets, indent-guide origin and row heights
// are identical for the same data — and differ from Fill, so the check is
// not vacuous.
func TestSelectBox_GeometryMatchesCheckbox(t *testing.T) {
	selectBoxTheme(t)
	on := geometryTree(SelectionCheckbox)
	hv := geometryTree(SelectionCheckboxOnHover)
	fill := geometryTree(SelectionFill)
	if !hv.selectionSlot() || !on.selectionSlot() || fill.selectionSlot() {
		t.Fatal("selectionSlot: want true for both checkbox styles, false for Fill")
	}
	if len(on.visible) != len(hv.visible) || len(on.visible) == 0 {
		t.Fatalf("visible rows differ: %d vs %d", len(on.visible), len(hv.visible))
	}
	differsFromFill := false
	for row := range on.visible {
		a, b := on.visible[row], hv.visible[row]
		for col := range on.columns {
			ra, rb := on.columnRectInRow(col, row), hv.columnRectInRow(col, row)
			if ra != rb {
				t.Fatalf("row %d col %d rect: %v vs %v", row, col, ra, rb)
			}
			ca, cb := on.cellFor(a, col), hv.cellFor(b, col)
			if (ca == nil) != (cb == nil) {
				t.Fatalf("row %d col %d: cell presence differs", row, col)
			}
			if ca != nil && ca.Bounds() != cb.Bounds() {
				t.Fatalf("row %d col %d cell bounds: %v vs %v", row, col, ca.Bounds(), cb.Bounds())
			}
			if fc := fill.cellFor(fill.visible[row], col); col == 0 && ca != nil && fc != nil && fc.Bounds() != ca.Bounds() {
				differsFromFill = true
			}
		}
		if on.hasCaret(a) && on.caretXOf(a) != hv.caretXOf(b) {
			t.Fatalf("row %d caret x: %d vs %d", row, on.caretXOf(a), hv.caretXOf(b))
		}
		if d := on.visualDepth(a); on.col0LeadAt(d, on.selectionSlot(), true) != hv.col0LeadAt(d, hv.selectionSlot(), true) {
			t.Fatalf("row %d indent-guide lead differs", row)
		}
		if on.selBoxes[a].Bounds() != hv.selBoxes[b].Bounds() {
			t.Fatalf("row %d box bounds: %v vs %v", row, on.selBoxes[a].Bounds(), hv.selBoxes[b].Bounds())
		}
	}
	if !differsFromFill {
		t.Fatal("column-0 cells match Fill too: the slot is not being reserved")
	}
	for col := range on.columns {
		if on.headerTitleStart(col, 0) != hv.headerTitleStart(col, 0) {
			t.Fatalf("header title start col %d: %d vs %d", col, on.headerTitleStart(col, 0), hv.headerTitleStart(col, 0))
		}
	}
	if on.headerSelectAllFor().Bounds() != hv.headerSelectAllFor().Bounds() {
		t.Fatal("header box bounds differ")
	}
	if on.Measure(render.Constraints{MaxW: 360}) != hv.Measure(render.Constraints{MaxW: 360}) {
		t.Fatal("measured size differs")
	}
}
