package inputs

import (
	"encoding/json"
	"sort"

	"github.com/ricochet2200/glimmer/predicate"
)

// Bound-filter contract — how a source-backed Tree filters and sorts.
//
// A Tree bound to a DataSource holds only the pages it has fetched, so a
// filter or sort judged against those rows alone would present a window as
// the whole set: a match on an unfetched page simply never appears. The
// Tree therefore evaluates a rule or a sort in exactly one of two places:
//
//  1. The source, when it can. A FilteringSource that accepts every data
//     rule receives them through SetRules and re-queries; a SortingSource
//     that accepts the sort column receives it through SetSort. The Tree
//     then applies neither in memory.
//  2. In memory over the complete level, otherwise. The Tree fetches every
//     remaining page of each visible level (requestRemaining) and filters
//     or sorts only once it holds them all; until then the level shows the
//     matches so far plus one loading row.
//
// Rules that reference only client-side row state (state.selected,
// state.hovered) are always evaluated in memory: that state exists only for
// rows the Tree holds, so the loaded set is the complete set for them.
// state.disabled is row data the source serves, so it is a data reference.
//
// Ancestor-keeping needs the rows. A static tree holds its whole graph, so
// an active data rule keeps every matching row plus every ancestor of a
// match (context rows), revealing collapsed context rows while the rules
// are active — see tree_filter_ancestors.go. A source-backed level the Tree
// does not hold completely cannot know whether an unfetched descendant
// matches, so those levels keep per-level filtering: a row lists only when
// it matches itself. A FilteringSource that returns matching rows plus
// their ancestors gets ancestor context with no Tree change: pushed rules
// list every row the source serves, and in-memory rules over complete
// levels filter what the Tree holds. No new source interface is needed for
// this — a source that wants tree-aware filtering serves the ancestors
// itself.
//
// **invariant:** a source-backed Tree never filters or sorts a level in
// memory while the source still owns rows of that level the Tree has not
// fetched — it either delegates or loads the level completely.
// **invariant:** a rule is handed to the source only after SupportsRule
// accepted it, and the sort only after SupportsSort accepted the column.
// **invariant:** the source receives SetRules / SetSort only when the
// delegated query actually changes, so a refresh never re-queries by
// itself.

// localStateRefs are the row-state references whose truth lives on the
// client: a source cannot evaluate them and the loaded rows are complete
// for them.
var localStateRefs = map[string]bool{
	"state.selected": true,
	"state.hovered":  true,
}

// completeInFlight caps how many page fetches requestRemaining keeps in
// flight for one sized level, so completing a large level streams instead
// of firing every page request at once.
const completeInFlight = 4

// srcQueryState is the Tree's record of what it has delegated to the bound
// source and what it must still evaluate in memory. Recomputed by
// syncSourceQuery at the start of every source refresh.
type srcQueryState struct {
	// rulesKey canonically encodes the rules last handed to the
	// FilteringSource; "" means none are delegated.
	rulesKey string
	// pushedCols names the columns whose rule the source applies;
	// passesFilters skips them.
	pushedCols map[int]bool
	// sortCol / sortDir are the sort last handed to the SortingSource
	// (sortCol -1, SortNone = natural order).
	sortCol int
	sortDir SortDir
	// sortPushed reports whether the active sort is the source's.
	sortPushed bool
	// memFilter reports whether some data rule filters in memory.
	memFilter bool
	// needComplete reports whether a rule or the sort is evaluated in
	// memory, so every visible level must be fetched completely.
	needComplete bool
	// totalsDelegated reports whether the totals row's values come from an
	// AggregatingSource; totalsLoad that they are reduced in memory, so the
	// root level must be fetched completely (see tree_totals.go).
	totalsDelegated bool
	totalsLoad      bool
}

// resetSourceQuery forgets every delegation: a new source starts from its
// natural order with no rules.
func (tt *Tree) resetSourceQuery() {
	tt.srcQuery = srcQueryState{sortCol: -1, sortDir: SortNone}
}

// syncSourceQuery decides, for the current rules and sort, what the bound
// source applies and what the Tree applies in memory, and hands the
// source any change. Called at the start of refreshSource, before the
// walk: a source that reloads synchronously re-enters refresh here, which
// completes before this walk begins.
func (tt *Tree) syncSourceQuery() {
	q := &tt.srcQuery
	if tt.source == nil {
		tt.resetSourceQuery()
		return
	}
	logic := tt.filterLogic
	dataRules := map[int]predicate.Node{}
	localRules := 0
	for _, col := range tt.RuleColumns() {
		n := tt.ColumnRule(col)
		if nodeEmpty(n) {
			continue
		}
		if ruleIsLocalState(n) {
			localRules++
			continue
		}
		dataRules[col] = n
	}

	push := false
	if fs, ok := tt.source.(FilteringSource); ok {
		// OR across columns cannot split between the source and memory: a
		// row the source drops could still match a local rule.
		push = len(dataRules) > 0 && !(logic == FilterLogicOr && localRules > 0)
		if push {
			for col, n := range dataRules {
				if !fs.SupportsRule(col, n) {
					push = false
					break
				}
			}
		}
		var want map[int]predicate.Node
		if push {
			want = dataRules
		}
		if key := rulesKey(want, logic); key != q.rulesKey {
			q.rulesKey = key
			fs.SetRules(want, logic)
		}
	}
	prevPushed := q.pushedCols
	q.pushedCols = nil
	if push {
		q.pushedCols = make(map[int]bool, len(dataRules))
		for col := range dataRules {
			q.pushedCols[col] = true
		}
	}
	// Where a rule applies can change with no filter edit — the source
	// learns its schema after the rule was set, and accepts it on a later
	// refresh. The column funnel captions that ("filtered after loading")
	// and a host may read PushdownStatus, so tell them; a filter edit
	// already notifies through applyFilters.
	if !sameCols(prevPushed, q.pushedCols) && !tt.applyingFilters {
		tt.filterPub.Publish(tt.ColumnFilters())
	}
	q.memFilter = len(dataRules) > 0 && !push

	q.sortPushed = false
	if ss, ok := tt.source.(SortingSource); ok {
		col, dir := -1, SortNone
		if tt.sortActive() && ss.SupportsSort(tt.SortColumn) {
			col, dir = tt.SortColumn, tt.SortDir
			q.sortPushed = true
		}
		if col != q.sortCol || dir != q.sortDir {
			q.sortCol, q.sortDir = col, dir
			ss.SetSort(col, dir)
		}
	}
	q.needComplete = q.memFilter || (tt.sortActive() && !q.sortPushed)
	tt.syncTotalsQuery(localRules)
}

// syncTotalsQuery decides where the totals row's values come from (see
// tree_totals.go). An AggregatingSource reduces them when it accepts every
// aggregated column and the rows it serves are exactly the rows the table
// lists: no data rule filters in memory, no client-state rule
// (state.selected) narrows the list, and RowVisible hides no row. Otherwise
// the Tree reduces in memory, so the root level must load completely
// (totalsLoad; flattenSourceLevel queues its remaining pages). A delegated
// request goes out here when the delegated rules, the source's data or the
// aggregated columns changed since the last one.
func (tt *Tree) syncTotalsQuery(localRules int) {
	q := &tt.srcQuery
	q.totalsDelegated, q.totalsLoad = false, false
	if !tt.totalsActive() {
		return
	}
	if as, ok := tt.source.(AggregatingSource); ok && !q.memFilter && localRules == 0 && tt.rowsShownUniformly() && tt.sourceAggregatesAll(as) {
		q.totalsDelegated = true
		tt.requestTotals(as)
		return
	}
	q.totalsLoad = true
}

// rowsShownUniformly reports whether RowVisible shows every row: true and
// with no per-row conditions.
func (tt *Tree) rowsShownUniformly() bool {
	_, conditional := tt.rowConds["RowVisible"]
	return tt.RowVisible && !conditional
}

// sourceAggregatesAll reports whether as accepts every aggregated column.
func (tt *Tree) sourceAggregatesAll(as AggregatingSource) bool {
	for _, col := range tt.aggregatedCols() {
		if !as.SupportsAggregate(col, tt.columns[col].Aggregate) {
			return false
		}
	}
	return true
}

// requestRemaining fetches the pages of kids the Tree does not hold yet,
// so an in-memory filter or sort sees the complete level. Cursor sources
// are walked strictly in sequence (they serve only the next page); sized
// sources fetch missing windows, at most completeInFlight at a time. A
// failed page stops the walk until the user retries it, and the level
// keeps showing its loading row.
func (tt *Tree) requestRemaining(kids *windowedKids) {
	if kids == nil || len(kids.failed) > 0 {
		return
	}
	if kids.total < 0 {
		if len(kids.loading) == 0 && !kids.exhausted {
			tt.requestPage(kids, len(kids.order))
		}
		return
	}
	lim := tt.pageLim()
	for off := 0; off < kids.total && len(kids.loading) < completeInFlight; off += lim {
		if kids.loading[off] || windowSettled(kids, off, lim) {
			continue
		}
		tt.requestPage(kids, off)
	}
}

// windowSettled reports whether the sized window at off needs no further
// fetch: every slot holds a row, or the source already answered it (a
// short answer means the source's Total overstates the rows it holds —
// asking again would loop).
func windowSettled(kids *windowedKids, off, lim int) bool {
	return kids.served[off] || windowLoaded(kids, off, lim)
}

// windowLoaded reports whether every slot of the sized window starting at
// off holds a fetched row.
func windowLoaded(kids *windowedKids, off, lim int) bool {
	end := off + lim
	if kids.total >= 0 && end > kids.total {
		end = kids.total
	}
	for i := off; i < end; i++ {
		if i >= len(kids.order) || kids.order[i] == "" {
			return false
		}
	}
	return true
}

// levelComplete reports whether the Tree holds every row the source will
// serve for kids: a cursor level is exhausted, and every window of a sized
// level is loaded or was already answered (see windowSettled).
func (tt *Tree) levelComplete(kids *windowedKids) bool {
	if kids == nil || len(kids.loading) > 0 || len(kids.failed) > 0 {
		return false
	}
	if kids.total < 0 {
		return kids.exhausted
	}
	lim := tt.pageLim()
	for off := 0; off < kids.total; off += lim {
		if !windowSettled(kids, off, lim) {
			return false
		}
	}
	return true
}

// sameCols reports whether two column sets hold the same columns.
func sameCols(a, b map[int]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for col := range a {
		if !b[col] {
			return false
		}
	}
	return true
}

// ruleIsLocalState reports whether every reference in n is client-only
// row state (see localStateRefs). A rule with no references is not.
func ruleIsLocalState(n predicate.Node) bool {
	refs := map[string]bool{}
	collectRuleRefs(n, refs)
	if len(refs) == 0 {
		return false
	}
	for ref := range refs {
		if !localStateRefs[ref] {
			return false
		}
	}
	return true
}

// collectRuleRefs adds every leaf reference in n to out.
func collectRuleRefs(n predicate.Node, out map[string]bool) {
	switch n.Op {
	case predicate.OpAnd, predicate.OpOr:
		for _, a := range n.Args {
			collectRuleRefs(a, out)
		}
	case predicate.OpNot:
		if n.Arg != nil {
			collectRuleRefs(*n.Arg, out)
		}
		for _, a := range n.Args {
			collectRuleRefs(a, out)
		}
	default:
		if n.Ref != "" {
			out[n.Ref] = true
		}
	}
}

// rulesKey canonically encodes rules and logic so syncSourceQuery can tell
// whether the delegated query changed. No rules encode as "".
func rulesKey(rules map[int]predicate.Node, logic FilterLogic) string {
	if len(rules) == 0 {
		return ""
	}
	type entry struct {
		Col  int            `json:"c"`
		Rule predicate.Node `json:"r"`
	}
	cols := make([]int, 0, len(rules))
	for col := range rules {
		cols = append(cols, col)
	}
	sort.Ints(cols)
	entries := make([]entry, 0, len(cols))
	for _, col := range cols {
		entries = append(entries, entry{Col: col, Rule: rules[col]})
	}
	b, err := json.Marshal(struct {
		Logic FilterLogic `json:"l"`
		Rules []entry     `json:"r"`
	}{logic, entries})
	if err != nil {
		// Unencodable operands (never produced by the editors) must still
		// read as "some rules", never collapse to the empty key.
		return "!" + err.Error()
	}
	return string(b)
}
