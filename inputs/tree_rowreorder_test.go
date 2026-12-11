package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func childLabels(n *TreeNode) string {
	ls := make([]string, len(n.Children))
	for i, c := range n.Children {
		ls[i] = c.Label
	}
	return strings.Join(ls, ",")
}

func rrFlatTree(labels ...string) *Tree {
	kids := make([]*TreeNode, len(labels))
	for i, l := range labels {
		kids[i] = &TreeNode{Label: l}
	}
	tt := NewTree("rr")
	tt.SuppressHeader = true
	tt.HideRoot = true
	// MoveNode/MoveNodes reorder the static graph
	// (parent pointers, cycle checks) and DnD arms/drops over it; sourced
	// reorder arrives through the backend. Shared by tree_dnd_test.go and
	// tree_dropgap_test.go.
	tt.SetRoot(&TreeNode{Expanded: true, Children: kids})
	return tt
}

func TestMoveNode_SameParentDown(t *testing.T) {
	tt := rrFlatTree("A", "B", "C", "D")

	tt.MoveNode(tt.Root().Children[1], tt.Root(), 3)
	if got := childLabels(tt.Root()); got != "A,C,B,D" {
		t.Fatalf("same-parent down: got %q, want A,C,B,D", got)
	}
}

func TestMoveNode_SameParentUp(t *testing.T) {
	tt := rrFlatTree("A", "B", "C", "D")

	tt.MoveNode(tt.Root().Children[3], tt.Root(), 1)
	if got := childLabels(tt.Root()); got != "A,D,B,C" {
		t.Fatalf("same-parent up: got %q, want A,D,B,C", got)
	}
}

func TestMoveNode_NoOpDoesNotFire(t *testing.T) {
	tt := rrFlatTree("A", "B", "C")
	fires := 0
	tt.SubscribeDesignerRowMoved(func(DesignerRowMovedEvent) { fires++ })

	tt.MoveNode(tt.Root().Children[1], tt.Root(), 1)
	if got := childLabels(tt.Root()); got != "A,B,C" {
		t.Fatalf("no-op changed order: got %q", got)
	}
	if fires != 0 {
		t.Fatalf("OnRowMoved fired %d times on a no-op", fires)
	}
}

func TestMoveNode_ReparentInto(t *testing.T) {
	tt := rrFlatTree("A", "B", "C", "D")
	a, c := tt.Root().Children[0], tt.Root().Children[2]

	tt.MoveNode(c, a, len(a.Children))
	if got := childLabels(tt.Root()); got != "A,B,D" {
		t.Fatalf("root after reparent: got %q, want A,B,D", got)
	}
	if got := childLabels(a); got != "C" {
		t.Fatalf("A's children: got %q, want C", got)
	}
	if c.parent != a {
		t.Fatalf("C.parent not repointed to A")
	}
}

func TestMoveNode_CycleRejected(t *testing.T) {
	tt := rrFlatTree("A", "B")
	a := tt.Root().Children[0]
	x := &TreeNode{Label: "X"}
	a.AppendChild(x)

	tt.MoveNode(a, x, 0)
	if got := childLabels(tt.Root()); got != "A,B" {
		t.Fatalf("root changed on cycle: got %q", got)
	}
	if got := childLabels(x); got != "" {
		t.Fatalf("X gained a child on a cycle move: got %q", got)
	}
	if a.parent != tt.Root() {
		t.Fatalf("A.parent corrupted by rejected cycle move")
	}
}

func TestMoveNodes_MultiContiguous(t *testing.T) {
	tt := rrFlatTree("A", "B", "C", "D")
	r := tt.Root()

	tt.MoveNodes([]*TreeNode{r.Children[1], r.Children[3]}, r, 0)
	if got := childLabels(r); got != "B,D,A,C" {
		t.Fatalf("multi contiguous: got %q, want B,D,A,C", got)
	}
}

func TestMoveNodes_PrunesInSetDescendant(t *testing.T) {
	tt := rrFlatTree("A", "E")
	a := tt.Root().Children[0]
	x := &TreeNode{Label: "X"}
	a.AppendChild(x)

	tt.MoveNodes([]*TreeNode{a, x}, tt.Root(), 2)
	if got := childLabels(tt.Root()); got != "E,A" {
		t.Fatalf("root after prune-move: got %q, want E,A", got)
	}
	if got := childLabels(a); got != "X" {
		t.Fatalf("A lost its carried child: got %q, want X", got)
	}
}

func TestMoveNodes_CrossTreeReownsSubtree(t *testing.T) {
	src := NewTree("src")
	src.SuppressHeader = true
	p := &TreeNode{Label: "P", Children: []*TreeNode{{Label: "X"}}}
	// cross-tree MoveNodes re-owns static owner
	// pointers; sourced rows never move between graphs.
	src.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{p}})

	dst := rrFlatTree("Q")

	dst.MoveNodes([]*TreeNode{p}, dst.Root(), len(dst.Root().Children))

	if got := childLabels(src.Root()); got != "" {
		t.Fatalf("source root still holds moved node: got %q", got)
	}
	if got := childLabels(dst.Root()); got != "Q,P" {
		t.Fatalf("dest root: got %q, want Q,P", got)
	}
	if p.owner != dst || p.parent != dst.Root() {
		t.Fatalf("P not re-owned/re-parented to dest")
	}
	if p.Children[0].owner != dst {
		t.Fatalf("descendant X keeps stale owner after cross-tree move")
	}
}

func TestMoveNode_FiresSignalWithFinalIndex(t *testing.T) {
	tt := rrFlatTree("A", "B", "C", "D")
	var gotNode, gotParent *TreeNode
	gotIndex := -1
	tt.SubscribeDesignerRowMoved(func(ev DesignerRowMovedEvent) { gotNode, gotParent, gotIndex = ev.Node, ev.NewParent, ev.Index })
	b := tt.Root().Children[1]
	tt.MoveNode(b, tt.Root(), 3)
	if gotNode != b || gotParent != tt.Root() || gotIndex != 2 {
		t.Fatalf("RowMoved(node,parent,index) = (%v,%v,%d), want (B,root,2)", gotNode != nil, gotParent != nil, gotIndex)
	}
}

func layoutFlat(t *testing.T, labels ...string) *Tree {
	t.Helper()
	tt := rrFlatTree(labels...)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 400})
	return tt
}

func TestRowDropTargetAt_FlatMidpointSplit(t *testing.T) {
	tt := layoutFlat(t, "a", "b", "c")
	rh := tt.rowHOf(1)
	bt := tt.bodyTop()

	if row, zone, ok := tt.rowDropTargetAt(render.Point{X: 10, Y: bt + rh + 2}, RowReorderFlat); !ok || row != 1 || zone != RowDropBefore {
		t.Fatalf("upper row1 flat: (row %d zone %d ok %v), want (1,before,true)", row, zone, ok)
	}
	if row, zone, ok := tt.rowDropTargetAt(render.Point{X: 10, Y: bt + rh + rh - 2}, RowReorderFlat); !ok || row != 1 || zone != RowDropAfter {
		t.Fatalf("lower row1 flat: (row %d zone %d ok %v), want (1,after,true)", row, zone, ok)
	}
}

func TestRowDropTargetAt_HierarchicalIntoBand(t *testing.T) {
	tt := layoutFlat(t, "a", "b", "c")
	rh := tt.rowHOf(1)
	bt := tt.bodyTop()

	if row, zone, ok := tt.rowDropTargetAt(render.Point{X: 10, Y: bt + rh + rh/2}, RowReorderHierarchical); !ok || row != 1 || zone != RowDropInto {
		t.Fatalf("mid row1 hier: (row %d zone %d ok %v), want (1,into,true)", row, zone, ok)
	}

	if _, zone, _ := tt.rowDropTargetAt(render.Point{X: 10, Y: bt + rh + rh/2}, RowReorderFlat); zone == RowDropInto {
		t.Fatalf("flat mode produced an into zone at the midpoint")
	}
}

func TestRowDropTargetAt_ScrollAware(t *testing.T) {
	tt := layoutFlat(t, "a", "b", "c", "d")
	rh := tt.rowHOf(1)
	p := render.Point{X: 10, Y: tt.bodyTop() + rh + rh/2}
	if row, _, ok := tt.rowDropTargetAt(p, RowReorderFlat); !ok || row != 1 {
		t.Fatalf("pre-scroll: row %d ok %v, want 1", row, ok)
	}
	tt.ScrollY = rh
	if row, _, ok := tt.rowDropTargetAt(p, RowReorderFlat); !ok || row != 2 {
		t.Fatalf("post-scroll: row %d ok %v, want 2 (scroll not accounted for)", row, ok)
	}
}

func TestRowDropTargetAt_EdgesAndEmpty(t *testing.T) {
	tt := layoutFlat(t, "a", "b")

	if _, _, ok := tt.rowDropTargetAt(render.Point{X: 10, Y: tt.bodyTop() - 5}, RowReorderFlat); ok {
		t.Fatalf("point above first row reported a target")
	}

	if row, zone, ok := tt.rowDropTargetAt(render.Point{X: 10, Y: tt.bodyTop() + 10000}, RowReorderFlat); !ok || row != 1 || zone != RowDropAfter {
		t.Fatalf("below last: (row %d zone %d ok %v), want (1,after,true)", row, zone, ok)
	}

	empty := NewTree("empty")
	empty.SuppressHeader = true
	empty.HideRoot = true
	emptySrc := &SliceSource[Row]{Items: []Row{}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	empty.SetSource(emptySrc)

	empty.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	if _, _, ok := empty.rowDropTargetAt(render.Point{X: 5, Y: 5}, RowReorderFlat); ok {
		t.Fatalf("empty tree reported a drop target")
	}
}

func TestResolveInsert_SiblingAndInto(t *testing.T) {
	tt := rrFlatTree("A", "B", "C")

	if p, i, ok := tt.resolveInsert(1, RowDropBefore); !ok || p != tt.Root() || i != 1 {
		t.Fatalf("before B: (parent=root? %v, i %d, ok %v), want (true,1,true)", p == tt.Root(), i, ok)
	}

	if p, i, ok := tt.resolveInsert(1, RowDropAfter); !ok || p != tt.Root() || i != 2 {
		t.Fatalf("after B: (parent=root? %v, i %d, ok %v), want (true,2,true)", p == tt.Root(), i, ok)
	}

	if p, i, ok := tt.resolveInsert(1, RowDropInto); !ok || p != tt.Root().Children[1] || i != 0 {
		t.Fatalf("into B: (parent=B? %v, i %d, ok %v), want (true,0,true)", p == tt.Root().Children[1], i, ok)
	}

	if p, i, ok := tt.resolveInsert(99, RowDropAfter); !ok || p != tt.Root() || i != 3 {
		t.Fatalf("oob row: (parent=root? %v, i %d, ok %v), want (true,3,true)", p == tt.Root(), i, ok)
	}
}
