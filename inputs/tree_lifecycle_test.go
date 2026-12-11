package inputs

import (
	"math/rand"
	"runtime/debug"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"

	"github.com/hajimehoshi/ebiten/v2"
)

func delTree(t *testing.T, n int) (*Tree, []*TreeNode) {
	t.Helper()
	tt := NewTree("d")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.Deletable = true
	root := &TreeNode{Label: "root", Expanded: true}
	var kids []*TreeNode
	for i := 0; i < n; i++ {
		k := &TreeNode{Label: "row" + strconv.Itoa(i)}
		root.Children = append(root.Children, k)
		kids = append(kids, k)
	}
	// deleteSelected/DeleteNode detach from the
	// static graph here (sourced rows leave via OnDelete + ChangeRemove);
	// the delete/detach contracts pin here until the engine goes.
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	return tt, kids
}

func TestLifecycle_DeleteSelectedRemovesOnlyTheSelection(t *testing.T) {
	gridTheme(t)
	tt, kids := delTree(t, 5)
	tt.Selection = SelectionMulti
	tt.Select(kids[1])
	tt.Select(kids[3])

	tt.deleteSelected()
	tt.Layout(tt.Bounds())

	var got []string
	for _, n := range tt.VisibleNodes() {
		got = append(got, n.Label)
	}
	want := []string{"row0", "row2", "row4"}
	if len(got) != len(want) {
		t.Fatalf("after deleting 2 of 5 rows the tree shows %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("rows after delete = %v, want %v", got, want)
		}
	}

	for _, n := range tt.SelectedNodes() {
		if n == kids[1] || n == kids[3] {
			t.Errorf("deleted row %q is still selected", n.Label)
		}
		if tt.indexOf(n) < 0 {
			t.Errorf("selection holds %q, which is not a visible row", n.Label)
		}
	}
}

func TestLifecycle_NoDeleteRowSurvivesDeleteSelected(t *testing.T) {
	gridTheme(t)
	tt, kids := delTree(t, 3)
	tt.Selection = SelectionMulti
	kids[1].NoDelete = true
	for _, k := range kids {
		tt.Select(k)
	}

	tt.deleteSelected()
	tt.Layout(tt.Bounds())

	found := false
	for _, n := range tt.VisibleNodes() {
		if n == kids[1] {
			found = true
		}
	}
	if !found {
		t.Error("a NoDelete row was removed by deleteSelected")
	}
}

func TestLifecycle_DeleteErrorIsPublished(t *testing.T) {
	gridTheme(t)
	tt, _ := delTree(t, 2)

	var got []string
	unsub := tt.SubscribeDeleteError(func(msg string) { got = append(got, msg) })

	const boom = "row is referenced elsewhere"
	tt.NotifyDeleteError(boom)
	if len(got) != 1 || got[0] != boom {
		t.Fatalf("delete error subscribers saw %v, want [%q]", got, boom)
	}

	unsub()
	tt.NotifyDeleteError(boom)
	if len(got) != 1 {
		t.Errorf("an unsubscribed handler still received %d errors", len(got)-1)
	}
}

func TestLifecycle_CreateRoutesThroughTheMutator(t *testing.T) {
	gridTheme(t)
	t.Run("with a handler", func(t *testing.T) {
		tt, _ := delTree(t, 2)
		inserted := 0
		tt.SubscribeCreate(func() {
			inserted++
			tt.Root().Children = append(tt.Root().Children, &TreeNode{Label: "created"})
			tt.Refresh()
		})
		tt.Create()
		if inserted != 1 {
			t.Fatalf("Create routed to OnCreate %d times, want 1", inserted)
		}
		if got := len(tt.VisibleNodes()); got != 3 {
			t.Errorf("after Create the tree shows %d rows, want 3", got)
		}
	})
	t.Run("with no handler", func(t *testing.T) {
		tt, _ := delTree(t, 2)
		tt.Create()
		if got := len(tt.VisibleNodes()); got != 2 {
			t.Errorf("Create with no handler changed the row count to %d", got)
		}
	})
}

func TestHelpers_RowIndexByLabel(t *testing.T) {
	gridTheme(t)
	tt := NewTree("t")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "row0", Label: "row0"},
		{Key: "row1", Label: "row1"},
		{Key: "row2", Label: "row2"},
		{Key: "row1b", Label: "row1"},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})

	if got := tt.RowIndexByLabel("row1"); got != 1 {
		t.Errorf("RowIndexByLabel(row1) = %d, want the first match (1)", got)
	}
	if got := tt.RowIndexByLabel("nope"); got != -1 {
		t.Errorf("RowIndexByLabel(miss) = %d, want -1", got)
	}
	if got := tt.RowIndexByLabel(""); got != -1 {
		t.Errorf("RowIndexByLabel(empty) = %d, want -1", got)
	}
}

func TestHelpers_ColumnLeftClampsAndAccumulates(t *testing.T) {
	gridTheme(t)
	tt := NewTree("c")
	tt.SetColumns([]TreeColumn{
		{Title: "a", Width: 50, Sizing: ColumnFixed},
		{Title: "b", Width: 30, Sizing: ColumnFixed},
		{Title: "c", Width: 20, Sizing: ColumnFixed},
	})
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "r", Label: "r"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)
	tt.Layout(render.Rect{X: 10, Y: 0, W: 100, H: 100})

	origin := tt.columnLeft(0)
	if origin != tt.columnsOriginX() {
		t.Errorf("columnLeft(0) = %d, want the grid origin %d", origin, tt.columnsOriginX())
	}
	if got, want := tt.columnLeft(-5), origin; got != want {
		t.Errorf("columnLeft(-5) = %d, want it clamped to the left edge %d", got, want)
	}
	past := tt.columnLeft(99)
	if past != origin+tt.TotalColumnsWidth() {
		t.Errorf("columnLeft(past the end) = %d, want the right edge %d", past, origin+tt.TotalColumnsWidth())
	}
	if a, b := tt.columnLeft(1), tt.columnLeft(2); !(origin < a && a < b) {
		t.Errorf("columnLeft is not increasing across columns: %d, %d, %d", origin, a, b)
	}
}

func TestHelpers_ParentIndexOf(t *testing.T) {
	gridTheme(t)
	tt := NewTree("p")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	kids := map[RowKey][]Row{
		"root":   {{Key: "parent", Label: "parent", HasKids: true}},
		"parent": {{Key: "child", Label: "child"}},
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "root", Label: "root", HasKids: true}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
		Kids:  func(r Row) []Row { return kids[r.Key] },
	})
	expandKey(t, tt, "root")
	expandKey(t, tt, "parent")
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})

	child := selNode(t, tt, "child")
	parent := selNode(t, tt, "parent")
	childRow := tt.indexOf(child)
	if got, want := tt.parentIndexOf(childRow), tt.indexOf(parent); got != want {
		t.Errorf("parentIndexOf(child row %d) = %d, want the parent's row %d", childRow, got, want)
	}
	if got := tt.parentIndexOf(-1); got != -1 {
		t.Errorf("parentIndexOf(-1) = %d, want -1", got)
	}
	if got := tt.parentIndexOf(999); got != -1 {
		t.Errorf("parentIndexOf(out of range) = %d, want -1", got)
	}
}

func TestHelpers_CellTypeOptionsGateTheMenuEntry(t *testing.T) {
	gridTheme(t)
	tt := NewTree("m")
	tt.SetColumns([]TreeColumn{{Title: "a"}})
	tt.ShowColumnType = true
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "r", Label: "r"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	if tt.hasCellTypeOptions() {
		t.Error("a tree with no ColumnTypeOptions should report none")
	}
	for _, it := range tt.buildColumnMenuItems(0) {
		if it.Label == "Cell type…" {
			t.Error(`"Cell type…" offered with no options behind it`)
		}
	}

	tt.SetColumnTypeOptions([]string{"Text", "Dropdown"})
	if !tt.hasCellTypeOptions() {
		t.Fatal("options were set but hasCellTypeOptions still reports none")
	}
	found := false
	for _, it := range tt.buildColumnMenuItems(0) {
		if it.Label == "Cell type…" {
			found = true
		}
	}
	if !found {
		t.Error(`"Cell type…" missing once options exist`)
	}
}

func TestHelpers_BeginCursorEditIsIdempotent(t *testing.T) {
	gridTheme(t)
	tt := cursorGrid(t, 2, 2)
	tt.beginCursorEdit()
	tt.SetCellCursor(0, 0)
	tt.beginCursorEdit()
	lbl := tt.cursorCell()
	if lbl == nil || !lbl.IsEditing() {
		t.Fatal("beginCursorEdit did not enter edit mode")
	}
	tt.beginCursorEdit()
	if !lbl.IsEditing() {
		t.Error("a second beginCursorEdit left the cell out of edit mode")
	}
}

type stubRows struct {
	n       int
	changes core.Publisher[data.Change[Row]]
	pages   int
}

func (s *stubRows) Page(parent data.Key, offset, limit int, done func(data.Page[Row], error)) {
	s.pages++
	if parent != "" {
		done(data.Page[Row]{}, nil)
		return
	}
	var items []Row
	for i := offset; i < offset+limit && i < s.n; i++ {
		items = append(items, Row{
			Key:    data.Key("k" + strconv.Itoa(i)),
			Label:  "row" + strconv.Itoa(i),
			Record: map[string]any{"name": "row" + strconv.Itoa(i)},
		})
	}
	done(data.Page[Row]{Items: items, Total: s.n}, nil)
}

func (s *stubRows) Changes() *core.Publisher[data.Change[Row]] { return &s.changes }

func (s *stubRows) Columns() []TreeColumn { return []TreeColumn{{Title: "Name", Field: "name"}} }

func TestSource_PlaceholdersAreNeverSelectable(t *testing.T) {
	gridTheme(t)
	tt := NewTree("src")
	tt.SetColumns([]TreeColumn{{Title: "Name", Field: "name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.PageLimit = 5
	tt.SetSource(&stubRows{n: 40})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 120})

	if got := len(tt.VisibleNodes()); got != 40 {
		t.Fatalf("a source reporting Total=40 produced %d visible rows", got)
	}
	for _, n := range tt.VisibleNodes() {
		tt.Select(n)
	}
	for _, n := range tt.SelectedNodes() {
		if n.IsPlaceholder {
			t.Error("a skeleton placeholder row was allowed into the selection")
		}
	}
}

func TestSource_ReloadRebuildsWithoutStrandingState(t *testing.T) {
	gridTheme(t)
	tt := NewTree("src")
	tt.SetColumns([]TreeColumn{{Title: "Name", Field: "name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.GridEdit = true
	tt.PageLimit = 5
	src := &stubRows{n: 12}
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	tt.SetCellCursor(9, 0)

	tt.SubscribeReload(func() {
		tt.SetSource(src)
	})
	src.n = 3
	tt.Reload()
	tt.Layout(tt.Bounds())

	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("after a reload to 3 rows the tree shows %d", got)
	}
	if r, _ := tt.cursorRow, tt.cursorCol; r >= len(tt.VisibleNodes()) {
		t.Errorf("the cell cursor still points at row %d of %d after the reload", r, len(tt.VisibleNodes()))
	}
	for _, n := range tt.SelectedNodes() {
		if tt.indexOf(n) < 0 {
			t.Error("the selection survived a reload holding a row that is gone")
		}
	}
}

func TestDraw_SurvivesEveryConfiguration(t *testing.T) {
	gridTheme(t)
	img := ebiten.NewImage(700, 400)
	surface := gpu.NewEbitenSurface(img)
	rng := rand.New(rand.NewSource(0xD4A))
	n := 150
	if testing.Short() {
		n = 20
	}

	for i := 0; i < n; i++ {
		cfg := randomTreeConfig(rng)
		cfg.W, cfg.H = 640, 380
		tt := buildConfiguredTree(cfg)
		layoutConfigured(tt, cfg)

		if vis := tt.VisibleNodes(); len(vis) > 0 {
			tt.Select(vis[rng.Intn(len(vis))])
			tt.hot = vis[rng.Intn(len(vis))]
			if rng.Intn(2) == 0 {
				tt.setDropGap(rng.Intn(len(vis)+1), 20, "drop here")
			}
		}
		if rng.Intn(3) == 0 {
			tt.SortColumn, tt.SortDir = rng.Intn(cfg.Cols), SortAsc
		}
		if rng.Intn(3) == 0 && cfg.Cols > 0 {
			tt.SetColumnFilter(rng.Intn(cfg.Cols), ColumnFilter{Op: FilterContains, Value: "row"})
		}
		tt.Layout(tt.Bounds())

		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("Draw panicked: %v [%s]\n%s", r, cfg, debug.Stack())
				}
			}()
			tt.Draw(surface)
			tt.DrawOverlay(surface)
		}()
	}
}
