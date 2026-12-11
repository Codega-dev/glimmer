package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// routedGraph builds two far-apart clusters: A-B in one, C-D in another, plus
// a long A-C edge. The clusters are thousands of units apart so moving a node
// in one can never disturb a route wholly inside the other.
func routedGraph(t *testing.T) *Graph {
	t.Helper()
	g := NewGraph("g")
	for _, n := range []GraphNode{
		{NodeID: "A", X: 0, Y: 0, W: 100, H: 60},
		{NodeID: "B", X: 300, Y: 0, W: 100, H: 60},
		{NodeID: "C", X: 5000, Y: 5000, W: 100, H: 60},
		{NodeID: "D", X: 5300, Y: 5000, W: 100, H: 60},
	} {
		if err := g.AddNode(&GraphNode{
			NodeID: n.NodeID, X: n.X, Y: n.Y, W: n.W, H: n.H,
		}); err != nil {
			t.Fatalf("AddNode %s: %v", n.NodeID, err)
		}
	}
	for _, e := range [][2]string{{"A", "B"}, {"C", "D"}, {"A", "C"}} {
		if err := g.AddEdge(&GraphEdge{FromID: e[0], ToID: e[1], Style: EdgeManhattan}); err != nil {
			t.Fatalf("AddEdge %v: %v", e, err)
		}
	}
	if routes := g.avoidEdgeRoutes(); len(routes) != 3 {
		t.Fatalf("setup: routed %d edges, want 3", len(routes))
	}
	return g
}

func snapshotRoutes(g *Graph) map[string][]pointF {
	out := make(map[string][]pointF, len(g.cachedRoutes))
	for id, pts := range g.cachedRoutes {
		cp := make([]pointF, len(pts))
		copy(cp, pts)
		out[id] = cp
	}
	return out
}

func samePolyline(a, b []pointF) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestGraph_MoveMarksNodesNotFullCache pins the drag-perf contract: moving a
// node must not flip the full routesDirty flag, or every drag mousemove pays
// a whole-diagram re-route (the UML-page freeze at 78 edges).
func TestGraph_MoveMarksNodesNotFullCache(t *testing.T) {
	g := routedGraph(t)
	g.SetNodePosition("B", 310, 10)
	if g.routesDirty {
		t.Error("SetNodePosition flipped routesDirty; a move must only mark dirtyNodes")
	}
	if !g.dirtyNodes["B"] {
		t.Error("SetNodePosition did not mark B in dirtyNodes")
	}
}

// TestGraph_IncrementalRoutingKeepsUnaffectedRoutes moves one node and
// checks the merge: the far cluster's route is byte-identical, every edge
// still has a route, and the dirty set drains.
func TestGraph_IncrementalRoutingKeepsUnaffectedRoutes(t *testing.T) {
	g := routedGraph(t)
	before := snapshotRoutes(g)

	g.SetNodePosition("B", 310, 10)
	after := g.avoidEdgeRoutes()

	if len(after) != 3 {
		t.Fatalf("after incremental: %d routes, want 3 (no edge may lose its route)", len(after))
	}
	// C-D lives thousands of units from B: its route must be reused verbatim.
	cdID := ""
	for _, e := range g.edges {
		if e.FromID == "C" && e.ToID == "D" {
			cdID = e.EdgeID
		}
	}
	if cdID == "" {
		t.Fatal("setup: C-D edge not found")
	}
	if !samePolyline(before[cdID], after[cdID]) {
		t.Error("C-D route changed after moving B; unaffected routes must be reused verbatim")
	}
	if g.routesDirty || len(g.dirtyNodes) != 0 {
		t.Error("incremental rebuild did not settle the dirty state")
	}
	// A second call with nothing dirty must return the same map without work.
	again := g.avoidEdgeRoutes()
	for id, pts := range after {
		if !samePolyline(pts, again[id]) {
			t.Fatalf("cached call changed route %s", id)
		}
	}
}

// TestGraph_DragSkipsRoutingUntilDrop pins the drag-preview contract: frames
// drawn while nodes are being dragged must not run the router (no full or
// incremental rebuild), so a dense diagram stays interactive mid-drag. The
// pending dirty set survives until the drop, when the next idle draw routes.
func TestGraph_DragSkipsRoutingUntilDrop(t *testing.T) {
	g := routedGraph(t)
	g.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	surf := canvas.NewCPUSurface(800, 600)

	g.SetNodePosition("B", 310, 10)
	g.interaction = isDraggingNodes
	g.Draw(surf)
	if len(g.dirtyNodes) == 0 {
		t.Error("Draw during drag consumed the dirty set; routing must wait for the drop")
	}
	g.interaction = isIdle
	g.Draw(surf)
	if len(g.dirtyNodes) != 0 || g.routesDirty {
		t.Error("idle Draw after the drop did not settle the pending routes")
	}
	if len(g.cachedRoutes) != 3 {
		t.Errorf("after the drop: %d routes, want 3", len(g.cachedRoutes))
	}
}

// node flips the full flag, and the next build routes every edge.
// TestGraph_StructuralChangeStillRebuildsAll guards the other half: adding a
// node flips the full flag, and the next build routes every edge.
func TestGraph_StructuralChangeStillRebuildsAll(t *testing.T) {
	g := routedGraph(t)
	if err := g.AddNode(&GraphNode{NodeID: "E", X: 150, Y: 300, W: 100, H: 60}); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
	if !g.routesDirty {
		t.Fatal("AddNode did not flip routesDirty")
	}
	if routes := g.avoidEdgeRoutes(); len(routes) != 3 {
		t.Fatalf("after full rebuild: %d routes, want 3", len(routes))
	}
	if len(g.dirtyNodes) != 0 {
		t.Error("full rebuild did not clear dirtyNodes")
	}
}

// anchoredFake is a test widget exposing named row anchors at fixed
// widget-local Y values, mirroring how a table card pins each FK
// column to its own row.
type anchoredFake struct {
	*testutil.FakeLeaf
	anchors map[string]int
}

// AnchorY resolves a row anchor to its widget-local Y.
func (a *anchoredFake) AnchorY(anchorID string) (int, bool) {
	y, ok := a.anchors[anchorID]
	return y, ok
}

// anchoredNode adds a node whose widget resolves anchors from at.
func anchoredNode(g *Graph, id string, x, y, w, h int, at map[string]int) {
	_ = g.AddNode(&GraphNode{NodeID: id, X: x, Y: y, W: w, H: h})
	g.SetNodeWidget(id, &anchoredFake{FakeLeaf: testutil.NewFakeLeaf(id, w, h), anchors: at})
}

// fkPair builds two source cards feeding one target card's "id" row,
// the UML shape: distinct source rows, one shared destination anchor.
func fkPair(t *testing.T, exactDst bool) *Graph {
	t.Helper()
	g := NewGraph("g")
	anchoredNode(g, "a", 0, 40, 100, 60, map[string]int{"f": 20})
	anchoredNode(g, "b", 0, 220, 100, 60, map[string]int{"f": 20})
	anchoredNode(g, "t", 400, 100, 120, 100, map[string]int{"id": 50})
	for _, e := range []struct{ id, from string }{{"e1", "a"}, {"e2", "b"}} {
		if err := g.AddEdge(&GraphEdge{
			EdgeID: e.id, FromID: e.from, ToID: "t",
			Style:        EdgeManhattan,
			TargetMarker: MarkerArrow,
			FromAnchor:   "f",
			ToAnchor:     "id",
			ExactDst:     exactDst,
		}); err != nil {
			t.Fatalf("AddEdge %s: %v", e.id, err)
		}
	}
	return g
}

// TestGraph_ExactDstStacksSharedAnchor verifies the ExactDst contract
// end to end: two FK edges into one target anchor terminate at the
// identical tip point instead of fanning into adjacent ports.
func TestGraph_ExactDstStacksSharedAnchor(t *testing.T) {
	g := fkPair(t, true)
	routes := g.avoidEdgeRoutes()
	if len(routes) != 2 {
		t.Fatalf("routed %d edges, want 2", len(routes))
	}
	tip1 := routes["e1"][len(routes["e1"])-1]
	tip2 := routes["e2"][len(routes["e2"])-1]
	if tip1 != tip2 {
		t.Errorf("ExactDst tips diverged: e1 ends at %+v, e2 at %+v", tip1, tip2)
	}
	if want := (pointF{X: 400, Y: 150}); tip1 != want {
		t.Errorf("stacked tip = %+v, want the shared anchor %+v", tip1, want)
	}
}

// TestGraph_PlainAnchorFansSharedAnchor pins the control case: without
// ExactDst the same two edges must still fan into distinct ports, so
// labelled edges sharing a node stay readable.
func TestGraph_PlainAnchorFansSharedAnchor(t *testing.T) {
	g := fkPair(t, false)
	routes := g.avoidEdgeRoutes()
	if len(routes) != 2 {
		t.Fatalf("routed %d edges, want 2", len(routes))
	}
	tip1 := routes["e1"][len(routes["e1"])-1]
	tip2 := routes["e2"][len(routes["e2"])-1]
	if tip1 == tip2 {
		t.Errorf("plain anchored tips stacked at %+v; expected fanned ports", tip1)
	}
}
