package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestTree_SubheaderSkipsSelection covers the rule that
// IsSubheader rows behave as static separators — clicking one must not
// update Selected.
func TestTree_SubheaderSkipsSelection(t *testing.T) {
	tt := NewTree("tt")
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "section", Label: "section", Subheader: true},
		{Key: "item", Label: "item"},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})
	tt.HideRoot = true
	tt.Refresh()

	header := selNode(t, tt, "section")
	item := selNode(t, tt, "item")
	tt.selectNode(header, 0)
	if len(tt.selected) != 0 {
		t.Errorf("subheader click must not select; Selected=%v", tt.selected)
	}
	tt.selectNode(item, 0)
	if !tt.selected[item] {
		t.Errorf("regular row click should select; Selected=%v", tt.selected)
	}
}

// TestTree_SortToggleCyclesAscDesc confirms toggleSort cycles
// none → asc → desc → asc on repeat clicks of the same column.
func TestTree_SortToggleCyclesAscDesc(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A", Sortable: true}, {Title: "B", Sortable: true}})

	var fired []SortDir
	tt.SubscribeSortChanged(func(ev SortChangedEvent) { fired = append(fired, ev.Dir) })

	tt.toggleSort(0)
	if tt.SortDir != SortAsc {
		t.Errorf("first click on col 0: want SortAsc, got %v", tt.SortDir)
	}
	tt.toggleSort(0)
	if tt.SortDir != SortDesc {
		t.Errorf("second click: want SortDesc, got %v", tt.SortDir)
	}
	tt.toggleSort(0)
	if tt.SortDir != SortAsc {
		t.Errorf("third click: want SortAsc again, got %v", tt.SortDir)
	}
	// Clicking a different column resets to Asc.
	tt.toggleSort(1)
	if tt.SortColumn != 1 || tt.SortDir != SortAsc {
		t.Errorf("col switch: want col=1 dir=Asc, got col=%d dir=%v", tt.SortColumn, tt.SortDir)
	}
	if len(fired) != 4 {
		t.Errorf("SortChanged should fire once per toggle; got %d events", len(fired))
	}
}

// TestTree_SortHitRectExcludesDeadHeaderSpace guards the
// user-reported "I should have to click on the sort toggle to change
// the sort. Right now, I can click on most places to the right of the
// sort icon." — the hit rect for a column's sort affordance must wrap
// only the title + caret slot, not the entire (wide) header cell. Dead
// space to the right of the title should NOT toggle sort.
func TestTree_SortHitRectExcludesDeadHeaderSpace(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Name", Sizing: ColumnFixed, Width: 200, Sortable: true}})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	tt.Refresh()

	hit := tt.sortHitRect(0)
	if hit.IsEmpty() {
		t.Fatalf("sortHitRect for a titled column must be non-empty")
	}
	// The rect must NOT span the full 200dp column width — the user's
	// complaint is exactly that it did. Generous bound: anything more
	// than half of the column means the dead space is still clickable.
	if hit.W >= 200/2 {
		t.Errorf("sort hit rect spans too much of the column: w=%d, colW=200", hit.W)
	}
	// Conversely, an untitled column has no anchor → empty rect (and so
	// a click anywhere in the header does nothing). This guards against
	// a regression where the hit rect falls back to the whole header.
	tt.columns[0].Title = ""
	if got := tt.sortHitRect(0); !got.IsEmpty() {
		t.Errorf("sortHitRect on an empty-title column must be empty; got %+v", got)
	}
}

// TestTree_ResizeHonoursMinWidth confirms that drag updates clamp
// to MinWidth, with a 32px floor when MinWidth is unset. Only non-last
// columns are resizable (the last column always absorbs slack), so both
// cases exercise interior columns.
func TestTree_ResizeHonoursMinWidth(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnFixed, Width: 100, MinWidth: 50, Resizable: true},
		{Title: "B", Sizing: ColumnFixed, Width: 100, Resizable: true},
		{Title: "C", Sizing: ColumnFixed, Width: 100, Resizable: true},
	})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	// Drag column 0 way to the left; should clamp to MinWidth=50.
	tt.beginResize(0, 100)
	tt.updateResize(10) // delta = -90 → would land at 10
	if tt.Columns()[0].Width != 50 {
		t.Errorf("resize below MinWidth=50 should clamp; got %d", tt.Columns()[0].Width)
	}

	// Column 1 has no MinWidth, so its floor is whatever effMinWidth derives —
	// which now includes the room its own header title needs. A drag may not
	// clip the header any more than a squeeze may; the bare 32px fallback only
	// applies when nothing else pins the column (a headerless List).
	tt.beginResize(1, 200)
	tt.updateResize(0)
	wantFloor := tt.headerMinWidth(1)
	if wantFloor <= 32 {
		t.Fatalf("test assumes the header floor exceeds the 32px fallback; got %d", wantFloor)
	}
	if got := tt.Columns()[1].Width; got != wantFloor {
		t.Errorf("resize should clamp at the header-title floor %d; got %d", wantFloor, got)
	}
}

// TestTree_ResizeFiresOnColumnResized confirms the OnColumnResized hook
// fires once on mouse-up after a divider drag, carrying the committed
// width — the signal a designer host uses to persist the new width.
func TestTree_ResizeFiresOnColumnResized(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnFixed, Width: 100, Resizable: true},
		{Title: "B", Sizing: ColumnFixed, Width: 100, Resizable: true},
		{Title: "C", Sizing: ColumnFixed, Width: 100, Resizable: true},
	})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	var gotCol, gotWidth, calls int
	gotCol = -1
	tt.SubscribeDesignerColumnResized(func(ev DesignerColumnResizedEvent) {
		gotCol, gotWidth, calls = ev.Col, ev.Width, calls+1
	})

	tt.beginResize(1, 200)
	tt.updateResize(260) // delta +60 → column 1 grows to 160
	tt.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft})

	if calls != 1 {
		t.Fatalf("ColumnResized should publish once on mouse-up; got %d calls", calls)
	}
	if gotCol != 1 || gotWidth != 160 {
		t.Errorf("OnColumnResized(col,width) = (%d,%d); want (1,160)", gotCol, gotWidth)
	}
}

// TestTree_DividerAtFindsResizableEdge confirms dividerAt finds
// the column whose right edge is within the hot zone.
func TestTree_DividerAtFindsResizableEdge(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A", Sizing: ColumnFixed, Width: 100}, {Title: "B", Sizing: ColumnFixed, Width: 100}, {Title: "C"}})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if got := tt.dividerAt(100); got != 0 {
		t.Errorf("x=100 should hit divider after col 0, got %d", got)
	}
	if got := tt.dividerAt(98); got != 0 {
		t.Errorf("x=98 (2px before) should still be inside hot zone, got %d", got)
	}
	if got := tt.dividerAt(50); got != -1 {
		t.Errorf("x=50 (mid-column) should miss any divider, got %d", got)
	}
	// Last column has no right divider (it bleeds into the widget edge).
	if got := tt.dividerAt(400); got != -1 {
		t.Errorf("x=400 (widget edge) should not hit any column divider, got %d", got)
	}
}

// TestTree_OnNodeToggleFiresBothDirections confirms the new
// callback fires on expand AND collapse (not just one direction like
// the original OnExpand / OnCollapse pair).
func TestTree_OnNodeToggleFiresBothDirections(t *testing.T) {
	tt := NewTree("tt")
	ttKids := map[RowKey][]Row{"root": []Row{
		{Key: "c", Label: "c"},
	}}
	ttSrc := &SliceSource[Row]{Items: []Row{
		{Key: "root", Label: "root", HasKids: true},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	root := selNode(t, tt, "root")

	type call struct {
		node     *TreeNode
		expanded bool
	}
	var calls []call
	tt.SubscribeNodeToggle(func(ev NodeToggleEvent) { calls = append(calls, call{ev.Node, ev.Expanded}) })

	tt.toggleExpand(root) // expand
	tt.toggleExpand(root) // collapse

	if len(calls) != 2 {
		t.Fatalf("want 2 OnNodeToggle calls, got %d", len(calls))
	}
	if calls[0].node != root || !calls[0].expanded {
		t.Errorf("first call: want (root, true), got (%p, %v)", calls[0].node, calls[0].expanded)
	}
	if calls[1].node != root || calls[1].expanded {
		t.Errorf("second call: want (root, false), got (%p, %v)", calls[1].node, calls[1].expanded)
	}
}

// TestTree_SetDefaultExpandedFlipsAndRefreshes covers the seed
// helper: nodes passed in should end up Expanded, and the visible list
// should reflect the new state.
func TestTree_SetDefaultExpandedFlipsAndRefreshes(t *testing.T) {
	tt := NewTree("tt")
	ttKids := map[RowKey][]Row{
		"root": {
			{Key: "a", Label: "a", HasKids: true},
			{Key: "b", Label: "b", HasKids: true},
		},
		"a": {{Key: "a1", Label: "a1"}},
		"b": {{Key: "b1", Label: "b1"}},
	}
	ttSrc := &SliceSource[Row]{Items: []Row{
		{Key: "root", Label: "root", HasKids: true},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}, Kids: func(r Row) []Row {
		return ttKids[r.Key]
	}}
	tt.SetSource(ttSrc)
	expandKey(t, tt, "root")
	a := selNode(t, tt, "a")

	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("baseline: want 3 visible (root + 2 kids), got %d", got)
	}
	tt.SetDefaultExpanded(a)
	if !a.Expanded {
		t.Errorf("a should be Expanded after SetDefaultExpanded")
	}
	if got := len(tt.VisibleNodes()); got != 4 {
		t.Errorf("after expanding a: want 4 visible, got %d", got)
	}
}

// TestList_DenseShrinksRowHeight confirms SetDense flips RowH
// from the M3 default 40 down to the 32dp dense value.
func TestList_DenseShrinksRowHeight(t *testing.T) {
	l := NewList("l")
	if l.RowHeightPx() != 40 {
		t.Fatalf("default RowH should be 40, got %d", l.RowHeightPx())
	}
	l.SetDense(true)
	if !l.IsDense() {
		t.Errorf("IsDense should be true after SetDense(true)")
	}
	if l.RowHeightPx() != 32 {
		t.Errorf("dense RowH should be 32, got %d", l.RowHeightPx())
	}
	l.SetDense(false)
	if l.RowHeightPx() != 40 {
		t.Errorf("non-dense RowH should reset to 40, got %d", l.RowHeightPx())
	}
}

// TestList_AppendSubheaderInsertsRow confirms AppendSubheader
// adds a row flagged IsSubheader.
func TestList_AppendSubheaderInsertsRow(t *testing.T) {
	l := NewList("l")
	h := l.AppendSubheader("Section")
	if !h.IsSubheader {
		t.Errorf("AppendSubheader should set IsSubheader=true")
	}
	if h.Label != "Section" {
		t.Errorf("subheader label not preserved, got %q", h.Label)
	}
	if got := len(l.VisibleNodes()); got != 1 {
		t.Errorf("subheader should be visible (1 row), got %d", got)
	}
}

// TestTree_StickyHeaderCompiles is a smoke test ensuring the
// StickyHeader bool exists and toggles cleanly. The sub-image clip path
// itself runs inside Draw (which needs an ebiten.Image — verified via
// the package-level integration tests).
func TestTree_StickyHeaderCompiles(t *testing.T) {
	tt := NewTree("tt")
	if tt.StickyHeader {
		t.Errorf("StickyHeader must default to false")
	}
	tt.StickyHeader = true
	if !tt.StickyHeader {
		t.Errorf("StickyHeader assignment did not stick")
	}
}

var _ = core.Widget(nil)
