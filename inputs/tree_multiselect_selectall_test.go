package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// gatedSource is a manual DataSource: Page calls park until answerAll
// serves them, so tests can hold a level load in flight.
type gatedPageReq struct {
	offset, limit int
	done          func(Page, error)
}

type gatedSource struct {
	rows    []Row
	pending []gatedPageReq
	changes core.Publisher[Change]
}

func (s *gatedSource) Columns() []TreeColumn            { return nil }
func (s *gatedSource) Changes() *core.Publisher[Change] { return &s.changes }
func (s *gatedSource) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	if parent != "" {
		done(Page{Total: 0}, nil)
		return
	}
	s.pending = append(s.pending, gatedPageReq{offset: offset, limit: limit, done: done})
}

func (s *gatedSource) answerAll() {
	reqs := s.pending
	s.pending = nil
	for _, r := range reqs {
		end := len(s.rows)
		if r.limit > 0 && r.offset+r.limit < end {
			end = r.offset + r.limit
		}
		start := r.offset
		if start > len(s.rows) {
			start = len(s.rows)
		}
		r.done(Page{Items: append([]Row(nil), s.rows[start:end]...), Total: len(s.rows)}, nil)
	}
}

func gatedRows(prefix string, n int) []Row {
	rows := make([]Row, n)
	for i := range rows {
		rows[i] = Row{Key: RowKey(prefix + string(rune('a'+i))), Label: prefix + string(rune('a'+i))}
	}
	return rows
}

func checkboxTree(t *testing.T) (*Tree, map[string]*TreeNode) {
	t.Helper()
	tt, rows := multiKindTree(t)
	tt.SelectionStyle = SelectionCheckbox
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	return tt, rows
}

// TestHeaderSelectAll_TriState pins the header box states: unchecked on an
// empty selection, indeterminate on a partial one, checked when every
// selectable listed row is selected.
func TestHeaderSelectAll_TriState(t *testing.T) {
	gridTheme(t)
	tt, rows := checkboxTree(t)
	cb := tt.headerSelectAllFor()
	tt.syncHeaderSelectAll()
	if cb.Selected[0] || cb.Indeterminate[0] {
		t.Fatal("empty selection: header box must be unchecked")
	}
	if tt.headerAllSelected() {
		t.Fatal("empty selection: headerAllSelected must be false")
	}
	tt.Select(rows["a"])
	tt.syncHeaderSelectAll()
	if cb.Selected[0] || !cb.Indeterminate[0] {
		t.Fatal("partial selection: header box must be indeterminate")
	}
	if tt.headerAllSelected() {
		t.Fatal("partial selection: headerAllSelected must be false")
	}
	tt.selectAllRows()
	tt.syncHeaderSelectAll()
	if !cb.Selected[0] || cb.Indeterminate[0] {
		t.Fatal("full selection: header box must be checked")
	}
	if !tt.headerAllSelected() {
		t.Fatal("full selection: headerAllSelected must be true")
	}
}

// clickHeaderBox drives a real dispatcher click at the header box centre,
// exercising Children exposure, hit-testing and the Changed handler.
func clickHeaderBox(t *testing.T, tt *Tree) {
	t.Helper()
	tt.Layout(tt.Bounds())
	if tt.Bounds().IsEmpty() {
		t.Fatal("tree has no bounds to click in")
	}
	cb := tt.headerSelectAllFor()
	b := cb.Bounds()
	if b.IsEmpty() {
		t.Fatal("header box has no bounds")
	}
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)
	d.SimulateClick(tt, core.MouseButtonLeft,
		render.ScreenPoint{X: b.X + b.W/2, Y: b.Y + b.H/2},
		core.Modifiers(0), time.Now())
}

// headerBoxInChildren reports whether Children exposes the header box.
func headerBoxInChildren(tt *Tree) bool {
	for _, w := range tt.Children() {
		if w == core.Widget(tt.headerSelBox) && tt.headerSelBox != nil {
			return true
		}
	}
	return false
}

// TestHeaderSelectAll_ClickSelectsAllUnlessAllSelected: a header-box click
// selects every listed selectable row; a second click clears.
func TestHeaderSelectAll_ClickSelectsAllUnlessAllSelected(t *testing.T) {
	gridTheme(t)
	tt, _ := checkboxTree(t)
	if !headerBoxInChildren(tt) {
		t.Fatal("header box must be exposed through Children")
	}
	clickHeaderBox(t, tt)
	if got, want := tt.SelectionCount(), 3; got != want {
		t.Fatalf("after first click: SelectionCount = %d, want %d (a, e, f)", got, want)
	}
	if !tt.headerAllSelected() {
		t.Fatal("after first click: headerAllSelected must be true")
	}
	clickHeaderBox(t, tt)
	if got := tt.SelectionCount(); got != 0 {
		t.Fatalf("after second click: SelectionCount = %d, want 0 (cleared)", got)
	}
	if tt.headerAllSelected() {
		t.Fatal("after clear: headerAllSelected must be false")
	}
}

// TestHeaderSelectAll_PagedSourceSelectsEveryRow: with a paged SliceSource
// holding far more rows than one page, select-all loads the complete level
// first and selects every row — not just the loaded first page.
func TestHeaderSelectAll_PagedSourceSelectsEveryRow(t *testing.T) {
	gridTheme(t)
	const n = 150
	items := make([]Row, n)
	for i := range items {
		items[i] = Row{Key: RowKey("r"), Label: "r"}
		items[i].Key = RowKey(string(rune('a'+i%26)) + string(rune('0'+i/26%10)) + string(rune('0'+i/260)))
		items[i].Label = string(items[i].Key)
	}
	src := &SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	}
	tt := NewTree("paged")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	tt.SelectionStyle = SelectionCheckbox
	tt.PageLimit = 20
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	loaded := 0
	for _, vis := range tt.VisibleNodes() {
		if !tt.isSourceSentinel(vis) {
			loaded++
		}
	}
	if loaded >= n {
		t.Fatalf("fixture must start partially loaded, got %d of %d", loaded, n)
	}
	clickHeaderBox(t, tt)
	if got := tt.SelectionCount(); got != n {
		t.Fatalf("select-all over a paged source: SelectionCount = %d, want %d (every row)", got, n)
	}
	if got := len(tt.SelectedNodes()); got != n {
		t.Fatalf("select-all over a paged source: %d visible selected, want %d", got, n)
	}
	for _, vis := range tt.SelectedNodes() {
		if tt.isSourceSentinel(vis) {
			t.Fatal("select-all must never select a loading sentinel")
		}
	}
	if !tt.headerAllSelected() {
		t.Fatal("select-all over a paged source: headerAllSelected must be true")
	}
}

// TestHeaderSelectAll_PendingLoadChangesNothing: while a source level is
// still loading, a select-all changes nothing (no partial first-page
// selection) and leaves the header box enabled; the selection applies once
// the level completes.
func TestHeaderSelectAll_PendingLoadChangesNothing(t *testing.T) {
	gridTheme(t)
	src := &gatedSource{rows: gatedRows("g", 5)}
	tt := NewTree("gated")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	tt.SelectionStyle = SelectionCheckbox
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	if len(src.pending) == 0 {
		t.Fatal("gated source must hold the first page in flight")
	}
	cb := tt.headerSelectAllFor()
	if !cb.Enabled {
		t.Fatal("header box must stay enabled while a select-all load is in flight")
	}
	clickHeaderBox(t, tt)
	if !tt.selectAllPending {
		t.Fatal("select-all with an incomplete level must park as pending")
	}
	if got := tt.SelectionCount(); got != 0 {
		t.Fatalf("pending select-all changed the selection: %d rows selected", got)
	}
	tt.syncHeaderSelectAll()
	if cb.Selected[0] || cb.Indeterminate[0] {
		t.Fatal("pending select-all must leave the header box unchecked")
	}
	if !cb.Enabled {
		t.Fatal("pending select-all must not disable the header box")
	}
	// Serve every parked page until the level completes.
	for i := 0; i < 10 && tt.selectAllPending; i++ {
		src.answerAll()
	}
	if tt.selectAllPending {
		t.Fatal("pending select-all never applied after the level completed")
	}
	if got := tt.SelectionCount(); got != 5 {
		t.Fatalf("applied select-all: SelectionCount = %d, want 5", got)
	}
	if !cb.Enabled {
		t.Fatal("header box must stay enabled after the load completes")
	}
}

// TestHeaderSelectAll_HiddenUnlessCheckboxMultiHeader: the box shows only
// for SelectionCheckbox + Multi with a visible header.
func TestHeaderSelectAll_HiddenUnlessCheckboxMultiHeader(t *testing.T) {
	gridTheme(t)
	t.Run("single", func(t *testing.T) {
		tt, _ := checkboxTree(t)
		tt.Selection = SelectionSingle
		tt.Layout(tt.Bounds())
		if tt.headerSelectAllVisible() {
			t.Fatal("Single: header box must be hidden")
		}
		if headerBoxInChildren(tt) {
			t.Fatal("Single: header box must not be exposed through Children")
		}
	})
	t.Run("fill style", func(t *testing.T) {
		tt, _ := checkboxTree(t)
		tt.SelectionStyle = SelectionFill
		tt.Layout(tt.Bounds())
		if tt.headerSelectAllVisible() {
			t.Fatal("Fill style: header box must be hidden")
		}
		if headerBoxInChildren(tt) {
			t.Fatal("Fill style: header box must not be exposed through Children")
		}
	})
	t.Run("suppressed header", func(t *testing.T) {
		tt, _ := checkboxTree(t)
		tt.SuppressHeader = true
		tt.Layout(tt.Bounds())
		if tt.headerSelectAllVisible() {
			t.Fatal("suppressed header: header box must be hidden")
		}
		if headerBoxInChildren(tt) {
			t.Fatal("suppressed header: header box must not be exposed through Children")
		}
	})
	t.Run("shown", func(t *testing.T) {
		tt, _ := checkboxTree(t)
		if !tt.headerSelectAllVisible() {
			t.Fatal("Checkbox+Multi+header: header box must show")
		}
		if !headerBoxInChildren(tt) {
			t.Fatal("Checkbox+Multi+header: header box must be exposed through Children")
		}
	})
}

// TestHeaderSelectAll_HeaderClickDoesNotSort: a press on the header box
// must not also toggle the column sort.
func TestHeaderSelectAll_HeaderClickDoesNotSort(t *testing.T) {
	gridTheme(t)
	tt, _ := checkboxTree(t)
	cols := tt.Columns()
	cols[0].Sortable = true
	tt.SetColumns(cols)
	tt.ShowSort = true
	tt.Layout(tt.Bounds())
	clickHeaderBox(t, tt)
	if tt.SortColumn != -1 {
		t.Fatalf("header-box click toggled sort to column %d; the box must consume its press", tt.SortColumn)
	}
	if got := tt.SelectionCount(); got != 3 {
		t.Fatalf("header-box click: SelectionCount = %d, want 3", got)
	}
}

// TestHeaderSelectAll_AlignedWithRowBoxes: the header box sits at the same
// x as the row checkboxes below it.
func TestHeaderSelectAll_AlignedWithRowBoxes(t *testing.T) {
	gridTheme(t)
	tt, _ := checkboxTree(t)
	hb := tt.headerSelectAllFor().Bounds()
	for _, n := range tt.VisibleNodes() {
		rb := tt.selectionCheckboxFor(n).Bounds()
		if hb.X != rb.X {
			t.Fatalf("header box x = %d, row box x = %d: must align", hb.X, rb.X)
		}
	}
	// And the column-0 title must start past the box, not under it.
	if got, want := tt.headerTitleStart(0, 0), hb.Right(); got < want {
		t.Fatalf("column-0 title starts at %d, inside the header box ending at %d", got, want)
	}
}
