package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// assertSelectionSubset asserts the hygiene invariant: the selection is a
// subset of the visible list, so SelectionCount always equals the number
// of visible selected rows.
func assertSelectionSubset(t *testing.T, tt *Tree, what string) {
	t.Helper()
	if got, want := tt.SelectionCount(), len(tt.SelectedNodes()); got != want {
		t.Fatalf("%s: SelectionCount() = %d, len(SelectedNodes()) = %d", what, got, want)
	}
	for n := range tt.selected {
		if tt.indexOf(n) < 0 {
			t.Fatalf("%s: selected row %q is not listed", what, n.Label)
		}
	}
}

// filterTree builds a static four-row tree filterable on column 0.
func filterTree(t *testing.T) (*Tree, map[string]*TreeNode) {
	t.Helper()
	tt := NewTree("h")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	byLabel := map[string]*TreeNode{}
	for _, label := range []string{"Apple", "Banana", "Cherry", "Date"} {
		n := &TreeNode{Label: label, Expanded: true}
		byLabel[label] = n
		tt.AppendRow(n)
	}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	return tt, byLabel
}

// TestHygiene_FilterPrunesSelection: rows hidden by a column filter leave
// the selection.
func TestHygiene_FilterPrunesSelection(t *testing.T) {
	gridTheme(t)
	tt, rows := filterTree(t)
	tt.Select(rows["Apple"])
	tt.Select(rows["Banana"])
	tt.SetColumnFilter(0, ColumnFilter{Op: FilterContains, Value: "Ban"})
	if got := len(tt.VisibleNodes()); got != 1 {
		t.Fatalf("filtered visible rows = %d, want 1 (Banana)", got)
	}
	if tt.IsSelected(rows["Apple"]) {
		t.Fatal("Apple left the visible list but stayed selected")
	}
	if !tt.IsSelected(rows["Banana"]) {
		t.Fatal("Banana still matches but lost its selection")
	}
	assertSelectionSubset(t, tt, "filter")
	// Clearing the filter does not resurrect the pruned row.
	tt.ClearColumnFilter(0)
	if tt.IsSelected(rows["Apple"]) {
		t.Fatal("clearing the filter resurrected Apple's selection")
	}
	assertSelectionSubset(t, tt, "filter cleared")
}

// TestHygiene_CollapsePrunesSelectionStatic: collapsing a parent prunes the
// hidden descendants; re-expanding does not restore them.
func TestHygiene_CollapsePrunesSelectionStatic(t *testing.T) {
	gridTheme(t)
	tt := NewTree("hc")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	parent := &TreeNode{Label: "P", Expanded: true, Children: []*TreeNode{
		{Label: "c1", Expanded: true},
		{Label: "c2", Expanded: true},
	}}
	sib := &TreeNode{Label: "s", Expanded: true}
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{parent, sib}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	var c1 *TreeNode
	for _, n := range tt.VisibleNodes() {
		if n.Label == "c1" {
			c1 = n
		}
	}
	tt.Select(c1)
	tt.Select(sib)
	tt.ToggleExpand(parent)
	if tt.IsSelected(c1) {
		t.Fatal("collapsed-away child stayed selected")
	}
	if !tt.IsSelected(sib) {
		t.Fatal("still-listed sibling lost its selection")
	}
	assertSelectionSubset(t, tt, "collapse")
	tt.ToggleExpand(parent)
	if tt.IsSelected(c1) {
		t.Fatal("re-expanding restored the pruned selection")
	}
	assertSelectionSubset(t, tt, "re-expand")
}

// TestHygiene_CollapsePrunesSelectionSource: same as above over a source,
// where the collapsed page is dropped but the selection must not linger.
func TestHygiene_CollapsePrunesSelectionSource(t *testing.T) {
	gridTheme(t)
	kids := map[RowKey][]Row{
		"P": {{Key: "c1", Label: "c1"}, {Key: "c2", Label: "c2"}},
	}
	src := &SliceSource[Row]{
		Items: []Row{{Key: "P", Label: "P", HasKids: true}, {Key: "s", Label: "s"}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
		Kids: func(parent Row) []Row {
			return kids[parent.Key]
		},
	}
	tt := NewTree("hcs")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	var pNode, c1Node *TreeNode
	for _, n := range tt.VisibleNodes() {
		switch tt.RowKeyOf(n) {
		case "P":
			pNode = n
		case "c1":
			c1Node = n
		}
	}
	if pNode == nil || pNode.Expanded {
		t.Fatal("P must start collapsed so the test can expand it")
	}
	tt.ToggleExpand(pNode)
	c1Node = nil
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == "c1" {
			c1Node = n
		}
	}
	if c1Node == nil {
		t.Fatal("expanding P must list c1")
	}
	tt.Select(c1Node)
	tt.ToggleExpand(pNode) // collapse
	if tt.IsSelected(c1Node) {
		t.Fatal("collapsed-away source child stayed selected")
	}
	assertSelectionSubset(t, tt, "source collapse")
}

// TestHygiene_RemovalPrunesSelection: static DeleteNode and source
// ChangeRemove both drop the row from the selection.
func TestHygiene_RemovalPrunesSelection(t *testing.T) {
	gridTheme(t)
	t.Run("static", func(t *testing.T) {
		tt, rows := filterTree(t)
		tt.Select(rows["Banana"])
		tt.Select(rows["Cherry"])
		if !tt.DeleteNode(rows["Banana"]) {
			t.Fatal("DeleteNode refused Banana")
		}
		if tt.IsSelected(rows["Banana"]) {
			t.Fatal("deleted row stayed selected")
		}
		if !tt.IsSelected(rows["Cherry"]) {
			t.Fatal("surviving row lost its selection")
		}
		assertSelectionSubset(t, tt, "static delete")
	})
	t.Run("source", func(t *testing.T) {
		tt, src := makeTreeSource([]string{"a", "b", "c"}, nil)
		tt.Selection = SelectionMulti
		nodes := tt.VisibleNodes()
		tt.Select(nodes[0])
		tt.Select(nodes[1])
		src.Remove("a")
		if got := len(tt.VisibleNodes()); got != 2 {
			t.Fatalf("visible after Remove = %d, want 2", got)
		}
		assertSelectionSubset(t, tt, "source remove")
		if got := tt.SelectionCount(); got != 1 {
			t.Fatalf("SelectionCount after Remove = %d, want 1", got)
		}
	})
}

// TestHygiene_SortKeepsSelection: re-sorting keeps every selected row.
func TestHygiene_SortKeepsSelection(t *testing.T) {
	gridTheme(t)
	tt, rows := filterTree(t)
	cols := tt.Columns()
	cols[0].Sortable = true
	tt.SetColumns(cols)
	tt.Select(rows["Cherry"])
	tt.Select(rows["Apple"])
	tt.toggleSort(0)
	tt.toggleSort(0)
	if !tt.IsSelected(rows["Cherry"]) || !tt.IsSelected(rows["Apple"]) {
		t.Fatal("sorting dropped selected rows")
	}
	assertSelectionSubset(t, tt, "sort")
}

// TestHygiene_RefetchKeepsSelectionByKey: a reload preserves selection for
// surviving keys and prunes keys the refetch dropped.
func TestHygiene_RefetchKeepsSelectionByKey(t *testing.T) {
	gridTheme(t)
	tt, src := makeTreeSource([]string{"a", "b", "c"}, nil)
	tt.Selection = SelectionMulti
	var bNode *TreeNode
	for _, n := range tt.VisibleNodes() {
		if n.Label == "b" {
			bNode = n
		}
	}
	tt.Select(bNode)
	src.Reload()
	if !tt.IsSelected(bNode) {
		t.Fatal("reload dropped the selection for a surviving key")
	}
	assertSelectionSubset(t, tt, "reload")
	// Now drop "b" from the backing slice and reload: the selection must go.
	src.Items = []string{"a", "c"}
	src.Reload()
	if tt.IsSelected(bNode) {
		t.Fatal("reload kept the selection for a key the refetch dropped")
	}
	assertSelectionSubset(t, tt, "reload without key")
}

// TestHygiene_ReloadInFlightKeepsSelection: while a reload's pages are
// still arriving, the retained selection is kept (it is refetching, not
// gone); it applies against the completed level.
func TestHygiene_ReloadInFlightKeepsSelection(t *testing.T) {
	gridTheme(t)
	src := &gatedSource{rows: gatedRows("g", 5)}
	tt := NewTree("hg")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = SelectionMulti
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 400})
	src.answerAll()
	var target *TreeNode
	for _, n := range tt.VisibleNodes() {
		if n.Label == "ga" {
			target = n
		}
	}
	if target == nil {
		t.Fatal("fixture must list ga")
	}
	tt.Select(target)
	src.changes.Publish(Change{Kind: ChangeReload, Parent: ""})
	if len(src.pending) == 0 {
		t.Fatal("reload must re-request the root page")
	}
	if !tt.IsSelected(target) {
		t.Fatal("in-flight reload pruned a selection that is still loading")
	}
	src.answerAll()
	if !tt.IsSelected(target) {
		t.Fatal("completed reload dropped the selection for a surviving key")
	}
	assertSelectionSubset(t, tt, "reload completed")
}
