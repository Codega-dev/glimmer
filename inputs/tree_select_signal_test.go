package inputs

import "testing"

// TestTree_MouseSelect_FiresSelectionChanged is the regression for "clicking
// the sidebar doesn't open the page." The mouse selection path (selectNode)
// updated the selection and fired the OnSelect callback but never published
// SubscribeSelectionChanged, so pub/sub consumers (the wiki sidebar, data
// binding's SelectedRowKey) stayed dead on click.
func TestTree_MouseSelect_FiresSelectionChanged(t *testing.T) {
	tt := NewTree("t")
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "a", Label: "a"},
		{Key: "b", Label: "b"},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})
	a := selNode(t, tt, "a")
	b := selNode(t, tt, "b")

	fired := 0
	var last *TreeNode
	tt.SubscribeSelectionChanged(func(n *TreeNode) { fired++; last = n })

	tt.selectNode(a, 0)
	if fired != 1 {
		t.Fatalf("selecting a published %d times, want 1", fired)
	}
	if last != a {
		t.Fatalf("signal payload = %v, want node a", last)
	}
	if got := tt.SelectedNodes(); len(got) != 1 || got[0] != a {
		t.Fatalf("SelectedNodes after click = %v, want [a]", got)
	}

	// Re-clicking the already-selected node is not a change → no republish.
	tt.selectNode(a, 0)
	if fired != 1 {
		t.Errorf("re-selecting a published again (%d), want still 1", fired)
	}

	// Clicking a different node is a change → publishes the new node.
	tt.selectNode(b, 0)
	if fired != 2 {
		t.Errorf("selecting b published %d times, want 2", fired)
	}
	if last != b {
		t.Errorf("signal payload after selecting b = %v, want node b", last)
	}
}

// TestTree_SelectionNone_DoesNotPublish guards the early-out: a SelectionNone
// tree never selects, so clicks must not publish.
func TestTree_SelectionNone_DoesNotPublish(t *testing.T) {
	tt := NewTree("t")
	tt.Selection = SelectionNone
	tt.SetSource(&SliceSource[Row]{Items: []Row{
		{Key: "a", Label: "a"},
	}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}})
	a := selNode(t, tt, "a")

	fired := 0
	tt.SubscribeSelectionChanged(func(*TreeNode) { fired++ })
	tt.selectNode(a, 0)
	if fired != 0 {
		t.Errorf("SelectionNone published %d times, want 0", fired)
	}
}
