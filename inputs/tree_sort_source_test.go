package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// sliceRows builds root-level Rows with the given labels in order.
func sliceRows(labels ...string) []Row {
	rows := make([]Row, 0, len(labels))
	for i, l := range labels {
		rows = append(rows, Row{Key: RowKey("row" + strconv.Itoa(i)), Label: l})
	}
	return rows
}

// sliceTree builds a single-column source-backed Tree over labels.
func sliceTree(labels ...string) *Tree {
	tt := NewTree("sort-src")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	rows := sliceRows(labels...)
	tt.SetSource(&SliceSource[Row]{
		Items: rows,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	return tt
}

// visibleLabels returns the Label of each visible node.
func visibleLabels(tt *Tree) []string {
	out := make([]string, 0, len(tt.VisibleNodes()))
	for _, n := range tt.VisibleNodes() {
		out = append(out, n.Label)
	}
	return out
}

func equalLabels(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// A fully loaded source sorts in memory: the header toggle reorders
// the column without any host hook.
func TestTree_SourceFullyLoadedSortsInMemory(t *testing.T) {
	tt := sliceTree("c", "a", "b")
	tt.ShowSort = true

	tt.toggleSort(0)
	if got, want := visibleLabels(tt), []string{"a", "b", "c"}; !equalLabels(got, want) {
		t.Fatalf("asc visible = %v, want %v", got, want)
	}
	tt.toggleSort(0)
	if got, want := visibleLabels(tt), []string{"c", "b", "a"}; !equalLabels(got, want) {
		t.Fatalf("desc visible = %v, want %v", got, want)
	}
}

// partialSource is a sized (total >= 0) or cursor (total == -1) stub
// holding fewer rows than its total, so levels stay incomplete.
type partialSource struct {
	rows    []Row
	total   int
	changes core.Publisher[Change]
}

func (s *partialSource) Columns() []TreeColumn { return nil }

func (s *partialSource) Changes() *core.Publisher[Change] { return &s.changes }

func (s *partialSource) Page(_ RowKey, offset, limit int, done func(Page, error)) {
	if done == nil {
		return
	}
	end := len(s.rows)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	if offset > end {
		offset = end
	}
	done(Page{Items: s.rows[offset:end], Total: s.total}, nil)
}

// A footer-paged source the Tree cannot hand the sort to is loaded
// completely and sorted globally: page 1 shows the first rows of the
// whole sorted set, never a reordered window. The hook still fires and
// the page resets.
func TestTree_SourcePaginatedSortsCompleteSet(t *testing.T) {
	tt := NewTree("sort-page")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.ShowSort = true
	tt.PageLimit = 2
	tt.Pagination = PaginationFooter
	rows := sliceRows("c", "a", "e", "b", "d")
	tt.SetSource(&SliceSource[Row]{
		Items: rows,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	// Move off page 1 so the reset is observable.
	tt.SetPage(2)
	if tt.Page() != 2 {
		t.Fatalf("setup: want page 2, got %d", tt.Page())
	}

	var gotCol, fired int
	var gotDir SortDir
	tt.SubscribeSortChanged(func(ev SortChangedEvent) { fired++; gotCol, gotDir = ev.Column, ev.Dir })

	tt.toggleSort(0)
	if fired != 1 || gotCol != 0 || gotDir != SortAsc {
		t.Fatalf("SortChanged = %d/%d/%v, want 1/0/asc", fired, gotCol, gotDir)
	}
	if tt.Page() != 1 {
		t.Fatalf("sort must reset to page 1, got %d", tt.Page())
	}
	// Page 1 shows the first two rows of the globally sorted set.
	if got, want := visibleLabels(tt), []string{"a", "b"}; !equalLabels(got, want) {
		t.Fatalf("paged visible = %v, want the global order's first page %v", got, want)
	}
}

// A cursor stream (unknown total) the Tree cannot hand the sort to is read
// to exhaustion, then sorted over the complete set.
func TestTree_SourceCursorSortsCompleteStream(t *testing.T) {
	tt := NewTree("sort-cursor")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.ShowSort = true
	tt.SetSource(&partialSource{rows: sliceRows("c", "a", "b"), total: -1})

	fired := 0
	tt.SubscribeSortChanged(func(SortChangedEvent) { fired++ })
	tt.toggleSort(0)
	if fired != 1 {
		t.Fatalf("SortChanged fired %d times, want 1", fired)
	}
	got := visibleLabels(tt)
	if !equalLabels(got, []string{"a", "b", "c"}) {
		t.Fatalf("cursor visible = %v, want the complete stream sorted [a b c]", got)
	}
}

// A sized source whose Total overstates the rows it serves can never be
// complete, so it keeps source order instead of presenting the rows it
// served as the sorted whole (and completing it terminates).
func TestTree_SourceIncompleteDelegatesToSource(t *testing.T) {
	tt := NewTree("sort-partial")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.ShowSort = true
	tt.SetSource(&partialSource{rows: sliceRows("c", "a", "b"), total: 5})

	tt.toggleSort(0)
	got := visibleLabels(tt)
	if len(got) < 3 || !equalLabels(got[:3], []string{"c", "a", "b"}) {
		t.Fatalf("partial visible = %v, want source-order [c a b] + skeletons", got)
	}
}
