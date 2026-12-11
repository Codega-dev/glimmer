package inputs

import (
	"image"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"

	"github.com/hajimehoshi/ebiten/v2"
)

func sampleTree() *Tree {
	tt := NewTree("tt")
	kids := map[RowKey][]Row{
		"root": {
			{Key: "a", Label: "a"},
			{Key: "b", Label: "b", HasKids: true},
		},
		"b": {
			{Key: "b1", Label: "b1"},
		},
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "root", Label: "root", HasKids: true}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
		Kids: func(r Row) []Row {
			return kids[r.Key]
		},
	})
	return tt
}

func expandKey(t *testing.T, tt *Tree, key string) {
	t.Helper()
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == RowKey(key) && !n.Expanded {
			tt.ToggleExpand(n)
			return
		}
	}
	t.Fatalf("no collapsed live node for key %q", key)
}

func TestTree_VisibleNodesReflectExpansion(t *testing.T) {
	tt := sampleTree()
	if got := len(tt.VisibleNodes()); got != 1 {
		t.Fatalf("collapsed root: want 1 visible (root only), got %d", got)
	}
	expandKey(t, tt, "root")
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("expanded root: want 3 visible (root + 2 kids), got %d", got)
	}
	expandKey(t, tt, "b")
	if got := len(tt.VisibleNodes()); got != 4 {
		t.Fatalf("expanded both: want 4 visible, got %d", got)
	}
}

func TestTree_CellForCachesPerNode(t *testing.T) {
	tt := sampleTree()
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Action"}})
	calls := 0
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		calls++
		return NewLabel(n.Label+"_c", n.Label)
	}
	expandKey(t, tt, "root")
	node := tt.VisibleNodes()[0]
	first := tt.cellFor(node, 0)
	second := tt.cellFor(node, 0)
	if first != second {
		t.Errorf("cellFor should cache: first=%p second=%p", first, second)
	}
	if calls != 1 {
		t.Errorf("CellFor invoked %d times for one cache slot, want 1", calls)
	}

	otherCol := tt.cellFor(node, 1)
	if otherCol == first {
		t.Errorf("cellFor should not share across columns")
	}
}

func TestTree_CellsPreferredOverCellFor(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Color"}})
	preset := NewLabel("preset", "preset")
	// cellFor reads the node passed in; no tree attach needed to pin the
	// pre-populated vs fallback precedence.
	root := &TreeNode{
		Label: "root",
		Cells: []core.Widget{nil, preset},
	}
	fallbackCalls := 0
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		fallbackCalls++
		return NewLabel("fallback", "fallback")
	}

	got := tt.cellFor(root, 1)
	if got != preset {
		t.Errorf("col 1 (pre-populated): want preset widget, got %p (preset=%p)", got, preset)
	}
	if fallbackCalls != 0 {
		t.Errorf("CellFor invoked %d times for pre-populated cell, want 0", fallbackCalls)
	}

	got = tt.cellFor(root, 0)
	if got == preset {
		t.Errorf("col 0 (nil entry): want CellFor result, got the preset widget")
	}
	if fallbackCalls != 1 {
		t.Errorf("CellFor invoked %d times for nil cell, want 1", fallbackCalls)
	}
}

func TestTree_CellsShortSliceFallsThrough(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}, {Title: "C"}})
	// Detached node: cellFor precedence needs no tree attach.
	root := &TreeNode{
		Label: "root",
		Cells: []core.Widget{NewLabel("only", "only")},
	}
	calls := 0
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		calls++
		return NewLabel("fb", "fb")
	}
	_ = tt.cellFor(root, 1)
	_ = tt.cellFor(root, 2)
	if calls != 2 {
		t.Errorf("CellFor: want 2 calls (cols 1,2), got %d", calls)
	}
}

func TestTree_FixedColumnsAreNeverInflated(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnFixed, Width: 120},
		{Title: "Size", Sizing: ColumnFixed, Width: 80},
		{Title: "Action", Sizing: ColumnFixed, Width: 100},
	})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 480, H: 200})
	widths := tt.columnWidths()
	if widths[0] != 120 || widths[1] != 80 || widths[2] != 100 {
		t.Errorf("pinned widths must survive verbatim: got %v, want [120 80 100]", widths)
	}
}

func TestTree_GrowersFillTheBounds(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "Name"},
		{Title: "Size", Sizing: ColumnFixed, Width: 80},
		{Title: "Action"},
	})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 480, H: 200})
	widths := tt.columnWidths()
	if widths[1] != 80 {
		t.Errorf("fixed column corrupted: got %v", widths)
	}
	if sum := widths[0] + widths[1] + widths[2]; sum != 480 {
		t.Errorf("columns must fill bounds: sum=%d want 480", sum)
	}
}

func TestTree_FlexWeightsTheLeftoverSplit(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnStretch, Flex: 2},
		{Title: "B", Sizing: ColumnStretch, Flex: 1},
	})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	widths := tt.columnWidths()
	if widths[0] != 200 || widths[1] != 100 {
		t.Errorf("flex 2:1 split: got %v, want [200 100]", widths)
	}
}

func TestTree_MaxWidthCapsAGrowerAndRedistributes(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnStretch, MaxWidth: 60},
		{Title: "B", Sizing: ColumnStretch},
	})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	widths := tt.columnWidths()
	if widths[0] != 60 {
		t.Errorf("capped column: got %d, want 60 (%v)", widths[0], widths)
	}
	if widths[0]+widths[1] != 300 {
		t.Errorf("capped column's unclaimed space must redistribute: got %v", widths)
	}
}

func TestTree_ToggleCaretMutatesExpansion(t *testing.T) {
	tt := sampleTree()
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	tt.Refresh()

	var root *TreeNode
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == "root" {
			root = n
		}
	}
	if root == nil {
		t.Fatal("root row not visible")
	}
	caretX := tt.caretXOf(root) + 2
	caretY := tt.headerH() + 4
	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: caretX, Y: caretY},
	})
	if !root.Expanded {
		t.Errorf("expected caret click to expand root")
	}
}

func TestTree_WrapGrowsRowNotClips(t *testing.T) {
	tt := NewTree("wrap")
	tt.SetColumns([]TreeColumn{{Title: "Desc", Sizing: ColumnFixed, Width: 80}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	const long = "The conformance rule raw-color reports a violation on this line and keeps going well past the column width"
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{
			{Key: "long", Label: long},
			{Key: "short", Label: "short"},
		},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 96, H: 400})

	base := tt.RowHeightPx()
	longIdx, shortIdx := -1, -1
	for i, n := range tt.VisibleNodes() {
		switch tt.RowKeyOf(n) {
		case "long":
			longIdx = i
		case "short":
			shortIdx = i
		}
	}
	if longIdx < 0 || shortIdx < 0 {
		t.Fatalf("rows not visible: longIdx=%d shortIdx=%d", longIdx, shortIdx)
	}
	if h := tt.rowHOf(longIdx); h <= base {
		t.Errorf("long text should wrap and grow the row: got %d, want > baseline %d", h, base)
	}
	if h := tt.rowHOf(shortIdx); h != base {
		t.Errorf("short row should stay at the baseline: got %d, want %d", h, base)
	}
}

func TestTree_VisibleRowRange(t *testing.T) {
	tt := NewTree("tt")

	tt.visible = make([]*TreeNode, 100)
	for i := range tt.visible {
		tt.visible[i] = &TreeNode{}
	}
	const bodyTop = 50
	const rowH = 20
	tt.rowYs = make([]int, len(tt.visible)+1)
	for i := range tt.rowYs {
		tt.rowYs[i] = i * rowH
	}
	tt.rowYsWidths = append([]int(nil), tt.columnWidths()...)

	cases := []struct {
		name      string
		clip      image.Rectangle
		wantFirst int
		wantLast  int
	}{
		{"empty clip falls back to full list", image.Rectangle{}, 0, 100},
		{"clip starts above body", image.Rect(0, 0, 200, 200), 0, (200 - bodyTop + rowH - 1) / rowH},
		{"clip past end", image.Rect(0, 5000, 200, 6000), 100, 100},
		{"clip in middle", image.Rect(0, 250, 200, 450), (250 - bodyTop) / rowH, (450 - bodyTop + rowH - 1) / rowH},
		{"clip exactly aligned with row 5", image.Rect(0, bodyTop+5*rowH, 200, bodyTop+8*rowH), 5, 8},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			first, last := tt.visibleRowRange(tc.clip, bodyTop)
			if first != tc.wantFirst || last != tc.wantLast {
				t.Errorf("clip=%v: got [%d, %d), want [%d, %d)", tc.clip, first, last, tc.wantFirst, tc.wantLast)
			}
		})
	}
}

func TestTree_VisibleRowRange_CompactRowsAreNotCulled(t *testing.T) {
	tt := NewTree("tt")
	tt.visible = make([]*TreeNode, 10)
	for i := range tt.visible {
		tt.visible[i] = &TreeNode{}
	}
	pitch := tt.rowH() / 2
	if pitch < 1 {
		pitch = 1
	}
	tt.rowYs = make([]int, len(tt.visible)+1)
	for i := range tt.rowYs {
		tt.rowYs[i] = i * pitch
	}
	tt.rowYsWidths = append([]int(nil), tt.columnWidths()...)

	const bodyTop = 40

	clip := image.Rect(0, bodyTop, 200, bodyTop+10*pitch)
	first, last := tt.visibleRowRange(clip, bodyTop)
	if first != 0 || last != 10 {
		t.Errorf("compact rows: got [%d, %d), want [0, 10) — the tail rows were culled", first, last)
	}
}

func TestTree_DrawCulling(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Width: 0}})
	tt.SuppressHeader = true
	calls := 0
	tt.CellFor = func(*TreeNode, int) core.Widget {
		calls++
		return nil
	}
	items := make([]Row, 10000)
	for i := range items {
		items[i] = Row{Key: RowKey("row" + strconv.Itoa(i)), Label: "x"}
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	img := ebiten.NewImage(200, 200)
	func() {
		defer func() {
			if r := recover(); r != nil {
				if !strings.Contains(toString(r), "command queue") {
					panic(r)
				}
			}
		}()
		tt.Draw(gpu.NewEbitenSurface(img))
	}()

	if calls > 11000 {
		t.Errorf("CellFor called %d times; Draw culling appears broken", calls)
	}
}

func toString(r interface{}) string {
	if s, ok := r.(string); ok {
		return s
	}
	if e, ok := r.(error); ok {
		return e.Error()
	}
	return ""
}

func TestTree_Smoke(t *testing.T) {
	tt := sampleTree()
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		return NewLabel(n.Label, n.Label)
	}
	sz := tt.Measure(render.Constraints{MaxW: 400, MaxH: 400})
	if sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("Measure: want non-zero, got %+v", sz)
	}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	if tt.Bounds().IsEmpty() {
		t.Fatalf("Layout: bounds empty")
	}
}

func flatTree(n int) *Tree {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Width: 0}})
	tt.SuppressHeader = true
	tt.HideRoot = true
	items := make([]Row, 0, n)
	for i := 0; i < n; i++ {
		items = append(items, Row{Key: RowKey("row" + strconv.Itoa(i)), Label: "row"})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: n * tt.rowH()})
	return tt
}

func rowYCenter(tt *Tree, row int) int {
	return tt.bodyTop() + row*tt.rowH() + tt.rowH()/2
}

func TestTree_Selection_SingleReplaces(t *testing.T) {
	tt := flatTree(4)
	tt.Selection = SelectionSingle
	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 10, Y: rowYCenter(tt, 1)},
	})
	if !tt.selected[tt.visible[1]] || len(tt.selected) != 1 {
		t.Fatalf("after click row 1: want only row 1 selected, got %d items", len(tt.selected))
	}
	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 10, Y: rowYCenter(tt, 3)},
	})
	if tt.selected[tt.visible[1]] {
		t.Errorf("row 1 should be deselected after clicking row 3")
	}
	if !tt.selected[tt.visible[3]] || len(tt.selected) != 1 {
		t.Errorf("after click row 3: want only row 3 selected, got %v", tt.selected)
	}
}

func TestTree_Selection_MultiCtrlToggles(t *testing.T) {
	tt := flatTree(5)
	tt.Selection = SelectionMulti
	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 10, Y: rowYCenter(tt, 1)},
	})
	tt.OnMouseDown(&core.MouseEvent{
		Button:    core.MouseButtonLeft,
		Pos:       render.Point{X: 10, Y: rowYCenter(tt, 3)},
		Modifiers: core.ModCtrl,
	})
	if !tt.selected[tt.visible[1]] || !tt.selected[tt.visible[3]] || len(tt.selected) != 2 {
		t.Fatalf("Ctrl+click row 3 after row 1: want {1,3}, got %d items", len(tt.selected))
	}

	tt.OnMouseDown(&core.MouseEvent{
		Button:    core.MouseButtonLeft,
		Pos:       render.Point{X: 10, Y: rowYCenter(tt, 1)},
		Modifiers: core.ModCtrl,
	})
	if tt.selected[tt.visible[1]] {
		t.Errorf("Ctrl+click on selected row should toggle off")
	}
	if !tt.selected[tt.visible[3]] {
		t.Errorf("row 3 should remain selected")
	}
}

func TestTree_Selection_MultiShiftRange(t *testing.T) {
	tt := flatTree(6)
	tt.Selection = SelectionMulti

	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 10, Y: rowYCenter(tt, 1)},
	})

	tt.OnMouseDown(&core.MouseEvent{
		Button:    core.MouseButtonLeft,
		Pos:       render.Point{X: 10, Y: rowYCenter(tt, 4)},
		Modifiers: core.ModShift,
	})
	for i := 1; i <= 4; i++ {
		if !tt.selected[tt.visible[i]] {
			t.Errorf("shift-range: row %d should be selected", i)
		}
	}
	for _, i := range []int{0, 5} {
		if tt.selected[tt.visible[i]] {
			t.Errorf("shift-range: row %d should NOT be selected", i)
		}
	}
}

func TestTree_Selection_NoneIgnoresClicks(t *testing.T) {
	tt := flatTree(3)
	tt.Selection = SelectionNone
	tt.OnMouseDown(&core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 10, Y: rowYCenter(tt, 1)},
	})
	if len(tt.selected) != 0 {
		t.Errorf("SelectionNone: clicks must not select; got %d items", len(tt.selected))
	}
}

func TestTree_Keyboard_ArrowDownArrowUp(t *testing.T) {
	tt := flatTree(4)

	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	if !tt.selected[tt.visible[0]] {
		t.Fatalf("ArrowDown from no selection: want row 0 selected")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	if !tt.selected[tt.visible[1]] || tt.selected[tt.visible[0]] {
		t.Errorf("ArrowDown: want row 1 selected (only)")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if !tt.selected[tt.visible[0]] || tt.selected[tt.visible[1]] {
		t.Errorf("ArrowUp: want row 0 selected (only)")
	}

	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp})
	if !tt.selected[tt.visible[0]] {
		t.Errorf("ArrowUp at row 0 should be a no-op, kept selection")
	}
}

func TestTree_Keyboard_HomeEnd(t *testing.T) {
	tt := flatTree(5)
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnd})
	if !tt.selected[tt.visible[4]] {
		t.Errorf("End: want last row (4) selected")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyHome})
	if !tt.selected[tt.visible[0]] {
		t.Errorf("Home: want first row (0) selected")
	}
}

func TestTree_Keyboard_ArrowRightExpandsCollapsed(t *testing.T) {
	tt := sampleTree()
	tt.SetColumns([]TreeColumn{{Width: 0}})
	tt.SuppressHeader = true
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	var root *TreeNode
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == "root" {
			root = n
		}
	}
	if root == nil {
		t.Fatal("root row not visible")
	}
	if root.Expanded {
		t.Fatalf("precondition: root should start collapsed")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowRight})
	if !root.Expanded {
		t.Errorf("ArrowRight on collapsed parent: want expanded")
	}
}

func TestTree_Keyboard_ArrowLeftCollapsesExpanded(t *testing.T) {
	tt := sampleTree()
	tt.SetColumns([]TreeColumn{{Width: 0}})
	tt.SuppressHeader = true
	expandKey(t, tt, "root")
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowLeft})
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == "root" && n.Expanded {
			t.Errorf("ArrowLeft on expanded parent: want collapsed")
		}
	}
}

func TestTree_Keyboard_EnterFiresActivate(t *testing.T) {
	tt := flatTree(3)
	var got *TreeNode
	tt.SubscribeActivated(func(ev RowActivated) { got = ev.Node })
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowDown})
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	if got != tt.visible[0] {
		t.Errorf("Enter: want Activated(row 0), got %v", got)
	}
}

func TestTree_LoaderPopulatesUnloadedChildren(t *testing.T) {
	tt := NewTree("tt")
	calls := 0
	leaf := &TreeNode{Label: "lazy", HasUnloadedChildren: true}
	root := &TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{leaf}}
	tt.Loader = func(n *TreeNode) ([]*TreeNode, error) {
		calls++
		return []*TreeNode{{Label: "loaded-1"}, {Label: "loaded-2"}}, nil
	}
	// the Loader hook is static-engine surface;
	// lazy source paging covers this in source mode (tree_source_test.go).
	tt.SetRoot(root)

	tt.ToggleExpand(leaf)
	if calls != 1 {
		t.Fatalf("Loader call count: want 1, got %d", calls)
	}
	if leaf.HasUnloadedChildren {
		t.Errorf("HasUnloadedChildren should clear after successful load")
	}
	if len(leaf.Children) != 2 {
		t.Errorf("loaded children: want 2, got %d", len(leaf.Children))
	}

	tt.ToggleExpand(leaf)
	tt.ToggleExpand(leaf)
	if calls != 1 {
		t.Errorf("Loader should fire only on first expand; got %d calls", calls)
	}
}

func TestTable_HideRootAndNoCaret(t *testing.T) {
	tw := NewTable("tw")
	twSrc := &SliceSource[Row]{Items: []Row{Row{Key: "r1", Label: "r1"}, Row{Key: "r2", Label: "r2"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tw.SetSource(twSrc)
	if got := len(tw.VisibleNodes()); got != 2 {
		t.Errorf("HideRoot=true: visible should be 2 rows, got %d", got)
	}
	if !tw.SuppressHierarchy {
		t.Errorf("Table must SuppressHierarchy")
	}
	if !tw.HideRoot {
		t.Errorf("Table must HideRoot")
	}
}

func TestList_ConfigDefaults(t *testing.T) {
	l := NewList("l")
	if len(l.Columns()) != 1 {
		t.Errorf("List: want 1 column, got %d", len(l.Columns()))
	}
	if !l.SuppressHeader {
		t.Errorf("List: want SuppressHeader=true")
	}
	if !l.SuppressHierarchy {
		t.Errorf("List: want SuppressHierarchy=true")
	}
	if !l.HideRoot {
		t.Errorf("List: want HideRoot=true")
	}
	if l.headerH() != 0 {
		t.Errorf("List: headerH() should be 0 with SuppressHeader; got %d", l.headerH())
	}
}

func TestList_AppendRowAndSetCellFor(t *testing.T) {
	l := NewList("l")
	var built []string
	l.SetCellFor(func(n *TreeNode) core.Widget {
		built = append(built, n.Label)
		return NewLabel(n.Label, n.Label)
	})
	lSrc := &SliceSource[Row]{Items: []Row{Row{Key: "alpha", Label: "alpha"}, Row{Key: "bravo", Label: "bravo"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	l.SetSource(lSrc)
	if got := len(l.VisibleNodes()); got != 2 {
		t.Fatalf("want 2 visible rows, got %d", got)
	}

	_ = l.cellFor(l.visible[0], 0)
	_ = l.cellFor(l.visible[1], 0)
	if len(built) != 2 || built[0] != "alpha" || built[1] != "bravo" {
		t.Errorf("SetCellFor build order: got %v", built)
	}
}
