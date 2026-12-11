package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// makeTreeSource returns a SliceSource[string] wired with predictable
// Key/Row callbacks, plus a freshly-built Tree with the source attached.
// Synchronous Children means SetSource fills tt.visible before returning.
func makeTreeSource(items []string, cols []TreeColumn) (*Tree, *SliceSource[string]) {
	src := &SliceSource[string]{
		Items: items,
		Cols:  cols,
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt := NewTree("tree-src")
	tt.SetSource(src)
	return tt, src
}

// TestTree_SetSourceAdoptsColumnsAndRows confirms columns travel with
// the source and the visible list reflects the initial page.
func TestTree_SetSourceAdoptsColumnsAndRows(t *testing.T) {
	cols := []TreeColumn{{Title: "Name"}, {Title: "Action"}}
	tt, _ := makeTreeSource([]string{"a", "b", "c"}, cols)
	if len(tt.Columns()) != 2 || tt.Columns()[0].Title != "Name" {
		t.Fatalf("Columns not adopted: %+v", tt.Columns())
	}
	if got := len(tt.VisibleNodes()); got != 3 {
		t.Fatalf("visible after sync SetSource: got %d want 3", got)
	}
	for i, want := range []string{"a", "b", "c"} {
		if tt.VisibleNodes()[i].Label != want {
			t.Fatalf("row %d label: got %q want %q", i, tt.VisibleNodes()[i].Label, want)
		}
	}
}

// TestTree_SourceUpdatePreservesSelection covers the row-update path: a
// selected node's pointer identity must survive an Update so Selected
// stays valid, and the cell cache is invalidated so the new Label
// renders.
func TestTree_SourceUpdatePreservesSelection(t *testing.T) {
	tt, src := makeTreeSource([]string{"a", "b"}, nil)
	tt.CellFor = func(n *TreeNode, _ int) core.Widget {
		return NewLabel(n.Label+"_cell", n.Label)
	}
	target := tt.VisibleNodes()[1]
	tt.ClearSelection()
	tt.Select(target)
	_ = tt.cellFor(target, 0) // populate cache
	src.Update("b", "BIG")
	if !tt.selected[target] {
		t.Fatal("Update broke Selected (pointer identity invariant)")
	}
	if target.Label != "BIG" {
		t.Fatalf("Update did not refresh Label: %q", target.Label)
	}
	// Cell cache should have been invalidated for the updated node so the
	// new Label renders next Layout.
	if _, ok := tt.cells[cellKey{node: target, col: 0}]; ok {
		t.Fatal("Update did not invalidate cell cache for the updated row")
	}
}

// TestTree_SourceRemoveDropsSelection is the only sanctioned mid-life
// node departure: ChangeRemove must drop the row from Selected so the
// package invariant holds.
func TestTree_SourceRemoveDropsSelection(t *testing.T) {
	tt, src := makeTreeSource([]string{"a", "b", "c"}, nil)
	target := tt.VisibleNodes()[1]
	tt.ClearSelection()
	tt.Select(target)
	src.Remove("b")
	if tt.selected[target] {
		t.Fatal("Remove left removed node in Selected (invariant violation)")
	}
	if got := len(tt.VisibleNodes()); got != 2 {
		t.Fatalf("visible after Remove: got %d want 2", got)
	}
	for _, n := range tt.VisibleNodes() {
		if n == target {
			t.Fatal("removed node still in visible list")
		}
	}
}

// TestTree_SourceInsertAtIndex confirms a precise Insert delta splices
// the new row into the visible list at the right index without disturbing
// the rest of the rows.
func TestTree_SourceInsertAtIndex(t *testing.T) {
	tt, src := makeTreeSource([]string{"a", "c"}, nil)
	src.Insert(1, "b")
	want := []string{"a", "b", "c"}
	if got := len(tt.VisibleNodes()); got != len(want) {
		t.Fatalf("visible after Insert: got %d want %d", got, len(want))
	}
	for i, w := range want {
		if tt.VisibleNodes()[i].Label != w {
			t.Fatalf("row %d after Insert: got %q want %q", i, tt.VisibleNodes()[i].Label, w)
		}
	}
}

// TestTree_SourceReloadKeepsSelectedNode confirms a coarse Reload re-
// pages from scratch but preserves the *TreeNode for currently-selected
// rows so Selected stays valid.
func TestTree_SourceReloadKeepsSelectedNode(t *testing.T) {
	tt, src := makeTreeSource([]string{"a", "b", "c"}, nil)
	target := tt.VisibleNodes()[1]
	tt.ClearSelection()
	tt.Select(target)
	src.Reload()
	// 'b' is still in the slice so the same *TreeNode pointer should
	// re-attach after the page refetch.
	if !tt.selected[target] {
		t.Fatal("Reload did not preserve Selected pointer for surviving row")
	}
}

// TestTree_SetSourceTwiceUnsubscribesFirst guards against publisher leaks
// — after SetSource(src2), src1's Publish must not drive the tree.
func TestTree_SetSourceTwiceUnsubscribesFirst(t *testing.T) {
	tt, src1 := makeTreeSource([]string{"a"}, nil)
	src2 := &SliceSource[string]{
		Items: []string{"x", "y"},
		Key:   func(s string) RowKey { return RowKey(s) },
		Row:   func(s string) Row { return Row{Key: RowKey(s), Label: s} },
	}
	tt.SetSource(src2)
	beforeLen := len(tt.VisibleNodes())
	// Publishing on the OLD source must be ignored.
	src1.Append("ghost")
	if got := len(tt.VisibleNodes()); got != beforeLen {
		t.Fatalf("old source's publish drove the tree after SetSource: got %d want %d", got, beforeLen)
	}
}

// TestTree_SetSourceNilReturnsToStatic verifies SetSource(nil) detaches
// the source cleanly so the tree can be driven by Root / SetRoot again.
func TestTree_SetSourceNilReturnsToStatic(t *testing.T) {
	tt, _ := makeTreeSource([]string{"a", "b"}, nil)
	tt.SetSource(nil)
	if tt.source != nil {
		t.Fatalf("Source not cleared: %#v", tt.source)
	}
	// this test pins the SetSource(nil) static
	// fallback; the SetRoot below IS the static path under test.
	tt.SetRoot(&TreeNode{Label: "r", Expanded: true, Children: []*TreeNode{{Label: "x"}}})
	if got := len(tt.VisibleNodes()); got != 2 {
		t.Fatalf("static mode after SetSource(nil): got %d visible want 2", got)
	}
}

// TestTree_SourceStreamingTrailingSentinel covers Total == -1: the
// flatten emits len(loaded)+1 rows, the trailing slot is a skeleton
// sentinel, and isSourceSentinel reports true for it.
func TestTree_SourceStreamingTrailingSentinel(t *testing.T) {
	// Streaming source: reports Total=-1 and exhausts only when the page
	// returns zero rows. We hand back the same 2 rows on offset==0 and an
	// empty page beyond.
	src := &streamSource{
		page0: []Row{
			{Key: "a", Label: "a"},
			{Key: "b", Label: "b"},
		},
	}
	tt := NewTree("tree-src-streaming")
	tt.SetSource(src)
	// Two loaded rows + one trailing skeleton slot until exhausted.
	visible := tt.VisibleNodes()
	if len(visible) != 3 {
		t.Fatalf("streaming visible: got %d want 3 (2 loaded + 1 sentinel)", len(visible))
	}
	if !tt.isSourceSentinel(visible[2]) {
		t.Fatal("trailing slot should be a source sentinel")
	}
	if tt.isSourceSentinel(visible[0]) {
		t.Fatal("first loaded row should not be a sentinel")
	}
}

// TestTree_SourceDeleteNodeFiresOnDelete confirms that in Source mode the
// "✕" / Delete path fires OnDelete — so the consumer can issue the backend
// mutation — instead of silently failing as it would if DeleteNode tried
// to detach the row from the absent static Root tree.
func TestTree_SourceDeleteNodeFiresOnDelete(t *testing.T) {
	tt, _ := makeTreeSource([]string{"a", "b", "c"}, nil)
	tt.Deletable = true
	var got *TreeNode
	calls := 0
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind != RowsDeleted {
			return
		}
		got = ev.Node
		calls++
	})

	target := tt.VisibleNodes()[1]
	tt.ClearSelection()
	tt.Select(target)

	if !tt.DeleteNode(target) {
		t.Fatal("DeleteNode returned false for a source-mode row")
	}
	if calls != 1 || got != target {
		t.Fatalf("OnDelete fired %d times with %v, want once with the target node", calls, got)
	}
	if tt.selected[target] {
		t.Error("DeleteNode left the row in Selected")
	}
	// The row is still source-tracked: DeleteNode must not detach it — the
	// source drops it when the backend mutation is reported.
	if k := tt.RowKeyOf(target); k != "b" {
		t.Errorf("RowKeyOf(target)=%q, want b — node should still be source-tracked", k)
	}
}

// TestTree_SourceDeleteNodeRejectsSentinel confirms a not-yet-loaded
// skeleton row cannot be deleted.
func TestTree_SourceDeleteNodeRejectsSentinel(t *testing.T) {
	src := &streamSource{page0: []Row{{Key: "a", Label: "a"}}}
	tt := NewTree("tree-src-del-sentinel")
	tt.SetSource(src)
	tt.Deletable = true
	called := false
	tt.SubscribeRowsChanged(func(ev RowsChanged) {
		if ev.Kind == RowsDeleted {
			called = true
		}
	})

	visible := tt.VisibleNodes()
	sentinel := visible[len(visible)-1]
	if tt.DeleteNode(sentinel) {
		t.Error("DeleteNode should reject a skeleton sentinel row")
	}
	if called {
		t.Error("OnDelete fired for a sentinel row")
	}
}

// streamSource simulates a cursor / Relay backend: page0 returns the
// initial rows with Total=-1; further offsets return an empty page so
// exhausted flips true. Mutations / kids are not exercised.
type streamSource struct {
	page0   []Row
	changes core.Publisher[Change]
	fetched bool
}

func (s *streamSource) Columns() []TreeColumn            { return nil }
func (s *streamSource) Changes() *core.Publisher[Change] { return &s.changes }
func (s *streamSource) Page(parent RowKey, offset, limit int, done func(Page, error)) {
	if parent != "" {
		done(Page{Total: -1}, nil)
		return
	}
	if !s.fetched && offset == 0 {
		s.fetched = true
		done(Page{Items: s.page0, Total: -1}, nil)
		return
	}
	done(Page{Total: -1}, nil)
}
