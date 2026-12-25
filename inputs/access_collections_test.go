package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func accessParent(t *testing.T, w core.Widget) *Container {
	t.Helper()
	p := NewContainer("access-parent")
	p.AddChild(w)
	p.SetAccess(core.AccessRead)
	return p
}

func layoutAccess(w core.Widget, r render.Rect) { w.Layout(r) }

type accessMutator struct{ updates []accessUpdate }

type accessUpdate struct {
	col  int
	text string
}

func (m *accessMutator) InsertRow([]string, func(bool)) {}
func (m *accessMutator) UpdateCell(_ *TreeNode, col int, text string) {
	m.updates = append(m.updates, accessUpdate{col, text})
}
func (m *accessMutator) DeleteRow(*TreeNode) {}

func accessEditTree() (*Tree, *accessMutator) {
	tt := NewTree("acc")
	mut := &accessMutator{}
	tt.Mutator = mut
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Editor: CellEditor{Kind: EditText}, Sortable: true, Resizable: true},
		{Title: "State", Editor: CellEditor{Kind: EditChoice, Options: []string{"open", "done"}}},
		{Title: "Flag", Editor: CellEditor{Kind: EditBool}},
	})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	root := &TreeNode{Expanded: true}
	root.Children = append(root.Children,
		&TreeNode{Label: "alpha", Texts: []string{"alpha", "open", "true"}},
		&TreeNode{Label: "beta", Texts: []string{"beta", "done", "false"}},
	)
	tt.SetRoot(root)
	return tt, mut
}

func accessNode(t *testing.T, tt *Tree, label string) *TreeNode {
	t.Helper()
	for _, n := range tt.visible {
		if n.Label == label {
			return n
		}
	}
	t.Fatalf("no visible node %q", label)
	return nil
}

func TestAccessRead_TreeCellsNoEdit(t *testing.T) {
	tt, mut := accessEditTree()
	p := accessParent(t, tt)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})

	// Text editor column: double click, F2, Enter, typing, Delete.
	node := accessNode(t, tt, "alpha")
	cell, ok := tt.cellFor(node, 0).(*Label)
	if !ok {
		t.Fatalf("text cell = %T, want *Label", tt.cellFor(node, 0))
	}
	if cell.Editable {
		t.Fatal("text cell built editable at read access")
	}
	if cell.OnDoubleClick != nil {
		cell.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	}
	if cell.IsEditing() {
		t.Fatal("double click entered edit mode at read access")
	}
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyF2})
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	tt.OnTextInput('X')
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	if len(mut.updates) != 0 {
		t.Fatalf("mutator called at read: %+v", mut.updates)
	}
	if got := cellTextFor(node, 0); got != "alpha" {
		t.Fatalf("text cell changed at read: %q", got)
	}

	// Choice column: built as a read-only Label at read access.
	if _, ok := tt.cellFor(node, 1).(*Label); !ok {
		t.Fatalf("choice cell at read = %T, want read-only Label", tt.cellFor(node, 1))
	}
	// Bool column: a string value renders a read-only Label at read.
	if _, ok := tt.cellFor(node, 2).(*Label); !ok {
		t.Fatalf("bool cell at read = %T, want read-only Label", tt.cellFor(node, 2))
	}

	// Dropdown cell via Designer hook.
	tt.Designer.CellDropdownFor = func(n *TreeNode, col int) *CellDropdown {
		if col == 0 {
			return &CellDropdown{Options: []ComboOption{{Value: "a", Label: "A"}, {Value: "b", Label: "B"}}, Value: "a"}
		}
		return nil
	}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	if _, ok := tt.cellFor(node, 0).(*Label); !ok {
		t.Fatalf("dropdown cell at read = %T, want read-only Label", tt.cellFor(node, 0))
	}
	if len(mut.updates) != 0 {
		t.Fatalf("dropdown built at read committed: %+v", mut.updates)
	}

	// Return to write: cells rebuild editable and a pick commits.
	tt.Designer.CellDropdownFor = nil
	p.SetAccess(core.AccessWrite)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	cell = tt.cellFor(node, 0).(*Label)
	if !cell.Editable {
		t.Fatal("text cell not editable after returning to write")
	}
	if cell.OnDoubleClick == nil {
		t.Fatal("text cell has no double-click editor after returning to write")
	}
	cell.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if !cell.IsEditing() {
		t.Fatal("double click did not enter edit mode after returning to write")
	}
	cell.CancelEdit()
	if cb, ok := tt.cellFor(node, 1).(*ComboBox); !ok {
		t.Fatalf("choice cell after write = %T, want *ComboBox", tt.cellFor(node, 1))
	} else {
		cb.commitIndex(1)
	}
	if len(mut.updates) != 1 || mut.updates[0].text != "done" {
		t.Fatalf("after write: updates = %+v, want one done commit", mut.updates)
	}
}

func TestAccessRead_TreeKeepsSortSelectAutofitExpand(t *testing.T) {
	tt, _ := accessEditTree()
	p := accessParent(t, tt)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})

	// Sort on a header click.
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	widths := tt.columnWidths()
	sr := tt.sortHitRect(0)
	x := sr.X + sr.W/2
	y := sr.Y + sr.H/2
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: x, Y: y}})
	if tt.SortColumn != 0 {
		t.Fatalf("header click did not sort at read: SortColumn=%d", tt.SortColumn)
	}
	// Select a row.
	pt := render.Point{X: tt.columnLeftW(widths, 0) + 5, Y: tt.bodyTop() + 5}
	row, _ := tt.rowColAt(pt)
	if row < 0 {
		t.Fatal("row hit test failed")
	}
	node := tt.visible[row]
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pt})
	if !tt.IsSelected(node) {
		t.Fatal("row not selected at read")
	}
	// Autofit on divider double click.
	before := tt.columns[0].Width
	tt.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: tt.columnLeftW(widths, 0) + widths[0], Y: y}})
	if tt.columns[0].Width == before || tt.columns[0].Sizing != ColumnFixed {
		t.Fatalf("divider double click did not autofit at read: width=%d sizing=%v", tt.columns[0].Width, tt.columns[0].Sizing)
	}
	// Expand on row double click.
	tt2 := NewTree("acc2")
	tt2.SetColumns([]TreeColumn{{Title: "Name", Sortable: true}})
	accessParent(t, tt2)
	root := &TreeNode{Expanded: true, Label: "root"}
	child := &TreeNode{Label: "kid"}
	parent := &TreeNode{Label: "parent", Expanded: false}
	parent.Children = []*TreeNode{child}
	root.Children = []*TreeNode{parent}
	tt2.SetRoot(root)
	tt2.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	idx := -1
	for i, n := range tt2.visible {
		if n.Label == "parent" {
			idx = i
		}
	}
	if idx < 0 {
		t.Fatal("parent row not visible")
	}
	tt2.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: tt2.bodyTop() + tt2.rowYOf(idx) + 5}})
	if !parent.Expanded {
		t.Fatal("row double click did not expand at read")
	}
	_ = p
}

func TestAccessRead_TreeCellEditorCancelledOnRead(t *testing.T) {
	tt, mut := accessEditTree()
	p := NewContainer("accp")
	p.AddChild(tt)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	node := accessNode(t, tt, "alpha")
	cell := tt.cellFor(node, 0).(*Label)
	cell.BeginEdit()
	if !cell.IsEditing() {
		t.Fatal("precondition: editor not open")
	}
	p.SetAccess(core.AccessRead)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	if cell.IsEditing() {
		t.Fatal("editor still open after parent became read")
	}
	if len(mut.updates) != 0 {
		t.Fatalf("cancelled editor wrote: %+v", mut.updates)
	}
	if got := cellTextFor(node, 0); got != "alpha" {
		t.Fatalf("cancelled editor changed value: %q", got)
	}
}

func TestAccessRead_GridEdit(t *testing.T) {
	tt := NewTree("ge")
	tt.SetColumns([]TreeColumn{{Title: "Name", Sizing: ColumnFixed, Width: 120}, {Title: "Age", Sizing: ColumnFixed, Width: 120}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.GridEdit = true
	root := &TreeNode{Expanded: true}
	root.Children = append(root.Children, &TreeNode{Label: "a", Texts: []string{"a", "1"}})
	tt.SetRoot(root)
	p := accessParent(t, tt)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	tt.SetCellCursor(0, 0)
	tt.BeginCellEdit()
	if c := tt.cursorCell(); c != nil && c.IsEditing() {
		t.Fatal("grid edit entered at read access")
	}
	tt.OnTextInput('X')
	if c := tt.cursorCell(); c != nil && c.IsEditing() {
		t.Fatal("typing started grid edit at read access")
	}
	// Navigation keeps working at read.
	ke := &core.KeyEvent{Key: core.KeyArrowRight}
	tt.OnKeyDown(ke)
	if tt.cursorCol != 1 || !ke.Handled {
		t.Fatalf("grid cursor did not move at read: col=%d handled=%v", tt.cursorCol, ke.Handled)
	}
	tt.SetCellCursor(0, 0)
	tt.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	if got := cellTextFor(tt.visible[0], 0); got != "a" {
		t.Fatalf("Delete cleared cell at read: %q", got)
	}
	p.SetAccess(core.AccessWrite)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	tt.BeginCellEdit()
	if c := tt.cursorCell(); c == nil || !c.IsEditing() {
		t.Fatal("grid edit did not enter after returning to write")
	}
}

func TestAccessRead_KanbanDrag(t *testing.T) {
	kb := testBoard()
	p := NewContainer("kbp")
	p.AddChild(kb)
	p.SetAccess(core.AccessRead)
	kb.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	var tile *Card
	for cand, key := range kb.tileKeys {
		if key == "a" {
			tile = cand
		}
	}
	if tile == nil {
		t.Fatal("tile a not built")
	}
	b := tile.Bounds()
	if kb.StartDrag(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}) != nil {
		t.Fatal("StartDrag succeeded at read access")
	}
	kb.requestMove("a", KanbanMoveTarget{Value: "done"}, 0)
	if got := kb.Cards()[0].Column; got != "todo" {
		t.Fatalf("requestMove moved card at read: %q", got)
	}
	p.SetAccess(core.AccessWrite)
	kb.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	if kb.StartDrag(render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}) == nil {
		t.Fatal("StartDrag refused after returning to write")
	}
}

func TestAccessRead_PropertyGrid(t *testing.T) {
	g := NewPropertyGrid("pg")
	src := NewPropertySliceSource(
		PropertyRow{Key: "f:Text", Field: catalog.FieldSpec{Name: "Text", Type: catalog.FieldString}, Value: "Save"},
		PropertyRow{Key: "f:Flag", Field: catalog.FieldSpec{Name: "Flag", Type: catalog.FieldBool}, Value: true},
	)
	g.SetSource(src)
	p := accessParent(t, g)
	r := render.Rect{W: 400, H: 300}
	g.Layout(r)
	g.Layout(r)
	if _, ok := gridWidget(g, "pg-f:Text-val").(*Label); !ok {
		t.Fatalf("text value cell at read = %T, want Label", gridWidget(g, "pg-f:Text-val"))
	}
	if cbx, ok := gridWidget(g, "pg-f:Flag-val").(*Checkbox); !ok || cbx.Enabled {
		t.Fatalf("bool value cell at read = %T enabled=%v, want disabled Checkbox", gridWidget(g, "pg-f:Flag-val"), ok)
	}
	edited := 0
	g.SubscribeEdited(func(PropertyEdited) { edited++ })
	if ti, ok := gridWidget(g, "pg-f:Text-val").(*TextInput); ok {
		ti.OnTextInput('x')
	}
	if edited != 0 {
		t.Fatalf("PropertyGrid published at read: %d", edited)
	}
	p.SetAccess(core.AccessWrite)
	g.Layout(r)
	if _, ok := gridWidget(g, "pg-f:Text-val").(*TextInput); !ok {
		t.Fatalf("text value cell after write = %T, want TextInput", gridWidget(g, "pg-f:Text-val"))
	}
}

func TestAccessRead_RuleEditorChip(t *testing.T) {
	installCardTheme(t)
	ed := NewRuleEditor("re", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "a"})
	p := NewContainer("rep")
	p.AddChild(ed)
	p.SetAccess(core.AccessRead)
	ed.Layout(render.Rect{W: 400, H: 200})
	changed := 0
	ed.SubscribeChanged(func(predicate.Node) { changed++ })
	if got := ed.Summary(); got == "" {
		t.Fatal("sentence empty at read")
	}
	ed.appendCondition()
	if changed != 0 || ed.Node().Op != predicate.OpEq {
		t.Fatalf("appendCondition changed model at read: changed=%d op=%q", changed, ed.Node().Op)
	}
	p.SetAccess(core.AccessWrite)
	ed.Layout(render.Rect{W: 400, H: 200})
	found := false
	for _, ch := range ed.Children() {
		if ch == core.Widget(ed.tree) {
			found = true
		}
	}
	if !found || len(ed.tree.visible) == 0 {
		t.Fatal("rule tree not rebuilt after returning to write")
	}
}

// TestAccessRead_RuleEditorFirstLayoutUnderReadParent pins that a
// RuleEditor mounted under a parent already at AccessRead shows its read
// layout on its very first Layout, with no prior write pass to seed it.
func TestAccessRead_RuleEditorFirstLayoutUnderReadParent(t *testing.T) {
	installCardTheme(t)
	p := NewContainer("rep-first")
	p.SetAccess(core.AccessRead)
	ed := NewRuleEditor("re-first", ruleTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "a"})
	p.AddChild(ed)
	ed.Layout(render.Rect{W: 400, H: 200})
	for _, ch := range ed.Children() {
		if ch == core.Widget(ed.tree) {
			t.Fatal("rule tree shown on first layout under a read parent; want read layout")
		}
	}
	if len(ed.Children()) == 0 {
		t.Fatal("read layout shows no sentence on first layout")
	}
	ed.appendCondition()
	if ed.Node().Op != predicate.OpEq {
		t.Fatalf("appendCondition changed model at read: op=%q", ed.Node().Op)
	}
	p.SetAccess(core.AccessWrite)
	ed.Layout(render.Rect{W: 400, H: 200})
	found := false
	for _, ch := range ed.Children() {
		if ch == core.Widget(ed.tree) {
			found = true
		}
	}
	if !found || len(ed.tree.visible) == 0 {
		t.Fatal("rule tree not rebuilt after returning to write")
	}
}

func TestAccessRead_ConditionChip(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("cond", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "a"})
	p := NewContainer("cp")
	p.AddChild(c)
	p.SetAccess(core.AccessRead)
	c.Layout(render.Rect{W: 300, H: 60})
	changed := 0
	c.SubscribeChanged(func(ConditionChangeEvent) { changed++ })
	if len(c.shell.Children()) == 0 {
		t.Fatal("condition shows no segments at read")
	}
	for _, ch := range c.shell.Children() {
		if _, ok := ch.(*Label); !ok {
			t.Fatalf("segment at read = %T, want static Label", ch)
		}
	}
	if c.Node().Val != "a" || changed != 0 {
		t.Fatalf("condition changed at read: node=%+v changed=%d", c.Node(), changed)
	}
	p.SetAccess(core.AccessWrite)
	c.Layout(render.Rect{W: 300, H: 60})
	hasEditor := false
	for _, ch := range c.shell.Children() {
		if _, ok := ch.(*ComboBox); ok {
			hasEditor = true
		}
	}
	if !hasEditor {
		t.Fatal("condition has no editor segment after returning to write")
	}
}

func TestAccessRead_GanttBar(t *testing.T) {
	b := NewGanttBar("gb", ganttTestScale())
	b.Start = ganttDayAt(2024, 6, 1)
	b.End = ganttDayAt(2024, 6, 10)
	b.Scheduled = true
	b.Kind = GanttBarTask
	b.Editable = true
	p := accessParent(t, b)
	b.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 40})
	br := b.barRect()
	moved := 0
	b.SubscribeMove(func(int) { moved++ })
	b.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: br.X + 5, Y: br.Y + br.H/2}})
	b.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: br.X + 45, Y: br.Y + br.H/2}, Buttons: core.MouseButtonMask(1 << core.MouseButtonLeft)})
	b.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: br.X + 45, Y: br.Y + br.H/2}})
	if moved != 0 {
		t.Fatalf("GanttBar published move at read: %d", moved)
	}
	p.SetAccess(core.AccessWrite)
	b.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: br.X + 5, Y: br.Y + br.H/2}})
	if !b.dragging {
		t.Fatal("GanttBar did not start drag after returning to write")
	}
	b.dragging = false
}

func TestAccessRead_ListEditable(t *testing.T) {
	l := NewList("l")
	l.Editable = true
	root := &TreeNode{Expanded: true}
	root.Children = append(root.Children, &TreeNode{Label: "one"})
	l.SetRoot(root)
	p := accessParent(t, l)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	node := l.visible[0]
	if cell, ok := l.cellFor(node, 0).(*Label); !ok || cell.Editable {
		t.Fatalf("list cell at read = %T editable=%v, want non-editable Label", l.cellFor(node, 0), ok)
	}
	p.SetAccess(core.AccessWrite)
	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	if cell, ok := l.cellFor(node, 0).(*Label); !ok || !cell.Editable {
		t.Fatalf("list cell after write = %T editable=%v, want editable Label", l.cellFor(node, 0), ok)
	}
}

func TestAccessRead_TableEditable(t *testing.T) {
	tbl := NewTable("t")
	tbl.SetColumns([]TreeColumn{{Title: "Name", Editor: CellEditor{Kind: EditText}}})
	root := &TreeNode{Expanded: true}
	root.Children = append(root.Children, &TreeNode{Label: "one", Texts: []string{"one"}})
	tbl.SetRoot(root)
	p := accessParent(t, tbl)
	tbl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 100})
	node := tbl.visible[0]
	if cell, ok := tbl.cellFor(node, 0).(*Label); !ok || cell.Editable {
		t.Fatalf("table cell at read = %T editable=%v, want non-editable Label", tbl.cellFor(node, 0), ok)
	}
	p.SetAccess(core.AccessWrite)
	tbl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 100})
	if cell, ok := tbl.cellFor(node, 0).(*Label); !ok || !cell.Editable {
		t.Fatalf("table cell after write = %T editable=%v, want editable Label", tbl.cellFor(node, 0), ok)
	}
}

func TestAccessRead_DrawOverlay(t *testing.T) {
	ov := NewDrawOverlay("ov")
	ov.SetContent(testutil.NewFakeLeaf("content", 400, 300))
	p := accessParent(t, ov)
	ov.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	ov.SetTool(ToolPen)
	ov.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if ov.mode != modeIdle {
		t.Fatal("DrawOverlay started a gesture at read access")
	}
	p.SetAccess(core.AccessWrite)
	ov.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	ov.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 10, Y: 10}})
	if ov.mode == modeIdle {
		t.Fatal("DrawOverlay did not start a gesture after returning to write")
	}
}

func TestAccessRead_TreeSetReadOnlyUnchanged(t *testing.T) {
	tt, _ := accessEditTree()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	tt.SetReadOnly(true)
	if !tt.ReadOnly || tt.Editable || tt.Deletable || tt.Insertable {
		t.Fatalf("SetReadOnly(true) = ReadOnly=%v Editable=%v Deletable=%v Insertable=%v", tt.ReadOnly, tt.Editable, tt.Deletable, tt.Insertable)
	}
	node := tt.visible[0]
	if cell, ok := tt.cellFor(node, 0).(*Label); !ok || cell.Editable {
		t.Fatalf("SetReadOnly cell = %T editable=%v, want non-editable Label", tt.cellFor(node, 0), ok)
	}
	tt.SetReadOnly(false)
	if tt.ReadOnly {
		t.Fatal("SetReadOnly(false) did not clear ReadOnly")
	}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 200})
	if cell, ok := tt.cellFor(node, 0).(*Label); !ok || !cell.Editable {
		t.Fatalf("after SetReadOnly(false) cell = %T editable=%v, want editable Label", tt.cellFor(node, 0), ok)
	}
}

var _ = time.Now
var _ data.Key

func TestAccessRead_TreeResizeFilterAndDrops(t *testing.T) {
	tt, _ := accessEditTree()
	other, _ := accessEditTree()
	p := accessParent(t, tt)
	r := render.Rect{X: 0, Y: 0, W: 500, H: 200}
	tt.Layout(r)

	// A default column (Resizable, tree-wide switch off) still resizes at read.
	if tt.ResizableColumns || !tt.columnResizable(0) {
		t.Fatalf("column 0 not resizable at read: ResizableColumns=%v", tt.ResizableColumns)
	}

	// A filtered column's funnel opens the filter popup at read.
	tt.ShowFilter = true
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "a"})
	tt.Layout(r)
	fr := tt.columnFilterRect(0)
	if fr.W == 0 {
		t.Fatal("no funnel rect for the filtered column")
	}
	tt.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: fr.X + fr.W/2, Y: fr.Y + fr.H/2}})
	if tt.filterPopup == nil {
		t.Fatal("filter popup did not open at read")
	}
	tt.closeFilterPopup()

	// Row drops are refused at read, whatever the payload was at drag start.
	if len(tt.AcceptedTypes()) != 0 {
		t.Fatalf("AcceptedTypes at read = %v, want none", tt.AcceptedTypes())
	}
	tt.RowReorder = RowReorderFlat
	before := len(tt.root.Children)
	drag := TreeRowDrag{Source: other, Nodes: []*TreeNode{other.root.Children[0]}}
	if tt.OnDrop(&core.DropEvent{Pos: render.Point{X: 10, Y: tt.bodyTop() + 5}, PayloadType: TreeRowPayloadType, Payload: drag}) {
		t.Fatal("OnDrop accepted a row drop at read")
	}
	if len(tt.root.Children) != before || len(other.root.Children) != 2 {
		t.Fatal("row drop moved rows at read")
	}
	p.SetAccess(core.AccessWrite)
	tt.Layout(r)
	if len(tt.AcceptedTypes()) == 0 {
		t.Fatal("tree accepts no row drops after returning to write")
	}
}

func TestAccessRead_ConditionStaleSegmentInput(t *testing.T) {
	installCardTheme(t)
	c := NewCondition("cond2", condTestSchema(), predicate.Node{Op: predicate.OpEq, Ref: "title", Val: "a"})
	p := NewContainer("cp2")
	p.AddChild(c)
	c.Layout(render.Rect{W: 300, H: 60})
	changed := 0
	c.SubscribeChanged(func(ConditionChangeEvent) { changed++ })
	var ed *TextInput
	for _, ch := range c.shell.Children() {
		if ti, ok := ch.(*TextInput); ok {
			ed = ti
		}
	}
	if ed == nil {
		t.Fatal("no text value editor at write")
	}
	// The parent flips to read before the Condition re-lays out: the segment
	// is still mounted, and its input must not touch the node.
	p.SetAccess(core.AccessRead)
	ed.SetText("zzz")
	if c.Node().Val != "a" || changed != 0 {
		t.Fatalf("stale segment edited the node at read: val=%v changed=%d", c.Node().Val, changed)
	}
}

func TestAccessRead_PropertyGridCheckboxClick(t *testing.T) {
	g := NewPropertyGrid("pgc")
	g.SetSource(NewPropertySliceSource(
		PropertyRow{Key: "f:Flag", Field: catalog.FieldSpec{Name: "Flag", Type: catalog.FieldBool}, Value: true},
	))
	p := accessParent(t, g)
	r := render.Rect{W: 400, H: 300}
	g.Layout(r)
	edited := 0
	g.SubscribeEdited(func(PropertyEdited) { edited++ })
	cbx, ok := gridWidget(g, "pgc-f:Flag-val").(*Checkbox)
	if !ok {
		t.Fatalf("flag cell = %T", gridWidget(g, "pgc-f:Flag-val"))
	}
	b := cbx.Bounds()
	click := render.Point{X: b.X + 2, Y: b.Y + b.H/2}
	cbx.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: click})
	if edited != 0 {
		t.Fatalf("checkbox click edited the grid at read: %d", edited)
	}
	p.SetAccess(core.AccessWrite)
	g.Layout(r)
	cbx, _ = gridWidget(g, "pgc-f:Flag-val").(*Checkbox)
	if cbx == nil || !cbx.Enabled {
		t.Fatal("checkbox not enabled after returning to write")
	}
	b = cbx.Bounds()
	cbx.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: b.X + 2, Y: b.Y + b.H/2}})
	if edited != 1 {
		t.Fatalf("checkbox click did not edit the grid after returning to write: %d", edited)
	}
}
