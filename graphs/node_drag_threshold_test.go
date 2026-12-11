package graphs

import (
	"reflect"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// dragClickGraph builds a two-node, one-edge graph laid out and
// route-cached, ready for a press/move/up gesture.
func dragClickGraph(t *testing.T) *Graph {
	t.Helper()
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 100, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 220, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	g.Layout(g.Bounds())
	if routes := g.avoidEdgeRoutes(); len(routes) != 1 {
		t.Fatalf("setup: routed %d edges, want 1", len(routes))
	}
	return g
}

// TestNodeClickJitterMovesNothing: a press, sub-threshold jitter, release
// selects the node but moves nothing, publishes no moves, and leaves the
// cached routes (and the dirty flag) untouched. This is the "clicking a
// card moves all the edges" regression: trackpad jitter between down and
// up used to nudge the node and re-route under it.
func TestNodeClickJitterMovesNothing(t *testing.T) {
	g := dragClickGraph(t)
	moves := 0
	g.SubscribeNodeMoved(func(NodeMoveEvent) { moves++ })

	before := snapshotRoutes(g)
	if g.routesDirty {
		t.Fatal("setup: routes dirty after initial build")
	}
	frame := nodeFrameForTest(g, "a")
	press := render.Point{X: 130, Y: 115}
	frame.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: press})
	jitter := render.Point{X: press.X + 2, Y: press.Y + 1}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: jitter})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: jitter})

	n := g.Node("a")
	if n.X != 100 || n.Y != 100 {
		t.Errorf("click jitter moved node to (%d,%d), want (100,100)", n.X, n.Y)
	}
	if moves != 0 {
		t.Errorf("click published %d moves, want none", moves)
	}
	if g.routesDirty {
		t.Error("click dirtied the route cache")
	}
	if after := snapshotRoutes(g); !reflect.DeepEqual(before, after) {
		t.Error("click changed cached routes")
	}
	if !n.Selected {
		t.Error("click should still select the node")
	}
	if g.interaction != isIdle {
		t.Errorf("interaction = %d after click release, want idle", g.interaction)
	}
}

// TestNodeDragAtThresholdStaysClick pins the boundary: exactly-threshold
// jitter (mirroring dnd's <= semantics) is still a click.
func TestNodeDragAtThresholdStaysClick(t *testing.T) {
	g := dragClickGraph(t)
	frame := nodeFrameForTest(g, "a")
	press := render.Point{X: 130, Y: 115}
	frame.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: press})
	at := render.Point{X: press.X + nodeDragThresholdPx, Y: press.Y}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: at})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: at})
	if n := g.Node("a"); n.X != 100 || n.Y != 100 {
		t.Errorf("threshold jitter moved node to (%d,%d), want (100,100)", n.X, n.Y)
	}
}

// TestNodeDragPastThresholdMoves is the control: a real drag still moves
// the node and publishes exactly one move.
func TestNodeDragPastThresholdMoves(t *testing.T) {
	g := dragClickGraph(t)
	moves := 0
	g.SubscribeNodeMoved(func(NodeMoveEvent) { moves++ })
	frame := nodeFrameForTest(g, "a")
	press := render.Point{X: 130, Y: 115}
	frame.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: press})
	far := render.Point{X: press.X + 50, Y: press.Y + 50}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: far})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: far})
	if n := g.Node("a"); n.X != 150 || n.Y != 150 {
		t.Errorf("drag moved node to (%d,%d), want (150,150)", n.X, n.Y)
	}
	if moves != 1 {
		t.Errorf("drag published %d moves, want 1", moves)
	}
}
