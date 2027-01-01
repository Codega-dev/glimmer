package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// AddColumn appends c to Columns and refreshes. The cell cache is
// invalidated: a cached cell from the old Columns slice would resolve to
// the wrong column index after an append. Use this in place of
// `tt.columns = append(tt.columns, c)` so the cache stays in step and the
// host's Columns editor sees the change on the next layout.
func (tt *Tree) AddColumn(c TreeColumn) {
	tt.columns = append(tt.columns, c)
	tt.invalidateCellCache()
	tt.refresh()
}

// InsertColumn inserts c at idx, clamping idx into [0, len(Columns)].
// Same cache invariants as AddColumn — a cached cell keyed by column
// index would shift when columns are inserted before it, so the entire
// cache is dropped rather than re-indexed.
func (tt *Tree) InsertColumn(idx int, c TreeColumn) {
	if idx < 0 {
		idx = 0
	}
	if idx > len(tt.columns) {
		idx = len(tt.columns)
	}
	tt.columns = append(tt.columns[:idx], append([]TreeColumn{c}, tt.columns[idx:]...)...)
	tt.invalidateCellCache()
	tt.refresh()
}

// RemoveColumn drops the column at idx. No-op when idx is out of range.
// Cell cache invalidation mirrors AddColumn / InsertColumn.
func (tt *Tree) RemoveColumn(idx int) {
	if idx < 0 || idx >= len(tt.columns) {
		return
	}
	tt.columns = append(tt.columns[:idx], tt.columns[idx+1:]...)
	tt.invalidateCellCache()
	tt.refresh()
}

// Columns returns the current column definitions. The returned slice is
// a snapshot — mutating it does not affect the Tree.
func (tt *Tree) Columns() []TreeColumn {
	out := make([]TreeColumn, len(tt.columns))
	copy(out, tt.columns)
	return out
}

// SetColumns replaces the column slice wholesale. Invalidates the cell
// cache (cached cells keyed by column index would resolve to the wrong
// column otherwise) and refreshes.
func (tt *Tree) SetColumns(cols []TreeColumn) {
	tt.columns = append([]TreeColumn(nil), cols...)
	tt.invalidateCellCache()
	tt.refresh()
}

// Root returns the current root node.
func (tt *Tree) Root() *TreeNode { return tt.root }

// SetRoot replaces the root node and rebuilds the flatten/cells caches.
// Selection is cleared since the previous root's nodes are no longer
// reachable. Walks the new subtree and wires every node's owner pointer
// back to this Tree so TreeNode.AppendChild / RemoveChild / SetChildren
// know which Refresh to fire after a runtime mutation.
func (tt *Tree) SetRoot(n *TreeNode) {
	tt.root = n
	tt.cells = map[cellKey]core.Widget{}
	tt.staleChildOrder()
	tt.dropColumnFloors()
	tt.delBtns = map[*TreeNode]*Button{}
	tt.selBoxes = map[*TreeNode]*Checkbox{}
	tt.selected = map[*TreeNode]bool{}
	tt.anchor = nil
	tt.hot = nil
	tt.keyCursor = nil
	tt.cursorByKeyboard = false
	tt.selectAllPending = false
	// A new held graph retires the verdict cache and any reveal override
	// recorded against the old nodes; the next refresh recomputes.
	tt.filterMatch = nil
	tt.filterMatchCount = 0
	tt.filterCollapsed = nil
	tt.filterRulesKey = ""
	tt.adoptSubtree(n, nil)
	tt.refresh()
}

// adoptSubtree wires owner/parent pointers across the subtree rooted at
// n. Recursive walk; safe with nil.
func (tt *Tree) adoptSubtree(n *TreeNode, parent *TreeNode) {
	if n == nil {
		return
	}
	n.owner = tt
	n.parent = parent
	for _, c := range n.Children {
		tt.adoptSubtree(c, n)
	}
}

// Refresh re-flattens the tree and invalidates layout. Call after
// mutating Children directly. Cells are NOT rebuilt — a cached cell for
// a still-visible node is reused.
func (tt *Tree) Refresh() { tt.refresh() }

// Reload re-fetches the Tree's data from the top — the data-refresh entry
// point a Button (or any caller) can trigger, distinct from Refresh, which
// only re-flattens already-fetched rows. With OnReload set it delegates there
// (so a data binding can re-evaluate its filter first); otherwise it reloads
// the bound Source directly when the source exposes a Reload() method
// (a GraphQL source and SliceSource both do). No-op for a static-tree Tree.
func (tt *Tree) Reload() {
	if tt.reloadPub.HasSubscribers() {
		tt.reloadPub.Publish(struct{}{})
		return
	}
	if r, ok := tt.source.(interface{ Reload() }); ok {
		r.Reload()
	}
}

// SubscribeReload registers fn to fire when Reload is invoked with a
// subscriber present (a data binding re-evaluates its filter, then
// re-fetches). Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeReload(fn func()) func() {
	return tt.reloadPub.Subscribe(func(struct{}) { fn() })
}

// Create runs the Tree's authored insert — the data-binding counterpart to
// Reload. It invokes OnCreate (installed by a data binding to read the
// create-form widgets, run the insert, then reload); a connector wires a
// Button's Clicked to Create(). No-op when OnCreate is unset.
func (tt *Tree) Create() {
	tt.createPub.Publish(struct{}{})
}

// SubscribeCreate registers fn to fire on every Create (the insert seam a
// data binding serves). Returns a handle that unsubscribes fn when called.
func (tt *Tree) SubscribeCreate(fn func()) func() {
	return tt.createPub.Subscribe(func(struct{}) { fn() })
}

// Update polls a Poller DataSource each frame so that background-goroutine
// results are delivered on the UI goroutine (before Draw) rather than
// directly on the network goroutine (which would race with Draw's
// tt.visible iteration). No-op when Source is nil or does not implement
// Poller. It applies queued saved-filter store results the same way, so a
// background store's answer lands on the next frame; with an empty queue
// that is one locked length check — no allocation, publish or repaint.
func (tt *Tree) Update() {
	tt.advanceDataTick()
	tt.reconcilePageLimit()
	if p, ok := tt.source.(Poller); ok {
		p.Poll()
	}
	tt.savedSession().drain()
	tt.updatePub.Publish(struct{}{})
	tt.checkDraftBlur()
	// A selection move under an open draft retargets the pending add:
	// refresh the draft hint so it always names the live destination.
	if tt.drafting {
		tt.refreshDraftPlaceholders()
	}
}

// VisibleNodes returns the currently expanded node list, in row order.
// Useful for iterating selection or external callbacks.
func (tt *Tree) VisibleNodes() []*TreeNode { return tt.visible }

func (tt *Tree) refresh() {
	// The cursor clamp has to cover BOTH branches: a source-backed tree is where
	// the row count moves most (paging, a reload against changed data, a
	// server-side filter), and it is the branch that returns early.
	defer tt.clampCellCursor()
	if tt.source != nil {
		tt.refreshSource()
		return
	}
	{
		tt.visible = tt.visible[:0]
		if tt.root != nil {
			// Built-in client-side sort: order siblings at every level
			// before flattening so a header click reorders the column.
			// Stable, so equal keys keep insertion order. The hook fired
			// by toggleSort/sortColumn still notifies server-backed
			// consumers, whose re-query lands pre-sorted and survives
			// this second pass unchanged.
			if tt.sortActive() {
				tt.sortStaticKids(tt.root.Children)
			}
			// Filter verdicts (and the reveal-override lifecycle) are
			// refreshed before the walk, so flatten reads the cache.
			tt.syncStaticFilterState()
			if tt.HideRoot {
				// Skip the root node itself — only its children flow into
				// the visible list. The root is treated as always-expanded
				// for this case (otherwise nothing would show).
				for _, c := range tt.root.Children {
					tt.flatten(c)
				}
			} else {
				tt.flatten(tt.root)
			}
		} else {
			// No held rows: no verdicts and no match count. The rule set
			// itself (and its key) survives — re-rooting under the same
			// rules recomputes from scratch.
			tt.filterMatch = nil
			tt.filterMatchCount = 0
		}
	}
	tt.injectDraftRows()
	if tt.colCount != len(tt.columns) {
		tt.cells = map[cellKey]core.Widget{}
		tt.staleChildOrder()
		tt.dropColumnFloors()
		tt.colCount = len(tt.columns)
	}
	tt.pruneSelectionToVisible()
	tt.invalidateCellMetrics()
	tt.pruneCellCache()
	tt.Repaint()
}

// clampCellCursor pulls the cell cursor back into range after the visible list
// changed under it. The cursor is an INDEX, not a node pointer, so anything that
// shortens the list — a filter, a collapse, a delete, a source re-page — leaves
// it addressing a row that is no longer there. Nothing crashes (every consumer
// bounds-checks), but the invariant its readers are written against stops
// holding, and clearing the filter would silently re-focus a different row than
// the user left the cursor on.
//
// Assigns the fields rather than calling SetCellCursor: that commits the
// in-progress edit first, and the cell it would commit into may be the one that
// just disappeared.
func (tt *Tree) clampCellCursor() {
	rows, cols := len(tt.visible), len(tt.columns)
	if rows == 0 || cols == 0 {
		tt.cursorRow, tt.cursorCol = -1, -1
		return
	}
	if tt.cursorRow >= rows {
		tt.cursorRow = rows - 1
	}
	if tt.cursorCol >= cols {
		tt.cursorCol = cols - 1
	}
}

func (tt *Tree) flatten(n *TreeNode) {
	// While rules filter a hierarchy, a row whose held descendant matches
	// stays visible as a context row — a filtered-out parent no longer
	// takes its subtree with it. The match/subtree verdicts come from the
	// per-refresh cache (see tree_filter_ancestors.go), never from a
	// per-row predicate walk. A flat tree behaves exactly as before: with
	// no children there are no context rows.
	if tt.filterMatch != nil {
		tt.flattenFiltered(n)
		return
	}
	// No active rules: a node failing RowVisible (and its subtree) drops
	// out of the visible list.
	if !tt.passesFilters(n) || !tt.rowShown(n) {
		return
	}
	tt.visible = append(tt.visible, n)
	if !n.Expanded {
		return
	}
	for _, c := range n.Children {
		tt.flatten(c)
	}
}

// flattenFiltered emits the ancestor-keeping walk over the verdict cache:
// a listed row is one passing RowVisible whose held subtree contains a
// match; matches and context rows alike. A collapsed row hiding matches
// draws expanded (the reveal) unless the user collapsed it during this
// filter session. The footer match count tallies listed self-matches.
func (tt *Tree) flattenFiltered(n *TreeNode) {
	if n == nil || !tt.rowShown(n) {
		return
	}
	v, ok := tt.filterMatch[n]
	if !ok || !v.sub {
		return
	}
	tt.visible = append(tt.visible, n)
	if v.self {
		tt.filterMatchCount++
	}
	if n.Expanded || tt.filterRevealed(n) {
		for _, c := range n.Children {
			tt.flattenFiltered(c)
		}
	}
}

func (tt *Tree) hasCaret(n *TreeNode) bool {
	return n != nil && (n.HasUnloadedChildren || n.hasKids || len(n.Children) > 0)
}

func (tt *Tree) toggleExpand(n *TreeNode) {
	// Source mode owns its own expand/collapse path (creates / drops
	// windowedKids; triggers Children fetch).
	if tt.source != nil {
		tt.toggleExpandSource(n)
		return
	}
	if n != nil && !n.Expanded && tt.filterRevealed(n) {
		// Collapsing a revealed row while filters are active: the row
		// draws expanded by the reveal, so a caret-toggle collapses the
		// reveal — recorded as an override, never by writing Expanded.
		// The user's own expansion state comes back untouched when the
		// rules clear.
		if tt.filterCollapsed == nil {
			tt.filterCollapsed = map[*TreeNode]bool{}
		}
		tt.filterCollapsed[n] = true
		tt.refresh()
		tt.collapsePub.Publish(n)
		tt.nodeTogglePub.Publish(NodeToggleEvent{Node: n, Expanded: n.Expanded})
		return
	}
	if !n.Expanded {
		// Lazy-load on first expand when the node advertised unloaded
		// children and a Loader is wired.
		if n.HasUnloadedChildren && tt.Loader != nil {
			if children, err := tt.Loader(n); err == nil {
				n.Children = children
				n.HasUnloadedChildren = false
			}
		}
		n.Expanded = true
		delete(tt.filterCollapsed, n)
		tt.refresh()
		tt.expandPub.Publish(n)
	} else {
		n.Expanded = false
		delete(tt.filterCollapsed, n)
		tt.refresh()
		tt.collapsePub.Publish(n)
	}
	tt.nodeTogglePub.Publish(NodeToggleEvent{Node: n, Expanded: n.Expanded})
}

// ToggleExpand exposes toggleExpand for callers that drive carets from
// their own input handlers (e.g. file-explorer style consumers).
func (tt *Tree) ToggleExpand(n *TreeNode) { tt.toggleExpand(n) }

// SetHot forces n to become the hot (hovered) row, which is what the
// trailing "✕" affordance keys off when Deletable is set. Production
// callers don't need this — the mouse-move handler maintains hot — but
// host / test fixtures need a way to surface the hover state
// without driving a synthetic MouseMoveEvent.
func (tt *Tree) SetHot(n *TreeNode) {
	tt.hot = n
	tt.RepaintSelf()
}

// SetDefaultExpanded flips Expanded=true on each supplied node and
// refreshes. Mirrors MUI TreeView's `defaultExpanded` array — call
// after SetRoot to seed an initial open state. Lazy Loader children
// are not triggered here (that path is reserved for user-driven
// expansion); pre-load any deferred children before calling this.
func (tt *Tree) SetDefaultExpanded(nodes ...*TreeNode) {
	for _, n := range nodes {
		if n != nil {
			n.Expanded = true
		}
	}
	tt.refresh()
}

// DepthOf returns the indent depth (in tree levels) of n, or 0 when n
// is the root or not in the tree.
func (tt *Tree) DepthOf(n *TreeNode) int { return tt.depthOf(n) }

func (tt *Tree) depthOf(target *TreeNode) int {
	if tt.source != nil {
		// Source mode: depth is the recursion depth recorded at flatten
		// time. A linear scan over srcVisMeta is fine — the user-visible
		// indent only needs to resolve at draw time.
		for i, vn := range tt.visible {
			if vn == target && i < len(tt.srcVisMeta) {
				return tt.srcVisMeta[i].depth
			}
		}
		return 0
	}
	var walk func(node *TreeNode, depth int) int
	walk = func(node *TreeNode, depth int) int {
		if node == target {
			return depth
		}
		for _, c := range node.Children {
			if d := walk(c, depth+1); d >= 0 {
				return d
			}
		}
		return -1
	}
	if tt.root == nil {
		return 0
	}
	if d := walk(tt.root, 0); d >= 0 {
		return d
	}
	return 0
}

// handleTreeFocus commits an open cell edit when focus is lost.
func (tt *Tree) handleTreeFocus(ev *core.FocusEvent) {
	tt.focused = ev.Gained
	// Losing focus commits an open cell edit, matching the
	// click-away-to-save behaviour of an editing Label.
	if !ev.Gained {
		tt.commitGridEdit()
	} else if !dispatch.FocusVisible() {
		// A press brought the focus, as a click on a row does.
		tt.cursorByKeyboard = false
	}
	// Focus changes toggle the keyboard cursor ring (see
	// cursorRingVisible), so the tree repaints on every transition.
	tt.RepaintSelf()
}
