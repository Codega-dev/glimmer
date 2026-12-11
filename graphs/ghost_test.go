package graphs

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// ghostGraph builds A→B→C in a row with explicit sizes (no widget layout
// needed) and primes the route cache.
func ghostGraph(t *testing.T) *Graph {
	t.Helper()
	g := NewGraph("g")
	for _, n := range []GraphNode{
		{NodeID: "A", X: 0, Y: 0, W: 100, H: 60},
		{NodeID: "B", X: 300, Y: 0, W: 100, H: 60},
		{NodeID: "C", X: 600, Y: 0, W: 100, H: 60},
	} {
		if err := g.AddNode(&GraphNode{
			NodeID: n.NodeID, X: n.X, Y: n.Y, W: n.W, H: n.H,
		}); err != nil {
			t.Fatalf("AddNode %s: %v", n.NodeID, err)
		}
	}
	for _, e := range [][2]string{{"A", "B"}, {"B", "C"}} {
		if err := g.AddEdge(&GraphEdge{FromID: e[0], ToID: e[1], Style: EdgeManhattan}); err != nil {
			t.Fatalf("AddEdge %v: %v", e, err)
		}
	}
	g.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 400})
	if routes := g.avoidEdgeRoutes(); len(routes) != 2 {
		t.Fatalf("setup: routed %d edges, want 2", len(routes))
	}
	return g
}

// TestGraph_AutoArrangeVisibleLeavesHidden: arranging the visible subgraph
// must not move hidden nodes and must only report the arranged ones, so a
// filter reflow never disturbs the hidden layout it will reveal later.
func TestGraph_AutoArrangeVisibleLeavesHidden(t *testing.T) {
	g := ghostGraph(t)
	g.SetNodeHidden("B", true)
	hx, hy := g.Node("B").X, g.Node("B").Y

	var moved []string
	g.SubscribeNodeMoved(func(ev NodeMoveEvent) { moved = append(moved, ev.NodeID) })
	// Scramble the visible nodes far from any sane layout so the arrange
	// has work to do.
	g.SetNodePosition("A", 9000, 9000)
	g.SetNodePosition("C", 9100, 9050)
	moved = nil
	g.AutoArrangeVisible(layered.Options{})

	if n := g.Node("B"); n.X != hx || n.Y != hy {
		t.Errorf("hidden B moved to (%d,%d), want it pinned at (%d,%d)", n.X, n.Y, hx, hy)
	}
	seen := map[string]bool{}
	for _, id := range moved {
		seen[id] = true
	}
	if seen["B"] {
		t.Error("hidden B reported NodeMoved; only arranged nodes may report")
	}
	if !seen["A"] || !seen["C"] {
		t.Errorf("visible nodes not reported moved: %v", moved)
	}
}

// TestGraph_CenterVisibleOnViewport: the visible bbox lands centred on the
// target, hidden nodes stay pinned, and an already-centred set is a no-op
// (no spurious move events).
func TestGraph_CenterVisibleOnViewport(t *testing.T) {
	g := ghostGraph(t)
	g.SetNodeHidden("B", true)

	var moved []string
	g.SubscribeNodeMoved(func(ev NodeMoveEvent) { moved = append(moved, ev.NodeID) })
	// A at (0,0,100x60), C at (600,0,100x60): visible bbox centre (350,30).
	g.CenterVisibleOn(render.Point{X: 1000, Y: 500})

	bx, by := 300, 0
	if n := g.Node("B"); n.X != bx || n.Y != by {
		t.Errorf("hidden B moved to (%d,%d), want it pinned at (%d,%d)", n.X, n.Y, bx, by)
	}
	// Bbox was [(0,0)-(700,60)] centre (350,30); shift (+650,+470).
	if n := g.Node("A"); n.X != 650 || n.Y != 470 {
		t.Errorf("A landed at (%d,%d), want (650,470)", n.X, n.Y)
	}
	if n := g.Node("C"); n.X != 1250 || n.Y != 470 {
		t.Errorf("C landed at (%d,%d), want (1250,470)", n.X, n.Y)
	}
	if len(moved) != 2 {
		t.Errorf("published %d moves, want 2 (visible only)", len(moved))
	}

	moved = nil
	g.CenterVisibleOn(render.Point{X: 1000, Y: 500})
	if len(moved) != 0 {
		t.Errorf("centred set published %d moves, want none", len(moved))
	}
}

// TestGraph_HiddenNodeSkipsDrawAndHit: hiding removes the card from paint
// and clicks while keeping it in the model. The drawCounter inner tallies
// rasterisations, so a hidden card must add zero draws.
func TestGraph_HiddenNodeSkipsDrawAndHit(t *testing.T) {
	g := NewGraph("g")
	dc := newDrawCounter("inner", 80, 40)
	if err := g.AddNode(&GraphNode{NodeID: "n", X: 10, Y: 10, W: 80, H: 40, Widget: dc}); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	surf := canvas.NewCPUSurface(400, 400)
	g.Draw(surf)
	if dc.draws != 1 {
		t.Fatalf("setup: inner drew %d times, want 1", dc.draws)
	}

	g.SetNodeHidden("n", true)
	g.Draw(surf)
	if dc.draws != 1 {
		t.Fatalf("hidden card rasterised: inner drew %d times, want 1 (no new draws)", dc.draws)
	}
	if hit := dispatch.HitTest(g, render.Point{X: 50, Y: 30}); hit != g {
		t.Fatalf("hidden card still hit-testable: got %T, want the graph root", hit)
	}

	g.SetNodeHidden("n", false)
	g.Draw(surf)
	if dc.draws != 1 {
		t.Fatalf("revealed card re-rasterised: inner drew %d times, want 1 (the pre-hide cache is still current)", dc.draws)
	}
}

// TestGraph_HiddenKeepsRoutes: hiding must not drop or invalidate routes —
// the hidden node stays an obstacle and incident edges keep polylines, which
// the ghost stubs draw from.
func TestGraph_HiddenKeepsRoutes(t *testing.T) {
	g := ghostGraph(t)
	g.SetNodeHidden("B", true)
	if routes := g.avoidEdgeRoutes(); len(routes) != 2 {
		t.Fatalf("after hiding B: %d routes, want 2 (hidden nodes stay routed)", len(routes))
	}
	if g.routesDirty || len(g.dirtyNodes) != 0 {
		t.Error("hiding a node must not disturb route state at all")
	}
}

// TestGraph_GhostPillOnlyForBoundary: a hidden node incident to a visible
// edge earns a pill; hiding both ends (or disabling edges) earns none.
func TestGraph_GhostPillOnlyForBoundary(t *testing.T) {
	g := ghostGraph(t)
	surf := canvas.NewCPUSurface(1200, 400)

	g.SetNodeHidden("B", true)
	g.Draw(surf)
	if _, ok := g.ghostRects["B"]; !ok {
		t.Fatal("hidden boundary node B drew no ghost pill")
	}

	g.SetNodeHidden("A", true)
	g.SetNodeHidden("C", true)
	g.Draw(surf)
	if len(g.ghostRects) != 0 {
		t.Errorf("all-hidden diagram drew %d pills, want 0", len(g.ghostRects))
	}

	g.SetNodeHidden("A", false)
	g.SetNodeHidden("C", false)
	g.EdgesVisible = false
	g.Draw(surf)
	if len(g.ghostRects) != 0 {
		t.Errorf("edges-hidden diagram drew %d pills, want 0", len(g.ghostRects))
	}
}

// TestGraph_GhostClickReveals: clicking a pill publishes NodeActivated with
// the hidden node's ID and consumes the event (no rubber band behind it).
func TestGraph_GhostClickReveals(t *testing.T) {
	g := ghostGraph(t)
	surf := canvas.NewCPUSurface(1200, 400)
	g.SetNodeHidden("B", true)
	g.Draw(surf)
	rect, ok := g.ghostRects["B"]
	if !ok {
		t.Fatal("setup: no pill recorded for B")
	}

	var got string
	g.SubscribeNodeActivated(func(id string) { got = id })
	ev := &core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2},
	}
	// Production always carries ScreenPos (the dispatcher sets it on every
	// synthesized event); the handler matches pills in screen space.
	ev.ScreenPos = ev.Pos
	g.handleGraphMouseDown(ev)
	if got != "B" {
		t.Errorf("ghost click activated %q, want B", got)
	}
	if !ev.Handled {
		t.Error("ghost click was not consumed; a rubber band would start behind it")
	}
}

// TestGraph_SetNodeHiddenDeselects: a hidden selection would drag invisibly,
// so hiding drops the node from the selection.
func TestGraph_SetNodeHiddenDeselects(t *testing.T) {
	g := ghostGraph(t)
	g.SetSelected("B", true)
	g.SetNodeHidden("B", true)
	if g.Node("B").Selected {
		t.Error("hidden node stayed selected")
	}
	if ids := g.SelectedIDs(); len(ids) != 0 {
		t.Errorf("selection after hide = %v, want empty", ids)
	}
}

// TestGraph_ZoomToFitExcludesHidden: fitting frames what is drawn — a hidden
// far-flung node must not leave empty space where it sits.
func TestGraph_ZoomToFitExcludesHidden(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(&GraphNode{NodeID: "A", X: 0, Y: 0, W: 100, H: 60})
	_ = g.AddNode(&GraphNode{NodeID: "far", X: 5000, Y: 5000, W: 100, H: 60})
	g.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	g.ZoomToFit(10)
	withHidden := g.PanX

	g.SetNodeHidden("far", true)
	g.ZoomToFit(10)
	if g.PanX == withHidden {
		t.Error("ZoomToFit did not move after hiding the far node; hidden nodes must not count")
	}
	// Sanity: the fit centres near A, not halfway to the hidden node.
	if g.PanX > 1000 {
		t.Errorf("fit still reaches toward the hidden node: PanX=%v", g.PanX)
	}
}
