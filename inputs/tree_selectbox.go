package inputs

import "github.com/ricochet2200/glimmer/core"

// The leading selection slot in column 0: whether it is reserved (geometry)
// and, separately, whether a given box in it is shown (paint + hit-test).
// SelectionCheckbox shows every box; SelectionCheckboxOnHover reserves the
// identical slot but reveals a box only where it is useful, so nothing moves
// when one appears.

// selectionSlot reports whether column 0 reserves the leading selection
// slot: the style is SelectionCheckbox or SelectionCheckboxOnHover and
// selection is enabled.
//
// **invariant:** every geometry site (cell rects, the header title start,
// caret and indent-guide positions, row heights, the row-kind chip) reads
// this one predicate, so the two checkbox styles lay out identically. The
// boxes themselves are laid out and synced whenever it holds, shown or not,
// so a revealed box is already in place.
func (tt *Tree) selectionSlot() bool {
	if tt.Selection == SelectionNone {
		return false
	}
	return tt.SelectionStyle == SelectionCheckbox || tt.SelectionStyle == SelectionCheckboxOnHover
}

// rowSelectBoxShown reports whether node's selection box is shown. Always
// for SelectionCheckbox. For SelectionCheckboxOnHover the box shows when the
// row is selected, hovered, holds the visible keyboard cursor, or would be
// indeterminate (some but not all descendants selected); once two or more
// rows are selected every selectable row shows its box. Subheader and
// separator rows never paint a box, so under the on-hover style they never
// show one.
//
// **invariant:** the row draw and Tree.Children both read this predicate,
// so a box is drawn exactly when the dispatcher can route hover, clicks and
// focus to it. A box that is not shown is not a child: a press over its
// slot is a row-body press.
func (tt *Tree) rowSelectBoxShown(node *TreeNode) bool {
	if !tt.selectionSlot() {
		return false
	}
	if tt.SelectionStyle == SelectionCheckbox {
		return true
	}
	if node == nil || node.IsSubheader || node.IsSeparator {
		return false
	}
	switch {
	case tt.selected[node], tt.hot == node:
		return true
	case node == tt.keyCursor && tt.cursorRingVisible():
		return true
	case tt.manySelected() && tt.canSelect(node):
		return true
	}
	return hasMixedDescendantSelection(node, tt.selected)
}

// headerSelectBoxShown reports whether the header's select-all box is
// shown. It requires headerSelectAllVisible (the header hosts a box at
// all); SelectionCheckbox then always shows it, SelectionCheckboxOnHover
// only while the pointer is over the header strip or two or more rows are
// selected.
//
// **invariant:** the header draw, Tree.Children and the header press
// hit-test all read this predicate, so the box is drawn exactly when it can
// be hovered or clicked.
func (tt *Tree) headerSelectBoxShown() bool {
	if !tt.headerSelectAllVisible() {
		return false
	}
	if tt.SelectionStyle == SelectionCheckbox {
		return true
	}
	return tt.hotHeader || tt.manySelected()
}

// manySelected reports whether two or more rows are selected — the point
// at which SelectionCheckboxOnHover reveals every selectable row's box and
// the header box. One selected row is not enough: a plain click selects a
// row on a data table (it opens that row), and revealing every box then
// would leave them showing nearly all the time.
func (tt *Tree) manySelected() bool {
	n := 0
	for _, on := range tt.selected {
		if on {
			if n++; n >= 2 {
				return true
			}
		}
	}
	return false
}

// handleHover clears the pointer state when the pointer leaves the Tree
// itself: the hovered row, the hovered header column and the header-strip
// flag all reset, with one repaint if any of them was set. A leave whose
// position is still inside the Tree is the pointer moving onto one of the
// Tree's own children (a cell, a box); the moves that follow still bubble
// into handleMouseMove, so nothing resets there.
func (tt *Tree) handleHover(ev *core.HoverEvent) {
	if ev.Entered || tt.Bounds().ContainsPoint(ev.Pos) {
		return
	}
	if tt.RowPointer != nil {
		core.SetCursorShape(core.CursorShapeDefault)
	}
	if tt.hot == nil && tt.hotHeaderCol < 0 && !tt.hotHeader {
		return
	}
	tt.hot = nil
	tt.hotHeaderCol = -1
	tt.hotHeader = false
	tt.RepaintSelf()
}
