package inputs

import (
	"fmt"
	"slices"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// trailingCountGapMult is the gap between the "N selected" label and the action
// group, as a Space multiple.
const trailingCountGapMult = 2.0

// trailingSlotW is the width of the trailing slot, a Space multiple
// (trailingSlotMult).
func (tt *Tree) trailingSlotW() int {
	return theme.Active().Tokens.Space(trailingSlotMult)
}

// addColumnReserved reports whether the designer's "+ Add column" has a
// header to sit in: an add-column subscriber and a header strip. A reader
// cannot add one and gets no slot.
func (tt *Tree) addColumnReserved() bool {
	return tt.designerAddColumnPub.HasSubscribers() && tt.headerVisible() && !tt.accessRead()
}

// trailingReserveW is the width the trailing slot takes out of the grid: the
// slot when the designer "+ Add column" is shown, or when the Tree is Deletable
// under ActionsRevealAlways (the trash's own slot), else 0. Under
// ActionsRevealOnHover the trash floats with the row's other actions and
// reserves nothing; the header's "+ Add column" is designer chrome and still
// reserves its slot, with the body rows' fill running under it.
//
// **invariant:** columnWidths subtracts this, and only this, from the width it
// distributes, and Measure adds the same; header and body read one set of
// column widths, so every column (an action column included) has the same
// edges in the header and the body.
func (tt *Tree) trailingReserveW() int {
	if tt.addColumnReserved() || (tt.Deletable && tt.ActionsReveal == ActionsRevealAlways) {
		return tt.trailingSlotW()
	}
	return 0
}

// rowShowsTrash reports whether the row at the given visible index shows its
// Deletable trash under ActionsRevealAlways: the hovered (hot) row when a
// pointer can hover, or — when hover is unavailable (a finger cannot hover) —
// a selected row. Exactly one of the two rules is live at a time: under no
// hover the hot row is a phantom (the row a press landed on, not a row a
// pointer rests over), so revealing on it would put the trash under the
// finger's own press and turn the first tap on a row into a delete. A
// subheader, a NoDelete row or the draft row never shows it.
//
// **invariant:** rowDeleteRect, Tree.Children, layoutDeleteBtn and the row
// draw all read this predicate, so the trash is drawn, laid out, exposed and
// routed by exactly one rule.
func (tt *Tree) rowShowsTrash(row int) bool {
	if tt.accessRead() || !tt.Deletable || tt.ActionsReveal != ActionsRevealAlways || row < 0 || row >= len(tt.visible) {
		return false
	}
	n := tt.visible[row]
	if n == nil || n.IsSubheader || n.NoDelete || rowAccess(n) != core.AccessWrite || n == tt.draftNode {
		return false
	}
	if core.HoverAvailable() {
		return n == tt.hot
	}
	return tt.IsSelected(n)
}

// rowDeleteRect returns the trailing trash slot for the row at the given
// visible index when that row shows its trash under ActionsRevealAlways
// (rowShowsTrash: the hovered row, or a selected row when hover is unavailable).
// Empty rect otherwise — the delete affordance is revealed per row, matching
// MUI's ListItem secondary actions, and under ActionsRevealOnHover the trash
// floats with the row's other actions (layoutRowActions) instead of owning a
// slot. The rect is where deleteBtnFor's icon button gets laid out. The slot
// ends at the right edge of the row viewport: when the Tree scrolls itself its
// vertical scrollbar gutter sits inside Bounds(), and the slot stops short of it
// (gutterW is zero otherwise), so the glyph is never clipped or covered.
func (tt *Tree) rowDeleteRect(row int) render.Rect {
	if !tt.rowShowsTrash(row) {
		return render.Rect{}
	}
	return tt.trashSlotRect(row)
}

// trashSlotRect is the reserved trailing slot on row, whether or not the row
// shows its trash: the same X span the header's "+ Add column" occupies, right
// of the last column, whose header and body edges agree (trailingReserveW).
// deleteBtnFor's icon button is centered within it by layoutTrash.
func (tt *Tree) trashSlotRect(row int) render.Rect {
	slot := tt.trailingSlotW()
	return render.Rect{
		X: tt.Bounds().Right() - tt.gutterW() - slot,
		Y: tt.bodyTop() + tt.rowYOf(row),
		W: slot,
		H: tt.rowHOf(row),
	}
}

// Row-action group geometry under ActionsRevealOnHover, as Space multiples.
const (
	// rowActionsGapMult separates the widgets of a row's floating group.
	rowActionsGapMult = 1.0
	// rowActionsInsetMult is the group's inset from the edge it is placed
	// against (the row's trailing edge, or the anchor column's right edge),
	// and the scrim's padding on either side of the group.
	rowActionsInsetMult = 2.0
	// rowActionsFadeMult is the width of the fade left of the scrim.
	rowActionsFadeMult = 8.0
)

// rowActionGroup lists node's row actions as one group, in column order: each
// action column's cell (the kebab when ActionsOverflow folds them, nothing for
// a column folded away), then the Deletable trash. A widget its host hid is
// left out. Under ActionsRevealOnHover this is what floats over a shown row
// (rowActionsShown); nil for a row that offers none.
func (tt *Tree) rowActionGroup(node *TreeNode) []core.Widget {
	if node == nil || node.IsSubheader || node.IsSeparator || node == tt.draftNode || tt.isSourceSentinel(node) {
		return nil
	}
	var out []core.Widget
	for col := range tt.columns {
		if !tt.isActionColumn(col) {
			continue
		}
		cell := tt.cellFor(node, col)
		if cell == nil || !cell.Base().IsVisible() {
			continue
		}
		out = append(out, cell)
	}
	if tt.Deletable && !node.NoDelete && rowAccess(node) == core.AccessWrite {
		out = append(out, tt.deleteBtnFor(node))
	}
	return out
}

// rowActionsAnchorCol is the column whose cell a shown row's actions replace
// under ActionsRevealOnHover (TreeColumn.ActionsAnchor): the first anchored
// column that is not itself an action column. -1 for the trailing placement,
// and always under ActionsRevealAlways.
func (tt *Tree) rowActionsAnchorCol() int {
	if tt.ActionsReveal != ActionsRevealOnHover {
		return -1
	}
	for i := range tt.columns {
		if tt.columns[i].ActionsAnchor && !tt.isActionColumn(i) {
			return i
		}
	}
	return -1
}

// rowActionsRight is the X a row's floating group ends at: the row's trailing
// edge (the body viewport's right, short of the scrollbar gutter) less the
// inset, or the anchor column's right edge less the inset when an anchor
// column ends further left.
func (tt *Tree) rowActionsRight(row int) int {
	inset := theme.Active().Tokens.Space(rowActionsInsetMult)
	right := tt.Bounds().Right() - tt.gutterW() - inset
	if a := tt.rowActionsAnchorCol(); a >= 0 {
		if r := tt.columnRectInRow(a, row).Right() - inset; r < right {
			right = r
		}
	}
	return right
}

// layoutRowActions lays node's floating group out under ActionsRevealOnHover:
// each widget at its natural size, vertically centred on the row, one gap
// apart, the group's right edge at rowActionsRight. A group wider than its
// anchor column keeps that right edge and runs left over the neighbouring
// cells. It returns the group's rect (the row's height tall); empty when the
// mode is Always, the row is not listed, it offers nothing, or its actions are
// not shown now (rowActionsShown) — a hidden row keeps no bounds on its action
// widgets either, so a hidden control is never a tap target ("no dead
// controls"). Callers that want the geometry for a row they already know is
// shown (handleMouseMove) can lay out unconditionally; the shown check is the
// guard every other caller needs, since a row's reveal changes without a
// layout (a selection, a focus move, a menu closing).
//
// Layout calls it for every shown row, handleMouseMove for a new hot row (the
// trash is per-row, so the new row's must be placed before the next paint),
// and the row draw once more before painting, so a row revealed by the
// keyboard, by focus or by its open menu is never drawn at stale bounds.
func (tt *Tree) layoutRowActions(node *TreeNode) render.Rect {
	if tt.ActionsReveal != ActionsRevealOnHover {
		return render.Rect{}
	}
	row := tt.indexOf(node)
	if row < 0 {
		return render.Rect{}
	}
	group := tt.rowActionGroup(node)
	if len(group) == 0 {
		return render.Rect{}
	}
	if !tt.rowActionsShown(node) {
		return render.Rect{}
	}
	rowY := tt.bodyTop() + tt.rowYOf(row)
	rowH := tt.rowSpanH(row)
	gap := theme.Active().Tokens.Space(rowActionsGapMult)
	sizes := make([]render.Size, len(group))
	total := 0
	for i, w := range group {
		s := w.Measure(render.Constraints{MaxH: rowH})
		if s.H > rowH {
			s.H = rowH
		}
		sizes[i] = s
		total += s.W
		if i > 0 {
			total += gap
		}
	}
	right := tt.rowActionsRight(row)
	x := right - total
	for i, w := range group {
		s := sizes[i]
		w.Layout(render.Rect{X: x, Y: rowY + (rowH-s.H)/2, W: s.W, H: s.H})
		x += s.W + gap
	}
	return render.Rect{X: right - total, Y: rowY, W: total, H: rowH}
}

// layoutShownRowActions lays out the group of every row whose actions are
// shown now (rowActionsShown). No-op under ActionsRevealAlways.
func (tt *Tree) layoutShownRowActions() {
	if tt.ActionsReveal != ActionsRevealOnHover {
		return
	}
	for _, n := range tt.shownActionRows() {
		tt.layoutRowActions(n)
	}
}

// shownActionRows returns the rows whose floating group is shown now, in
// visible order: only the hovered, keyboard-cursor, focused-action and
// menu-open rows can be — and, when hover is unavailable, every selected row —
// so the candidates are checked, not every row. Nil under ActionsRevealAlways.
func (tt *Tree) shownActionRows() []*TreeNode {
	if tt.ActionsReveal != ActionsRevealOnHover {
		return nil
	}
	fc := tt.focusedOwnChild()
	cands := []*TreeNode{tt.hot, tt.keyCursor, tt.actionsFold.menuRow}
	if !core.HoverAvailable() {
		// A finger cannot hover: the selected rows' actions show on them
		// (rowActionsShownWith), so they join the candidates.
		cands = append(cands, tt.SelectedNodes()...)
	}
	if fc != nil {
		// The focused widget's row: only a row action can reveal its row, so
		// the walk is over the listed rows' action widgets alone.
		for _, n := range tt.visible {
			if tt.rowOwnsAction(n, fc) {
				cands = append(cands, n)
				break
			}
		}
	}
	var out []*TreeNode
	for i, n := range cands {
		if n == nil || !tt.rowActionsShownWith(n, fc) {
			continue
		}
		dup := false
		for _, m := range cands[:i] {
			if m == n {
				dup = true
			}
		}
		if !dup {
			out = append(out, n)
		}
	}
	if len(out) > 1 {
		slices.SortFunc(out, func(a, b *TreeNode) int { return tt.indexOf(a) - tt.indexOf(b) })
	}
	return out
}

// deleteBtnFor returns the cached "trash" icon button for node, building
// it on first use. Composing icon button (rather than hand-drawing
// a glyph) gives the row delete affordance the Material 3 state layer, focus
// ring, and theme reactivity for free. The button's OnClick removes node
// via DeleteNode.
func (tt *Tree) deleteBtnFor(node *TreeNode) *Button {
	if b, ok := tt.delBtns[node]; ok {
		return b
	}
	ib := NewButton(tt.ID()+"-del", "")
	ib.SetVariant(theme.ButtonIcon)
	ib.SetStartIcon(theme.IconDelete)
	// In-cell density contract: the row trash is a Small control, so it
	// keeps its 4px inset from the row dividers instead of filling the row.
	ib.SetSize(theme.ButtonSizeSmall)
	// Dense per-row affordance: smaller-than-default icon so the trash
	// reads at the same visual weight as the chrome-sized "+ Add row" /
	// "+ Add column" glyphs above it. layoutDeleteBtn centers the button
	// within the trailing-affordance slot.
	ib.SetIconSize(deleteIconSize())
	// Flat tint (OnSurfaceVariant → OnSurface on hover) suppresses the
	// state-layer rect that previously read as an extra "box" floating
	// beside the icon.
	ib.SetFlat(true)
	ib.SetParent(tt)
	ib.SubscribeClicked(func() { tt.DeleteNode(node) })
	tt.delBtns[node] = ib
	return ib
}

// selectionCheckboxFor returns the cached single-option Checkbox for
// node's leading selection slot, building it on first use. The checkbox
// mirrors tt.selected[node] (plus tri-state via Indeterminate for parents
// with mixed-selected descendants) and toggles it on click. Composing
// Checkbox keeps the state-layer, focus ring, density, color, and
// theme reactivity free instead of hand-painting glyphs.
func (tt *Tree) selectionCheckboxFor(node *TreeNode) *Checkbox {
	if c, ok := tt.selBoxes[node]; ok {
		tt.syncCheckboxState(c, node)
		return c
	}
	cb := NewCheckbox(tt.ID()+"-sel-"+node.Label, []string{""})
	cb.Size = SelectableSizeSmall
	cb.SetParent(tt)
	// Shift+clicks route through the Tree's Gmail-style range rule instead
	// of the checkbox's own single-row toggle: every selectable row in the
	// anchor..row range takes the clicked box's new state. The press is
	// intercepted before the internal toggle so Changed never fires for it
	// (no double publish); plain clicks fall through to the mirror below.
	prevDown := cb.Base().OnMouseDown
	cb.Base().OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft && tt.Selection == SelectionMulti && ev.Modifiers&core.ModShift != 0 {
			ev.Handled = true
			tt.checkboxClick(node, ev.Modifiers)
			tt.syncCheckboxState(cb, node)
			return
		}
		if prevDown != nil {
			prevDown(ev)
		}
	}
	cb.SubscribeChanged(func(_ []int) {
		// Mirror checkbox state back into Tree.Selected, then publish so
		// subscribers see the change.
		if cb.Selected[0] {
			tt.selected[node] = true
		} else {
			delete(tt.selected, node)
		}
		tt.anchor = node
		tt.selectionPub.Publish(tt.SelectedNode())
		tt.Repaint()
	})
	tt.selBoxes[node] = cb
	tt.syncCheckboxState(cb, node)
	return cb
}

// syncCheckboxState writes node's current Selected / Disabled state into
// the checkbox, including tri-state Indeterminate when the node has some
// but not all descendants selected. Called every Layout pass before the
// checkbox is drawn so the visual stays in sync with the model.
func (tt *Tree) syncCheckboxState(cb *Checkbox, node *TreeNode) {
	// The checkbox's own Layout no longer repaints, so this sync is the one
	// place that knows its state moved: it dirties the checkbox only on a
	// real change.
	wasSel, wasInd, wasEn := cb.Selected[0], cb.Indeterminate[0], cb.Enabled
	defer func() {
		if cb.Selected[0] != wasSel || cb.Indeterminate[0] != wasInd || cb.Enabled != wasEn {
			cb.RepaintSelf()
		}
	}()
	if tt.selected[node] {
		cb.Selected[0] = true
		delete(cb.Indeterminate, 0)
	} else {
		delete(cb.Selected, 0)
		// Tri-state: parent shows partial-fill when some-but-not-all of its
		// descendants are selected. Leaves are never indeterminate.
		if hasMixedDescendantSelection(node, tt.selected) {
			cb.Indeterminate[0] = true
		} else {
			delete(cb.Indeterminate, 0)
		}
	}
	cb.Enabled = !node.Disabled
}

// hasMixedDescendantSelection reports whether node has both at least one
// selected and at least one unselected descendant (i.e., it should render
// as tri-state Indeterminate). Returns false for leaves.
func hasMixedDescendantSelection(node *TreeNode, selected map[*TreeNode]bool) bool {
	if node == nil || len(node.Children) == 0 {
		return false
	}
	var anySel, anyUnsel bool
	var walk func(n *TreeNode)
	walk = func(n *TreeNode) {
		for _, c := range n.Children {
			if selected[c] {
				anySel = true
			} else if len(c.Children) == 0 {
				anyUnsel = true
			}
			walk(c)
			if anySel && anyUnsel {
				return
			}
		}
	}
	walk(node)
	return anySel && anyUnsel
}

// headerSelectAllVisible reports whether the header carries the select-all
// Checkbox at all (laid out and synced): the selection slot is reserved,
// with Multi selection and a visible header strip to host it in. Whether
// it is shown is headerSelectBoxShown.
func (tt *Tree) headerSelectAllVisible() bool {
	return tt.selectionSlot() && tt.Selection == SelectionMulti && tt.headerVisible()
}

// headerSelectAllFor returns the header's select-all Checkbox, building it
// on first use. The box mirrors the listed selection (checked when every
// selectable listed row is selected, indeterminate on a partial set) and a
// click selects all unless all are selected, then clears. Composing
// Checkbox keeps the tri-state, state-layer and theme reactivity free
// instead of hand-painting a box. Never disabled: while a source-mode
// select-all load is in flight the selection simply does not change yet.
func (tt *Tree) headerSelectAllFor() *Checkbox {
	if tt.headerSelBox != nil {
		return tt.headerSelBox
	}
	cb := NewCheckbox(tt.ID()+"-sel-all", []string{""})
	cb.Size = SelectableSizeSmall
	cb.SetParent(tt)
	cb.SubscribeChanged(func(_ []int) {
		if tt.headerAllSelected() {
			tt.ClearSelection()
		} else {
			tt.selectAllRows()
		}
		tt.syncHeaderSelectAll()
	})
	tt.headerSelBox = cb
	tt.syncHeaderSelectAll()
	return cb
}

// headerSelectCounts returns the select-all basis: how many listed rows
// can carry selection, and how many of those are selected.
func (tt *Tree) headerSelectCounts() (total, sel int) {
	for _, n := range tt.visible {
		if !tt.canSelect(n) {
			continue
		}
		total++
		if tt.selected[n] {
			sel++
		}
	}
	return total, sel
}

// headerAllSelected reports whether every selectable listed row is
// selected (the checked state). Empty or partial reads as not-all.
func (tt *Tree) headerAllSelected() bool {
	total, sel := tt.headerSelectCounts()
	return total > 0 && sel == total
}

// syncHeaderSelectAll writes the listed selection into the header box:
// checked when all selectable listed rows are selected, unchecked when
// none are, indeterminate otherwise. Called every Layout pass and before
// every header paint so the visual stays in sync with the model.
func (tt *Tree) syncHeaderSelectAll() {
	cb := tt.headerSelectAllFor()
	total, sel := tt.headerSelectCounts()
	wasSel, wasInd := cb.Selected[0], cb.Indeterminate[0]
	defer func() {
		if cb.Selected[0] != wasSel || cb.Indeterminate[0] != wasInd {
			cb.RepaintSelf()
		}
	}()
	switch {
	case total > 0 && sel == total:
		cb.Selected[0] = true
		delete(cb.Indeterminate, 0)
	case sel == 0:
		delete(cb.Selected, 0)
		delete(cb.Indeterminate, 0)
	default:
		delete(cb.Selected, 0)
		cb.Indeterminate[0] = true
	}
}

// headerTitleStart is column col's header content start: the padded column
// edge, pushed past the selection slot for column 0 when row checkboxes
// show, so the title (and the sort caret anchored to it) never paints
// under the header's select-all box. The lead matches a depth-0 row's own
// content start (see col0LeadAt), so header and body content align.
func (tt *Tree) headerTitleStart(col int, x int) int {
	start := x + tt.cellPad()
	if col == 0 && tt.selectionSlot() {
		indentCol0 := !tt.SuppressHierarchy && tt.hasAnyVisibleCaret()
		start = x + tt.col0LeadAt(0, true, indentCol0) + tt.cellPad()
	}
	return start
}

// SetSelected is the imperative API mirror of MUI's `apiRef.setItemSelection`:
// toggle node's selected state and (when the selection slot is reserved)
// keep the per-row checkbox widget in sync. Skips disabled nodes. Publishes
// SubscribeSelectionChanged when the state actually changes.
func (tt *Tree) SetSelected(node *TreeNode, selected bool) {
	if node == nil || node.Disabled || node.IsSubheader {
		return
	}
	if tt.Selection == SelectionNone {
		return
	}
	cur := tt.selected[node]
	if cur == selected {
		return
	}
	if selected {
		if tt.Selection == SelectionSingle {
			tt.selected = map[*TreeNode]bool{node: true}
		} else {
			tt.selected[node] = true
		}
		tt.anchor = node
	} else {
		delete(tt.selected, node)
	}
	if cb, ok := tt.selBoxes[node]; ok {
		tt.syncCheckboxState(cb, node)
	}
	tt.selectionPub.Publish(tt.SelectedNode())
	tt.Repaint()
}

// removeNode detaches n from its parent's Children. Returns true when n
// was found and removed. The Root node is never removed (returns false).
func (tt *Tree) removeNode(n *TreeNode) bool {
	if n == nil || n == tt.root || tt.root == nil {
		return false
	}
	parent := tt.findParent(tt.root, n)
	if parent == nil {
		return false
	}
	for i, c := range parent.Children {
		if c == n {
			parent.Children = append(parent.Children[:i], parent.Children[i+1:]...)
			return true
		}
	}
	return false
}

// SetDescendantRules retains rules for the virtual cell kind and
// applies them now. Implements catalog.DescendantStyler: rules naming a
// TreeCell kind resolve through the Tree's own ChildKind specs against
// the Tree itself (cells are paint, not widgets, so no instance walk
// could reach them); rules for any other base are left to the
// ApplyVariant walk over real children. Registration plus CI
// resolution make apply-time failure unreachable for registered
// variants, so the error is dropped by design — like RuleEditor,
// the Tree has no channel for it outside a rebuild it never does.
func (tt *Tree) SetDescendantRules(rules []catalog.DescendantRule) {
	tt.descendantRules = append([]catalog.DescendantRule(nil), rules...)
	for _, r := range rules {
		specs, ok := catalog.ChildKindSpecs("Tree", r.Base)
		if !ok {
			continue
		}
		_ = catalog.ApplyFields(tt, specs, r.Overrides)
	}
	tt.Repaint()
}

// DeleteNode removes n from the tree, clears it from Selected, refreshes
// the flatten/cells caches, and fires OnDelete(n). No-op (returns false)
// when n is nil, the Root, or not reachable from Root. Exposed so
// consumers can wire their own "delete" affordance (toolbar button,
// menu) without re-implementing the detach/refresh dance.
func (tt *Tree) DeleteNode(n *TreeNode) bool {
	if tt.accessRead() || rowAccess(n) != core.AccessWrite {
		return false
	}
	if tt.source != nil {
		// Source mode: removing the row is the backend's job. The
		// consumer's OnDelete issues the mutation; the source then
		// reports the drop (ChangeRemove / ChangeReload) and the row
		// leaves the tree. There is no static Root tree to detach from,
		// so removeNode does not apply — skip it and just fire OnDelete.
		if n == nil || tt.isSourceSentinel(n) {
			return false
		}
		delete(tt.selected, n)
		delete(tt.delBtns, n)
		if tt.anchor == n {
			tt.anchor = nil
		}
		if tt.hot == n {
			tt.hot = nil
		}
		// A SubscribeRowsChanged subscriber is the primary delete path for
		// source-backed trees: the page's Wire() subscribes with a working
		// client and error surface. The Mutator is Insert/Update machinery;
		// falling through to Mutator.DeleteRow is the last resort so trees
		// with no delete subscriber but a Mutator still function.
		if tt.rowsChangedPub.HasSubscribers() {
			tt.announceRows(RowsDeleted, tt.RowKeyOf(n), tt.levelOf(n), n)
		} else if m := tt.activeMutator(); m != nil {
			m.DeleteRow(n)
		}
		tt.Repaint()
		return true
	}
	level := tt.levelOf(n)
	if !tt.removeNode(n) {
		return false
	}
	delete(tt.selected, n)
	delete(tt.delBtns, n)
	if tt.anchor == n {
		tt.anchor = nil
	}
	if tt.hot == n {
		tt.hot = nil
	}
	tt.refresh()
	tt.announceRows(RowsDeleted, "", level, n)
	tt.Repaint()
	return true
}

// deleteSelected removes every currently-selected node (in visible
// order, so OnDelete fires top-to-bottom). After removal, selection
// moves to the row that took the first-removed row's position (or the
// last row, or nothing when the tree is empty).
func (tt *Tree) deleteSelected() {
	tt.DeleteSelected()
}

// DeleteSelected removes every currently-selected node — the wireable,
// nullary bulk-delete seam a trailing action-bar button (or any Button's
// Clicked signal) targets. It reads the live selection, so callers never
// snapshot row indices or node pointers across frames: identity is
// resolved at execution time. In source mode each row routes through the
// same per-row path as DeleteNode (OnDelete, else the active mutator);
// static rows detach from Root. No-op when nothing is selected or the
// Tree is not Deletable; NoDelete rows survive.
func (tt *Tree) DeleteSelected() {
	if tt.accessRead() || !tt.Deletable || len(tt.selected) == 0 {
		return
	}
	victims := tt.SelectedNodes()
	// Filter out NoDelete nodes — selection can still include them (e.g.
	// the user shift-selected across a deletable + non-deletable range).
	filtered := victims[:0]
	for _, n := range victims {
		if !n.NoDelete && rowAccess(n) == core.AccessWrite {
			filtered = append(filtered, n)
		}
	}
	victims = filtered
	if len(victims) == 0 {
		return
	}
	firstIdx := tt.indexOf(victims[0])
	for _, n := range victims {
		tt.DeleteNode(n)
	}
	switch {
	case len(tt.visible) == 0:
		// nothing left to select
	case firstIdx < 0:
		// fall through
	default:
		i := firstIdx
		if i >= len(tt.visible) {
			i = len(tt.visible) - 1
		}
		tt.selectIndex(i)
	}
}

// addRowEnabled reports whether the Tree offers an "Add row" affordance at all.
// Both paths that can add a row route through the one button in the top band:
// A add subscriber (append to the authored data) and Insertable (open the inline
// insert draft). Keeping it a single predicate is what stops the two from
// drifting into separate affordances in separate places again.
func (tt *Tree) addRowEnabled() bool {
	if tt.accessRead() {
		return false
	}
	return tt.designerAddPub.HasSubscribers() || (tt.Insertable && len(tt.columns) > 0 && tt.canInsertHere())
}

// trailingDeleteVisible reports whether the bulk-delete action shows: the
// Tree is Deletable, multi-select is on, and something is selected. It is
// the show/hide rule for the action — no disabled Delete sitting at zero
// selection (see syncTrailingGroup).
func (tt *Tree) trailingDeleteVisible() bool {
	if tt.accessRead() || !tt.Deletable || tt.Selection != SelectionMulti || len(tt.selected) == 0 {
		return false
	}
	for _, n := range tt.SelectedNodes() {
		if !n.NoDelete && rowAccess(n) == core.AccessWrite {
			return true
		}
	}
	return false
}

// selectionActionsVisible reports whether any selection action shows. The
// count and the clear icon follow it, so a multi-select Tree with nothing to
// do to its selection grows no band chrome.
func (tt *Tree) selectionActionsVisible() bool {
	return tt.trailingDeleteVisible() || tt.hasBulkEdit()
}

// trailingGroupVisible reports whether the top band's trailing group has
// anything to show at all.
func (tt *Tree) trailingGroupVisible() bool {
	return tt.addRowEnabled() || tt.selectionActionsVisible()
}

// syncTrailingGroup aligns the trailing actions with current state: which
// entries show, and the live counts in their labels. Called at the top of
// every band measurement so the band always sizes against the fresh set;
// visibility changes rebuild the group's connected styles so a lone
// visible button keeps full rounding.
func (tt *Tree) syncTrailingGroup() {
	g := tt.trailingGroupFor()
	showAdd := tt.addRowEnabled()
	showDel := tt.trailingDeleteVisible()
	showEdit := tt.hasBulkEdit()
	showSelection := showDel || showEdit
	if showDel {
		tt.trailingDelBtn.SetText(fmt.Sprintf("Delete (%d)", len(tt.selected)))
	}
	if showEdit {
		tt.trailingEditBtn.SetText(fmt.Sprintf("Edit (%d)", len(tt.selected)))
	}
	if showSelection {
		tt.trailingCount.SetText(fmt.Sprintf("%d selected", len(tt.selected)))
	}
	changed := false
	for _, e := range []struct {
		btn  *Button
		show bool
	}{
		{tt.trailingAddBtn, showAdd},
		{tt.trailingDelBtn, showDel},
		{tt.trailingEditBtn, showEdit},
		{tt.trailingClearBtn, showSelection},
	} {
		if e.btn.Base().IsVisible() != e.show {
			e.btn.Base().SetVisible(e.show)
			changed = true
		}
	}
	if changed {
		g.rebuildConnectedStyles()
	}
}

// trailingGroupSize is the trailing group's slot size, or the zero size
// when the Tree offers no trailing action. topBandH, layoutTopBand,
// trailingGroupRect and Measure all size the band through here, so what
// the band reserves and what the group is laid out at can't drift.
//
// The group is measured live (not pinned at build like the old single
// button was): its visible set changes with selection, and a pinned size
// would size the band against a stale set.
func (tt *Tree) trailingGroupSize() render.Size {
	tt.syncTrailingGroup()
	if !tt.trailingGroupVisible() {
		return render.Size{}
	}
	return tt.trailingGroupFor().Measure(render.Constraints{MaxW: unboundedMeasureW})
}

// trailingCountSize is the "N selected" label's slot, including its gap from
// the group, or the zero size when the label does not show. The label is the
// first thing to go when the band is too narrow: the actions still work without
// it, and the action labels already carry the count.
func (tt *Tree) trailingCountSize() render.Size {
	a := tt.trailingGroupSize()
	if a.W == 0 || !tt.selectionActionsVisible() {
		return render.Size{}
	}
	nat := tt.trailingCount.Measure(render.Constraints{MaxW: unboundedMeasureW})
	s := render.Size{W: nat.W + theme.Active().Tokens.Space(trailingCountGapMult), H: nat.H}
	if w := tt.Bounds().W; w > 0 && a.W+s.W+2*tt.topBandInset() > w {
		return render.Size{}
	}
	return s
}

// trailingCountShown reports whether the "N selected" label occupies the band.
func (tt *Tree) trailingCountShown() bool { return tt.trailingCountSize().W > 0 }

// trailingGroupRect returns the trailing group's slot in the top band,
// right-aligned against the widget's inner edge, on the same horizon as
// the FilterBar's "Add filter". Empty rect when the Tree offers no
// trailing action.
//
// It shares the top band rather than occupying a full-width strip along the
// bottom: that strip was a square FillRect painted over the container's rounded
// bottom corners, so a Soft/Pill table's top corners rounded while its bottom
// corners read square.
func (tt *Tree) trailingGroupRect() render.Rect {
	n := tt.trailingGroupSize()
	if n.W == 0 {
		return render.Rect{}
	}
	b := tt.Bounds()
	inset := tt.topBandInset()
	return render.Rect{
		X: b.Right() - inset - n.W,
		Y: b.Y + (tt.topBandH()-n.H)/2,
		W: n.W,
		H: n.H,
	}
}

// sortHitRect returns the rect of column i's title + sort-caret slot in
// the header strip. The hit-test for "click → toggle sort" uses this
// instead of the full column rect: dead space to the right of the title
// must NOT toggle sort, since at typical column widths most of the
// header is empty and clicking it was reading as accidental.
//
// Empty rect when the column has no title and isn't being renamed —
// nothing to anchor the affordance to, so there's no click target.
func (tt *Tree) sortHitRect(i int) render.Rect {
	if i < 0 || i >= len(tt.columns) {
		return render.Rect{}
	}
	c := tt.columns[i]
	// A hidden title has no sort target: the header paints no title for
	// the caret to anchor to, so a click there must not toggle sort.
	if c.HideTitle {
		return render.Rect{}
	}
	title := c.Title
	if tt.IsEditingColumn(i) {
		title = string(tt.editBuf)
	}
	if title == "" {
		return render.Rect{}
	}
	widths := tt.columnWidths()
	if i >= len(widths) {
		return render.Rect{}
	}
	headerH := tt.headerH()
	x := tt.columnLeftW(widths, i)
	colW := widths[i]
	tw := measureSubheaderText(title)
	titleStart := tt.headerTitleStart(i, x)
	// The title's x follows the paint (drawHeader): aligned within
	// [titleStart, contentRight], where contentRight stops at the funnel /
	// "⋮" affordances or the padded column edge.
	contentRight := tt.headerAffordanceLeft(i, x+colW)
	if contentRight >= x+colW {
		contentRight = x + colW - tt.cellPad()
	}
	tx := titleStart
	align := c.EffectiveAlign()
	switch align {
	case ColumnAlignCenter:
		tx = titleStart + (contentRight-titleStart-tw)/2
	case ColumnAlignRight:
		tx = contentRight - tw
	}
	if tx < titleStart {
		tx = titleStart
	}
	// Reserve room for a sort-caret icon whether or not this column is the
	// active sort — keeps the hit area stable when sort engages so the
	// user doesn't see the click target shift under their cursor. A
	// right-aligned title paints its caret on the leading side, half a
	// cell-pad off the title, so the reserve sits left of the title there.
	caretW := chevronIconSize()
	if align == ColumnAlignRight {
		caretW += tt.cellPad() / 2
		return render.Rect{X: tx - caretW, Y: tt.headerTop(), W: tw + caretW, H: headerH}
	}
	return render.Rect{X: tx, Y: tt.headerTop(), W: tw + caretW, H: headerH}
}

// addColumnRect returns the synthetic "+ Add column" hit rect at the
// right edge of the header strip with a add-column subscriber, in the
// trailing slot trailingReserveW keeps clear of the columns.
// Empty rect when not set, when SuppressHeader hides the strip, or when
// the header is too narrow to host the affordance. The slot ends at the scrollbar gutter when the Tree scrolls itself,
// the same right edge rowDeleteRect uses, so the two stay aligned. It reads
// only gutterW (cached flag) — column resolution calls this function.
func (tt *Tree) addColumnRect() render.Rect {
	if !tt.addColumnReserved() {
		return render.Rect{}
	}
	b := tt.Bounds()
	slot := tt.trailingSlotW()
	if b.W < slot {
		return render.Rect{}
	}
	return render.Rect{
		X: b.Right() - tt.gutterW() - slot,
		Y: tt.headerTop(),
		W: slot,
		H: tt.headerH(),
	}
}

// invalidateCellCache drops every per-(node, col) cached cell widget so
// the next layout rebuilds with the current Columns. Required after any
// mutation that changes column identity / count (Columns mutation, or
// AddColumn / InsertColumn / RemoveColumn).
func (tt *Tree) invalidateCellCache() {
	tt.staleColumnWidths()
	tt.cells = map[cellKey]core.Widget{}
	tt.staleChildOrder()
	tt.dropColumnFloors()
}

// dropColumnFloors clears the memoized per-column height floors (text and
// control alike) so the next layout re-probes them. Every site that reset
// colMinH resets both; invalidateCellMetrics calls this too, which covers
// the fold-flip sites outside this file that nil colMinH directly.
func (tt *Tree) dropColumnFloors() {
	tt.colMinH = nil
	tt.colCtrlH = nil
	tt.colIsText = nil
}

// pruneCellCache drops cached cells whose node is no longer visible. Cells
// are keyed by node pointer and Children() exposes the whole cache to the
// dispatcher's hit-test; after a refresh/reload swaps the visible rows (an
// property panel selection change re-pages its Fields tree to a different field
// set), the departed rows' cell widgets would otherwise linger with their
// stale bounds — overlapping the new cells at the same row Y — and steal
// clicks at random (Go map iteration order picks the winner). The draft row
// (pinned, not in visible) is retained. Cheap: one pass over cells + visible,
// only on the reflatten paths.
func (tt *Tree) pruneCellCache() {
	tt.staleChildOrder() // the visible rows were reflattened
	if len(tt.cells) == 0 {
		return
	}
	live := make(map[*TreeNode]struct{}, len(tt.visible)+1)
	for _, n := range tt.visible {
		live[n] = struct{}{}
	}
	if tt.draftNode != nil {
		live[tt.draftNode] = struct{}{}
	}
	for k := range tt.cells {
		if _, ok := live[k.node]; !ok {
			delete(tt.cells, k)
			tt.staleChildOrder()
		}
	}
}
