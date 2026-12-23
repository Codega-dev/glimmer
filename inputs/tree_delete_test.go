package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestTree_DeleteNode_DetachesAndFiresCallback covers the programmatic
// path: DeleteNode removes the node from its parent's Children, drops it
// from Selected, re-flattens, and fires OnDelete with the detached node.
func TestTree_DeleteNode_DetachesAndFiresCallback(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	root := &TreeNode{Expanded: true}
	for i := 0; i < 3; i++ {
		root.Children = append(root.Children, &TreeNode{Label: "row" + strconv.Itoa(i)})
	}
	// DeleteNode detaches from the static graph;
	// sourced rows leave through the backend (ChangeRemove). This pins the
	// static detach contract until the engine goes.
	tt.SetRoot(root)
	tt.Deletable = true
	var deleted *TreeNode
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind == RowsDeleted {
			deleted = ev.Node
		}
	})

	victim := tt.visible[1]
	tt.ClearSelection()
	tt.Select(victim)

	if !tt.DeleteNode(victim) {
		t.Fatalf("DeleteNode returned false on a reachable node")
	}
	if deleted != victim {
		t.Errorf("OnDelete fired with %v, want the removed node", deleted)
	}
	if len(tt.VisibleNodes()) != 2 {
		t.Errorf("after delete: %d visible rows, want 2", len(tt.VisibleNodes()))
	}
	if tt.selected[victim] {
		t.Errorf("deleted node still in Selected")
	}
	for _, n := range tt.VisibleNodes() {
		if n == victim {
			t.Errorf("deleted node still visible")
		}
	}
}

// TestTree_DeleteNode_RejectsRoot confirms the Root node is never
// removable — DeleteNode is a no-op and returns false.
func TestTree_DeleteNode_RejectsRoot(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	root := &TreeNode{Expanded: true}
	root.Children = append(root.Children, &TreeNode{Label: "a"}, &TreeNode{Label: "b"})
	// root irremovability is a static-graph
	// property; sourced trees have no root node to attempt.
	tt.SetRoot(root)
	tt.Deletable = true
	called := false
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind == RowsDeleted {
			called = true
		}
	})
	if tt.DeleteNode(tt.Root()) {
		t.Errorf("DeleteNode(Root) returned true")
	}
	if called {
		t.Errorf("OnDelete fired for a Root delete attempt")
	}
}

// TestTree_DeleteKey_DoesNothing pins down the deliberate omission: the
// Delete and Backspace keys are NOT bound to row removal even on a
// Deletable tree with a selection. Losing a row to a stray keystroke is
// too costly; the hover ✕ button is the only delete affordance.
func TestTree_DeleteKey_DoesNothing(t *testing.T) {
	for _, k := range []core.Key{core.KeyDelete, core.KeyBackspace} {
		tt := flatTree(3)
		tt.Deletable = true
		tt.ClearSelection()
		tt.Select(tt.visible[1])
		tt.OnKeyDown(&core.KeyEvent{Key: k})
		if len(tt.VisibleNodes()) != 3 {
			t.Errorf("key %v removed rows: %d visible, want 3", k, len(tt.VisibleNodes()))
		}
	}
}

// TestTree_DeleteButton_HoverRevealedAndRemovesRow covers the pointer
// path: the hovered row exposes a Button (Icon variant) in Children() / lays
// it out in rowDeleteRect, and triggering that button removes the row.
func TestTree_DeleteButton_HoverRevealedAndRemovesRow(t *testing.T) {
	tt := NewTree("tt")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	root := &TreeNode{Expanded: true}
	for i := 0; i < 3; i++ {
		root.Children = append(root.Children, &TreeNode{Label: "row" + strconv.Itoa(i)})
	}
	// per DeleteNode above: the hover-✕ path ends
	// in the static detach.
	tt.SetRoot(root)
	tt.Deletable = true
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 60})
	victim := tt.visible[1]
	tt.hot = victim // simulate hover

	dr := tt.rowDeleteRect(1)
	if dr.IsEmpty() {
		t.Fatalf("rowDeleteRect(1) empty for a hovered, deletable row")
	}
	// The hot row's delete button should be among Children() so the
	// dispatcher can route a click to it.
	var btn core.Widget
	for _, ch := range tt.Children() {
		if _, ok := ch.(*Button); ok {
			btn = ch
		}
	}
	if btn == nil {
		t.Fatalf("hovered row's delete IconButton not exposed in Children()")
	}
	ib := btn.(*Button)
	ib.Enabled = true
	ib.TriggerClick()
	if len(tt.VisibleNodes()) != 2 {
		t.Errorf("delete button didn't remove the row: %d rows", len(tt.VisibleNodes()))
	}
	for _, n := range tt.VisibleNodes() {
		if n == victim {
			t.Errorf("victim row still present after delete-button click")
		}
	}
}

// TestTree_DeleteRect_OnlyOnHotRow confirms the ✕ affordance is hidden
// on rows that aren't hovered and on subheader rows.
func TestTree_DeleteRect_OnlyOnHotRow(t *testing.T) {
	tt := flatTree(3)
	tt.Deletable = true
	tt.hot = tt.visible[2]
	if !tt.rowDeleteRect(0).IsEmpty() {
		t.Errorf("rowDeleteRect(0) non-empty when row 0 isn't hot")
	}
	if tt.rowDeleteRect(2).IsEmpty() {
		t.Errorf("rowDeleteRect(2) empty when row 2 is hot")
	}
	tt.visible[2].IsSubheader = true
	if !tt.rowDeleteRect(2).IsEmpty() {
		t.Errorf("rowDeleteRect on a subheader row should be empty")
	}
}
