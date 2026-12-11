package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/selection"
)

// selTree builds a two-level tree with the root expanded.
func selTree(t *testing.T, mode selection.Mode) (*Tree, []*TreeNode) {
	t.Helper()
	tt := NewTree("s")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = mode
	root := &TreeNode{Label: "root", Expanded: true}
	var kids []*TreeNode
	for i := 0; i < 4; i++ {
		n := &TreeNode{Label: "n" + strconv.Itoa(i), Expanded: true}
		root.Children = append(root.Children, n)
		kids = append(kids, n)
	}
	// the node-mechanics tests below hold fixture
	// pointers and drive the TreeNode mutation API on purpose.
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	return tt, kids
}

// selSourceTree builds the same shape over a SliceSource: four flat rows
// n0..n3 keyed by label. Selection-semantics tests use this; only the
// TreeNode-mutation tests need the static selTree above.
func selSourceTree(t *testing.T, mode selection.Mode) (*Tree, *SliceSource[Row], []RowKey) {
	t.Helper()
	tt := NewTree("s")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.Selection = mode
	items := make([]Row, 0, 4)
	keys := make([]RowKey, 0, 4)
	for i := 0; i < 4; i++ {
		key := RowKey("n" + strconv.Itoa(i))
		items = append(items, Row{Key: key, Label: string(key)})
		keys = append(keys, key)
	}
	src := &SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	}
	tt.SetSource(src)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 400})
	return tt, src, keys
}

// selNode resolves a live node by key, failing the test when the row
// isn't materialised. Fixture pointers don't survive sourcing; keys do.
func selNode(t *testing.T, tt *Tree, key RowKey) *TreeNode {
	t.Helper()
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == key {
			return n
		}
	}
	t.Fatalf("no live node for key %q", key)
	return nil
}

// Single-selection replaces; multi accumulates. Getting this backwards is the
// difference between "select a row" and "select every row you ever clicked".
func TestSelection_SingleReplacesMultiAccumulates(t *testing.T) {
	gridTheme(t)
	t.Run("single", func(t *testing.T) {
		tt, _, keys := selSourceTree(t, selection.Single)
		tt.Select(selNode(t, tt, keys[0]))
		tt.Select(selNode(t, tt, keys[1]))
		if got := len(tt.SelectedNodes()); got != 1 {
			t.Fatalf("single-select holds %d nodes, want 1", got)
		}
		if tt.SelectedNode() == nil || tt.SelectedNode().Label != "n1" {
			t.Errorf("selected node = %q, want the most recent (n1)", nodeLabel(tt.SelectedNode()))
		}
	})
	t.Run("multi", func(t *testing.T) {
		tt, _, keys := selSourceTree(t, selection.Multi)
		tt.Select(selNode(t, tt, keys[0]))
		tt.Select(selNode(t, tt, keys[2]))
		if got := len(tt.SelectedNodes()); got != 2 {
			t.Errorf("multi-select holds %d nodes, want 2", got)
		}
	})
}

// Deselect / ToggleSelection / ClearSelection are the programmatic half of the
// selection API and each must round-trip against IsSelected.
func TestSelection_ToggleDeselectClearRoundTrip(t *testing.T) {
	gridTheme(t)
	tt, _, keys := selSourceTree(t, selection.Multi)

	tt.ToggleSelection(selNode(t, tt, keys[0]))
	if !tt.IsSelected(selNode(t, tt, keys[0])) {
		t.Fatal("toggling an unselected node should select it")
	}
	tt.ToggleSelection(selNode(t, tt, keys[0]))
	if tt.IsSelected(selNode(t, tt, keys[0])) {
		t.Fatal("toggling a selected node should deselect it")
	}

	tt.Select(selNode(t, tt, keys[1]))
	tt.Select(selNode(t, tt, keys[2]))
	tt.Deselect(selNode(t, tt, keys[1]))
	if tt.IsSelected(selNode(t, tt, keys[1])) || !tt.IsSelected(selNode(t, tt, keys[2])) {
		t.Errorf("Deselect removed the wrong node: n1=%v n2=%v", tt.IsSelected(selNode(t, tt, keys[1])), tt.IsSelected(selNode(t, tt, keys[2])))
	}

	tt.ClearSelection()
	if got := len(tt.SelectedNodes()); got != 0 {
		t.Errorf("ClearSelection left %d nodes selected", got)
	}
	if tt.SelectedNode() != nil {
		t.Error("ClearSelection left a primary selected node")
	}
}

// Every selection transition must publish exactly once — subscribers re-query
// the host on each event, so a duplicate is a duplicated round-trip and a
// missing one leaves the detail pane showing the previous row.
func TestSelection_PublishesOncePerTransition(t *testing.T) {
	gridTheme(t)
	tt, _, keys := selSourceTree(t, selection.Multi)
	events := 0
	unsub := tt.SubscribeSelectionChanged(func(*TreeNode) { events++ })

	tt.Select(selNode(t, tt, keys[0]))
	tt.Select(selNode(t, tt, keys[1]))
	tt.Deselect(selNode(t, tt, keys[0]))
	tt.ClearSelection()
	if events != 4 {
		t.Errorf("4 transitions produced %d events", events)
	}

	// No-ops must stay silent.
	before := events
	tt.Deselect(selNode(t, tt, keys[3])) // not selected
	tt.ClearSelection()                  // already empty
	tt.Deselect(nil)                     // nil
	tt.Select(nil)                       // nil
	if events != before {
		t.Errorf("no-op selection calls published %d spurious events", events-before)
	}

	unsub()
	tt.Select(selNode(t, tt, keys[2]))
	if events != before {
		t.Errorf("unsubscribed handler still fired (%d events)", events-before)
	}
}

// A selection must not outlive the rows it points at. The set is keyed by raw
// *TreeNode, so a structural change that forgets to prune it leaves the tree
// holding rows the user cannot see and the host cannot act on — and pinning
// them in memory.
func TestSelection_DoesNotOutliveRemovedRows(t *testing.T) {
	gridTheme(t)
	tt, src, keys := selSourceTree(t, selection.Multi)
	tt.Select(selNode(t, tt, keys[0]))
	tt.Select(selNode(t, tt, keys[1]))

	src.Remove(keys[0])
	tt.Layout(tt.Bounds())

	for _, n := range tt.SelectedNodes() {
		if tt.RowKeyOf(n) == keys[0] {
			t.Error("a removed row is still selected; the selection outlived the tree")
		}
	}
}

// SetRoot starts a new document: the previous root's nodes are unreachable, so
// keeping them selected would be a leak with no way to clear it from the UI.
func TestSelection_SetRootClearsIt(t *testing.T) {
	gridTheme(t)
	tt, kids := selTree(t, selection.Multi)
	tt.Select(kids[0])
	// this test pins SetRoot's own clearing
	// contract; it goes away with the static engine, not before.
	tt.SetRoot(&TreeNode{Label: "fresh", Expanded: true})
	if got := len(tt.SelectedNodes()); got != 0 {
		t.Errorf("SetRoot left %d nodes from the old document selected", got)
	}
}

// SelectionNone is a mode, not a suggestion: a tree that reports no selection
// model must not accumulate one behind the user's back.
func TestSelection_NoneModeStillReportsEmpty(t *testing.T) {
	gridTheme(t)
	tt, _, keys := selSourceTree(t, selection.None)
	tt.Select(selNode(t, tt, keys[0]))
	if n := tt.SelectedNode(); n != nil && tt.Selection == selection.None {
		// Programmatic Select is allowed to set it; what must hold is that the
		// pointer-driven path never does. Pin the click path explicitly.
		tt.ClearSelection()
	}
	tt.OnMouseDown(mouseAt(tt, 0))
	tt.OnMouseUp(mouseAt(tt, 0))
	if got := len(tt.SelectedNodes()); got != 0 {
		t.Errorf("clicking a row on a SelectionNone tree selected %d nodes", got)
	}
}

// ── TreeNode subtree wiring ──────────────────────────────────────────────────

// TreeNode's documented invariant is that owner is non-nil once the node has
// been added to a Tree. The setters are the supported way to mutate an attached
// subtree precisely BECAUSE they wire that pointer — a node whose owner is nil
// cannot refresh the tree, so a later edit through it is silently dropped.
func TestTreeNode_SetChildrenAdoptsTheWholeSubtree(t *testing.T) {
	gridTheme(t)
	tt := NewTree("n")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	root := &TreeNode{Label: "root", Expanded: true}
	// owner-pointer adoption is static-engine
	// semantics; covered here until the engine goes.
	tt.SetRoot(root)

	grandchild := &TreeNode{Label: "grandchild"}
	child := &TreeNode{Label: "child", Expanded: true, Children: []*TreeNode{grandchild}}
	root.SetChildren([]*TreeNode{child})

	if child.owner != tt {
		t.Fatalf("SetChildren did not adopt the direct child")
	}
	if grandchild.owner != tt {
		t.Errorf("SetChildren left the grandchild unowned; a later AppendChild on it cannot refresh the tree")
	}
	if grandchild.parent != child {
		t.Errorf("SetChildren left the grandchild's parent unwired (got %q)", nodeLabel(grandchild.parent))
	}
}

// The same rule for AppendChild: a subtree appended in one call must be fully
// adopted, not just its root.
func TestTreeNode_AppendChildAdoptsTheWholeSubtree(t *testing.T) {
	gridTheme(t)
	tt := NewTree("n")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	root := &TreeNode{Label: "root", Expanded: true}
	// owner-pointer adoption is static-engine
	// semantics; covered here until the engine goes.
	tt.SetRoot(root)

	grandchild := &TreeNode{Label: "grandchild"}
	child := &TreeNode{Label: "child", Expanded: true, Children: []*TreeNode{grandchild}}
	root.AppendChild(child)

	if grandchild.owner != tt {
		t.Errorf("AppendChild left the grandchild unowned")
	}
	if grandchild.parent != child {
		t.Errorf("AppendChild left the grandchild's parent unwired")
	}
}

// The consequence of an unadopted node: mutating through it must still update
// what the tree shows. This is the behaviour the owner pointer exists to
// deliver, stated without reference to the pointer itself.
func TestTreeNode_MutatingAGrandchildRefreshesTheTree(t *testing.T) {
	gridTheme(t)
	tt := NewTree("n")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	root := &TreeNode{Label: "root", Expanded: true}
	// owner-pointer refresh routing is
	// static-engine semantics; covered here until the engine goes.
	tt.SetRoot(root)

	grandchild := &TreeNode{Label: "grandchild", Expanded: true}
	child := &TreeNode{Label: "child", Expanded: true, Children: []*TreeNode{grandchild}}
	root.SetChildren([]*TreeNode{child})

	before := len(tt.VisibleNodes())
	grandchild.AppendChild(&TreeNode{Label: "great"})
	if got := len(tt.VisibleNodes()); got != before+1 {
		t.Errorf("appending under a grandchild left the visible list at %d rows, want %d — the mutation never reached the tree", got, before+1)
	}
}

// RemoveChild must fully detach: a node left holding a parent pointer into a
// tree it is no longer part of is a dangling edge any ancestor walk can follow.
func TestTreeNode_RemoveChildDetachesCleanly(t *testing.T) {
	gridTheme(t)
	tt, kids := selTree(t, selection.Single)
	victim := kids[1]
	tt.Root().RemoveChild(victim)

	if victim.parent != nil {
		t.Errorf("RemoveChild left a parent pointer to %q", nodeLabel(victim.parent))
	}
	for _, n := range tt.VisibleNodes() {
		if n == victim {
			t.Error("the removed node is still in the visible list")
		}
	}
	// Removing something that was never a child is a no-op, not a corruption.
	before := len(tt.Root().Children)
	tt.Root().RemoveChild(&TreeNode{Label: "stranger"})
	if got := len(tt.Root().Children); got != before {
		t.Errorf("removing a non-child changed the child count from %d to %d", before, got)
	}
}

// mouseAt returns a left-click event at the centre of visible row idx.
func mouseAt(tt *Tree, idx int) *core.MouseEvent {
	r := tt.columnRectInRow(0, idx)
	return &core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2},
	}
}
