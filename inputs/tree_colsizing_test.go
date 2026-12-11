package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func sizingTree(t *testing.T, cols []TreeColumn, labels ...string) *Tree {
	t.Helper()
	tt := NewTree("tt")
	tt.SetColumns(cols)
	tt.SetSource(&SliceSource[string]{
		Items: labels,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})
	return tt
}

// TestTree_ResizeDragPinsTheColumn covers the policy override: dragging a
// divider must switch the column to ColumnFixed, not just write Width. Leaving
// it Auto would let the next layout re-derive a width and snap back over the
// user's drag.
func TestTree_ResizeDragPinsTheColumn(t *testing.T) {
	tt := sizingTree(t, []TreeColumn{
		{Title: "A", Resizable: true},
		{Title: "B"},
	}, "one", "two")

	tt.beginResize(0, 100)
	tt.updateResize(180)

	if got := tt.columns[0].Sizing; got != ColumnFixed {
		t.Errorf("dragged column Sizing = %v, want ColumnFixed", got)
	}
	if tt.columns[0].Width <= 0 {
		t.Errorf("dragged column Width = %d, want the dragged-to width", tt.columns[0].Width)
	}
	// The pinned width must survive a re-layout rather than being re-derived.
	pinned := tt.columns[0].Width
	tt.Layout(render.Rect{X: 0, Y: 0, W: 900, H: 300})
	if got := tt.columnWidths()[0]; got != pinned {
		t.Errorf("pinned width did not survive re-layout: got %d, want %d", got, pinned)
	}
}

// TestTree_ResizeDragHonoursMaxWidth keeps the drag inside the column's own
// ceiling — the clamp applies to the user gesture, not just to the resolver.
func TestTree_ResizeDragHonoursMaxWidth(t *testing.T) {
	tt := sizingTree(t, []TreeColumn{
		{Title: "A", Resizable: true, MaxWidth: 120},
		{Title: "B"},
	}, "one")

	tt.beginResize(0, 100)
	tt.updateResize(500)

	if got := tt.columns[0].Width; got != 120 {
		t.Errorf("drag past MaxWidth: Width = %d, want 120", got)
	}
}

// TestTree_AutoFitColumnPinsToContent covers the double-click-divider gesture:
// it measures the content once and pins, rather than installing a live
// fit-to-content mode whose width would shift as rows expand.
func TestTree_AutoFitColumnPinsToContent(t *testing.T) {
	tt := sizingTree(t, []TreeColumn{
		{Title: "A", Resizable: true},
		{Title: "B"},
	}, "a much longer cell value than the header")

	tt.AutoFitColumn(0)

	if got := tt.columns[0].Sizing; got != ColumnFixed {
		t.Errorf("auto-fit Sizing = %v, want ColumnFixed", got)
	}
	want := tt.columnNaturalWidth(0)
	if got := tt.columns[0].Width; got != want {
		t.Errorf("auto-fit Width = %d, want the measured natural %d", got, want)
	}
}

// TestTree_AutoFitColumnIgnoresOutOfRange guards the exported entry point.
func TestTree_AutoFitColumnIgnoresOutOfRange(t *testing.T) {
	tt := sizingTree(t, []TreeColumn{{Title: "A"}}, "x")
	tt.AutoFitColumn(-1)
	tt.AutoFitColumn(7)
	if len(tt.columns) != 1 || tt.columns[0].Sizing != ColumnAuto {
		t.Errorf("out-of-range auto-fit mutated the columns: %+v", tt.columns)
	}
}

// TestTree_ContentWidthCacheRefreshesOnExpand pins the cache-invalidation
// contract: measuring is O(visible rows) and runs from Draw, so it is cached —
// but a refresh (here, expanding a node into view) must re-measure, otherwise a
// content column would keep a width computed before the rows existed.
func TestTree_ContentWidthCacheRefreshesOnExpand(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnContent}})
	kids := map[RowKey][]Row{
		"root": {{Key: "p", Label: "p", HasKids: true}},
		"p":    {{Key: "wide", Label: "a considerably wider child cell value"}},
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "root", Label: "root", HasKids: true}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
		Kids:  func(r Row) []Row { return kids[r.Key] },
	})
	expandKey(t, tt, "root")
	tt.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})

	collapsed := tt.columnWidths()[0]
	expandKey(t, tt, "p")
	tt.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})

	if expanded := tt.columnWidths()[0]; expanded <= collapsed {
		t.Errorf("content width did not re-measure after expand: %d -> %d", collapsed, expanded)
	}
}
