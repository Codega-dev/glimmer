package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestTree_EditableBuildsEditableCellOverValue(t *testing.T) {
	tt := NewTree("grid")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Editor: CellEditor{Kind: EditText}},
		{Title: "Email", Editor: CellEditor{Kind: EditText}},
	})
	node := &TreeNode{
		Label: "Ada",
		Texts: []string{"Ada", "ada@x.io"},
		Cells: []core.Widget{NewLabel("c0", "Ada"), NewLabel("c1", "ada@x.io")},
	}
	cell := tt.cellFor(node, 1)
	if cell == node.Cells[1] {
		t.Fatal("Editable tree should not reuse the read-only source cell")
	}
	lbl, ok := cell.(*Label)
	if !ok {
		t.Fatalf("editable cell should be a *Label, got %T", cell)
	}
	if lbl.Text != "ada@x.io" {
		t.Errorf("editable cell shows %q, want the source value ada@x.io", lbl.Text)
	}
}

func insertableTree(cols ...string) *Tree {
	tt := NewTree("grid")
	tt.Insertable = true
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tc := make([]TreeColumn, len(cols))
	for i, c := range cols {
		tc[i] = TreeColumn{Title: c, Sizing: ColumnFixed, Width: 120}
	}
	tt.SetColumns(tc)
	// insert-draft commits route through
	// staticMutator; this helper covers the static path on purpose.
	tt.SetRoot(&TreeNode{Expanded: true})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})

	tt.beginDraft()
	return tt
}

func setDraftCell(t *testing.T, tt *Tree, col int, text string) {
	t.Helper()
	ti, ok := tt.draftNode.Cells[col].(*TextInput)
	if !ok {
		t.Fatalf("draft cell %d is not a TextInput", col)
	}
	ti.SetText(text)
}

func TestTree_InsertableStaticDraftCommits(t *testing.T) {
	tt := insertableTree("Name", "Age")
	if tt.draftNode == nil {
		t.Fatal("Insertable tree should have a draft row")
	}
	for _, n := range tt.VisibleNodes() {
		if n == tt.draftNode {
			t.Fatal("draft should be a sticky footer, not in the visible row list")
		}
	}
	if tt.footerH() == 0 {
		t.Fatal("Insertable tree should reserve a sticky footer band for the draft")
	}

	setDraftCell(t, tt, 0, "Ada")
	setDraftCell(t, tt, 1, "30")
	tt.commitDraft()

	rows := tt.Root().Children
	if len(rows) != 1 {
		t.Fatalf("commit should append one row, got %d", len(rows))
	}
	if cellTextFor(rows[0], 0) != "Ada" || cellTextFor(rows[0], 1) != "30" {
		t.Errorf("appended row = %q/%q, want Ada/30", cellTextFor(rows[0], 0), cellTextFor(rows[0], 1))
	}
	if v := tt.draftValues(); v[0] != "" || v[1] != "" {
		t.Errorf("draft should reset after commit, got %v", v)
	}
}

func TestTree_InsertableDraftStaysPinnedWhileScrolling(t *testing.T) {
	tt := insertableTree("Name")
	items := make([]Row, 0, 40)
	for i := 0; i < 40; i++ {
		items = append(items, Row{Key: RowKey("row" + strconv.Itoa(i)), Label: "Row " + strconv.Itoa(i)})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})

	footerY := tt.footerRect().Y
	if footerY <= 0 {
		t.Fatalf("footer band should sit near the bottom of the bounds, got Y=%d", footerY)
	}
	c0 := tt.draftNode.Cells[0].(*TextInput)
	// The draft editor keeps Space(1) to the footer band's top and bottom
	// (see layoutCellEditor): it is centred, not flush with the band.
	wantY := footerY + theme.Active().Tokens.Space(1)
	if got := c0.Bounds().Y; got != wantY {
		t.Errorf("draft cell laid out at Y=%d, want footer band Y=%d plus the editor gap (%d)", got, footerY, wantY)
	}

	tt.ScrollY = 400
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	if got := c0.Bounds().Y; got != wantY {
		t.Errorf("draft cell moved to Y=%d after scroll, want pinned footer Y=%d plus the editor gap (%d)", got, footerY, wantY)
	}
}

func TestTree_InsertableDraftCellsHavePlaceholders(t *testing.T) {
	tt := insertableTree("Name", "Email")
	if tt.draftNode == nil {
		t.Fatal("expected a draft")
	}
	for col, want := range []string{"Name", "Email"} {
		ti := tt.draftNode.Cells[col].(*TextInput)
		if ti.Placeholder() != want {
			t.Errorf("draft cell %d placeholder = %q, want %q", col, ti.Placeholder(), want)
		}
	}
}

func TestTree_InsertableAddRowButtonOpensDraft(t *testing.T) {
	tt := NewTree("grid")
	tt.Insertable = true
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{{Title: "Name", Sizing: ColumnFixed, Width: 120}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})

	if !tt.addRowEnabled() {
		t.Fatal("an Insertable tree must offer the shared Add row affordance")
	}
	if tt.trailingGroupRect().IsEmpty() {
		t.Fatal("Add row button has no slot in the top band on an Insertable tree")
	}

	if got := tt.footerH(); got != 0 {
		t.Errorf("footerH = %d before any draft was opened, want 0", got)
	}

	tt.trailingGroupFor()
	tt.trailingAddBtn.TriggerClick()
	if !tt.drafting {
		t.Fatal("clicking Add row did not open the draft")
	}
	if tt.footerH() == 0 {
		t.Error("draft band not reserved after Add row opened the draft")
	}
	if tt.draftNode == nil {
		t.Error("no draft row built after Add row")
	}
}

func TestTree_DesignerOnAddWinsOverInsertable(t *testing.T) {
	tt := NewTree("grid")
	tt.Insertable = true
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{{Title: "Name", Sizing: ColumnFixed, Width: 120}})
	ttSrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	added := 0
	tt.SubscribeAddRow(func() { added++ })
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})

	tt.trailingGroupFor()
	tt.trailingAddBtn.TriggerClick()
	if added != 1 {
		t.Errorf("designer add published %d times, want 1", added)
	}
	if tt.drafting {
		t.Error("OnAdd click also opened an insert draft; the two must not both fire")
	}
}

func TestTree_InsertableTabAdvancesThenCommits(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	tt := insertableTree("Name", "Age")
	fm := &fakeMutator{}
	tt.Mutator = fm

	c0 := tt.draftNode.Cells[0].(*TextInput)
	c1 := tt.draftNode.Cells[1].(*TextInput)
	dispatch.SetFocus(c0)

	tt.draftTab(0, 1, false)
	if dispatch.Focused() != c1 {
		t.Error("Tab on column 0 should advance focus to column 1")
	}
	if len(fm.inserted) != 0 {
		t.Errorf("Tab mid-row should not commit, got %v", fm.inserted)
	}

	setDraftCell(t, tt, 0, "Ada")
	tt.draftTab(1, 1, false)
	if len(fm.inserted) != 1 || fm.inserted[0][0] != "Ada" {
		t.Errorf("Tab on the last column should commit, got %v", fm.inserted)
	}
}

type fakeMutator struct {
	inserted [][]string
	done     func(bool)
}

func (f *fakeMutator) InsertRow(cells []string, done func(ok bool)) {
	f.inserted = append(f.inserted, cells)
	f.done = done
}
func (f *fakeMutator) UpdateCell(*TreeNode, int, string) {}
func (f *fakeMutator) DeleteRow(*TreeNode)               {}

func TestTree_InsertableOptimisticPending(t *testing.T) {
	tt := insertableTree("Name")
	fm := &fakeMutator{}
	tt.Mutator = fm

	setDraftCell(t, tt, 0, "Ada")
	tt.commitDraft()

	if len(fm.inserted) != 1 || fm.inserted[0][0] != "Ada" {
		t.Fatalf("InsertRow not called with Ada: %v", fm.inserted)
	}
	if len(tt.pendingRows) != 1 {
		t.Fatalf("expected 1 optimistic pending row while the insert is in flight, got %d", len(tt.pendingRows))
	}
	if v := tt.draftValues(); v[0] != "" {
		t.Errorf("draft should reset immediately (optimistic), got %v", v)
	}

	fm.done(true)
	if len(tt.pendingRows) != 0 {
		t.Errorf("pending row should clear once the insert resolves, got %d", len(tt.pendingRows))
	}
}

func TestTree_InsertableCommitsOnBlur(t *testing.T) {
	tt := insertableTree("Name")
	fm := &fakeMutator{}
	tt.Mutator = fm
	setDraftCell(t, tt, 0, "Ada")

	ti := tt.draftNode.Cells[0].(*TextInput)
	ti.OnFocus(&core.FocusEvent{Gained: false})
	if !tt.draftBlurPending {
		t.Fatal("blur should arm a pending commit")
	}
	tt.checkDraftBlur()
	if len(fm.inserted) != 1 || fm.inserted[0][0] != "Ada" {
		t.Errorf("row-blur should commit the draft, got %v", fm.inserted)
	}
}

func TestTree_InsertableBlurKeepsDraftWhenTabbing(t *testing.T) {
	tt := insertableTree("Name", "Age")
	fm := &fakeMutator{}
	tt.Mutator = fm
	setDraftCell(t, tt, 0, "Ada")

	c0 := tt.draftNode.Cells[0].(*TextInput)
	c1 := tt.draftNode.Cells[1].(*TextInput)
	c0.OnFocus(&core.FocusEvent{Gained: false})
	c1.OnFocus(&core.FocusEvent{Gained: true})
	tt.checkDraftBlur()
	if len(fm.inserted) != 0 {
		t.Errorf("tabbing between draft cells should not commit, got %v", fm.inserted)
	}
}

func hierarchicalInsertableTree(children ...*TreeNode) *Tree {
	tt := NewTree("grid")
	tt.Insertable = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "Age"}})
	tt.SetRoot(&TreeNode{Expanded: true, Children: children})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	tt.beginDraft()
	return tt
}

// Committing with a row selected nests the new row as its last child:
// hierarchy-capable trees grow where pointed, at the end.
func TestTree_InsertDraftAddsChildOfSelectedAtEnd(t *testing.T) {
	parent := &TreeNode{Label: "P", Expanded: true, Children: []*TreeNode{{Label: "A"}}}
	tt := hierarchicalInsertableTree(parent)
	tt.Select(parent)
	setDraftCell(t, tt, 0, "B")
	setDraftCell(t, tt, 1, "1")
	tt.commitDraft()
	if len(parent.Children) != 2 {
		t.Fatalf("parent children = %d, want 2 (A, B)", len(parent.Children))
	}
	last := parent.Children[1]
	if cellTextFor(last, 0) != "B" || cellTextFor(last, 1) != "1" {
		t.Errorf("new child = %q/%q, want B/1", cellTextFor(last, 0), cellTextFor(last, 1))
	}
	if len(tt.Root().Children) != 1 {
		t.Errorf("root children = %d, want 1 (no root-level add)", len(tt.Root().Children))
	}
}

// No selection adds at the end of the root, same as before.
func TestTree_InsertDraftNoSelectionGoesRootEnd(t *testing.T) {
	tt := hierarchicalInsertableTree(&TreeNode{Label: "A"})
	setDraftCell(t, tt, 0, "B")
	setDraftCell(t, tt, 1, "1")
	tt.commitDraft()
	rows := tt.Root().Children
	if len(rows) != 2 {
		t.Fatalf("root children = %d, want 2", len(rows))
	}
	if cellTextFor(rows[1], 0) != "B" {
		t.Errorf("appended row = %q, want B at the end", cellTextFor(rows[1], 0))
	}
}

// A flat (hierarchy-suppressed) tree adds at root level even with a
// selection: nesting an invisible child under a caretless row would
// strand it.
func TestTree_InsertDraftFlatVariantGoesRootDespiteSelection(t *testing.T) {
	sel := &TreeNode{Label: "A"}
	tt := hierarchicalInsertableTree(sel)
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	tt.Select(sel)
	setDraftCell(t, tt, 0, "B")
	setDraftCell(t, tt, 1, "1")
	tt.commitDraft()
	rows := tt.Root().Children
	if len(rows) != 2 {
		t.Fatalf("root children = %d, want 2", len(rows))
	}
	if len(sel.Children) != 0 {
		t.Error("flat tree nested under the selection")
	}
	if cellTextFor(rows[1], 0) != "B" {
		t.Errorf("appended row = %q, want B at the end", cellTextFor(rows[1], 0))
	}
}

// Adding under a collapsed parent expands it, so the new row is visible
// instead of landing invisibly inside a closed subtree.
func TestTree_InsertDraftExpandsCollapsedParent(t *testing.T) {
	parent := &TreeNode{Label: "P", Expanded: false, Children: []*TreeNode{{Label: "A"}}}
	tt := hierarchicalInsertableTree(parent)
	tt.Select(parent)
	setDraftCell(t, tt, 0, "B")
	setDraftCell(t, tt, 1, "1")
	tt.commitDraft()
	if !parent.Expanded {
		t.Error("collapsed parent not expanded by child add")
	}
	if len(parent.Children) != 2 || cellTextFor(parent.Children[1], 0) != "B" {
		t.Errorf("parent children = %+v, want A then B", parent.Children)
	}
}

type rootOnlyMutator struct {
	inserted [][]string
}

func (m *rootOnlyMutator) InsertRow(cells []string, done func(ok bool)) {
	m.inserted = append(m.inserted, cells)
	if done != nil {
		done(true)
	}
}
func (m *rootOnlyMutator) UpdateCell(*TreeNode, int, string) {}
func (m *rootOnlyMutator) DeleteRow(*TreeNode)               {}

// Mutators without the child-insert extension keep the root-level path:
// the tree falls back instead of failing.
func TestTree_InsertDraftFallsBackWithoutHierarchicalInserter(t *testing.T) {
	tt := hierarchicalInsertableTree()
	sel := &TreeNode{Label: "A", Expanded: true}
	tt.Root().Children = []*TreeNode{sel}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	tt.Select(sel)
	rm := &rootOnlyMutator{}
	tt.Mutator = rm
	setDraftCell(t, tt, 0, "B")
	setDraftCell(t, tt, 1, "1")
	tt.commitDraft()
	if len(rm.inserted) != 1 || rm.inserted[0][0] != "B" {
		t.Errorf("fallback insert = %v, want root-level [B 1]", rm.inserted)
	}
}
