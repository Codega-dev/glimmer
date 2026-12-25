package inputs

import (
	"github.com/ricochet2200/glimmer/core"
)

// handleKey is the keyboard handler. In SelectionMulti the arrow / Home /
// End / PageUp / PageDown keys move a keyboard cursor that is distinct from
// the selection (Shift extends a range from the anchor, Primary moves the
// cursor alone); Space toggles the cursor row, Primary+A selects all, and
// Escape clears the selection. Single and None keep the legacy behaviour:
// arrows move the selection itself. Arrow right/left (expand/collapse),
// Enter (activate), Alt+Up/Down (reorder) and Ctrl+C (copy) are shared.
func (tt *Tree) handleKey(ev *core.KeyEvent) {
	tt.syncAccess()
	if tt.ReadOnly {
		return
	}
	if tt.accessRead() {
		// Navigation, selection, expand and activation keep working; editing,
		// reorder, delete, bulk-edit, grid-edit and paste do not.
		if tt.GridEdit {
			if tt.gridHandleKey(ev) {
				ev.Handled = true
			}
			return
		}
		if idx := tt.firstSelected(); idx >= 0 && ev.Modifiers.Has(core.ModAlt) {
			return // reorder
		}
		if tt.cursorRow >= 0 && tt.cursorCol >= 0 && (ev.Key == core.KeyDelete || ev.Key == core.KeyBackspace) {
			return
		}
		if ev.Key == core.KeyF2 {
			return
		}
		if ev.Key == core.KeyV && ev.Modifiers.Primary() {
			return // paste
		}
		switch ev.Key {
		case core.KeyArrowUp, core.KeyArrowDown, core.KeyHome, core.KeyEnd,
			core.KeyPageUp, core.KeyPageDown, core.KeySpace, core.KeyA,
			core.KeyEscape, core.KeyArrowRight, core.KeyArrowLeft,
			core.KeyEnter, core.KeyC:
			// fall through to the shared navigation below
		default:
			return
		}
		if ev.Key == core.KeyC && !ev.Modifiers.Primary() {
			return
		}
		if ev.Key == core.KeyA && !(tt.Selection == SelectionMulti && ev.Modifiers.Primary()) {
			return
		}
		if ev.Key == core.KeySpace && ev.Modifiers != 0 {
			return
		}
		if ev.Key == core.KeyEscape && !(tt.Selection == SelectionMulti && len(tt.selected) > 0) {
			return
		}
		// Shared navigation: arrows move, expand/collapse, Enter activates,
		// Primary+A selects all, Escape clears, Primary+C copies.
		tt.handleKeyNavigation(ev)
		return
	}
	// Shift+F10 (the platform "context menu" chord) opens the keyboard-cursor
	// row's actions menu, in every mode and either ActionsReveal: the keyboard
	// path to row actions that are hover-revealed, folded, or a trash.
	if ev.Key == core.KeyF10 && ev.Modifiers == core.ModShift {
		if tt.openCursorRowActions() {
			ev.Handled = true
		}
		return
	}
	// Grid-edit mode replaces row-selection navigation entirely with the
	// cell cursor. Keys gridHandleKey declines (Esc/Home/End when not
	// editing) are left unhandled so they bubble to the host.
	if tt.GridEdit {
		if tt.gridHandleKey(ev) {
			ev.Handled = true
		}
		return
	}
	tt.handleKeyNavigation(ev)
}

// handleKeyNavigation is the shared navigation half of handleKey: cursor
// moves, expand/collapse, activation, select-all, clear and copy. The
// Alt+Up/Down reorder inside it is gated by rowsReorderable, which is
// false at read access, so the read path can use it as-is.
func (tt *Tree) handleKeyNavigation(ev *core.KeyEvent) {
	if len(tt.visible) == 0 {
		return
	}
	idx := tt.firstSelected()
	// Alt+Up/Down is the keyboard equivalent of a drag reorder: move the
	// selected row one slot among its siblings. In-memory (static) trees
	// only — a source-backed move needs the drag path's key resolution.
	if idx >= 0 && ev.Modifiers.Has(core.ModAlt) && tt.source == nil && tt.rowsReorderable() {
		switch ev.Key {
		case core.KeyArrowUp:
			tt.moveSelectedSibling(idx, -1)
			ev.Handled = true
			return
		case core.KeyArrowDown:
			tt.moveSelectedSibling(idx, +1)
			ev.Handled = true
			return
		}
	}
	switch ev.Key {
	case core.KeyArrowUp:
		if tt.Selection == SelectionMulti {
			tt.stepCursor(-1, ev)
			return
		}
		switch {
		case idx < 0:
			tt.selectIndex(0)
		case idx > 0:
			tt.selectIndex(idx - 1)
		}
		ev.Handled = true
	case core.KeyArrowDown:
		if tt.Selection == SelectionMulti {
			tt.stepCursor(+1, ev)
			return
		}
		switch {
		case idx < 0:
			tt.selectIndex(0)
		case idx < len(tt.visible)-1:
			tt.selectIndex(idx + 1)
		}
		ev.Handled = true
	case core.KeyHome:
		if tt.Selection == SelectionMulti {
			tt.jumpCursor(tt.firstSelectable(), ev)
			return
		}
		tt.selectIndex(0)
		ev.Handled = true
	case core.KeyEnd:
		if tt.Selection == SelectionMulti {
			tt.jumpCursor(tt.lastSelectable(), ev)
			return
		}
		tt.selectIndex(len(tt.visible) - 1)
		ev.Handled = true
	case core.KeyPageUp:
		if tt.Selection == SelectionMulti {
			tt.pageCursor(-1, ev)
		}
	case core.KeyPageDown:
		if tt.Selection == SelectionMulti {
			tt.pageCursor(+1, ev)
		}
	case core.KeySpace:
		// Modifier-free Space toggles the cursor row in Multi (anchor =
		// cursor) and selects the cursor row in Single. In None, and with
		// modifiers held, it bubbles so host shortcuts still fire.
		if ev.Modifiers != 0 {
			return
		}
		switch tt.Selection {
		case SelectionMulti:
			tt.toggleCursorRow()
			ev.Handled = true
		case SelectionSingle:
			tt.spaceSelectSingle()
			ev.Handled = true
		}
	case core.KeyA:
		// Primary+A selects all listed rows in Multi; otherwise it bubbles
		// (a host "select all" or a text field may want it).
		if tt.Selection == SelectionMulti && ev.Modifiers.Primary() {
			tt.selectAllRows()
			ev.Handled = true
		}
	case core.KeyEscape:
		// Escape clears a non-empty Multi selection; with nothing selected
		// it is left unhandled so it bubbles (dialog dismiss, drag cancel).
		// Single and None keep the legacy behaviour (unhandled).
		if tt.Selection == SelectionMulti && len(tt.selected) > 0 {
			tt.ClearSelection()
			ev.Handled = true
		}
	case core.KeyArrowRight:
		if idx < 0 {
			return
		}
		node := tt.visible[idx]
		switch {
		case !tt.SuppressHierarchy && !tt.SuppressCaret && tt.hasCaret(node) && !node.Expanded:
			tt.toggleExpand(node)
		case node.Expanded && len(node.Children) > 0:
			tt.selectIndex(idx + 1)
		}
		ev.Handled = true
	case core.KeyArrowLeft:
		if idx < 0 {
			return
		}
		node := tt.visible[idx]
		switch {
		case !tt.SuppressHierarchy && !tt.SuppressCaret && node.Expanded && tt.hasCaret(node):
			tt.toggleExpand(node)
		default:
			if pi := tt.parentIndexOf(idx); pi >= 0 {
				tt.selectIndex(pi)
			}
		}
		ev.Handled = true
	case core.KeyEnter:
		if idx < 0 {
			return
		}
		tt.activate(tt.visible[idx])
		ev.Handled = true
	case core.KeyC:
		if ev.Modifiers.Primary() {
			tt.copySelectionToClipboard()
			ev.Handled = true
		}
	}
	// Row deletion is deliberately NOT bound to Delete or Backspace: it is
	// too easy to lose work when a stray keystroke lands on a focused tree.
	// The hover ✕ button is the only path to remove a row.
}

// cursorRingVisible reports whether the keyboard cursor ring paints: the
// Tree holds keyboard focus, the cursor last moved by keyboard
// (focus-visible), and it points at a listed row. Mouse clicks place the
// cursor but clear the keyboard flag, so mouse use shows no ring; hot
// stays hover-only throughout.
func (tt *Tree) cursorRingVisible() bool {
	return tt.focused && tt.cursorByKeyboard && tt.keyCursor != nil && tt.indexOf(tt.keyCursor) >= 0
}

// cursorIndex resolves the keyboard cursor to a visible index: the cursor
// row when it is still listed, else the first selected row. -1 when neither
// is usable (no cursor yet and nothing selected).
func (tt *Tree) cursorIndex() int {
	if tt.keyCursor != nil {
		if i := tt.indexOf(tt.keyCursor); i >= 0 {
			return i
		}
	}
	return tt.firstSelected()
}

// firstSelectable returns the first visible index that can carry selection,
// or -1 when no listed row can.
func (tt *Tree) firstSelectable() int {
	for i, n := range tt.visible {
		if tt.canSelect(n) {
			return i
		}
	}
	return -1
}

// lastSelectable returns the last visible index that can carry selection,
// or -1 when no listed row can.
func (tt *Tree) lastSelectable() int {
	for i := len(tt.visible) - 1; i >= 0; i-- {
		if tt.canSelect(tt.visible[i]) {
			return i
		}
	}
	return -1
}

// scanSelectable walks from index from in direction dir (+1 / -1) and
// returns the first selectable index, or -1 when the walk leaves the list
// without one.
func (tt *Tree) scanSelectable(from, dir int) int {
	for i := from; i >= 0 && i < len(tt.visible); i += dir {
		if tt.canSelect(tt.visible[i]) {
			return i
		}
	}
	return -1
}

// applyCursorMove is the single landing point for cursor moves in Multi
// mode: it places the cursor, then applies the modifier rule — Shift
// replaces the selection with the anchor..cursor range (the anchor stays),
// Primary moves the cursor without touching the selection, and a plain move
// selects only the cursor row (anchor = cursor). A Shift with no usable
// anchor behaves as a plain move. Publishes once on a real change.
func (tt *Tree) applyCursorMove(to int, ev *core.KeyEvent) {
	if to < 0 || to >= len(tt.visible) {
		ev.Handled = true
		return
	}
	node := tt.visible[to]
	tt.keyCursor = node
	tt.cursorByKeyboard = true
	shift := ev.Modifiers&core.ModShift != 0
	primary := ev.Modifiers.Primary()
	prev := make(map[*TreeNode]bool, len(tt.selected))
	for k, v := range tt.selected {
		prev[k] = v
	}
	switch {
	case shift:
		if ai := tt.usableAnchor(); ai >= 0 {
			lo, hi := rangeBounds(ai, to)
			next := map[*TreeNode]bool{}
			for i := lo; i <= hi; i++ {
				if n := tt.visible[i]; tt.canSelect(n) {
					next[n] = true
				}
			}
			tt.selected = next
		} else {
			tt.selected = map[*TreeNode]bool{node: true}
			tt.anchor = node
		}
	case primary:
		// The cursor moves; the selection (and anchor) stay.
	default:
		if tt.selected == nil {
			tt.selected = map[*TreeNode]bool{}
		}
		tt.selected = map[*TreeNode]bool{node: true}
		tt.anchor = node
	}
	if !sameSelection(prev, tt.selected) {
		tt.selectionPub.Publish(tt.SelectedNode())
	}
	tt.Repaint()
	ev.Handled = true
}

// stepCursor moves the cursor one selectable row in direction dir. From
// nowhere it lands on the first (Down) or last (Up) selectable row; at the
// edge it stays.
func (tt *Tree) stepCursor(dir int, ev *core.KeyEvent) {
	from := tt.cursorIndex()
	var to int
	switch {
	case from < 0:
		if dir > 0 {
			to = tt.firstSelectable()
		} else {
			to = tt.lastSelectable()
		}
	default:
		to = tt.scanSelectable(from+dir, dir)
		if to < 0 {
			to = from
		}
	}
	tt.applyCursorMove(to, ev)
}

// jumpCursor moves the cursor to visible index to (Home/End callers pass
// firstSelectable/lastSelectable). An empty target list consumes the key
// without moving.
func (tt *Tree) jumpCursor(to int, ev *core.KeyEvent) {
	if to < 0 {
		ev.Handled = true
		return
	}
	tt.applyCursorMove(to, ev)
}

// pageCursor moves the cursor by one viewport page in direction dir. From
// nowhere it behaves like a step; a landing on (or past) a non-selectable
// run snaps forward in the movement direction, and stays when nothing
// selectable lies that way.
func (tt *Tree) pageCursor(dir int, ev *core.KeyEvent) {
	from := tt.cursorIndex()
	if from < 0 {
		tt.stepCursor(dir, ev)
		return
	}
	landing := from + dir*tt.pageStep()
	if landing < 0 {
		landing = 0
	}
	if landing >= len(tt.visible) {
		landing = len(tt.visible) - 1
	}
	to := tt.scanSelectable(landing, dir)
	if to < 0 {
		to = from
	}
	tt.applyCursorMove(to, ev)
}

// pageStep returns how many rows PageUp/PageDown move: the number of rows
// that fit in the body's viewport, at least 1. Without a layout (zero
// bounds, e.g. a headless tree that never measured) it falls back to 10.
func (tt *Tree) pageStep() int {
	n := len(tt.visible)
	if n <= 1 {
		return 1
	}
	b := tt.Bounds()
	bodyH := b.H - (tt.bodyTop() - b.Y) - tt.bottomChromeH()
	if bodyH <= 0 {
		return 10
	}
	ref := tt.cursorIndex()
	if ref < 0 {
		ref = 0
	}
	rowH := tt.rowHOf(ref)
	if rowH <= 0 {
		rowH = 1
	}
	if step := bodyH / rowH; step >= 1 {
		return step
	}
	return 1
}

// toggleCursorRow toggles the cursor row's selection membership (Space in
// Multi mode); anchor = cursor. From nowhere it toggles the first
// selectable row. No-op (but consumed) when no listed row can be selected.
func (tt *Tree) toggleCursorRow() {
	idx := tt.cursorIndex()
	if idx < 0 || !tt.canSelect(tt.visible[idx]) {
		idx = tt.firstSelectable()
	}
	if idx < 0 {
		return
	}
	node := tt.visible[idx]
	tt.toggleSelected(node)
	tt.keyCursor = node
	tt.cursorByKeyboard = true
}

// spaceSelectSingle selects the cursor row (Space in Single mode); anchor =
// cursor. From nowhere it selects the first selectable row.
func (tt *Tree) spaceSelectSingle() {
	idx := tt.cursorIndex()
	if idx < 0 || !tt.canSelect(tt.visible[idx]) {
		idx = tt.firstSelectable()
	}
	if idx < 0 {
		return
	}
	node := tt.visible[idx]
	prev := make(map[*TreeNode]bool, len(tt.selected))
	for k, v := range tt.selected {
		prev[k] = v
	}
	tt.selected = map[*TreeNode]bool{node: true}
	tt.anchor = node
	tt.keyCursor = node
	tt.cursorByKeyboard = true
	if !sameSelection(prev, tt.selected) {
		tt.selectionPub.Publish(tt.SelectedNode())
	}
	tt.Repaint()
}

func (tt *Tree) selectIndex(i int) {
	if i < 0 || i >= len(tt.visible) {
		return
	}
	node := tt.visible[i]
	if node.IsSubheader || node.Disabled {
		return
	}
	tt.selected = map[*TreeNode]bool{node: true}
	tt.anchor = node
	tt.hot = node
	tt.selectionPub.Publish(tt.SelectedNode())
	tt.Repaint()
}

// parentIndexOf returns the row index of the parent of the node at row
// idx, or -1 when no visible parent exists (root, top-level, or detached).
func (tt *Tree) parentIndexOf(idx int) int {
	if idx <= 0 || idx >= len(tt.visible) {
		return -1
	}
	if tt.source != nil {
		// Source mode has no static root graph; the flatten records each
		// row's depth, so the parent is the nearest preceding row one
		// level up. (This is also what ArrowLeft uses to jump to a parent
		// in a sourced tree.)
		if idx >= len(tt.srcVisMeta) {
			return -1
		}
		depth := tt.srcVisMeta[idx].depth
		for i := idx - 1; i >= 0; i-- {
			if tt.srcVisMeta[i].depth == depth-1 {
				return i
			}
		}
		return -1
	}
	target := tt.visible[idx]
	parent := tt.findParent(tt.root, target)
	if parent == nil {
		return -1
	}
	return tt.indexOf(parent)
}

func (tt *Tree) findParent(node, target *TreeNode) *TreeNode {
	if node == nil {
		return nil
	}
	for _, c := range node.Children {
		if c == target {
			return node
		}
		if p := tt.findParent(c, target); p != nil {
			return p
		}
	}
	return nil
}
