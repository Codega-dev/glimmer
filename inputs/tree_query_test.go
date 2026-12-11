package inputs

// Regression suite for the bound-filter contract (tree_query.go): a
// source-backed Tree never filters or sorts only the rows it has paged in.
// The motivating bug: the garnish Tickets page filtered its Type column over
// the first 50 of 119 open tickets, so 25 of the 27 plan tasks — served on
// later pages — could never be found by filtering.

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
)

// pagedRows is a plain DataSource (no filtering, no sorting) that serves
// rows strictly by window, counting fetches. cursor makes it a streaming
// source (Total -1, empty page at the end) instead of a sized one.
type pagedRows struct {
	rows    []Row
	cols    []TreeColumn
	cursor  bool
	calls   int
	changes core.Publisher[Change]
}

func (p *pagedRows) Columns() []TreeColumn            { return p.cols }
func (p *pagedRows) Changes() *core.Publisher[Change] { return &p.changes }
func (p *pagedRows) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	p.calls++
	if parent != "" {
		done(Page{Total: 0}, nil)
		return
	}
	end := offset + limit
	if limit <= 0 || end > len(p.rows) {
		end = len(p.rows)
	}
	if offset > len(p.rows) {
		offset = len(p.rows)
	}
	total := len(p.rows)
	if p.cursor {
		total = -1
	}
	done(Page{Items: append([]Row(nil), p.rows[offset:end]...), Total: total}, nil)
}

// filteringRows is a pagedRows that also implements FilteringSource and
// SortingSource. It records what the Tree hands it and applies nothing, so
// a test can tell whether the Tree filtered in memory: every row stays
// visible exactly when the Tree delegated.
type filteringRows struct {
	pagedRows
	accept   func(col int, rule predicate.Node) bool
	sortable map[int]bool
	rules    map[int]predicate.Node
	logic    FilterLogic
	setRules int
	sortCol  int
	sortDir  SortDir
	setSorts int
}

func (f *filteringRows) SupportsRule(col int, rule predicate.Node) bool {
	if f.accept == nil {
		return true
	}
	return f.accept(col, rule)
}

func (f *filteringRows) SetRules(rules map[int]predicate.Node, logic FilterLogic) {
	f.rules, f.logic = rules, logic
	f.setRules++
	f.changes.Publish(Change{Kind: ChangeReload})
}

func (f *filteringRows) SupportsSort(col int) bool { return f.sortable[col] }

func (f *filteringRows) SetSort(col int, dir SortDir) {
	f.sortCol, f.sortDir = col, dir
	f.setSorts++
	f.changes.Publish(Change{Kind: ChangeReload})
}

var queryCols = []TreeColumn{{Title: "Title", Field: "title"}, {Title: "Kind", Field: "kind"}}

// ticketRows builds n rows; every row whose index is in tasks is a Task,
// the rest Requirements.
func ticketRows(n int, tasks ...int) []Row {
	isTask := map[int]bool{}
	for _, i := range tasks {
		isTask[i] = true
	}
	rows := make([]Row, n)
	for i := range rows {
		kind := "requirements"
		if isTask[i] {
			kind = "tasks"
		}
		key := RowKey(fmt.Sprintf("t%03d", i))
		rows[i] = Row{Key: key, Label: string(key), Record: map[string]any{"title": string(key), "kind": kind}}
	}
	return rows
}

func countKind(tt *Tree, kind string) int {
	n := 0
	for _, node := range tt.VisibleNodes() {
		if node.Record != nil && node.Record["kind"] == kind {
			n++
		}
	}
	return n
}

// loadedRows counts visible rows that hold data, leaving out the
// placeholder rows a sized source's unfetched slots render as.
func loadedRows(tt *Tree) int {
	n := 0
	for _, node := range tt.VisibleNodes() {
		if node.Record != nil {
			n++
		}
	}
	return n
}

func boundTree(src DataSource) *Tree {
	tt := NewTable("q")
	tt.ShowFilter = true
	tt.PageLimit = 10
	tt.SetSource(src)
	return tt
}

// The Tickets-page bug, on a sized source: the matches live on pages the
// Tree has not fetched. Filtering must load the rest and find them all.
func TestBoundFilter_SizedSourceFindsMatchesOnUnfetchedPages(t *testing.T) {
	src := &pagedRows{rows: ticketRows(119, 3, 70, 95, 118), cols: queryCols}
	tt := boundTree(src)
	if got := countKind(tt, "tasks"); got != 1 {
		t.Fatalf("before filtering only the first page is loaded: %d tasks visible, want 1", got)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "tasks"})
	if got := countKind(tt, "tasks"); got != 4 {
		t.Fatalf("filtered tasks visible = %d, want all 4 (pages past the first were never searched)", got)
	}
	if got := len(tt.VisibleNodes()); got != 4 {
		t.Fatalf("visible rows = %d, want exactly the 4 matches", got)
	}
}

// The same on a cursor source (Total -1), the gqlsource shape: pages are
// walked strictly in sequence until the source is exhausted.
func TestBoundFilter_CursorSourceFindsMatchesOnUnfetchedPages(t *testing.T) {
	src := &pagedRows{rows: ticketRows(119, 3, 70, 95, 118), cols: queryCols, cursor: true}
	tt := boundTree(src)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "tasks"})
	if got := countKind(tt, "tasks"); got != 4 {
		t.Fatalf("filtered tasks visible = %d, want all 4", got)
	}
	if got := len(tt.VisibleNodes()); got != 4 {
		t.Fatalf("visible rows = %d, want exactly the 4 matches (no trailing loading row once exhausted)", got)
	}
}

// Without a filter the Tree still pages lazily: completion is driven only
// by a rule or a sort evaluated in memory.
func TestBoundFilter_NoRuleKeepsLazyPaging(t *testing.T) {
	src := &pagedRows{rows: ticketRows(119), cols: queryCols}
	boundTree(src)
	if src.calls != 1 {
		t.Fatalf("an unfiltered bound tree fetched %d pages, want 1", src.calls)
	}
}

// A FilteringSource that accepts the rule receives it and the Tree applies
// nothing in memory (the fake applies nothing either, so every row stays).
func TestBoundFilter_FilteringSourceReceivesRules(t *testing.T) {
	src := &filteringRows{pagedRows: pagedRows{rows: ticketRows(30, 1, 2), cols: queryCols}}
	tt := boundTree(src)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "tasks"})
	if src.setRules != 1 {
		t.Fatalf("SetRules called %d times, want 1", src.setRules)
	}
	rule, ok := src.rules[1]
	if !ok || rule.Ref != "kind" {
		t.Fatalf("source got rules %+v, want column 1's rule referencing kind", src.rules)
	}
	if got := loadedRows(tt); got != 10 {
		t.Fatalf("loaded rows visible = %d, want the source's first page untouched (10): the Tree filtered in memory", got)
	}
	if src.calls > 2 {
		t.Fatalf("a delegated filter fetched %d pages: the Tree loaded the level it did not need", src.calls)
	}
	// Refreshing with the same rules must not re-query.
	tt.Refresh()
	if src.setRules != 1 {
		t.Fatalf("an unchanged refresh re-sent rules (%d calls)", src.setRules)
	}
	tt.ClearColumnFilter(1)
	if src.setRules != 2 || len(src.rules) != 0 {
		t.Fatalf("clearing must hand the source no rules: calls=%d rules=%v", src.setRules, src.rules)
	}
}

// A FilteringSource that refuses a rule gets none, and the Tree falls back
// to loading the whole level and filtering in memory.
func TestBoundFilter_RefusedRuleFallsBackToCompleteLevel(t *testing.T) {
	src := &filteringRows{
		pagedRows: pagedRows{rows: ticketRows(40, 35), cols: queryCols},
		accept:    func(int, predicate.Node) bool { return false },
	}
	tt := boundTree(src)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "tasks"})
	if len(src.rules) != 0 {
		t.Fatalf("a refused rule reached the source: %v", src.rules)
	}
	if got := countKind(tt, "tasks"); got != 1 {
		t.Fatalf("tasks visible = %d, want the one on the last page", got)
	}
	if tt.PushdownStatus(1) {
		t.Fatal("PushdownStatus must report the load-everything fallback so the editor captions it")
	}
}

// A rule over client-side row state only is never handed to the source and
// never forces a full load: selection exists only on loaded rows.
func TestBoundFilter_LocalStateRuleStaysLocal(t *testing.T) {
	src := &filteringRows{pagedRows: pagedRows{rows: ticketRows(40), cols: queryCols}}
	tt := boundTree(src)
	tt.SetColumnRule(0, predicate.Node{Op: predicate.OpEq, Ref: "state.selected", Val: "true"})
	if src.setRules != 0 {
		t.Fatalf("a row-state rule reached the source: %v", src.rules)
	}
	if src.calls > 1 {
		t.Fatalf("a row-state rule forced %d page fetches, want the first only", src.calls)
	}
	if !tt.PushdownStatus(0) {
		t.Fatal("a row-state rule applies without loading every row")
	}
}

// Sorting a level the Tree does not hold: a SortingSource that accepts the
// column orders it; a plain source is loaded completely, then sorted.
func TestBoundSort_DelegatesOrLoadsComplete(t *testing.T) {
	t.Run("sorting source", func(t *testing.T) {
		src := &filteringRows{pagedRows: pagedRows{rows: ticketRows(40), cols: queryCols}, sortable: map[int]bool{0: true}}
		tt := boundTree(src)
		tt.toggleSort(0)
		if src.setSorts != 1 || src.sortCol != 0 || src.sortDir != SortAsc {
			t.Fatalf("SetSort got col=%d dir=%v calls=%d, want col 0 asc once", src.sortCol, src.sortDir, src.setSorts)
		}
		if src.calls > 2 {
			t.Fatalf("a delegated sort fetched %d pages", src.calls)
		}
	})
	t.Run("plain source", func(t *testing.T) {
		rows := ticketRows(40)
		// Reverse so the global first row (t000) sits on the last page.
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
		src := &pagedRows{rows: rows, cols: queryCols}
		tt := boundTree(src)
		tt.toggleSort(0)
		vis := tt.VisibleNodes()
		if len(vis) != 40 {
			t.Fatalf("sorted level shows %d rows, want all 40 loaded", len(vis))
		}
		if vis[0].Record["title"] != "t000" {
			t.Fatalf("first row after sort = %v, want t000 (sorted over the complete level)", vis[0].Record["title"])
		}
	})
}

// Footer pagination pages the matches, not the source's unfiltered total.
func TestBoundFilter_FooterPaginationPagesMatches(t *testing.T) {
	src := &pagedRows{rows: ticketRows(60, 5, 15, 25, 35, 45, 55), cols: queryCols}
	tt := NewTable("q")
	tt.PageLimit = 4
	tt.Pagination = PaginationFooter
	tt.SetSource(src)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "tasks"})
	if got := tt.PageCount(); got != 2 {
		t.Fatalf("PageCount = %d, want 2 (6 matches, 4 per page)", got)
	}
	if got := len(tt.VisibleNodes()); got != 4 {
		t.Fatalf("first page shows %d rows, want a full page of 4 matches", got)
	}
}

// repeatingRows is a cursor source that ignores offset: every page is the
// same rows, and it never serves an empty page.
type repeatingRows struct {
	pagedRows
}

func (r *repeatingRows) Page(_ RowKey, _, _ int, done func(Page, error)) {
	r.calls++
	done(Page{Items: append([]Row(nil), r.rows...), Total: -1}, nil)
}

// Completing a level over a source that never reports its end must still
// terminate: a page of rows the level already holds ends the stream.
func TestBoundFilter_RepeatingCursorSourceTerminates(t *testing.T) {
	src := &repeatingRows{pagedRows: pagedRows{rows: ticketRows(5, 2), cols: queryCols}}
	tt := boundTree(src)
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterEquals, Value: "tasks"})
	if got := countKind(tt, "tasks"); got != 1 {
		t.Fatalf("tasks visible = %d, want 1 (no duplicates)", got)
	}
	if src.calls > 3 {
		t.Fatalf("fetched %d pages from a repeating source; completion must stop", src.calls)
	}
}
