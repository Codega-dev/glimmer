package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// gridTree builds a 2-column ("Name"/"Age") flat Tree with the given
// row (label, age) pairs, laid out wide enough to host the header
// affordances.
func gridTree(rows [][2]string) *Tree {
	tt := NewTree("grid")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnFixed, Width: 120},
		{Title: "Age", Sizing: ColumnFixed, Width: 120},
	})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	items := make([]Row, 0, len(rows))
	for i, r := range rows {
		items = append(items, Row{
			Key:   RowKey("row" + strconv.Itoa(i)),
			Label: r[0],
			Texts: []string{"", r[1]},
		})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	return tt
}

// TestTree_ColumnMenuRect_GatedByAllowFlags confirms the "⋮" hit rect is
// empty until at least one Allow* flag (or ExtraColumnMenuItems) makes
// the column menu non-empty.
func TestTree_ColumnMenuRect_GatedByAllowFlags(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	if r := tt.columnMenuRect(0); !r.IsEmpty() {
		t.Errorf("columnMenuRect: want empty with no Allow flags, got %+v", r)
	}
	tt.ShowSort = true
	if r := tt.columnMenuRect(0); r.IsEmpty() {
		t.Errorf("columnMenuRect: want non-empty once ShowSort is set")
	}
}

// TestTree_HeaderAffordanceLayout confirms the "⋮" takes the rightmost
// slot and the funnel sits one slot to its left, both inside the column.
// The funnel is an active-filter badge, so a filter must be set for its
// rect to exist.
func TestTree_HeaderAffordanceLayout(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	tt.ShowSort = true
	tt.ShowFilter = true
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "Ann"})

	x, w := tt.headerColBounds(0)
	fr := tt.columnFilterRect(0)
	mr := tt.columnMenuRect(0)
	if fr.IsEmpty() || mr.IsEmpty() {
		t.Fatalf("funnel/⋮ rects must be non-empty: funnel=%+v menu=%+v", fr, mr)
	}
	// "⋮" flush at the right edge (one rpad gap).
	if mr.Right() != x+w-headerAffordRPad {
		t.Errorf("⋮ should sit flush at the column's right edge: menu.Right=%d want %d", mr.Right(), x+w-headerAffordRPad)
	}
	// Funnel immediately left of the "⋮".
	if fr.X != mr.X-headerAffordBox {
		t.Errorf("funnel should sit one slot left of the ⋮: funnel.X=%d menu.X=%d", fr.X, mr.X)
	}
	if fr.X < x {
		t.Errorf("funnel should stay inside the column: funnel.X=%d colX=%d", fr.X, x)
	}
}

// TestTree_SortColumn_FiresOnSortChanged covers the column menu's Sort
// items: sortColumn sets the column + an explicit direction and fires
// the consumer hook.
func TestTree_SortColumn_FiresOnSortChanged(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	var gotCol int
	var gotDir SortDir
	fired := 0
	tt.SubscribeSortChanged(func(ev SortChangedEvent) {
		fired++
		gotCol, gotDir = ev.Column, ev.Dir
	})
	tt.sortColumn(1, SortDesc)
	if fired != 1 || gotCol != 1 || gotDir != SortDesc {
		t.Errorf("sortColumn: fired=%d col=%d dir=%v, want 1/1/SortDesc", fired, gotCol, gotDir)
	}
	if tt.SortColumn != 1 || tt.SortDir != SortDesc {
		t.Errorf("sortColumn: state SortColumn=%d SortDir=%v, want 1/SortDesc", tt.SortColumn, tt.SortDir)
	}
}

// TestTree_HeaderClickSort_GatedByShowSort confirms a header-title
// click only sorts when ShowSort (or the per-column Sortable flag) is
// set — the table-level switch the user asked for.
func TestTree_HeaderClickSort_GatedByShowSort(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	tt.Columns()[0].Sortable = false
	hit := tt.sortHitRect(0)
	click := func() {
		tt.OnMouseDown(&core.MouseEvent{
			Button: core.MouseButtonLeft,
			Pos:    render.Point{X: hit.X + 2, Y: hit.Y + hit.H/2},
		})
	}
	click()
	if tt.SortColumn != -1 {
		t.Errorf("header click sorted with ShowSort off and Sortable false")
	}
	tt.ShowSort = true
	click()
	if tt.SortColumn != 0 {
		t.Errorf("header click did not sort with ShowSort on (SortColumn=%d)", tt.SortColumn)
	}
}

// TestTree_ApplyColumnAlign confirms the Align menu items set
// Columns[col].Align.
func TestTree_ApplyColumnAlign(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	tt.applyColumnAlign(1, ColumnAlignRight)
	if tt.Columns()[1].Align != ColumnAlignRight {
		t.Errorf("applyColumnAlign: Columns[1].Align = %v, want Right", tt.Columns()[1].Align)
	}
}

// TestTree_ApplyCellType_RebuildsColumnCells confirms a cell-type change
// sets CellType and rebuilds that column's
// cached cell widgets (a fresh widget instance, not the stale one).
func TestTree_ApplyCellType_RebuildsColumnCells(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	node := tt.VisibleNodes()[0]
	before := tt.cellFor(node, 1)
	tt.applyCellType(1, "Chip")
	if tt.Columns()[1].CellType != "Chip" {
		t.Errorf("applyCellType: CellType = %q, want Chip", tt.Columns()[1].CellType)
	}
	if after := tt.cellFor(node, 1); after == before {
		t.Errorf("applyCellType did not rebuild the column's cached cell")
	}
}

// TestTree_ColumnTypeOptionsFor_PerColumn confirms the host's per-column
// cell-type provider overrides the global list for the column's picker, that
// the picker shows when only the provider supplies options, and that a nil
// result falls back to the global list.
func TestTree_ColumnTypeOptionsFor_PerColumn(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	tt.ShowColumnType = true
	// No global options yet, but a per-column provider supplies them for col 0
	// only — the picker should appear for col 0 and not col 1.
	tt.Designer.ColumnTypeOptionsFor = func(col int) []string {
		if col == 0 {
			return []string{"Checkbox"}
		}
		return nil
	}
	if got := tt.cellTypeOptionsFor(0); len(got) != 1 || got[0] != "Checkbox" {
		t.Errorf("col 0 options = %v, want [Checkbox]", got)
	}
	if got := tt.cellTypeOptionsFor(1); len(got) != 0 {
		t.Errorf("col 1 options = %v, want global (empty) fallback", got)
	}
	if !contains1(tt.buildColumnMenuItems(0), "Cell type…") {
		t.Error("col 0 menu should offer Cell type… from the per-column provider")
	}
	if contains1(tt.buildColumnMenuItems(1), "Cell type…") {
		t.Error("col 1 menu should not offer Cell type… (no options)")
	}
	// A global list is the fallback when the provider returns nil.
	tt.SetColumnTypeOptions([]string{"Label"})
	if got := tt.cellTypeOptionsFor(1); len(got) != 1 || got[0] != "Label" {
		t.Errorf("col 1 options = %v, want global [Label] fallback", got)
	}
}

func contains1(items []menus.MenuItem, label string) bool {
	for _, it := range items {
		if it.Label == label {
			return true
		}
	}
	return false
}

// TestTree_Filter_ReflattensVisibleAndFires confirms SetColumnFilter
// drops non-matching rows from the visible list, fires OnFilterChanged,
// and that ClearColumnFilter restores every row.
func TestTree_Filter_ReflattensVisibleAndFires(t *testing.T) {
	tt := gridTree([][2]string{{"Apple", "1"}, {"Banana", "2"}, {"Apricot", "3"}})
	fires := 0
	tt.SubscribeFilterChanged(func(map[int]ColumnFilter) { fires++ })

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "ap"})
	if got := len(tt.VisibleNodes()); got != 2 {
		t.Errorf("after Contains=ap filter: visible=%d, want 2 (Apple, Apricot)", got)
	}
	if fires != 1 {
		t.Errorf("OnFilterChanged fired %d times, want 1", fires)
	}

	tt.ClearColumnFilter(0)
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Errorf("after ClearColumnFilter: visible=%d, want 3", got)
	}
	if fires != 2 {
		t.Errorf("OnFilterChanged fired %d times total, want 2", fires)
	}
}

// TestTree_FunnelClick_OpensFilterPopup confirms a click on the funnel
// affordance opens the filter popup. The funnel is an active-filter badge, so a
// filter is set first to surface it. The popup now lives on the popup layer, so
// dismissal is the dispatcher's click-outside job (not a tree-local toggle) —
// re-clicking the funnel just reopens a fresh editor, matching the column ⋮
// menu; closeFilterPopup tears it down.
func TestTree_FunnelClick_OpensFilterPopup(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	tt.ShowFilter = true
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "Ann"})
	fr := tt.columnFilterRect(0)
	if fr.IsEmpty() {
		t.Fatalf("columnFilterRect empty with an active filter set")
	}
	click := func() {
		tt.OnMouseDown(&core.MouseEvent{
			Button: core.MouseButtonLeft,
			Pos:    render.Point{X: fr.X + fr.W/2, Y: fr.Y + fr.H/2},
		})
	}
	click()
	if tt.filterPopup == nil {
		t.Fatalf("funnel click did not open the filter popup")
	}
	// Re-clicking reopens (menu-style) — still open, not toggled shut.
	click()
	if tt.filterPopup == nil {
		t.Errorf("second funnel click should reopen a fresh popup, got nil")
	}
	tt.closeFilterPopup()
	if tt.filterPopup != nil {
		t.Errorf("closeFilterPopup should tear down the popup")
	}
}

// TestFilterPopup_ResistsSquash confirms the filter popup self-sizes to
// its natural stacked height: laid out far shorter than it needs, it
// still reports its full height and gives every child its natural
// height. A squashed popup would shrink the operator / value fields, and
// a TextInput shrunk below its natural height overdraws its neighbour —
// the operator/value overlap users saw.
func TestFilterPopup_ResistsSquash(t *testing.T) {
	tt := gridTree([][2]string{{"Ann", "30"}})
	tt.ShowFilter = true
	tt.openFilterPopup(0)
	p := tt.filterPopup
	if p == nil {
		t.Fatal("openFilterPopup did not create the popup")
	}
	natural := p.Measure(render.Constraints{MaxW: filterPopupWidth()})
	p.Layout(render.Rect{X: 0, Y: 0, W: filterPopupWidth(), H: 30})
	if p.Bounds().H != natural.H {
		t.Errorf("popup laid out short should self-size to %d, got %d", natural.H, p.Bounds().H)
	}
	for _, ch := range p.Children() {
		want := ch.Measure(render.Constraints{MaxW: filterPopupWidth()}).H
		if ch.Bounds().H < want {
			t.Errorf("popup child %s was squashed: bounds.H=%d natural=%d", ch.ID(), ch.Bounds().H, want)
		}
	}
}

// TestColumnFilter_Matches exercises each operator against representative
// cell values, including the numeric-vs-non-numeric guard.
func TestColumnFilter_Matches(t *testing.T) {
	cases := []struct {
		op   FilterOp
		val  string
		cell string
		want bool
	}{
		{FilterContains, "pp", "Apple", true},
		{FilterContains, "xz", "Apple", false},
		{FilterEquals, "apple", "Apple", true}, // case-insensitive
		{FilterEquals, "app", "Apple", false},
		{FilterStartsWith, "ap", "Apple", true},
		{FilterStartsWith, "pl", "Apple", false},
		{FilterGreaterThan, "10", "12", true},
		{FilterGreaterThan, "10", "8", false},
		{FilterLessThan, "10", "8", true},
		{FilterGreaterThan, "10", "notnum", false}, // non-numeric cell never matches
		{FilterContains, "", "anything", true},     // empty value matches all
	}
	for _, c := range cases {
		f := ColumnFilter{Op: c.op, Value: c.val}
		if got := f.matches(c.cell); got != c.want {
			t.Errorf("%v %q vs %q: got %v, want %v", c.op, c.val, c.cell, got, c.want)
		}
	}
}
