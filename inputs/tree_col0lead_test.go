package inputs

import (
	"testing"
)

// TestTree_Col0LeadPxSuppressCaret pins the no-caret-slot mode: with
// SuppressCaret set on a reorderable tree, the depth-0 content sits one cell
// inset past the handle gutter (no caret slot and no caret pad), and each
// deeper level adds exactly one indent step. The resolver must also agree
// with the layout's own per-row lead math plus the cell inset. Padding is
// left at its default: a zero pad once hid a resolver that disagreed with
// the layout by exactly that pad.
func TestTree_Col0LeadPxSuppressCaret(t *testing.T) {
	build := func(suppressCaret bool) *Tree {
		tt := NewTree("lead")
		tt.SetColumns([]TreeColumn{{Title: "Name"}})
		tt.HideRoot = true
		tt.Indent = 3
		tt.SuppressCaret = suppressCaret
		tt.RowReorder = RowReorderFlat
		tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
			{Label: "leaf", Expanded: true},
			{Label: "group", Expanded: true, Children: []*TreeNode{
				{Label: "nested", Expanded: true},
			}},
		}})
		tt.Refresh()
		return tt
	}

	tt := build(true)
	if !tt.rowsReorderable() {
		t.Fatal("test needs reorderable rows so the handle gutter is live")
	}
	if !tt.hasAnyVisibleCaret() {
		t.Fatal("test needs a caret-eligible row so the indent is reserved")
	}
	if tt.cellPad() == 0 {
		t.Fatal("test needs a non-zero cell inset to tell the pads apart")
	}
	if got, want := tt.Col0LeadPx(0), tt.rowHandleSlotW()+tt.cellPad(); got != want {
		t.Errorf("Col0LeadPx(0) = %d, want the handle gutter + cell inset %d", got, want)
	}
	if got := tt.Col0LeadPx(1) - tt.Col0LeadPx(0); got != tt.IndentStepPx() {
		t.Errorf("depth step = %d, want IndentStepPx %d", got, tt.IndentStepPx())
	}
	// The resolver agrees with the layout's per-row lead for every row.
	for _, node := range tt.visible {
		d := tt.visualDepth(node)
		want := tt.col0LeadOffset(node, false, true) + tt.cellPad()
		if got := tt.Col0LeadPx(d); got != want {
			t.Errorf("Col0LeadPx(%d) = %d, want col0LeadOffset + cell inset %d", d, got, want)
		}
	}

	// Without the field the same tree reserves the caret slot and the pad
	// that separates it.
	plain := build(false)
	if got, want := plain.Col0LeadPx(0), tt.Col0LeadPx(0)+plain.cellPad()+plain.caretSlotW(); got != want {
		t.Errorf("plain Col0LeadPx(0) = %d, want suppressed %d + caret pad %d + caret slot %d",
			got, tt.Col0LeadPx(0), plain.cellPad(), plain.caretSlotW())
	}
}
