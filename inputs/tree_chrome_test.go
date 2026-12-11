package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
)

func barTree(t *testing.T) (*Tree, *FilterBar) {
	t.Helper()
	tt := NewTree("b")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "State"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowFilter = true
	items := make([]Row, 0, 4)
	for i := 0; i < 4; i++ {
		items = append(items, Row{
			Key:   RowKey("row" + strconv.Itoa(i)),
			Label: "row" + strconv.Itoa(i),
			Texts: []string{"row" + strconv.Itoa(i), "open"},
		})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	return tt, tt.ensureFilterBar()
}

func TestFilterBar_PanelOpensAndReplacesItself(t *testing.T) {
	gridTheme(t)
	_, bar := barTree(t)

	bar.openPanel(-1, bar.addBtn)
	first := bar.pop
	if first == nil {
		t.Fatal(`"Add filter" opened no panel`)
	}

	bar.openPanel(0, bar.addBtn)
	if bar.pop == nil {
		t.Fatal("re-opening the panel left none open")
	}
	if bar.pop == first {
		t.Error("re-opening reused the previous popover instead of building a fresh editor")
	}

	bar.closePanel()
	if bar.pop != nil {
		t.Error("closePanel left the popover attached")
	}
	bar.closePanel()
}

func TestFilterBar_PanelDeclinesWithoutTargetOrAnchor(t *testing.T) {
	gridTheme(t)
	_, bar := barTree(t)

	bar.openPanel(0, nil)
	if bar.pop != nil {
		t.Error("openPanel built a panel with no anchor to attach it to")
	}

	orphan := NewFilterBar("orphan", nil)
	orphan.openPanel(0, orphan.addBtn)
	if orphan.pop != nil {
		t.Error("openPanel built a panel with no filter target to edit")
	}
}

func TestFilterBar_CloseUnsubscribesAndDismisses(t *testing.T) {
	gridTheme(t)
	tt, bar := barTree(t)
	bar.openPanel(0, bar.addBtn)

	bar.Close()
	if bar.pop != nil {
		t.Error("Close left the editor panel open")
	}
	if bar.unsub != nil {
		t.Error("Close left the target subscription in place")
	}

	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "row1"})
	bar.Close()
}

func TestRowReorder_HandleRectOnlyExistsWhenReorderable(t *testing.T) {
	gridTheme(t)
	tt := NewTree("rr")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	root := &TreeNode{Expanded: true}
	for i := 0; i < 3; i++ {
		root.Children = append(root.Children, &TreeNode{Label: "row" + strconv.Itoa(i)})
	}
	// the reorder handle only exists when rows are
	// reorderable, and sourced rows need a MoveSource for that; this chrome
	// test covers the static reorder path.
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 5, Y: 7, W: 200, H: 200})

	if got := tt.rowHandleRect(0); !got.IsEmpty() {
		t.Errorf("a non-reorderable tree reserved a handle gutter: %v", got)
	}

	tt.RowReorder = RowReorderFlat
	tt.Layout(tt.Bounds())

	r := tt.rowHandleRect(0)
	if r.IsEmpty() {
		t.Fatal("a reorderable tree has no row handle")
	}
	if r.X != tt.Bounds().X {
		t.Errorf("handle X = %d, want the tree's left edge %d", r.X, tt.Bounds().X)
	}
	if r.H != tt.rowHOf(0) {
		t.Errorf("handle height = %d, want the row's height %d", r.H, tt.rowHOf(0))
	}

	if second := tt.rowHandleRect(1); second.Y <= r.Y {
		t.Errorf("row 1's handle at Y=%d is not below row 0's at Y=%d", second.Y, r.Y)
	}
	for _, bad := range []int{-1, 99} {
		if got := tt.rowHandleRect(bad); !got.IsEmpty() {
			t.Errorf("rowHandleRect(%d) returned %v, want an empty rect", bad, got)
		}
	}
}

func TestDnD_DelegateIsInstallable(t *testing.T) {
	gridTheme(t)
	tt := NewTree("dnd")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "a", Label: "a"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	if tt.dndDelegate != nil {
		t.Fatal("a fresh tree should have no DnD delegate")
	}
	d := &recordingDnD{}
	tt.SetDnDDelegate(d)
	if tt.dndDelegate != TreeDnDDelegate(d) {
		t.Error("SetDnDDelegate did not install the delegate")
	}
	tt.SetDnDDelegate(nil)
	if tt.dndDelegate != nil {
		t.Error("SetDnDDelegate(nil) did not clear the delegate")
	}
}

type recordingDnD struct{ drops int }

func (r *recordingDnD) StartDrag(render.Point) *dnd.Payload { return nil }
func (r *recordingDnD) AcceptedTypes() []string             { return []string{TreeRowPayloadType} }
func (r *recordingDnD) OnDragEnter(*core.DragEvent)         {}
func (r *recordingDnD) OnDragOver(*core.DragEvent)          {}
func (r *recordingDnD) OnDragLeave(*core.DragEvent)         {}
func (r *recordingDnD) OnDrop(*core.DropEvent) bool         { r.drops++; return true }

type nestedRows struct {
	changes  core.Publisher[data.Change[Row]]
	kidCalls int
}

func (s *nestedRows) Page(parent data.Key, offset, limit int, done func(data.Page[Row], error)) {
	if parent == "" {
		var items []Row
		for i := 0; i < 3; i++ {
			items = append(items, Row{
				Key:     data.Key("p" + strconv.Itoa(i)),
				Label:   "parent" + strconv.Itoa(i),
				HasKids: true,
				Record:  map[string]any{"name": "parent" + strconv.Itoa(i)},
			})
		}
		done(data.Page[Row]{Items: items, Total: 3}, nil)
		return
	}
	s.kidCalls++
	var kids []Row
	for i := 0; i < 2; i++ {
		kids = append(kids, Row{
			Key:    data.Key(string(parent) + "-c" + strconv.Itoa(i)),
			Label:  string(parent) + "-child" + strconv.Itoa(i),
			Record: map[string]any{"name": "child"},
		})
	}
	done(data.Page[Row]{Items: kids, Total: 2}, nil)
}

func (s *nestedRows) Changes() *core.Publisher[data.Change[Row]] { return &s.changes }
func (s *nestedRows) Columns() []TreeColumn {
	return []TreeColumn{{Title: "Name", Field: "name"}}
}

func TestSource_ExpandFetchesAndCollapseReleases(t *testing.T) {
	gridTheme(t)
	tt := NewTree("nest")
	tt.HideRoot = true
	src := &nestedRows{}
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})

	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("root level shows %d rows, want 3 parents", got)
	}
	parent := tt.VisibleNodes()[0]
	if !tt.hasCaret(parent) {
		t.Fatal("a parent advertising children should render a caret")
	}

	tt.toggleExpand(parent)
	tt.Layout(tt.Bounds())
	expanded := len(tt.VisibleNodes())
	if expanded <= 3 {
		t.Fatalf("expanding a parent left %d rows; its children were never spliced in", expanded)
	}
	if src.kidCalls == 0 {
		t.Error("expanding never asked the source for the parent's children")
	}

	tt.toggleExpand(parent)
	tt.Layout(tt.Bounds())
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Errorf("collapsing left %d rows, want back to the 3 parents", got)
	}
}
