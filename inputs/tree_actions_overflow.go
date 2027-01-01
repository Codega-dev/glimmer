package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ActionsOverflowMode decides whether a Tree's action columns stay as one
// button per action or fold into a single trailing "⋮" column.
//
// An action column is one whose CellType is "action", or whose CellTemplate is a
// Button: it carries no row value, only a control that fires RowAction{Col}.
// Three of them cost three columns, and on a narrow grid they crush the data
// columns, so the Tree can fold them the way ButtonGroup.CollapseToMenu folds
// trailing entries (docs/kb/breakpoints.md: content-driven fit).
//
//   - ActionsOverflowNever (default) keeps every action column as authored.
//   - ActionsOverflowNarrow folds when the granted width is smaller than the data
//     columns' minimum widths plus the action columns' natural widths, and
//     re-decides on every Layout, so widening the Tree unfolds them.
//   - ActionsOverflowAlways always folds: the dense preset.
type ActionsOverflowMode int

const (
	ActionsOverflowNever ActionsOverflowMode = iota
	ActionsOverflowNarrow
	ActionsOverflowAlways
)

// ActionsRevealMode decides where a Tree's row actions are shown: in their own
// columns on every row, or floating over the row the user is working with.
//
// The row actions are a row's action-column buttons (or the folded "⋮" when
// ActionsOverflow folds them) followed by the Deletable trash.
//
//   - ActionsRevealAlways (default) gives every action column its width and
//     draws its buttons on every row; the Deletable trash keeps its reserved
//     trailing slot and shows on the hovered row. Choose it where there is no
//     hover (touch): glimmer has no pointer-kind signal, so the host decides.
//   - ActionsRevealOnHover gives action columns no width and reserves no trash
//     slot. The row's actions float, as one group, over the trailing cells of
//     the row under the pointer, the keyboard-cursor row, a row whose action
//     holds focus and the row whose actions menu is open, on an opaque scrim in
//     the row's own wash with a fade to its left (the Gmail / Linear / Notion
//     pattern). A column with TreeColumn.ActionsAnchor gives the group its
//     place instead: the actions replace that column's cell on the shown row.
//     When hover is unavailable — a finger cannot hover (core.HoverAvailable) —
//     the selected rows' actions float on them too, since no row can ever be
//     the hovered row on a touch screen; every row's actions still do not show,
//     because that would cost table width.
//
// Shift+F10 opens the keyboard-cursor row's actions menu in either mode, so
// the actions stay reachable by keyboard.
type ActionsRevealMode int

const (
	ActionsRevealAlways ActionsRevealMode = iota
	ActionsRevealOnHover
)

// actionsRevealOptions lists ActionsRevealMode for the property panel picker.
var actionsRevealOptions = []catalog.FieldOption{
	{Value: ActionsRevealAlways, Label: "Always"},
	{Value: ActionsRevealOnHover, Label: "On hover"},
}

// SetActionsReveal selects where row actions are shown and drops the
// measurements the previous mode produced: action columns change width, and
// the trash gains or loses its reserved slot.
func (tt *Tree) SetActionsReveal(m ActionsRevealMode) {
	tt.ActionsReveal = m
	tt.colMinH = nil
	tt.invalidateCellMetrics()
	tt.staleChildOrder()
	tt.Repaint()
}

// actionColumnFloats reports whether col is an action column that
// ActionsRevealOnHover takes out of the grid: it resolves to zero width, paints
// no header title, and its cells draw only inside a shown row's floating
// group (rowActionsShown).
func (tt *Tree) actionColumnFloats(col int) bool {
	return tt.ActionsReveal == ActionsRevealOnHover && tt.isActionColumn(col)
}

// rowActionsShown reports whether node's row actions are shown. Under
// ActionsRevealAlways they always are: the action cells are ordinary cells (the
// Deletable trash keeps its own per-row rule, rowShowsTrash). Under
// ActionsRevealOnHover the group shows on the hovered row, the row holding the
// visible keyboard cursor, a row one of whose actions holds keyboard focus, the
// row whose actions menu is open, and — when hover is unavailable — every
// selected row, since a finger cannot hover. Subheader, separator, draft and
// skeleton (source placeholder) rows never show it.
//
// **invariant:** the row draw and Tree.Children both read this predicate, so a
// row action is drawn exactly when the dispatcher can route hover, clicks and
// focus to it. Hidden-by-reveal is not hidden-by-host: rowActions still lists a
// hidden row's actions (the menu offers them) and no SetVisible is toggled.
func (tt *Tree) rowActionsShown(node *TreeNode) bool {
	return tt.rowActionsShownWith(node, tt.focusedOwnChild())
}

// rowActionsShownWith is rowActionsShown with the Tree's focused direct child
// (focusedOwnChild) already resolved, so a caller walking every row resolves
// the focus chain once.
func (tt *Tree) rowActionsShownWith(node *TreeNode, focused core.Widget) bool {
	if node == nil || node.IsSubheader || node.IsSeparator || node == tt.draftNode || tt.isSourceSentinel(node) {
		return false
	}
	if tt.ActionsReveal != ActionsRevealOnHover {
		return true
	}
	switch {
	case node == tt.hot:
		return true
	case node == tt.keyCursor && tt.cursorRingVisible():
		return true
	case tt.actionsMenuOpenFor(node):
		return true
	case !core.HoverAvailable() && tt.IsSelected(node):
		// A finger cannot hover, so no row is ever the hovered row: the
		// selected rows' actions show on them.
		return true
	}
	return focused != nil && tt.rowOwnsAction(node, focused)
}

// actionsMenuOpenFor reports whether the actions menu is open for node: the
// row openActionsMenu last opened it for, while the menu is still open. A
// dismissed menu no longer counts, whichever path closed it.
func (tt *Tree) actionsMenuOpenFor(node *TreeNode) bool {
	f := &tt.actionsFold
	return node != nil && node == f.menuRow && f.menu != nil && f.menu.IsOpen()
}

// focusedOwnChild returns the Tree's direct child that holds keyboard focus or
// contains the focused widget, or nil when focus is outside the Tree's
// children (or on the Tree itself).
func (tt *Tree) focusedOwnChild() core.Widget {
	self := core.Widget(tt)
	for w := dispatch.Focused(); w != nil; {
		p := w.Base().Parent()
		if p == self {
			return w
		}
		w = p
	}
	return nil
}

// rowOwnsAction reports whether w is one of node's row-action widgets: an
// action column's cached cell, the row's kebab, or its trash. It only looks
// widgets up, never builds one.
func (tt *Tree) rowOwnsAction(node *TreeNode, w core.Widget) bool {
	if w == nil {
		return false
	}
	for col := range tt.columns {
		if tt.isActionColumn(col) {
			if c, ok := tt.cells[cellKey{node: node, col: col}]; ok && c == w {
				return true
			}
		}
	}
	if c, ok := tt.cells[cellKey{node: node, col: kebabCol}]; ok && c == w {
		return true
	}
	if b, ok := tt.delBtns[node]; ok && core.Widget(b) == w {
		return true
	}
	return false
}

// kebabCol keys a row's kebab button in Tree.cells. It is below every real
// column index, so the per-column cache sweeps (InvalidateColumnCells, the
// Children walk) never mistake it for a column's cell, while the per-row sweeps
// (pruneCellCache, a cache reset) drop it with the row's other cells.
const kebabCol = -2

// actionsFoldState is the Tree's action-fold bookkeeping.
//
// **invariant:** probe is zero outside a fold decision or a Measure under
// ActionsOverflowNarrow; while it is positive the Tree behaves as if nothing were
// folded, which is how the "unfolded" widths a fold decision compares against
// are read without perturbing the live state.
//
// **invariant:** menuRow is the row openActionsMenu last opened the menu for;
// it counts as "menu open" only while menu.IsOpen(), so a dismissal by any
// path (a pick, Escape, a click outside) clears it without a hook.
type actionsFoldState struct {
	narrowFolded bool // ActionsOverflowNarrow's decision from the last Layout
	probe        int
	menu         *Menu
	menuRow      *TreeNode
	// revealFocus / revealMenu are what syncActionsReveal saw last frame: the
	// focused direct child and the open menu's row, whose changes repaint.
	revealFocus core.Widget
	revealMenu  *TreeNode
}

// actionsOverflowOptions lists ActionsOverflowMode for the property panel picker.
var actionsOverflowOptions = []catalog.FieldOption{
	{Value: ActionsOverflowNever, Label: "Never"},
	{Value: ActionsOverflowNarrow, Label: "Narrow"},
	{Value: ActionsOverflowAlways, Label: "Always"},
}

// SetActionsOverflow selects the action-column overflow mode and drops the
// measurements the previous mode produced, so the next layout re-decides.
func (tt *Tree) SetActionsOverflow(m ActionsOverflowMode) {
	tt.ActionsOverflow = m
	tt.actionsFold.narrowFolded = false
	tt.colMinH = nil
	tt.invalidateCellMetrics()
	tt.Repaint()
}

// isActionColumn reports whether col is declared as an action column.
func (tt *Tree) isActionColumn(col int) bool {
	if col < 0 || col >= len(tt.columns) {
		return false
	}
	c := &tt.columns[col]
	return c.CellType == "action" || (c.CellTemplate != nil && c.CellTemplate.Widget == "Button")
}

// foldHost is the action column that hosts the kebab when the actions fold: the
// last one, so the kebab lands where the trailing action sat. -1 when the Tree
// has no action columns.
func (tt *Tree) foldHost() int {
	for i := len(tt.columns) - 1; i >= 0; i-- {
		if tt.isActionColumn(i) {
			return i
		}
	}
	return -1
}

// foldActive reports whether the action columns are folded right now. It is
// false while a probe is open and for a Tree with no action columns.
func (tt *Tree) foldActive() bool {
	if tt.actionsFold.probe > 0 {
		return false
	}
	switch tt.ActionsOverflow {
	case ActionsOverflowAlways:
		return tt.foldHost() >= 0
	case ActionsOverflowNarrow:
		return tt.actionsFold.narrowFolded
	}
	return false
}

// cellFolded reports whether col is an action column that is folded away: it
// either collapses to zero width (every folded column but the host) or hosts the
// kebab. The ActionsOverflowNever check comes first so an unconfigured Tree pays one
// comparison per lookup.
func (tt *Tree) cellFolded(col int) bool {
	return tt.ActionsOverflow != ActionsOverflowNever && tt.isActionColumn(col) && tt.foldActive()
}

// columnCollapsed reports whether col resolves to zero width: a folded action
// column other than the kebab's host, or any action column ActionsRevealOnHover
// floats out of the grid (actionColumnFloats).
func (tt *Tree) columnCollapsed(col int) bool {
	return tt.actionColumnFloats(col) || (tt.cellFolded(col) && col != tt.foldHost())
}

// foldedWidth is the width a folded or floating column resolves to: zero for a
// collapsed column (folded away, or floated by ActionsRevealOnHover), the kebab
// slot (plus cell padding) for the fold host. ok is false when col keeps its
// authored sizing.
func (tt *Tree) foldedWidth(col int) (w int, ok bool) {
	if tt.actionColumnFloats(col) {
		return 0, true
	}
	if !tt.cellFolded(col) {
		return 0, false
	}
	if col != tt.foldHost() {
		return 0, true
	}
	return tt.kebabSlotW() + 2*tt.cellPad(), true
}

// ActionsFolded reports whether the action columns are currently folded into
// the kebab.
func (tt *Tree) ActionsFolded() bool {
	h := tt.foldHost()
	return h >= 0 && tt.cellFolded(h)
}

// ActionsMenu returns the live kebab menu (the one the most recent kebab press
// built), or nil before any has opened. Exposed for tooling and shots that need
// to drive the open menu's items.
func (tt *Tree) ActionsMenu() *Menu { return tt.actionsFold.menu }

// reevaluateActionFold re-decides ActionsOverflowNarrow against the width the Tree was
// just granted. Layout calls it first: row heights, cell positions and column
// widths all read the decision.
func (tt *Tree) reevaluateActionFold() {
	if tt.ActionsOverflow != ActionsOverflowNarrow {
		return
	}
	now := tt.actionsDontFit()
	if now == tt.actionsFold.narrowFolded {
		return
	}
	tt.actionsFold.narrowFolded = now
	tt.colMinH = nil
	tt.invalidateCellMetrics()
}

// actionsDontFit reports whether the granted width is smaller than what the
// grid needs unfolded: each data column at its minimum plus each action column
// at its natural width. Reading both unfolded (a probe) is what keeps the
// decision from flapping — folding shrinks the grid, but never the number this
// compares the grant against.
func (tt *Tree) actionsDontFit() bool {
	if tt.foldHost() < 0 {
		return false
	}
	tt.actionsFold.probe++
	defer func() { tt.actionsFold.probe-- }()

	granted := tt.Bounds().W - tt.gutterW() - tt.trailingReserveW()
	need := 0
	for i := range tt.columns {
		if tt.isActionColumn(i) {
			need += tt.actionNaturalWidth(i)
		} else {
			need += tt.effMinWidth(i)
		}
	}
	return granted < need
}

// actionNaturalWidth is the width an action column takes unfolded: its header
// or its widest cell, whichever is larger. It measures directly rather than
// through the shared content-width cache, which belongs to whichever fold state
// is live.
func (tt *Tree) actionNaturalWidth(col int) int {
	pad := tt.cellPad()
	n := tt.headerMinWidth(col)
	if cw := tt.measureColumnCellWidth(col); cw+2*pad > n {
		n = cw + 2*pad
	}
	return n
}

// withUnfoldedActions runs fn with the fold suspended when the mode is
// ActionsOverflowNarrow, so Measure reports the width the Tree WANTS rather than the
// width it settled on. Reporting the folded width would let a content-sized
// parent grant exactly that and pin the Tree folded forever.
func (tt *Tree) withUnfoldedActions(fn func()) {
	if tt.ActionsOverflow != ActionsOverflowNarrow {
		fn()
		return
	}
	tt.actionsFold.probe++
	defer func() { tt.actionsFold.probe-- }()
	fn()
}

// foldedCell is the cell cellFor hands out for a folded action column: nothing
// for a collapsed one, the row's kebab for the host (nothing when the row has no
// action to offer, so no dead control is drawn).
func (tt *Tree) foldedCell(node *TreeNode, col int) core.Widget {
	if col != tt.foldHost() || len(tt.rowActions(node)) == 0 {
		return nil
	}
	return tt.kebabFor(node)
}

// childCell is the cached cell Children exposes for (n, col), honouring the
// fold: a collapsed column exposes nothing, the host its kebab. A floating
// action column (ActionsRevealOnHover) exposes nothing here either: its cells,
// or the kebab, are children only inside a shown row's group, which Children
// appends after every cell.
func (tt *Tree) childCell(n *TreeNode, col int) (core.Widget, bool) {
	if tt.actionColumnFloats(col) {
		return nil, false
	}
	if tt.cellFolded(col) {
		if col != tt.foldHost() || len(tt.rowActions(n)) == 0 {
			return nil, false
		}
		w, ok := tt.cells[cellKey{node: n, col: kebabCol}]
		return w, ok
	}
	w, ok := tt.cells[cellKey{node: n, col: col}]
	return w, ok
}

// rowAction is one entry of a row's kebab menu: the action column it stands for
// and the label to show.
type rowAction struct {
	col   int
	label string
}

// rowActions lists the actions a row's kebab offers, in column order. An action
// whose button is hidden or disabled is left out — the menu must not offer what
// the unfolded button would not let the user press. The label is the button's
// own text, else the column title, else "Action".
func (tt *Tree) rowActions(node *TreeNode) []rowAction {
	if node == nil || node.IsSubheader || node.IsSeparator || node == tt.draftNode {
		return nil
	}
	var out []rowAction
	for col := range tt.columns {
		if !tt.isActionColumn(col) {
			continue
		}
		cell := tt.realCellFor(node, col)
		if cell == nil || !cell.Base().IsVisible() {
			continue
		}
		label := tt.columns[col].Title
		if b, ok := cell.(*Button); ok {
			if !b.Enabled {
				continue
			}
			if b.Text != "" {
				label = b.Text
			}
		}
		if label == "" {
			label = "Action"
		}
		out = append(out, rowAction{col: col, label: label})
	}
	return out
}

// newKebab builds a "⋮" button: the Icon variant of Button, the same
// composition ButtonGroup's CollapseToMenu uses for its overflow.
func (tt *Tree) newKebab(id string) *Button {
	b := NewButton(id, "")
	b.SetStartIcon(theme.IconMore)
	b.Checkable = false
	b.SetVariant(theme.ButtonIcon)
	// In-cell density contract: the kebab is a Small control, so it keeps
	// its 4px inset from the row dividers instead of filling the row.
	b.SetSize(theme.ButtonSizeSmall)
	b.SetParent(tt)
	return b
}

// kebabSlotW is the width of the kebab button, probed once per Tree.
func (tt *Tree) kebabSlotW() int {
	if tt.kebabProbe == nil {
		tt.kebabProbe = tt.newKebab(tt.ID() + "-kebab-probe")
	}
	return tt.kebabProbe.Measure(render.Constraints{}).W
}

// kebabFor returns the node's cached kebab button, building it on first use.
// Pressing it opens the node's actions menu anchored under the button.
func (tt *Tree) kebabFor(node *TreeNode) core.Widget {
	key := cellKey{node: node, col: kebabCol}
	if w, ok := tt.cells[key]; ok && w != nil {
		return w
	}
	b := tt.newKebab(tt.cellID(node, kebabCol))
	b.SubscribeClicked(func() { _ = tt.openActionsMenu(node, b) })
	tt.cells[key] = b
	tt.staleChildOrder()
	return b
}

// openActionsMenu lists the node's actions under anchor, then "Delete" when the
// row is deletable (the trash is one of the row's actions). Picking an action
// publishes the RowAction{Col} the unfolded button would have, through
// FireRowAction, so every wire that listens to the button listens to the menu;
// picking Delete does what the trash does. It reports whether a menu opened:
// false for a row with nothing to offer, and for the click whose press on anchor
// closed it. The row is recorded as the menu's row,
// so under ActionsRevealOnHover it stays shown while the menu is open.
func (tt *Tree) openActionsMenu(node *TreeNode, anchor core.Widget) bool {
	actions := tt.rowActions(node)
	deletable := tt.rowTrashable(node)
	if len(actions) == 0 && !deletable {
		return false
	}
	items := make([]menus.MenuItem, 0, len(actions)+1)
	for _, a := range actions {
		col := a.col
		items = append(items, menus.MenuItem{Label: a.label, OnClick: func() {
			tt.FireRowAction(col, node)
			tt.RepaintSelf()
		}})
	}
	if deletable {
		items = append(items, menus.MenuItem{Label: "Delete", OnClick: func() { tt.DeleteNode(node) }})
	}
	if tt.actionsFold.menu == nil {
		tt.actionsFold.menu = NewMenu(tt.ID()+"-actionsmenu", items)
	} else {
		tt.actionsFold.menu.Items = items
	}
	tt.actionsFold.menuRow = node
	tt.actionsFold.menu.ShowAnchored(anchor)
	tt.RepaintSelf()
	return tt.actionsFold.menu.IsOpen()
}

// rowTrashable reports whether node offers the Deletable trash: a deletable
// Tree, and a listed content row that has not opted out (NoDelete).
func (tt *Tree) rowTrashable(node *TreeNode) bool {
	return tt.Deletable && node != nil && !node.NoDelete && rowAccess(node) == core.AccessWrite &&
		!node.IsSubheader && !node.IsSeparator &&
		node != tt.draftNode && !tt.isSourceSentinel(node)
}

// openCursorRowActions is Shift+F10: it opens the keyboard-cursor row's actions
// menu (openActionsMenu) in either reveal mode, anchored at the row's kebab when
// ActionsOverflow folds the actions, else at the row's last action widget (the
// trash counts), placed where it sits now. It reports whether a menu opened;
// a row with no actions opens nothing.
func (tt *Tree) openCursorRowActions() bool {
	idx := tt.cursorIndex()
	if idx < 0 {
		return false
	}
	node := tt.visible[idx]
	var anchor core.Widget
	if tt.ActionsFolded() && len(tt.rowActions(node)) > 0 {
		anchor = tt.kebabFor(node)
	}
	// Place the row's actions before anchoring at one: under On hover the
	// group may not be shown yet, and under Always the trash is laid out only
	// on the hot row.
	if tt.ActionsReveal == ActionsRevealOnHover {
		tt.layoutRowActions(node)
	} else if tt.rowTrashable(node) {
		tt.layoutTrash(tt.deleteBtnFor(node), tt.trashSlotRect(idx))
	}
	if anchor == nil {
		if g := tt.rowActionGroup(node); len(g) > 0 {
			anchor = g[len(g)-1]
		}
	}
	if anchor == nil {
		return false
	}
	return tt.openActionsMenu(node, anchor)
}

// syncActionsReveal repaints when a reveal input that reaches the Tree through
// no event of its own changes under ActionsRevealOnHover: focus moving into or
// out of a row's action widgets (the widget gets the focus event, not the
// Tree), and the actions menu closing by any path. Update calls it once a
// frame; hot and keyboard-cursor changes repaint where they happen.
func (tt *Tree) syncActionsReveal() {
	if tt.ActionsReveal != ActionsRevealOnHover {
		return
	}
	f := &tt.actionsFold
	fc := tt.focusedOwnChild()
	var open *TreeNode
	if f.menu != nil && f.menu.IsOpen() {
		open = f.menuRow
	}
	if fc == f.revealFocus && open == f.revealMenu {
		return
	}
	f.revealFocus, f.revealMenu = fc, open
	tt.layoutShownRowActions()
	tt.RepaintSelf()
}
