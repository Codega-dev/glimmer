package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// rowAccessTree builds one Tree with an editable text column and a
// dropdown (Choice) column over three rows: one with no access set,
// one whose field access is read, and one whose field access is
// hidden.
func rowAccessTree(t *testing.T) (*Tree, *recordingMutator, []*TreeNode) {
	t.Helper()
	gridTheme(t)
	rec := &recordingMutator{}
	tt := NewTree("rowacc")
	tt.Mutator = rec
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Field: "name", Editor: CellEditor{Kind: EditText}},
		{Title: "State", Field: "state", Editor: CellEditor{Kind: EditChoice, Options: []string{"open", "done"}}},
	})
	write := &TreeNode{Label: "write", Texts: []string{"write", "open"}, Record: map[string]any{"name": "write", "state": "open"}}
	read := &TreeNode{Label: "read", Texts: []string{"read", "open"}, Record: map[string]any{"name": "read", "state": "open"},
		FieldAccess: map[string]core.Access{"name": core.AccessRead, "state": core.AccessRead}}
	hidden := &TreeNode{Label: "hidden", Texts: []string{"hidden", "open"}, Record: map[string]any{"name": "hidden", "state": "open"},
		FieldAccess: map[string]core.Access{"name": core.AccessHidden, "state": core.AccessHidden}}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{write, read, hidden}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	return tt, rec, []*TreeNode{write, read, hidden}
}

func TestTree_CellFollowsRowAccess(t *testing.T) {
	tt, rec, rows := rowAccessTree(t)
	write, read, hidden := rows[0], rows[1], rows[2]

	// Read row: text cell renders as plain text, no edit on double
	// click, F2 or typing.
	cell, ok := tt.cellFor(read, 0).(*Label)
	if !ok {
		t.Fatalf("read text cell = %T, want *Label", tt.cellFor(read, 0))
	}
	if cell.Editable {
		t.Fatal("read text cell built editable")
	}
	if cell.OnDoubleClick != nil {
		cell.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	}
	if cell.IsEditing() {
		t.Fatal("double click entered edit on a read cell")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyF2})
	if cell.IsEditing() {
		t.Fatal("F2 entered edit on a read cell")
	}
	if cell.OnTextInput != nil {
		cell.OnTextInput('X')
	}
	if len(rec.updates) != 0 {
		t.Fatalf("read cell committed: %+v", rec.updates)
	}
	if _, ok := tt.cellFor(read, 1).(*Label); !ok {
		t.Fatalf("read dropdown cell = %T, want read-only *Label", tt.cellFor(read, 1))
	}

	// Write row: text cell edits and commits; dropdown is a ComboBox.
	wcell := tt.cellFor(write, 0).(*Label)
	if !wcell.Editable {
		t.Fatal("write text cell not editable")
	}
	wcell.BeginEdit()
	wcell.OnTextInput('X')
	wcell.CommitEdit()
	if len(rec.updates) != 1 || rec.updates[0].text != "X" {
		t.Fatalf("write commit = %+v, want one X", rec.updates)
	}
	if _, ok := tt.cellFor(write, 1).(*ComboBox); !ok {
		t.Fatalf("write dropdown cell = %T, want *ComboBox", tt.cellFor(write, 1))
	}

	// Hidden row: lock icon, no value, in both columns.
	for _, col := range []int{0, 1} {
		lbl, ok := tt.cellFor(hidden, col).(*Label)
		if !ok {
			t.Fatalf("hidden col %d cell = %T, want *Label", col, tt.cellFor(hidden, col))
		}
		if lbl.IconName != theme.IconLock {
			t.Errorf("hidden col %d icon = %q, want lock", col, lbl.IconName)
		}
		if lbl.Text != "" {
			t.Errorf("hidden col %d shows value %q", col, lbl.Text)
		}
		if lbl.Editable {
			t.Errorf("hidden col %d cell editable", col)
		}
	}
}

func TestTree_ReadRowNoDeleteNoDrag(t *testing.T) {
	tt := NewTree("readrow")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.Deletable = true
	tt.RowReorder = RowReorderFlat
	tt.SetColumns([]TreeColumn{{Title: "Name", Sortable: true}})
	write := &TreeNode{Label: "write"}
	read := &TreeNode{Label: "read", Access: core.AccessRead}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{write, read}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if tt.rowTrashable(read) {
		t.Fatal("read row offers a delete affordance")
	}
	if !tt.rowTrashable(write) {
		t.Fatal("write row lost its delete affordance")
	}
	if tt.DeleteNode(read) {
		t.Fatal("DeleteNode removed a read row")
	}
	if !tt.IsSelected(read) && len(tt.visible) != 2 {
		t.Fatal("read row vanished from the visible list")
	}
	// Drag: read row refused, write row drags.
	tt.pressHandleNode = read
	if p := tt.StartDrag(render.Point{}); p != nil {
		t.Fatalf("StartDrag on read row = %+v, want nil", p)
	}
	tt.pressHandleNode = write
	if p := tt.StartDrag(render.Point{}); p == nil {
		t.Fatal("StartDrag on write row refused")
	}
	// Sorting and selecting still work.
	tt.toggleSort(0)
	if tt.SortColumn != 0 {
		t.Fatalf("sort did not apply: SortColumn=%d", tt.SortColumn)
	}
	tt.Select(read)
	if !tt.IsSelected(read) {
		t.Fatal("read row not selectable")
	}
}

func TestTree_BulkEditRequiresWritableEveryRow(t *testing.T) {
	f := newBulkFixture(t, "a", "b")
	// Column 1 (Owner) is field "col1"; make it read on one row only.
	f.kids[1].FieldAccess = map[string]core.Access{"col1": core.AccessRead}
	rows := f.tt.bulkEditRows(f.kids)
	for _, r := range rows {
		if r.col == 1 {
			t.Fatal("bulk edit offered Owner while one selected row is read for it")
		}
	}
	// The other column is still offered.
	found := false
	for _, r := range rows {
		if r.col == 2 {
			found = true
		}
	}
	if !found {
		t.Fatal("bulk edit dropped the still-writable State column")
	}
	// With no access restrictions, both columns are offered.
	f.kids[1].FieldAccess = nil
	rows = f.tt.bulkEditRows(f.kids)
	cols := map[int]bool{}
	for _, r := range rows {
		cols[r.col] = true
	}
	if !cols[1] || !cols[2] {
		t.Fatalf("bulk edit cols = %v, want both 1 and 2", cols)
	}
}

func TestKanban_ReadCardCannotDrag(t *testing.T) {
	kb := movesBoard()
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "q", Title: "First", Access: core.AccessRead},
		{Key: "b", Column: "q", Title: "Second"},
	})
	layoutMovesBoard(kb)
	b := kb.tileByKey["a"].Bounds()
	if p := kb.StartDrag(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}); p != nil {
		t.Fatalf("StartDrag on read card = %+v, want nil", p)
	}
	if targets, _ := kb.targetsFor("a"); len(targets) != 0 {
		t.Fatalf("read card targets = %+v, want none", targets)
	}
	b = kb.tileByKey["b"].Bounds()
	if p := kb.StartDrag(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}); p == nil {
		t.Fatal("StartDrag on write card refused")
	}
}

// stampedItem is a Container root holding one TextInput, bound to the
// row's title.
func stampedItem() ItemTemplate {
	return func() (core.Widget, func(data.Row)) {
		root := NewContainer("item")
		ti := NewTextInput("item-ti")
		root.AddChild(ti)
		return root, func(r data.Row) {
			if v, ok := r.Record["title"].(string); ok {
				ti.SetText(v)
			}
		}
	}
}

func TestContainer_StampedRowSetsAccess(t *testing.T) {
	src := &fakeRowSource{rows: []data.Row{
		{Key: "r1", Record: map[string]any{"title": "one"}, Access: core.AccessRead},
		{Key: "r2", Record: map[string]any{"title": "two"}},
	}}
	c := NewContainer("grid")
	c.SetSource(src, stampedItem())
	kids := c.Children()
	if len(kids) != 2 {
		t.Fatalf("stamped %d children, want 2", len(kids))
	}
	readRoot, writeRoot := kids[0], kids[1]
	if got := readRoot.Base().Access(); got != core.AccessRead {
		t.Fatalf("read row root access = %v, want read", got)
	}
	if got := writeRoot.Base().Access(); got != core.AccessWrite {
		t.Fatalf("write row root access = %v, want write", got)
	}
	ti := readRoot.Children()[0].(*TextInput)
	ti.OnTextInput('x')
	if ti.Text() != "one" {
		t.Fatalf("read item accepted typing: %q", ti.Text())
	}
	ti2 := writeRoot.Children()[0].(*TextInput)
	ti2.OnTextInput('x')
	if ti2.Text() == "two" {
		t.Fatal("write item rejected typing")
	}
}

func TestRowAccess_NoAccessBehavesAsBefore(t *testing.T) {
	// Tree: editable text cell, dropdown ComboBox, commit works.
	gridTheme(t)
	rec := &recordingMutator{}
	tt := NewTree("noacc")
	tt.Mutator = rec
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Field: "name", Editor: CellEditor{Kind: EditText}},
		{Title: "State", Field: "state", Editor: CellEditor{Kind: EditChoice, Options: []string{"open", "done"}}},
	})
	node := &TreeNode{Label: "n", Texts: []string{"n", "open"}, Record: map[string]any{"name": "n", "state": "open"}}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{node}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	lbl := tt.cellFor(node, 0).(*Label)
	if !lbl.Editable {
		t.Fatal("no-access text cell not editable")
	}
	if _, ok := tt.cellFor(node, 1).(*ComboBox); !ok {
		t.Fatalf("no-access dropdown = %T, want *ComboBox", tt.cellFor(node, 1))
	}
	lbl.BeginEdit()
	lbl.OnTextInput('Z')
	lbl.CommitEdit()
	if len(rec.updates) != 1 || rec.updates[0].text != "Z" {
		t.Fatalf("no-access commit = %+v", rec.updates)
	}

	// Kanban: StartDrag works.
	kb := movesBoard()
	layoutMovesBoard(kb)
	b := kb.tileByKey["a"].Bounds()
	if p := kb.StartDrag(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}); p == nil {
		t.Fatal("no-access Kanban StartDrag refused")
	}

	// Stamped Container: root access write, typing works.
	src := &fakeRowSource{rows: []data.Row{{Key: "r1", Record: map[string]any{"title": "one"}}}}
	c := NewContainer("grid")
	c.SetSource(src, stampedItem())
	if got := c.Children()[0].Base().Access(); got != core.AccessWrite {
		t.Fatalf("no-access stamped root access = %v", got)
	}
	ti := c.Children()[0].Children()[0].(*TextInput)
	ti.OnTextInput('x')
	if ti.Text() == "one" {
		t.Fatal("no-access stamped item rejected typing")
	}
	_ = data.Key("") // data import guard
}
