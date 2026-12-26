package inputs

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
)

// canSelect reports whether node can carry selection. Subheaders and
// separators are structural chrome, disabled rows are inert, and source
// loading sentinels are placeholders for rows that have not arrived —
// none of them can be selected by any path (click, range, select-all).
// Mirrors MUI DataGrid's non-selectable rows.
func (tt *Tree) canSelect(node *TreeNode) bool {
	if node == nil || node.IsSubheader || node.IsSeparator || node.Disabled {
		return false
	}
	if tt.isSourceSentinel(node) {
		return false
	}
	return true
}

// usableAnchor returns the visible index of the range anchor, or -1 when
// there is no anchor a Shift range can grow from (nil, no longer visible,
// or no longer selectable). Shift+click with no usable anchor behaves as
// the same click without Shift.
func (tt *Tree) usableAnchor() int {
	if tt.anchor == nil || !tt.canSelect(tt.anchor) {
		return -1
	}
	return tt.indexOf(tt.anchor)
}

// rangeBounds orders the anchor and target indices for a Shift range.
func rangeBounds(a, b int) (lo, hi int) {
	if a > b {
		a, b = b, a
	}
	return a, b
}

// selectNode applies a click-time selection update for node, respecting
// Selection mode and Primary/Shift modifiers. In Multi mode: a plain click
// selects only node; Primary+click toggles it; Shift+click replaces the
// selection with the anchor..node range; Primary+Shift+click adds the
// range. Ranges skip rows that cannot be selected. The anchor is the row
// a range grows from: plain and Primary clicks move it, Shift ranges grow
// from it without moving it.
func (tt *Tree) selectNode(node *TreeNode, mods core.Modifiers) {
	if !tt.canSelect(node) {
		return
	}
	if tt.Selection == SelectionNone {
		return
	}
	// Snapshot so the selection publisher fires only on a real change, like
	// Select/Deselect do. A shallow copy is required because the Primary
	// branch mutates tt.selected in place rather than reassigning it.
	prev := make(map[*TreeNode]bool, len(tt.selected))
	for k, v := range tt.selected {
		prev[k] = v
	}
	switch tt.Selection {
	case SelectionNone:
		return
	case SelectionSingle:
		// Single keeps today's behaviour: any click selects the row,
		// including Primary+click (no toggle).
		tt.selected = map[*TreeNode]bool{node: true}
		tt.anchor = node
	case SelectionMulti:
		shift := mods&core.ModShift != 0
		primary := mods.Primary()
		ai := tt.usableAnchor()
		bi := tt.indexOf(node)
		switch {
		case shift && ai >= 0 && bi >= 0:
			lo, hi := rangeBounds(ai, bi)
			if primary {
				for i := lo; i <= hi; i++ {
					if n := tt.visible[i]; tt.canSelect(n) {
						tt.selected[n] = true
					}
				}
			} else {
				next := map[*TreeNode]bool{}
				for i := lo; i <= hi; i++ {
					if n := tt.visible[i]; tt.canSelect(n) {
						next[n] = true
					}
				}
				tt.selected = next
			}
		case shift && primary:
			// Shift with no usable anchor behaves as the same click
			// without Shift: a Primary click toggles.
			if tt.selected[node] {
				delete(tt.selected, node)
			} else {
				tt.selected[node] = true
			}
			tt.anchor = node
		case shift:
			// Shift with no usable anchor behaves as a plain click.
			tt.selected = map[*TreeNode]bool{node: true}
			tt.anchor = node
		case primary:
			if tt.selected[node] {
				delete(tt.selected, node)
			} else {
				tt.selected[node] = true
			}
			tt.anchor = node
		default:
			tt.selected = map[*TreeNode]bool{node: true}
			tt.anchor = node
		}
	}
	// Fire SubscribeSelectionChanged on a true transition — the mouse path
	// historically only fired the OnSelect callback, leaving pub/sub consumers
	// (data binding's SelectedRowKey, the wiki sidebar) dead on click.
	if !sameSelection(prev, tt.selected) {
		tt.selectionPub.Publish(tt.SelectedNode())
	}
	tt.Repaint()
}

// selectVisible selects every selectable row currently listed. It is the
// static landing point of select-all: filters, searches and collapsed
// parents have already narrowed tt.visible, so "all" is exactly the rows
// that match. The anchor is left alone — a later Shift+click still grows
// from the last gesture that set one.
func (tt *Tree) selectVisible() {
	prev := make(map[*TreeNode]bool, len(tt.selected))
	for k, v := range tt.selected {
		prev[k] = v
	}
	next := map[*TreeNode]bool{}
	for _, n := range tt.visible {
		if tt.canSelect(n) {
			next[n] = true
		}
	}
	tt.selected = next
	if !sameSelection(prev, tt.selected) {
		tt.selectionPub.Publish(tt.SelectedNode())
	}
	tt.Repaint()
}

// selectAll selects every listed row (Primary+A and the header select-all
// checkbox share it). In static mode that is every selectable visible row.
// In source mode each listed level loads completely first (through
// requestRemaining, the same fallback filters and sorts use): while the
// load is in flight nothing changes — no partial first-page selection —
// and the selection applies once every listed level is complete. A filter
// in force narrows "all" to the rows that match, and in a hierarchical
// tree "all" is every row currently listed, with expanded levels loaded.
func (tt *Tree) selectAllRows() {
	if tt.Selection != SelectionMulti {
		return
	}
	if tt.source == nil {
		tt.selectVisible()
		return
	}
	if tt.selectAllPending {
		return // a load is already in flight; its completion applies it
	}
	if tt.listedLevelsBlocked() {
		return // a listed level failed: all is unknowable; change nothing
	}
	if !tt.listedLevelsComplete() {
		tt.selectAllPending = true
		tt.loadListedLevels()
	}
	if tt.listedLevelsComplete() {
		tt.selectAllPending = false
		tt.selectVisible()
	}
}

// listedLevels returns the source page caches backing the rows currently
// listed: the root level plus one entry per expanded visible row. Only
// these levels matter to select-all — collapsed subtrees are not listed.
func (tt *Tree) listedLevels() []*windowedKids {
	if tt.source == nil {
		return nil
	}
	var out []*windowedKids
	if k, ok := tt.srcKids[""]; ok {
		out = append(out, k)
	}
	seen := map[*windowedKids]bool{}
	for _, k := range out {
		seen[k] = true
	}
	for _, n := range tt.visible {
		if !n.Expanded {
			continue
		}
		ref, ok := tt.srcNodeKey[n]
		if !ok {
			continue
		}
		k, ok := tt.srcKids[ref.key]
		if !ok || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, k)
	}
	return out
}

// listedLevelsComplete reports whether every listed level holds its full
// row set (see levelComplete).
func (tt *Tree) listedLevelsComplete() bool {
	if tt.source == nil {
		return true
	}
	for _, k := range tt.listedLevels() {
		if !tt.levelComplete(k) {
			return false
		}
	}
	return true
}

// listedLevelsBlocked reports whether any listed level failed a page: its
// full row set is unknowable until the user retries, so a pending
// select-all is dropped rather than hung.
func (tt *Tree) listedLevelsBlocked() bool {
	if tt.source == nil {
		return false
	}
	for _, k := range tt.listedLevels() {
		if len(k.failed) > 0 {
			return true
		}
	}
	return false
}

// loadListedLevels fetches the remaining pages of every listed level so an
// in-memory select-all sees the complete set (same fallback the filter and
// sort paths use). Gated fetches make repeated calls safe.
func (tt *Tree) loadListedLevels() {
	for _, k := range tt.listedLevels() {
		tt.requestRemaining(k)
	}
}

// maybeApplyPendingSelectAll continues a select-all whose levels were still
// loading: it tops up the in-flight fetches and applies the selection once
// every listed level is complete (or drops the pending state when a level
// failed). Called from the page-result path.
func (tt *Tree) maybeApplyPendingSelectAll() {
	if !tt.selectAllPending {
		return
	}
	if tt.listedLevelsBlocked() {
		tt.selectAllPending = false
		return
	}
	tt.loadListedLevels()
	if tt.listedLevelsComplete() {
		tt.selectAllPending = false
		tt.selectVisible()
	}
}

// pruneSelectionToVisible drops selected rows that are no longer listed,
// so the selection is always a subset of what the Tree lists and
// SelectionCount() always equals len(SelectedNodes()): a row that leaves
// the visible list through a column filter, a search, a collapsed parent
// or a removal leaves the selection. Sorting keeps the selection (listed
// rows stay listed), and a refetch keeps it by key (see
// selectionMayStillLoad). Publishes on a real change, like the other
// selection transitions; the caller repaints. Called from both refresh
// paths.
func (tt *Tree) pruneSelectionToVisible() {
	if len(tt.selected) == 0 {
		return
	}
	live := make(map[*TreeNode]bool, len(tt.visible))
	for _, n := range tt.visible {
		live[n] = true
	}
	changed := false
	for n := range tt.selected {
		if live[n] {
			continue
		}
		if tt.source != nil && tt.selectionMayStillLoad(n) {
			continue
		}
		delete(tt.selected, n)
		changed = true
		if tt.anchor == n {
			tt.anchor = nil
		}
		if tt.hot == n {
			tt.hot = nil
		}
		if tt.keyCursor == n {
			tt.keyCursor = nil
			tt.cursorByKeyboard = false
		}
	}
	if changed {
		tt.selectionPub.Publish(tt.SelectedNode())
	}
}

// selectionMayStillLoad reports whether a selected-but-not-visible row's
// absence is merely a page in flight: the row is materialised under a
// currently listed level that does not hold its full row set yet. Such
// rows are kept through a refetch (which preserves selection by key), and
// pruned once the level completes without them. Rows hidden by a
// collapsed ancestor are gone, not loading.
func (tt *Tree) selectionMayStillLoad(n *TreeNode) bool {
	ref, ok := tt.srcNodeKey[n]
	if !ok {
		return false
	}
	if !tt.srcLevelListed(ref.parent) {
		return false
	}
	kids, ok := tt.srcKids[ref.parent]
	if !ok {
		return false
	}
	return !tt.levelComplete(kids)
}

// srcLevelListed reports whether parent's level is currently listed: the
// root level always is; any other level is listed only while its parent
// row is visible and expanded.
func (tt *Tree) srcLevelListed(parent RowKey) bool {
	if parent == "" {
		return true
	}
	pn := tt.srcNode(parent)
	if pn == nil || !pn.Expanded {
		return false
	}
	return tt.indexOf(pn) >= 0
}

// sameSelection reports whether two selection sets hold the same nodes.
func sameSelection(a, b map[*TreeNode]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// checkboxClick applies a click on node through its row checkbox (or a
// checkboxClickToggles list row), honouring Shift. A plain click toggles
// the row, keeping the others; anchor = row. A Shift+click gives every
// selectable row in the anchor..row range the clicked checkbox's new state
// (the state the click moves the row to), without touching rows outside
// the range (Gmail); anchor = row. With no usable anchor a Shift+click
// behaves as a plain click. Publishes once per gesture, as selectNode does.
func (tt *Tree) checkboxClick(node *TreeNode, mods core.Modifiers) {
	if !tt.canSelect(node) {
		return
	}
	if tt.Selection == SelectionNone {
		return
	}
	if tt.selected == nil {
		tt.selected = map[*TreeNode]bool{}
	}
	prev := make(map[*TreeNode]bool, len(tt.selected))
	for k, v := range tt.selected {
		prev[k] = v
	}
	newState := !tt.selected[node]
	if tt.Selection == SelectionMulti && mods&core.ModShift != 0 {
		if ai := tt.usableAnchor(); ai >= 0 {
			if bi := tt.indexOf(node); bi >= 0 {
				lo, hi := rangeBounds(ai, bi)
				for i := lo; i <= hi; i++ {
					if n := tt.visible[i]; tt.canSelect(n) {
						if newState {
							tt.selected[n] = true
						} else {
							delete(tt.selected, n)
						}
					}
				}
				tt.anchor = node
				if !sameSelection(prev, tt.selected) {
					tt.selectionPub.Publish(tt.SelectedNode())
				}
				tt.Repaint()
				return
			}
		}
	}
	tt.toggleSelected(node)
}

// toggleSelected flips node's membership in the selection set and notifies
// (OnSelect + the selection publisher). Used by CheckboxClickToggles so a
// plain click on a checkbox row toggles it without disturbing other rows.
func (tt *Tree) toggleSelected(node *TreeNode) {
	if node == nil {
		return
	}
	if tt.selected == nil {
		tt.selected = map[*TreeNode]bool{}
	}
	if tt.selected[node] {
		delete(tt.selected, node)
	} else {
		tt.selected[node] = true
	}
	tt.anchor = node
	tt.selectionPub.Publish(tt.SelectedNode())
	tt.Repaint()
}

// indexOf returns the row index of node in the visible list, or -1.
func (tt *Tree) indexOf(node *TreeNode) int {
	for i, n := range tt.visible {
		if n == node {
			return i
		}
	}
	return -1
}

// firstSelected returns the row index of the lowest-indexed selected
// node, or -1 if none of Selected is currently visible.
func (tt *Tree) firstSelected() int {
	idx := -1
	for n := range tt.selected {
		i := tt.indexOf(n)
		if i >= 0 && (idx < 0 || i < idx) {
			idx = i
		}
	}
	return idx
}

// IsSelected reports whether n is in the current selection. Safe to call
// with nil (returns false).
func (tt *Tree) IsSelected(n *TreeNode) bool {
	if tt.selected == nil {
		return false
	}
	return tt.selected[n]
}

// Select adds n to the selection (or replaces the entire selection with
// n when multi-select is off). No-op when n is already in that state.
// Fires SubscribeSelectionChanged on a true transition.
func (tt *Tree) Select(n *TreeNode) {
	if n == nil {
		return
	}
	if tt.selected == nil {
		tt.selected = map[*TreeNode]bool{}
	}
	if tt.Selection == SelectionMulti {
		if tt.selected[n] {
			return
		}
		tt.selected[n] = true
	} else {
		if len(tt.selected) == 1 && tt.selected[n] {
			return
		}
		tt.selected = map[*TreeNode]bool{n: true}
	}
	tt.selectionPub.Publish(tt.SelectedNode())
	tt.RepaintSelf()
}

// Deselect removes n from the selection. No-op when n is not selected.
func (tt *Tree) Deselect(n *TreeNode) {
	if n == nil || !tt.selected[n] {
		return
	}
	delete(tt.selected, n)
	tt.selectionPub.Publish(tt.SelectedNode())
	tt.RepaintSelf()
}

// ToggleSelection flips n's selection state. Equivalent to calling
// Deselect when IsSelected(n), Select otherwise.
func (tt *Tree) ToggleSelection(n *TreeNode) {
	if tt.IsSelected(n) {
		tt.Deselect(n)
	} else {
		tt.Select(n)
	}
}

// ClearSelection drops every node from the selection. No-op when the
// selection is already empty.
func (tt *Tree) ClearSelection() {
	if len(tt.selected) == 0 {
		return
	}
	tt.selected = map[*TreeNode]bool{}
	tt.selectionPub.Publish(tt.SelectedNode())
	tt.RepaintSelf()
}

// SubscribeSelectionChanged registers fn to fire on every selection
// transition (programmatic Select/Deselect/ClearSelection and the internal
// click / keyboard / Source-driven paths), delivering the new current
// selection — the primary selected node, or nil when the selection is now
// empty. For a multi-select tree fn receives the primary node; the full set
// is still available via SelectedNodes(). Returns a handle that unsubscribes
// fn when called.
func (tt *Tree) SubscribeSelectionChanged(fn func(*TreeNode)) func() {
	return tt.selectionPub.Subscribe(fn)
}

// SubscribeSelectionCountChanged registers fn to fire on every selection
// transition with the new selection size. It derives from the same publish
// points as SubscribeSelectionChanged, so the two can never disagree —
// this is the signal a trailing action bar (or a "N selected" label)
// subscribes to, while the handler itself reads the rows via
// SelectedNodes() at execution time. Returns a handle that unsubscribes
// fn when called.
func (tt *Tree) SubscribeSelectionCountChanged(fn func(int)) func() {
	return tt.selectionPub.Subscribe(func(*TreeNode) { fn(len(tt.selected)) })
}

// RowActivated is the payload of the Activated signal — a row was committed
// (double-clicked, Entered, or, in menu/dropdown mode, single-clicked). It
// carries the row's stable identity plus a cheap display snapshot so a handler
// can react without holding the Tree: Key is the DataSource key ("" in static
// mode), Label and Texts are the column-0 label and the per-column raw values,
// and Node is the activated node itself (never nil) for callers that want
// node-level access. The identity-carrying half — Key, surfaced as the
// activatedRow binding output via ActivatedRowKey — is what a detail record
// binding reads; Texts is the escape-hatch snapshot a handler renders directly.
type RowActivated struct {
	Key   RowKey
	Label string
	Texts []string
	Node  *TreeNode
}

// SubscribeActivated registers fn to fire on every row activation (the
// double-click / Enter / activate-on-click paths), delivering the RowActivated
// payload. It is the typed counterpart to the OnNodeActivate callback: both
// observe the same event, so a connection wiring and a hand-written hook can
// coexist. Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeActivated(fn func(RowActivated)) func() {
	return tt.activatedPub.Subscribe(fn)
}

// ActivatedRowKey returns the DataSource key of the most recently activated
// row, or "" before the first activation / in static mode. It is the single-
// value accessor a record binding reads when an activated master row feeds a
// detail query's filter — pair it with SubscribeActivated to re-fetch when the
// user opens a different row.
func (tt *Tree) ActivatedRowKey() string {
	return string(tt.lastActivatedKey)
}

// SelectedRowField reports the display text of field in the first selected
// row, or "" when nothing is selected, the field names no column, or the
// tree is static. Display text, not raw values — the same reading the
// funnel's predicate matcher uses — so what a filter compares is what the
// table shows.
func (tt *Tree) SelectedRowField(field string) string {
	return tt.rowFieldText(tt.SelectedNode(), field)
}

// ActivatedRowField reports the display text of field in the most recently
// activated row, or "" when no row has been activated, the field names no
// column, or the tree is static.
func (tt *Tree) ActivatedRowField(field string) string {
	return tt.rowFieldText(tt.keyedNode(tt.lastActivatedKey, tt.lastActivatedNode), field)
}

// ActionRowField reports the display text of field in the row whose action
// button was most recently clicked, or "" when none has been, the field
// names no column, or the tree is static.
func (tt *Tree) ActionRowField(field string) string {
	return tt.rowFieldText(tt.keyedNode(tt.lastActionKey, tt.lastActionNode), field)
}

// rowFieldText reads one column's display text off a row. A column is
// addressed by its bound field; anything unresolvable reads "". Without a
// field-bound column the row's own record is read instead: source-fed rows
// mirror their field-keyed values there whether or not a column binds
// them, so an unbound display column still resolves.
func (tt *Tree) rowFieldText(n *TreeNode, field string) string {
	if tt == nil || n == nil || strings.TrimSpace(field) == "" {
		return ""
	}
	for i := range tt.columns {
		if tt.columns[i].Field == field {
			return tt.cellDisplayText(n, i)
		}
	}
	if n.Record == nil {
		return ""
	}
	return cellValueString(n.Record[field])
}

// nodeByKey locates the row carrying key, or nil. Only mounted rows are
// searchable — a filtered-out row reads as absent, like an unselected one.
func (tt *Tree) nodeByKey(key RowKey) *TreeNode {
	if key == "" || tt.root == nil {
		return nil
	}
	var found *TreeNode
	var walk func(n *TreeNode)
	walk = func(n *TreeNode) {
		if n == nil || found != nil {
			return
		}
		if tt.RowKeyOf(n) == key {
			found = n
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(tt.root)
	return found
}

// keyedNode resolves a key-tracked row, falling back to a node captured
// beside the key when keys are absent (static trees) or a refetch
// replaced the nodes. The fallback is used only while still mounted with
// a matching key, so a deleted or rebound row reads as absent instead of
// a stranger.
func (tt *Tree) keyedNode(key RowKey, fallback *TreeNode) *TreeNode {
	if n := tt.nodeByKey(key); n != nil {
		return n
	}
	if fallback == nil || !tt.mounted(fallback) {
		return nil
	}
	if key != "" && tt.RowKeyOf(fallback) != key {
		return nil
	}
	return fallback
}

// mounted reports whether n is currently in the tree.
func (tt *Tree) mounted(n *TreeNode) bool {
	if n == nil || tt.root == nil {
		return false
	}
	found := false
	var walk func(m *TreeNode)
	walk = func(m *TreeNode) {
		if m == nil || found {
			return
		}
		if m == n {
			found = true
			return
		}
		for _, c := range m.Children {
			walk(c)
		}
	}
	walk(tt.root)
	return found
}

// activate is the single choke point for row activation. It records the row's
// key (for ActivatedRowKey), fires the low-level OnNodeActivate hook when set,
// and publishes the typed Activated signal — so the callback, the connection
// tab, and any record binding all observe one event. The caller applies the
// mode-specific eligibility guards (subheader / disabled) before calling.
func (tt *Tree) activate(node *TreeNode) {
	if node == nil {
		return
	}
	tt.lastActivatedKey = tt.RowKeyOf(node)
	tt.lastActivatedNode = node
	tt.activatedPub.Publish(tt.rowSnapshot(node))
}

// rowSnapshot builds the RowActivated payload every row-level signal carries
// (Activated, RowAction, RowClicked) — one constructor so the three can't
// drift on what a handler receives.
func (tt *Tree) rowSnapshot(node *TreeNode) RowActivated {
	return RowActivated{
		Key:   tt.RowKeyOf(node),
		Label: node.Label,
		Texts: node.Texts,
		Node:  node,
	}
}

// SubscribeRowClicked registers fn to fire on every primary-button click that
// operates on a row as a row, delivering the same RowActivated snapshot the
// Activated signal carries (Node is the clicked row; Node.Record its data).
// It is the pointer-gesture counterpart to SubscribeSelectionChanged: it
// re-fires when the already-selected row is clicked again, and it never fires
// from keyboard navigation (Enter fires Activated instead). Clicks the row
// swallows as control interactions — the caret, the drag handle, an
// action-column button, an in-cell dropdown, the header — do not fire it, and
// neither do separator, subheader, or disabled rows. In activateOnClick mode a
// single click fires both RowClicked and Activated. Returns a handle that
// unsubscribes fn when called.
func (tt *Tree) SubscribeRowClicked(fn func(RowActivated)) func() {
	return tt.rowClickedPub.Subscribe(fn)
}

// RowActionEvent is the payload of the RowAction signal — a button in an
// unbound "action" column was clicked. Col is the column index the button
// sits in (so a table with several action columns can disambiguate which
// button fired) and Row is the same cheap row snapshot the Activated signal
// carries. A consumer wires this to a method (Row.Node gives node-level
// access, Row.Key the DataSource identity) or to a dialog's Open, pairing it
// with an actionRow record binding for the data-flow half. Cell names the
// templated widget that fired the action, so a host can anchor a popover to
// the clicked cell.
type RowActionEvent struct {
	Col int
	Row RowActivated
	// Cell is the widget that fired the action when a column's CellTemplate widget did (its Clicked or Changed) — the anchor for a popover the action opens. Nil when the action was fired from Go through FireRowAction.
	Cell core.Widget
}

// FireRowAction records the row as the last action target (for ActionRowKey)
// and publishes a RowActionEvent for col. The button an action column renders
// calls this from its Clicked handler; all behaviour then lives in the wires a
// consumer attaches via SubscribeRowAction, keeping the button itself free of
// consumer concepts. No-op when node is nil. The event's Cell is nil: only a
// column's CellTemplate widget path carries one.
func (tt *Tree) FireRowAction(col int, node *TreeNode) {
	tt.fireRowAction(col, node, nil)
}

// fireRowAction is FireRowAction's body with the widget that fired the
// action: cell is published as RowActionEvent.Cell, nil when the action came
// from Go rather than a templated cell widget.
func (tt *Tree) fireRowAction(col int, node *TreeNode, cell core.Widget) {
	if node == nil {
		return
	}
	tt.lastActionKey = tt.RowKeyOf(node)
	tt.lastActionNode = node
	tt.actionPub.Publish(RowActionEvent{Col: col, Row: tt.rowSnapshot(node), Cell: cell})
}

// SubscribeRowAction registers fn to fire on every action-column button click
// (FireRowAction), delivering the RowActionEvent. Returns a handle that
// unsubscribes fn when called.
func (tt *Tree) SubscribeRowAction(fn func(RowActionEvent)) func() {
	return tt.actionPub.Subscribe(fn)
}

// ActionRowKey returns the DataSource key of the row whose action button was
// most recently clicked, or "" before the first click / in static mode. It is
// the single-value accessor a record binding reads when an action button feeds
// a detail query's filter — pair it with SubscribeRowAction to re-fetch when
// the user clicks a different row's button.
func (tt *Tree) ActionRowKey() string {
	return string(tt.lastActionKey)
}

// DeleteRow removes the event's node from the tree, the wireable counterpart
// to DeleteNode a connector targets from the RowAction signal so an action
// column's button can drop its row without the consumer writing a handler. The
// RowActivated payload's Node is the row to delete; a nil Node is a no-op.
func (tt *Tree) DeleteRow(ev RowActivated) {
	if ev.Node == nil {
		return
	}
	tt.DeleteNode(ev.Node)
}

// SubscribeDeleteError registers fn to fire when a row deletion fails. The
// argument is the error string from the mutation, so callers can surface it
// in a banner or status label. Returns an unsubscribe handle.
func (tt *Tree) SubscribeDeleteError(fn func(string)) func() {
	return tt.deleteErrorPub.Subscribe(fn)
}

// NotifyDeleteError publishes msg to all SubscribeDeleteError subscribers.
// Called by the generated delete closure when the backend mutation returns an
// error, so the error can be routed to an Alert or Label via the connection tab.
func (tt *Tree) NotifyDeleteError(msg string) {
	tt.deleteErrorPub.Publish(msg)
}

// RowsChangeKind says what happened to the rows in a RowsChanged event.
type RowsChangeKind int

const (
	// RowsInserted: a row was added (draft commit, grid append, or a source
	// ChangeInsert).
	RowsInserted RowsChangeKind = iota
	// RowsUpdated: a row's content changed in place (cell edit commit or a
	// source ChangeUpdate).
	RowsUpdated
	// RowsDeleted: a row was removed.
	RowsDeleted
	// RowsReloaded: a subtree was re-paged. Key is the reloaded parent ("" =
	// the whole tree) and Node is that parent when it is materialised.
	RowsReloaded
)

// RowsChanged is the one change signal a Tree publishes. Key is the source
// RowKey of the affected row ("" in static mode, and for an insert the
// source has not yet reported); Level is its zero-based nesting depth, with a
// hidden root not counted; Node is the affected node when the Tree holds one
// (nil for a source insert whose page is not cached, and for the whole-tree
// reload).
type RowsChanged struct {
	Kind  RowsChangeKind
	Key   RowKey
	Level int
	Node  *TreeNode
}

// SubscribeRowsChanged registers fn to fire after every row mutation the
// Tree performs on static data (draft commit, grid edit commit, delete) and
// after every source Change it applies (insert, update, remove, reload). A
// mutation made through a source-backed Tree surfaces here when the source
// reports it, not when the Tree issues it, so a failed write publishes
// nothing. Returns an unsubscribe handle.
func (tt *Tree) SubscribeRowsChanged(fn func(RowsChanged)) func() {
	return tt.rowsChangedPub.Subscribe(fn)
}

// SortChangedEvent is what a sort-header click publishes: the column index
// driving the sort caret and its direction.
type SortChangedEvent struct {
	Column int
	Dir    SortDir
}

// NodeToggleEvent is what every expand or collapse publishes: the node and
// its new Expanded state.
type NodeToggleEvent struct {
	Node     *TreeNode
	Expanded bool
}

// SubscribeExpand registers fn to fire after every expand. Returns a handle
// that unsubscribes fn when called.
func (tt *Tree) SubscribeExpand(fn func(*TreeNode)) func() {
	return tt.expandPub.Subscribe(fn)
}

// SubscribeCollapse registers fn to fire after every collapse. Returns a
// handle that unsubscribes fn when called.
func (tt *Tree) SubscribeCollapse(fn func(*TreeNode)) func() {
	return tt.collapsePub.Subscribe(fn)
}

// SubscribeNodeToggle registers fn to fire after every expand or collapse.
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeNodeToggle(fn func(NodeToggleEvent)) func() {
	return tt.nodeTogglePub.Subscribe(fn)
}

// SubscribeSortChanged registers fn to fire when the user clicks a sortable
// column header. Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeSortChanged(fn func(SortChangedEvent)) func() {
	return tt.sortChangedPub.Subscribe(fn)
}

// SubscribeGridExit registers fn to fire when a cursor move would leave the
// grid through an edge. Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeGridExit(fn func(GridEdge)) func() {
	return tt.gridExitPub.Subscribe(fn)
}

// SubscribeRowDrop registers fn to fire for a foreign drop landing on a
// row. Set ev.Accepted to consume it. Returns a handle that unsubscribes fn
// when called.
func (tt *Tree) SubscribeRowDrop(fn func(*RowDropEvent)) func() {
	return tt.rowDropPub.Subscribe(fn)
}

// SubscribeUpdate registers fn to fire once per frame from Update (the
// per-frame poll hook a data binding uses). Returns a handle that
// unsubscribes fn when called.
func (tt *Tree) SubscribeUpdate(fn func()) func() {
	return tt.updatePub.Subscribe(func(struct{}) { fn() })
}

// DesignerColumnRenameEvent carries an in-place header rename commit.
type DesignerColumnRenameEvent struct {
	Col   int
	Title string
}

// DesignerCellEditedEvent carries a default-cell edit commit: the node,
// column, and new text (already written back into the node).
type DesignerCellEditedEvent struct {
	Node *TreeNode
	Col  int
	Text string
}

// DesignerColumnResizedEvent carries a header divider-drag commit.
type DesignerColumnResizedEvent struct {
	Col   int
	Width int
}

// DesignerRowMovedEvent carries a row drag-move commit: the moved node,
// its new parent, and its final child position within it.
type DesignerRowMovedEvent struct {
	Node      *TreeNode
	NewParent *TreeNode
	Index     int
}

// SubscribeAddRow registers fn for the top-band "Add row" click.
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeAddRow(fn func()) func() {
	return tt.designerAddPub.Subscribe(func(struct{}) { fn() })
}

// HasDesignerAdd reports whether an add subscriber is present.
func (tt *Tree) HasDesignerAdd() bool { return tt.designerAddPub.HasSubscribers() }

// HasDesignerRowMenu reports whether a row-menu subscriber is present.
func (tt *Tree) HasDesignerRowMenu() bool { return tt.designerRowMenuPub.HasSubscribers() }

// SubscribeDesignerRowMenu registers fn for row right-clicks. Returns a
// handle that unsubscribes fn when called.
func (tt *Tree) SubscribeDesignerRowMenu(fn func(DesignerRowMenuEvent)) func() {
	return tt.designerRowMenuPub.Subscribe(fn)
}

// SubscribeAddColumn registers fn for the header "+" click.
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeAddColumn(fn func()) func() {
	return tt.designerAddColumnPub.Subscribe(func(struct{}) { fn() })
}

// SubscribeDesignerColumnRename registers fn for header rename commits.
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeDesignerColumnRename(fn func(DesignerColumnRenameEvent)) func() {
	return tt.designerColumnRenamePub.Subscribe(fn)
}

// SubscribeDesignerCellEdited registers fn for default-cell edit commits.
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeDesignerCellEdited(fn func(DesignerCellEditedEvent)) func() {
	return tt.designerCellEditedPub.Subscribe(fn)
}

// publishCellEdited publishes a default-cell edit commit. Internal
// fan-out used by the grid, mutator, and cell-commit paths.
func (tt *Tree) publishCellEdited(node *TreeNode, col int, text string) {
	tt.designerCellEditedPub.Publish(DesignerCellEditedEvent{Node: node, Col: col, Text: text})
}

// SubscribeDesignerColumnResized registers fn for divider-drag commits.
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeDesignerColumnResized(fn func(DesignerColumnResizedEvent)) func() {
	return tt.designerColumnResizedPub.Subscribe(fn)
}

// SubscribeDesignerRowMoved registers fn for row drag-move commits.
// Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeDesignerRowMoved(fn func(DesignerRowMovedEvent)) func() {
	return tt.designerRowMovedPub.Subscribe(fn)
}

// levelOf is a node's nesting depth as RowsChanged.Level reports it: the
// same depth RowKinds indexes by.
func (tt *Tree) levelOf(node *TreeNode) int {
	if node == nil {
		return 0
	}
	if ref, ok := tt.srcNodeKey[node]; ok && tt.source != nil {
		return tt.srcChildLevel(ref.parent)
	}
	d := tt.visualDepth(node)
	if !tt.HideRoot {
		d--
	}
	if d < 0 {
		return 0
	}
	return d
}

func (tt *Tree) announceRows(kind RowsChangeKind, key RowKey, level int, node *TreeNode) {
	tt.rowsChangedPub.Publish(RowsChanged{Kind: kind, Key: key, Level: level, Node: node})
}

// SelectionCount returns the number of currently-selected nodes (visible
// or not). For just the visible ones in row order, use SelectedNodes.
func (tt *Tree) SelectionCount() int { return len(tt.selected) }

// SelectedNodes returns the selected nodes in visible row order. Useful
// for callers iterating selection in a stable sequence.
func (tt *Tree) SelectedNodes() []*TreeNode {
	out := make([]*TreeNode, 0, len(tt.selected))
	for _, n := range tt.visible {
		if tt.selected[n] {
			out = append(out, n)
		}
	}
	return out
}

// copySelectionToClipboard writes selected rows to the OS clipboard as TSV
// (columns separated by tabs, rows by newlines) in visible row order.
func (tt *Tree) copySelectionToClipboard() {
	nodes := tt.SelectedNodes()
	if len(nodes) == 0 {
		return
	}
	var sb strings.Builder
	for i, n := range nodes {
		if i > 0 {
			sb.WriteByte('\n')
		}
		for col := range tt.columns {
			if col > 0 {
				sb.WriteByte('\t')
			}
			if tt.cellHidden(n, col) {
				continue // hidden field: nothing copied for that cell
			}
			sb.WriteString(tt.cellDisplayText(n, col))
		}
	}
	_ = clipboard.SetClipboard(sb.String())
}

// SelectedNode returns the first selected node in visible order, or nil.
func (tt *Tree) SelectedNode() *TreeNode {
	for _, n := range tt.visible {
		if tt.selected[n] {
			return n
		}
	}
	return nil
}

// handleMouseDown routes a press through gutters, the sticky page
// band, the header strip, drag handles, and row selection/activation.
func (tt *Tree) handleMouseDown(ev *core.MouseEvent) {
	tt.syncAccess()
	if ev.Button != core.MouseButtonLeft {
		return
	}
	// A press in a scrollbar gutter is claimed before any row / header
	// hit-test: the bars are painted over the Tree's own body, so without
	// this a thumb grab would also select the row behind it.
	if tt.scrollsAny() && tt.scroll.PressInGutter(ev.Pos) {
		tt.applyScrollOffset()
		dispatch.CaptureMouse(tt)
		ev.Handled = true
		return
	}
	// Sticky page band hit-test: Previous / Next consume the press
	// (even when disabled, so a dead button can't select the row
	// above the band). Row hit-tests below already return -1 here.
	if tt.paginationPress(ev.Pos) {
		ev.Handled = true
		return
	}
	// The open filter popup (if any) lives on the popup layer: the
	// dispatcher dismisses it on a click outside its paper before this
	// handler runs, so there's nothing to intercept here — a click on the
	// funnel simply reopens a fresh editor.
	//
	if tt.handleHeaderPress(ev.Pos) {
		ev.Handled = true
		return
	}
	// Row-press diagnostics for the dnd trace: every gate the drag-arm
	// depends on, so a live "StartDrag returned nil" explains itself.
	if dnd.Trace != nil {
		hr, hok := tt.rowHandleAt(ev.Pos)
		prow, pcol := tt.rowColAt(ev.Pos)
		dnd.Trace(fmt.Sprintf(
			"tree %s press %v: handle=%d/%v rowcol=%d/%d dragAlways=%v reorder=%d sourced=%v gridEdit=%v visible=%d bounds=%v bodyTop=%d",
			tt.ID(), ev.Pos, hr, hok, prow, pcol, tt.RowDragAlways, tt.RowReorder,
			tt.source != nil, tt.GridEdit, len(tt.visible), tt.Bounds(), tt.bodyTop()))
	}
	// Drag-handle press: stash the row for StartDrag (the dnd layer arms
	// the Tree as the drag source). Grabbing the handle must not select
	// or activate the row.
	if r, ok := tt.rowHandleAt(ev.Pos); ok {
		tt.pressHandleNode = tt.visible[r]
		ev.Handled = true
		return
	}
	row, col := tt.rowColAt(ev.Pos)
	if row < 0 || row >= len(tt.visible) {
		return
	}
	node := tt.visible[row]
	// A click puts the keyboard cursor on the clicked row and drops the
	// focus-visible state: mouse use shows no cursor ring (see Draw). hot
	// stays hover-only.
	tt.keyCursor = node
	tt.cursorByKeyboard = false
	// Grid-edit: a body click moves the cell cursor, no row selection.
	if tt.GridEdit {
		tt.SetCellCursor(row, col)
		ev.Handled = true
		return
	}
	// Caret hit-test in column 0 only — skipped when hierarchy is
	// suppressed (Table) since there is no caret affordance, and when
	// carets are suppressed (their slot is released, so there is
	// nothing to hit).
	if col == 0 && !tt.SuppressHierarchy && !tt.SuppressCaret && tt.hasCaret(node) {
		caretX := tt.caretXOf(node)
		if ev.Pos.X >= caretX && ev.Pos.X < caretX+tt.caretSlotW()+tt.cellPad() {
			tt.toggleExpand(node)
			ev.Handled = true
			return
		}
	}
	// A press on an interactive cell affordance (an action-column Button, an
	// in-cell dropdown) operates that control in place: the widget already
	// received this mouse-down on the way up the bubble, so the Tree must not
	// also select/activate the row or arm a row drag from it.
	if tt.cellConsumesClick(node, col) {
		return
	}
	// Whole-row drag: on a RowDragAlways tree, a body press also arms a drag
	// (in addition to its normal select/activate below). The dnd layer only
	// calls StartDrag once the cursor crosses the drag threshold, so a plain
	// click still selects — the press just makes the whole row a grab point,
	// not only the leading handle gutter. A custom RowPayload drag-out needs
	// no move persistence (nothing reorders), so it arms even when the
	// reorder gate below stays shut for source-backed trees.
	if tt.RowDragAlways && (tt.rowsReorderable() || tt.RowPayload != nil) && node != nil &&
		!node.IsSeparator && !node.IsSubheader && !node.Disabled && !tt.isSourceSentinel(node) {
		tt.pressHandleNode = node
	}
	if tt.checkboxClickToggles && node != nil && !node.IsSubheader && !node.Disabled {
		// Checkbox-list / multi-select-dropdown mode: a plain click toggles
		// this row's checkbox. Shift+click applies the Gmail range rule.
		// Keyboard nav still uses selectNode (it moves the highlight), so
		// click-toggle and arrow-move stay distinct.
		tt.checkboxClick(node, ev.Modifiers)
	} else {
		tt.selectNode(node, ev.Modifiers)
		if tt.activateOnClick && !node.IsSubheader && !node.Disabled {
			tt.activate(node)
		}
	}
	if node != nil && !node.IsSubheader && !node.IsSeparator && !node.Disabled {
		tt.rowClickedPub.Publish(tt.rowSnapshot(node))
	}
}

// handleDoubleClick autofits divider double-clicks, renames header
// double-clicks, and expands/activates row double-clicks.
func (tt *Tree) handleDoubleClick(ev *core.MouseEvent) {
	tt.syncAccess()
	if ev.Button != core.MouseButtonLeft || tt.ReadOnly {
		return
	}
	read := tt.accessRead()
	inHeader := !tt.SuppressHeader &&
		ev.Pos.Y >= tt.headerTop() && ev.Pos.Y < tt.headerTop()+tt.headerH()
	// Double-clicking a resizable column's divider fits it to its content,
	// the standard spreadsheet/grid gesture. Checked before the rename
	// hit-test below because the divider zone overlaps the header title of
	// the column it terminates.
	if inHeader {
		if c := tt.dividerAt(ev.Pos.X); c >= 0 && tt.columnResizable(c) {
			tt.AutoFitColumn(c)
			ev.Handled = true
			return
		}
	}
	// Header strip double-click → enter rename mode for the clicked
	// column (when the host hook is wired). Runs before the row
	// hit-test so clicks on the header don't fall through to row
	// activation. Skipped on the "+ Add column" slot.
	if !read && inHeader && tt.designerColumnRenamePub.HasSubscribers() {
		if tt.addColumnRect().ContainsPoint(ev.Pos) {
			return
		}
		if c := tt.headerColAt(ev.Pos.X); c >= 0 && !tt.columns[c].HideTitle {
			tt.BeginColumnRename(c)
			ev.Handled = true
			return
		}
	}
	row, col := tt.rowColAt(ev.Pos)
	if row < 0 || row >= len(tt.visible) {
		return
	}
	// Grid-edit: a double-click positions the cursor and enters edit
	// mode on that cell. At read access only the cursor moves.
	if tt.GridEdit {
		tt.SetCellCursor(row, col)
		if !read {
			tt.beginCursorEdit()
		}
		ev.Handled = true
		return
	}
	node := tt.visible[row]
	if !tt.SuppressHierarchy && !tt.SuppressCaret && tt.hasCaret(node) {
		tt.toggleExpand(node)
	}
	tt.activate(node)
}
