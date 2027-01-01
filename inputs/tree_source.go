package inputs

import (
	"image"
	"image/color"
	"sort"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// defaultPageLimit is the per-Children page size when Tree.PageLimit is
// zero. Picked to comfortably exceed a typical viewport's row count.
const defaultPageLimit = 64

// windowedKids is Tree's per-parent paging cache in Source mode. One
// entry per *expanded* parent (plus the root, keyed by ""); collapsed
// nodes drop their entry until re-expanded.
type windowedKids struct {
	key       RowKey
	total     int // Page.Total; -1 = unknown / cursor-streaming
	byKey     map[RowKey]*TreeNode
	order     []RowKey // index → key; "" entries are sparse-tail slots
	loading   map[int]bool
	failed    map[int]bool
	failedErr map[int]error
	// served marks page offsets the source has answered successfully
	// since the last reload. A sized source can answer a window short
	// (its Total overstates the rows it holds); requestRemaining never
	// re-requests a served window, so completing a level terminates.
	served    map[int]bool
	exhausted bool // streaming: last page returned 0 rows
	// reloading marks a ChangeReload refetch in flight. The rows already
	// held stay painted (and in order/byKey) until the first page answers,
	// then reconcileReload replaces them with the new answer.
	reloading bool

	// skeletons holds the stable placeholder *TreeNode for each
	// not-yet-arrived row, so indexOf and the per-row Selected map keep
	// working before the real row materialises. A placeholder is
	// discarded as soon as the matching real row arrives.
	skeletons map[int]*TreeNode

	// flatLim is the page size the root window was last flattened with;
	// 0 until the first paging flatten. Reconciled on Update so a direct
	// PageLimit write takes effect without waiting for another refresh.
	flatLim int
}

// srcRowMeta is the per-visible-row side table that complements
// tt.visible in Source mode. (kids, index) lets the Change handlers and
// Draw locate the row's page within srcKids; sentinel marks skeletons;
// depth is the indent level (column 0 caret/indent reservation).
type srcRowMeta struct {
	kids     *windowedKids
	index    int
	depth    int
	sentinel bool
}

// srcNodeRef remembers which (parent, key) produced a materialised
// *TreeNode. Used to route node-keyed actions (toggleExpand, delete) back
// through the right windowedKids.
type srcNodeRef struct {
	parent RowKey
	key    RowKey
}

// Source returns the bound DataSource, or nil in static *TreeNode mode.
func (tt *Tree) Source() DataSource { return tt.source }

// DataState reports the bound source's load state.
func (tt *Tree) DataState() (data.State, error) { return tt.fetch.Get() }

// SetSource swaps Tree onto a DataSource. Pass nil to return Tree to its
// static *TreeNode mode (Root / SetRoot / Loader). Calling SetSource
// twice is safe — the previous source's Changes() subscription is
// dropped before the new one is attached.
//
// On SetSource(s) with non-nil s: tt.columns is replaced by s.Columns()
// when non-nil; the root page (Children("", 0, pageLimit, …)) is
// requested; tt.root and the static *TreeNode caches are cleared
// (selection is reset because the previous *TreeNode pointers are no
// longer valid).
func (tt *Tree) SetSource(s DataSource) {
	if tt.unsubChanges != nil {
		tt.unsubChanges()
		tt.unsubChanges = nil
	}
	tt.source = s
	// Reset the static *TreeNode tree state and the source-mode caches
	// in lockstep before refreshing — refreshSource walks srcKids, so
	// going through SetRoot here (which calls refresh) would panic on
	// the still-nil srcKids map.
	tt.root = nil
	tt.cells = map[cellKey]core.Widget{}
	tt.staleChildOrder()
	tt.selected = map[*TreeNode]bool{}
	tt.anchor = nil
	tt.hot = nil
	tt.keyCursor = nil
	tt.cursorByKeyboard = false
	tt.selectAllPending = false
	tt.colPerm = nil // a new source pages record-order rows; moves re-apply after
	tt.srcKids = map[RowKey]*windowedKids{}
	tt.srcVisMeta = tt.srcVisMeta[:0]
	tt.srcNodeKey = map[*TreeNode]srcNodeRef{}
	tt.resetSourceQuery()
	tt.resetTotalsSource()
	tt.srcRootFiltered = -1
	tt.resetPageOffset()
	// A new source starts from no data: reset the fetch state so a
	// waiting first answer reports waiting (not the previous source's
	// ready), and a failed first answer reports failed.
	tt.fetch = data.FetchState{}
	if s == nil {
		tt.refresh()
		return
	}
	if tt.variant == TreeList {
		// A List is single-column by definition; ignore any columns the source
		// advertises (formerly the List.SetSource override).
		tt.SetColumns([]TreeColumn{{Width: 0}})
		tt.colCount = 1
	} else if cols := s.Columns(); cols != nil {
		tt.SetColumns(cols)
	}
	tt.unsubChanges = s.Changes().Subscribe(tt.onSourceChange)
	if a, ok := s.(interface{ attachTree(func(*TreeNode) RowKey) }); ok {
		a.attachTree(tt.RowKeyOf)
	}
	tt.ensureKids("") // triggers the initial root-page fetch
	tt.refresh()
}

// pageLim returns the effective per-page row count.
func (tt *Tree) pageLim() int {
	if tt.PageLimit > 0 {
		return tt.PageLimit
	}
	return defaultPageLimit
}

// ensureKids returns the cached windowedKids for parent, creating it on
// first call (which also kicks off the first-page fetch). Safe to call
// on every refresh — no duplicate fetches because requestPage gates on
// loading/failed.
func (tt *Tree) ensureKids(parent RowKey) *windowedKids {
	if k, ok := tt.srcKids[parent]; ok {
		return k
	}
	k := &windowedKids{
		key:     parent,
		total:   -1, // unknown until first page returns
		byKey:   map[RowKey]*TreeNode{},
		loading: map[int]bool{},
		failed:  map[int]bool{},
	}
	tt.srcKids[parent] = k
	tt.requestPage(k, 0)
	return k
}

// requestPage initiates a Children fetch for the page starting at the
// given offset. No-op when the page is already in flight or has failed
// (failed pages retry only via RetryFailedPages, the "Try again" button
// in the failed-page row).
func (tt *Tree) requestPage(kids *windowedKids, offset int) {
	if tt.source == nil {
		return
	}
	if kids.loading[offset] || kids.failed[offset] {
		return
	}
	if kids.exhausted && offset >= len(kids.order) {
		return
	}
	kids.loading[offset] = true
	if kids.key == "" && offset == 0 {
		tt.fetch.Begin()
	}
	limit := tt.pageLim()
	tt.source.Page(kids.key, offset, limit, func(page Page, err error) {
		tt.handlePageResult(kids, offset, page, err)
	})
}

// handlePageResult is the done callback for requestPage. Must be invoked
// on the UI goroutine (callers that fetch from a background goroutine
// are responsible for marshaling — the framework provides no UI-thread
// post primitive today).
func (tt *Tree) handlePageResult(kids *windowedKids, offset int, page Page, err error) {
	delete(kids.loading, offset)
	if kids.key == "" && offset == 0 {
		if err != nil {
			tt.fetch.Fail(err)
		} else {
			tt.fetch.Succeed()
		}
	}
	if err != nil {
		kids.reloading = false
		if kids.failed == nil {
			kids.failed = map[int]bool{}
		}
		if kids.failedErr == nil {
			kids.failedErr = map[int]error{}
		}
		kids.failed[offset] = true
		kids.failedErr[offset] = err
		tt.Repaint()
		return
	}
	if offset == 0 && kids.reloading {
		tt.reconcileReload(kids)
	}
	delete(kids.failed, offset)
	delete(kids.failedErr, offset)
	if kids.served == nil {
		kids.served = map[int]bool{}
	}
	kids.served[offset] = true
	// Update total. -1 stays -1 (cursor); otherwise adopt the latest.
	if page.Total >= 0 {
		kids.total = page.Total
	}
	// Empty page on a cursor source = exhausted.
	if kids.total < 0 && len(page.Items) == 0 {
		kids.exhausted = true
	}
	// A cursor page made only of rows the level already holds (a source
	// that ignores offset) ends the stream too: placing them again would
	// duplicate rows, and completing the level (requestRemaining) would
	// otherwise ask for the next page forever.
	if kids.total < 0 && offset > 0 && len(page.Items) > 0 && pageRepeatsLevel(kids, offset, page.Items) {
		kids.exhausted = true
		tt.refresh()
		tt.Repaint()
		return
	}
	// Place rows into order + byKey starting at offset.
	for i, r := range page.Items {
		idx := offset + i
		// Grow order to fit.
		for len(kids.order) <= idx {
			kids.order = append(kids.order, "")
		}
		// If the slot held an old key (e.g. after a Reload), drop its
		// byKey entry unless the row is still Selected (preserve
		// pointer identity for selected nodes through a refetch).
		if old := kids.order[idx]; old != "" && old != r.Key {
			if n := kids.byKey[old]; n != nil && !tt.selected[n] {
				delete(kids.byKey, old)
				delete(tt.srcNodeKey, n)
			}
		}
		kids.order[idx] = r.Key
		if existing, ok := kids.byKey[r.Key]; ok {
			tt.applyRowTo(existing, r)
		} else {
			n := tt.makeNodeFromRow(r)
			kids.byKey[r.Key] = n
			tt.srcNodeKey[n] = srcNodeRef{parent: kids.key, key: r.Key}
		}
		// Drop the matching skeleton placeholder if one was minted.
		if kids.skeletons != nil {
			delete(kids.skeletons, idx)
		}
	}
	tt.refresh()
	tt.maybeApplyPendingSelectAll()
	tt.Repaint()
}

// pageRepeatsLevel reports whether every row of a page at offset is
// already placed in the level before offset.
func pageRepeatsLevel(kids *windowedKids, offset int, items []Row) bool {
	if offset > len(kids.order) {
		offset = len(kids.order)
	}
	placed := make(map[RowKey]bool, offset)
	for _, k := range kids.order[:offset] {
		if k != "" {
			placed[k] = true
		}
	}
	for _, r := range items {
		if !placed[r.Key] {
			return false
		}
	}
	return true
}

// makeNodeFromRow allocates a fresh *TreeNode from a Row payload. The
// HasUnloadedChildren bit drives the expand caret; it's cleared by
// toggleExpandSource when the user actually expands (children load via
// the source, not the SetRoot Loader). A pending column move (colPerm)
// applies at birth so freshly paged rows match the moved display.
func (tt *Tree) makeNodeFromRow(r Row) *TreeNode {
	n := &TreeNode{
		Label:               r.Label,
		HasUnloadedChildren: r.HasKids,
		hasKids:             r.HasKids,
		IsSubheader:         r.Subheader,
		Cells:               r.Cells,
		Texts:               r.Texts,
		Record:              r.Record,
		Detail:              r.Detail,
		Icon:                r.Icon,
		IsSeparator:         r.Separator,
		Disabled:            r.Disabled,
		Dimmed:              r.Dimmed,
		NoDelete:            r.NoDelete,
		Access:              r.Access,
		FieldAccess:         r.FieldAccess,
	}
	if tt.colPerm != nil {
		permuteNodeCells(n, tt.colPerm)
		n.permApplied = tt.colPerm
	}
	return n
}

// applyRowTo updates an existing materialised *TreeNode in place so its
// pointer identity (and thus Selected, cell cache, expansion state)
// survives. Cells reuse is intentional — a Row that returns the same
// cells leaves Tree's per-cell cache untouched.
func (tt *Tree) applyRowTo(n *TreeNode, r Row) {
	// Return to record order first: the node may hold display-order data
	// from an earlier column move, and partial updates only overwrite the
	// fields the Row carries — permuting on top would double-move the rest.
	if n.permApplied != nil {
		permuteNodeCells(n, invertPerm(n.permApplied))
		n.permApplied = nil
	}
	n.Label = r.Label
	n.IsSubheader = r.Subheader
	n.hasKids, n.HasUnloadedChildren = r.HasKids, r.HasKids
	if r.Cells != nil {
		n.Cells = r.Cells
	}
	if r.Texts != nil {
		n.Texts = r.Texts
	}
	if r.Record != nil {
		n.Record = r.Record
	}
	// Scalar chrome flags always overwrite: unlike Cells/Texts/Record
	// there is no "unset" Row value to preserve, and a server toggling
	// Disabled off must reach the node.
	n.Detail = r.Detail
	n.Icon = r.Icon
	n.IsSeparator = r.Separator
	n.Disabled = r.Disabled
	n.Dimmed = r.Dimmed
	n.NoDelete = r.NoDelete
	n.Access = r.Access
	if r.FieldAccess != nil {
		n.FieldAccess = r.FieldAccess
	}
	if tt.colPerm != nil {
		permuteNodeCells(n, tt.colPerm)
		n.permApplied = tt.colPerm
	}
}

// nodeFor returns the *TreeNode to place at visible position i within
// kids. Skeleton placeholders are stable per (kids, i) so indexOf works
// before the page arrives.
func (tt *Tree) nodeFor(kids *windowedKids, i int) (*TreeNode, bool) {
	if i >= 0 && i < len(kids.order) {
		if key := kids.order[i]; key != "" {
			if real, ok := kids.byKey[key]; ok {
				return real, false
			}
		}
	}
	if kids.skeletons == nil {
		kids.skeletons = map[int]*TreeNode{}
	}
	if s, ok := kids.skeletons[i]; ok {
		return s, true
	}
	s := &TreeNode{}
	kids.skeletons[i] = s
	return s, true
}

// rowCountFor returns the number of visible rows under kids: total when
// sized; len(loaded) + (1 trailing loading slot) for an unexhausted
// cursor source; len(loaded) when exhausted.
func (tt *Tree) rowCountFor(kids *windowedKids) int {
	if kids.total >= 0 {
		return kids.total
	}
	n := len(kids.order)
	if !kids.exhausted {
		n++
	}
	return n
}

// sourceRootDepth is the depth recorded for root-level rows: 1, counting
// the hidden root level exactly like the static walk (whose root is depth
// 0 and whose visible children are depth 1). visualDepth subtracts the
// hidden level back out, so indent rendering is identical in both modes —
// this only unifies the raw DepthOf accessor across modes.
const sourceRootDepth = 1

// refreshSource is the Source-mode equivalent of refresh(). Walks the
// srcKids cache starting at root and emits one tt.visible entry per
// row, alongside a parallel srcVisMeta entry that lets Draw and input
// handlers find the row's windowedKids slot.
func (tt *Tree) refreshSource() {
	// Delegate first: a source taking new rules or a new sort may reload
	// synchronously, re-entering refresh — that nested pass finishes
	// before this walk starts, so the walk below sees the settled state.
	tt.syncSourceQuery()
	tt.visible = tt.visible[:0]
	tt.srcVisMeta = tt.srcVisMeta[:0]
	tt.srcRootFiltered = -1
	// The totals capture the root's listed rows afresh on every walk
	// (captureTotalsRows); a walk that skips the root leaves none.
	tt.totals.rows, tt.totals.rowsComplete = tt.totals.rows[:0], false
	rootKids := tt.ensureKids("")
	// Defer first-page fetches until the walk below completes: a
	// synchronous source's page callback re-enters refresh, and fetching
	// mid-flatten would append the rest of this walk twice. Each flushed
	// fetch refreshes on its own with the cache warm, so this terminates.
	// Completion fetches (in-memory rules or sort over a level the Tree
	// does not fully hold) defer the same way.
	tt.srcPendingFetch = map[RowKey]bool{}
	tt.srcPendingComplete = tt.srcPendingComplete[:0]
	tt.flattenSourceLevel(rootKids, sourceRootDepth)
	pendingComplete := append([]*windowedKids(nil), tt.srcPendingComplete...)
	tt.srcPendingComplete = tt.srcPendingComplete[:0]
	for key := range tt.srcPendingFetch {
		tt.ensureKids(key)
	}
	tt.srcPendingFetch = nil
	for _, kids := range pendingComplete {
		tt.requestRemaining(kids)
	}
	tt.injectDraftRows()
	if tt.colCount != len(tt.columns) {
		tt.cells = map[cellKey]core.Widget{}
		tt.staleChildOrder()
		tt.colCount = len(tt.columns)
	}
	tt.pruneSelectionToVisible()
	tt.invalidateCellMetrics()
	tt.pruneCellCache()
	tt.Repaint()
}

// levelSortable reports whether a source level holds its full row set,
// so an in-memory sort of the level is a true global order rather than
// a reshuffle of whatever pages happen to be loaded. A cursor stream not
// yet exhausted, in-flight/failed pages, a sized level's skeleton
// placeholders, and short/sparse orders all mean the source still owns
// rows the Tree hasn't seen — sorting those would fake a global order
// from a window. (A cursor stream's stale trailing placeholder survives
// exhaustion and does not count.)
// Such levels keep source order while requestRemaining fetches the rest
// (or the SortingSource orders them itself).
func (tt *Tree) levelSortable(kids *windowedKids) bool {
	if kids == nil {
		return false
	}
	// A cursor stream holds its full set only once exhausted.
	if kids.total < 0 && !kids.exhausted {
		return false
	}
	if len(kids.loading) > 0 || len(kids.failed) > 0 {
		return false
	}
	if len(kids.skeletons) > 0 && kids.total >= 0 {
		return false
	}
	if len(kids.order) < kids.total {
		return false
	}
	for _, k := range kids.order {
		if k == "" {
			return false
		}
	}
	return true
}

func (tt *Tree) flattenSourceLevel(kids *windowedKids, depth int) {
	n := tt.rowCountFor(kids)
	// A rule or the sort evaluated in memory needs every row of this
	// level, and totals reduced in memory every row of the root: queue the
	// remaining pages (fetched after the walk).
	needAll := tt.srcQuery.needComplete || (depth == sourceRootDepth && tt.srcQuery.totalsLoad)
	if needAll && !tt.levelComplete(kids) {
		tt.srcPendingComplete = append(tt.srcPendingComplete, kids)
	}
	// Built-in client-side sort, per level: when the source does not order
	// rows itself and the level holds its full row set, sort the full index
	// range in memory without mutating kids.order (whose slots are
	// addressed by source offset — paging fetches write by offset).
	// Skeletons carry no data and stay last, stable. Each hierarchy level
	// sorts its own siblings so parent-child structure survives. A level
	// the Tree does not fully hold keeps source order while its remaining
	// pages load: sorting a window would present a partial order as global.
	full := make([]int, 0, n)
	for i := 0; i < n; i++ {
		full = append(full, i)
	}
	if tt.sortActive() && !tt.srcQuery.sortPushed && len(full) > 1 && tt.levelSortable(kids) {
		less := tt.sortLess()
		sort.SliceStable(full, func(a, b int) bool {
			ia, ib := full[a], full[b]
			na, sa := tt.nodeFor(kids, ia)
			nb, sb := tt.nodeFor(kids, ib)
			if sa && !sb {
				return false
			}
			if !sa && sb {
				return true
			}
			if sa && sb {
				return false
			}
			return less(na, nb)
		})
	}
	// Rules the source does not apply filter here, before footer paging
	// windows the root, so a page holds a page of matches. Columns the
	// source filters are skipped by passesFilters. Unloaded slots
	// (sentinels) carry no data to test; while a data rule filters this
	// level in memory they collapse to one trailing loading row — the
	// remaining pages are already queued above, and a block of empty
	// skeletons between matches would read as missing rows.
	if len(tt.RuleColumns()) > 0 {
		kept := make([]int, 0, len(full))
		sentinelKept := false
		for _, i := range full {
			node, sentinel := tt.nodeFor(kids, i)
			if sentinel {
				if tt.srcQuery.memFilter && sentinelKept {
					continue
				}
				sentinelKept = true
				kept = append(kept, i)
				continue
			}
			if tt.passesFilters(node) {
				kept = append(kept, i)
			}
		}
		full = kept
		if depth == sourceRootDepth && !sentinelKept {
			tt.srcRootFiltered = len(full)
		}
	}
	// Totals reduced in memory read the root's listed rows here, after the
	// in-memory rules and before footer paging windows them.
	if depth == sourceRootDepth && tt.srcQuery.totalsLoad {
		tt.captureTotalsRows(kids, full)
	}
	lo, hi := 0, len(full)
	if depth == sourceRootDepth && tt.paginating() {
		// Footer paging windows the root level only: expanded children
		// flatten inline (depth > 0) and don't consume page slots.
		// The window slices the (possibly sorted) full order, so a
		// fully-loaded source still pages its sorted rows correctly.
		// Sparse slots stay skeletons — Draw's sentinel fetch fills them.
		lim := tt.pageLim()
		lo = tt.clampPageOffset(tt.pageOffset)
		tt.pageOffset = lo
		hi = lo + lim
		if hi > len(full) {
			hi = len(full)
		}
		kids.flatLim = lim
	} else if depth == sourceRootDepth {
		kids.flatLim = 0
	}
	for _, i := range full[lo:hi] {
		node, sentinel := tt.nodeFor(kids, i)
		// Rules already filtered full above; RowVisible still hides rows.
		// Sentinels stay: their scroll-in triggers the page fetch, and the
		// materialized row is filtered on the re-flatten that follows.
		if !sentinel && !tt.rowShown(node) {
			continue
		}
		tt.visible = append(tt.visible, node)
		tt.srcVisMeta = append(tt.srcVisMeta, srcRowMeta{kids: kids, index: i, depth: depth, sentinel: sentinel})
		if sentinel || !node.Expanded {
			continue
		}
		key := kids.order[i]
		childKids, ok := tt.srcKids[key]
		if !ok {
			// First sight of this subtree: fetch after the walk (see
			// refreshSource) and skip descending this pass. The page
			// callback refreshes with the cache warm.
			if tt.srcPendingFetch != nil {
				tt.srcPendingFetch[key] = true
				continue
			}
			childKids = tt.ensureKids(key)
		}
		tt.flattenSourceLevel(childKids, depth+1)
	}
}

// ExpandKey expands the visible source row keyed key, loading its children,
// and reports whether such a row is showing. An already-expanded row is left
// as it is. A host that just gave a row children (a property panel field gaining
// its first condition) uses it to open the row it changed.
func (tt *Tree) ExpandKey(key RowKey) bool {
	for _, n := range tt.visible {
		if ref, ok := tt.srcNodeKey[n]; ok && ref.key == key {
			if !n.Expanded {
				tt.toggleExpandSource(n)
			}
			return true
		}
	}
	return false
}

// toggleExpandSource handles caret clicks / arrow keys in Source mode.
// Looks up the node's RowKey via srcNodeKey, flips Expanded, and
// triggers ensureKids on first expand (which kicks off the page fetch).
func (tt *Tree) toggleExpandSource(n *TreeNode) {
	if n == nil {
		return
	}
	ref, ok := tt.srcNodeKey[n]
	if !ok {
		return
	}
	if !n.Expanded {
		n.Expanded = true
		n.HasUnloadedChildren = false
		// A collapse drops the cached page but keeps the kids entry, so a
		// re-expand must re-request it — ensureKids alone only fetches on
		// first creation. Gated on pre-existence so the first expand never
		// fetches twice (requestPage would no-op while in flight, but a
		// synchronous source already completed by then).
		_, existed := tt.srcKids[ref.key]
		kids := tt.ensureKids(ref.key)
		if existed && len(kids.order) == 0 {
			tt.requestPage(kids, 0)
		}
		tt.refresh()
		tt.expandPub.Publish(n)
	} else {
		n.Expanded = false
		// Drop the cached page for this subtree, keeping byKey entries
		// for nodes still in Selected so pointer identity holds across
		// a future re-expand.
		if k, ok := tt.srcKids[ref.key]; ok {
			retained := map[RowKey]*TreeNode{}
			for key, node := range k.byKey {
				if tt.selected[node] {
					retained[key] = node
				} else {
					delete(tt.srcNodeKey, node)
				}
			}
			k.byKey = retained
			k.order = k.order[:0]
			k.loading = map[int]bool{}
			k.failed = map[int]bool{}
			k.failedErr = nil
			k.served = nil
			k.exhausted = false
			k.skeletons = nil
			k.total = -1
		}
		tt.refresh()
		tt.collapsePub.Publish(n)
	}
	tt.nodeTogglePub.Publish(NodeToggleEvent{Node: n, Expanded: n.Expanded})
}

// isSkeletonRow reports whether the visible row at index i is a
// not-yet-arrived placeholder. Safe to call in static mode (returns
// false — srcVisMeta is empty).
func (tt *Tree) isSkeletonRow(i int) bool {
	if i < 0 || i >= len(tt.srcVisMeta) {
		return false
	}
	return tt.srcVisMeta[i].sentinel
}

// ensurePageForRow requests the page covering visible row i if it's a
// skeleton and the page isn't loading/failed. Called from Draw inside
// the visibleRowRange loop so fetches fire only for rows the user is
// actually looking at.
func (tt *Tree) ensurePageForRow(i int) {
	if !tt.isSkeletonRow(i) {
		return
	}
	meta := tt.srcVisMeta[i]
	kids := meta.kids
	limit := tt.pageLim()
	var offset int
	if kids.total >= 0 {
		offset = (meta.index / limit) * limit
	} else {
		// Cursor source: only ever the next page is fetchable.
		offset = len(kids.order)
		if meta.index != offset {
			return
		}
	}
	tt.requestPage(kids, offset)
}

// RowKeyOf returns the DataSource RowKey associated with node, or "" in
// static mode / for unknown nodes. Consumers wire up mutators via the
// source (e.g. on Delete, call source.Remove(tt.RowKeyOf(node))).
func (tt *Tree) RowKeyOf(n *TreeNode) RowKey {
	ref, ok := tt.srcNodeKey[n]
	if !ok {
		return ""
	}
	return ref.key
}

// SelectedRowKey returns the DataSource RowKey of the first selected row, or
// "" when nothing is selected (or in static mode). It is the single-value
// accessor a data binding reads when a Tree/Table/List feeds another query's
// filter — pair it with SubscribeSelectionChanged to react to the user
// picking a different row.
func (tt *Tree) SelectedRowKey() string {
	n := tt.SelectedNode()
	if n == nil {
		return ""
	}
	return string(tt.RowKeyOf(n))
}

// onSourceChange is the subscriber Tree attaches to DataSource.Changes().
// Routes each row-level delta into the right windowedKids.
func (tt *Tree) onSourceChange(c Change) {
	if tt.source == nil {
		return
	}
	// Any change can move a total: mark them stale before applying it, and
	// ask a delegating source again after (see totalsSourceChanged).
	tt.totalsSourceChanged()
	defer tt.requestTotalsAgain()
	switch c.Kind {
	case ChangeInsert:
		tt.applyInsert(c)
		tt.announceRows(RowsInserted, c.Key, tt.srcChildLevel(c.Parent), tt.srcNode(c.Key))
	case ChangeUpdate:
		n := tt.srcNode(c.Key)
		tt.applyUpdate(c)
		if n != nil {
			tt.announceRows(RowsUpdated, c.Key, tt.levelOf(n), n)
		}
	case ChangeRemove:
		n := tt.srcNode(c.Key)
		level := 0
		if n != nil {
			level = tt.levelOf(n)
		}
		tt.applyRemove(c)
		if n != nil {
			tt.announceRows(RowsDeleted, c.Key, level, n)
		}
	case ChangeReload:
		tt.applyReload(c.Parent)
		tt.announceRows(RowsReloaded, c.Parent, tt.srcChildLevel(c.Parent), tt.srcNode(c.Parent))
	}
}

// srcNode returns the materialised node for key, or nil when no cached level
// holds it (the empty key is never a node).
func (tt *Tree) srcNode(key RowKey) *TreeNode {
	if key == "" {
		return nil
	}
	for _, kids := range tt.srcKids {
		if n, ok := kids.byKey[key]; ok {
			return n
		}
	}
	return nil
}

// srcChildLevel is the nesting depth of the rows under parent: 0 for the
// top level, else one below the parent's own depth.
func (tt *Tree) srcChildLevel(parent RowKey) int {
	level := 0
	for parent != "" && level < 64 {
		found := false
		for _, ref := range tt.srcNodeKey {
			if ref.key == parent {
				parent, found = ref.parent, true
				break
			}
		}
		if !found {
			break
		}
		level++
	}
	return level
}

func (tt *Tree) applyInsert(c Change) {
	kids, ok := tt.srcKids[c.Parent]
	if !ok {
		return // subtree not currently cached; will page fresh on expand
	}
	idx := c.Index
	if idx < 0 {
		idx = 0
	}
	if idx > len(kids.order) {
		idx = len(kids.order)
	}
	// Splice into order.
	kids.order = append(kids.order, "")
	copy(kids.order[idx+1:], kids.order[idx:])
	kids.order[idx] = c.Key
	// Materialise.
	if c.Item != nil {
		if existing, ok := kids.byKey[c.Key]; ok {
			tt.applyRowTo(existing, *c.Item)
		} else {
			n := tt.makeNodeFromRow(*c.Item)
			kids.byKey[c.Key] = n
			tt.srcNodeKey[n] = srcNodeRef{parent: kids.key, key: c.Key}
		}
	}
	if kids.total >= 0 {
		kids.total++
	}
	// Shift skeleton placeholders down so existing pointers still cover
	// the right indices (rare path: insert above an unloaded region).
	if len(kids.skeletons) > 0 {
		shifted := map[int]*TreeNode{}
		for i, s := range kids.skeletons {
			if i >= idx {
				shifted[i+1] = s
			} else {
				shifted[i] = s
			}
		}
		kids.skeletons = shifted
	}
	tt.refresh()
	tt.Repaint()
}

func (tt *Tree) applyUpdate(c Change) {
	for _, kids := range tt.srcKids {
		n, ok := kids.byKey[c.Key]
		if !ok {
			continue
		}
		if c.Item != nil {
			tt.applyRowTo(n, *c.Item)
		}
		// Invalidate the cell cache for this node so cellFor rebuilds
		// with the new Row.Cells / labels on next layout.
		for k := range tt.cells {
			if k.node == n {
				delete(tt.cells, k)
				tt.staleChildOrder()
			}
		}
		tt.Repaint()
		return
	}
}

func (tt *Tree) applyRemove(c Change) {
	for _, kids := range tt.srcKids {
		idx := -1
		for i, k := range kids.order {
			if k == c.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			continue
		}
		n := kids.byKey[c.Key]
		if n != nil {
			// ChangeRemove is the sanctioned mid-life departure: drop
			// from Selected to keep the package invariant true.
			delete(tt.selected, n)
			if tt.anchor == n {
				tt.anchor = nil
			}
			if tt.hot == n {
				tt.hot = nil
			}
			delete(kids.byKey, c.Key)
			delete(tt.srcNodeKey, n)
			for k := range tt.cells {
				if k.node == n {
					delete(tt.cells, k)
					tt.staleChildOrder()
				}
			}
		}
		kids.order = append(kids.order[:idx], kids.order[idx+1:]...)
		if kids.total > 0 {
			kids.total--
		}
		if len(kids.skeletons) > 0 {
			shifted := map[int]*TreeNode{}
			for i, s := range kids.skeletons {
				switch {
				case i == idx:
					// dropped
				case i > idx:
					shifted[i-1] = s
				default:
					shifted[i] = s
				}
			}
			kids.skeletons = shifted
		}
		tt.refresh()
		tt.Repaint()
		return
	}
}

func (tt *Tree) applyReload(parent RowKey) {
	// A reload refetches without blanking what the tree already holds:
	// the rows stay painted (and in order/byKey) until the first page of
	// the new answer arrives, then reconcileReload swaps them out. A
	// source that never answers leaves the held rows on screen.
	kids, ok := tt.srcKids[parent]
	if !ok {
		if parent != "" {
			return
		}
		tt.ensureKids("")
		tt.refresh()
		tt.Repaint()
		return
	}
	kids.reloading = true
	kids.loading = map[int]bool{}
	kids.failed = map[int]bool{}
	kids.failedErr = nil
	kids.served = nil
	kids.exhausted = false
	tt.requestPage(kids, 0)
	tt.refresh()
	tt.Repaint()
}

// reconcileReload replaces the rows held for a reloaded level with the new
// answer, keeping pointer identity for rows that are still Selected or
// Expanded (a selection or an expanded row that survives the reload still
// points at its node, so applyRowTo keeps its expansion and the children
// re-flatten from its kept entry). For the root it also drops every cache
// below, except the retained nodes, and returns the pagination window to
// the start.
func (tt *Tree) reconcileReload(kids *windowedKids) {
	kids.reloading = false
	if kids.key == "" {
		retainedNode := map[*TreeNode]srcNodeRef{}
		for n, ref := range tt.srcNodeKey {
			if tt.selected[n] || n.Expanded {
				retainedNode[n] = ref
			}
		}
		tt.srcNodeKey = retainedNode
		// Reset the root level in place so handlePageResult keeps placing
		// into the same *windowedKids it was called with.
		kids.byKey = map[RowKey]*TreeNode{}
		kids.order = nil
		kids.total = -1
		kids.failed = map[int]bool{}
		kids.failedErr = nil
		kids.loading = map[int]bool{}
		kids.served = nil
		kids.exhausted = false
		kids.skeletons = nil
		tt.srcKids = map[RowKey]*windowedKids{"": kids}
		tt.resetPageOffset()
		// Every row re-pages with fresh Cells; a retained selected row is
		// updated in place via applyRowTo during the page fetch. Drop the
		// display cache so it rebuilds from the fresh Cells — otherwise a
		// retained row (same RowKey across selections, e.g. the host's
		// "f:Label" row for two same-kind inputs) keeps its old editor
		// widget showing the previous selection's value.
		tt.cells = map[cellKey]core.Widget{}
		tt.staleChildOrder()
		for n, ref := range retainedNode {
			k := kids
			if ref.parent != "" {
				var ok bool
				k, ok = tt.srcKids[ref.parent]
				if !ok {
					k = &windowedKids{key: ref.parent, total: -1, byKey: map[RowKey]*TreeNode{}, loading: map[int]bool{}, failed: map[int]bool{}}
					tt.srcKids[ref.parent] = k
				}
			}
			k.byKey[ref.key] = n
		}
		return
	}
	retained := map[RowKey]*TreeNode{}
	for key, n := range kids.byKey {
		if tt.selected[n] || n.Expanded {
			retained[key] = n
		} else {
			delete(tt.srcNodeKey, n)
		}
	}
	kids.byKey = retained
	kids.order = nil
	kids.loading = map[int]bool{}
	kids.failed = map[int]bool{}
	kids.failedErr = nil
	kids.served = nil
	kids.exhausted = false
	kids.skeletons = nil
	kids.total = -1
	// Retained rows are updated in place via applyRowTo during the page
	// fetch, but that refreshes node data only — drop their display cache
	// so the editors rebuild from the fresh Cells (same staleness as the
	// whole-tree path above).
	for _, n := range retained {
		for k := range tt.cells {
			if k.node == n {
				delete(tt.cells, k)
				tt.staleChildOrder()
			}
		}
	}
}

// isSourceSentinel reports whether n is a skeleton placeholder minted by
// nodeFor for a row whose page hasn't arrived yet. Real materialised rows
// are recorded in srcNodeKey; sentinels are not. Returns false in static
// mode so callers can use this as a guard at every site that walks
// tt.visible.
func (tt *Tree) isSourceSentinel(n *TreeNode) bool {
	if tt.source == nil || n == nil {
		return false
	}
	_, ok := tt.srcNodeKey[n]
	return !ok
}

// requestVisibleSentinels asks the DataSource to fill the pages covering
// any skeleton placeholders in the visible row range. Called from Draw so
// fetches fire only for rows the user is actually looking at — paging
// from a flatten loop would re-enter refresh recursively when sources
// invoke done() synchronously.
func (tt *Tree) requestVisibleSentinels(firstRow, lastRow int) {
	if tt.source == nil {
		return
	}
	if firstRow < 0 {
		firstRow = 0
	}
	if lastRow > len(tt.srcVisMeta) {
		lastRow = len(tt.srcVisMeta)
	}
	for i := firstRow; i < lastRow; i++ {
		tt.ensurePageForRow(i)
	}
}

// drawSkeletonRow paints the placeholder fill for a not-yet-arrived row.
// The fill is the high surface at reduced opacity, derived from tokens.
func (tt *Tree) drawSkeletonRow(target canvas.Surface, rect render.Rect) {
	if rect.W <= 0 || rect.H <= 0 {
		return
	}
	fill := skeletonRowFill(theme.Active().Tokens)
	if fill.A == 0 {
		return
	}
	target.FillRect(image.Rect(rect.X, rect.Y, rect.X+rect.W, rect.Y+rect.H), fill)
}

// skeletonRowFill is the placeholder tone a source-backed row shows while its
// data is in flight: the high surface at reduced opacity, so the row reads as
// present but not yet real. It is the same expression the local fallback uses.
func skeletonRowFill(t theme.Tokens) color.RGBA {
	return render.WithOpacity(t.SurfaceHigh, render.PendingFillOpacity)
}
