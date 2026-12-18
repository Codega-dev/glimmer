package graphs

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// pinchGraph builds a one-node graph with a known bounds, laid out and ready
// for viewport gestures. Zoom starts at 1 and MaxZoom is raised so the pinch
// tests can zoom well past the default without the clamp firing.
func pinchGraph(t *testing.T) *Graph {
	t.Helper()
	g := NewGraph("pinch-g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	g.MaxZoom = 8
	_ = g.AddNode(graphMakeNode("a", 100, 100, 60, 30))
	g.Layout(g.Bounds())
	return g
}

// pinchCenter is the fingers' midpoint the events are delivered at: away from
// both the node and the origin, so a zoom that anchored anywhere but the
// midpoint would move the node's screen position.
var pinchCenter = render.Point{X: 300, Y: 250}

// pinchCenterPointF is pinchCenter in the float space the zoom math uses.
var pinchCenterF = pointF{X: float64(pinchCenter.X), Y: float64(pinchCenter.Y)}

// pinchSend delivers one frame of pinch to the graph.
func pinchSend(g *Graph, scale float64, pan render.Point) *core.PinchEvent {
	ev := &core.PinchEvent{Center: pinchCenter, Scale: scale, Pan: pan, Pointer: core.PointerTouch}
	g.OnPinch(ev)
	return ev
}

// pinchWorldScreenPos returns the widget-local screen position of a world
// point: the same transform WorldToScreen applies, minus the bounds origin.
func pinchWorldScreenPos(g *Graph, p pointF) render.Point {
	return render.Point{
		X: int(math.Round((p.X-g.PanX)*g.Zoom + float64(g.Bounds().X))),
		Y: int(math.Round((p.Y-g.PanY)*g.Zoom + float64(g.Bounds().Y))),
	}
}

// TestGraphPinchZoomsAboutMidpoint: PinchEvents whose Scale values multiply to
// 2 double Zoom (from 1, with MaxZoom above 2), and the world point under
// Center keeps the screen position it had before the gesture to within 1 px.
func TestGraphPinchZoomsAboutMidpoint(t *testing.T) {
	g := pinchGraph(t)
	if g.Zoom != 1 {
		t.Fatalf("setup: zoom %v, want 1", g.Zoom)
	}

	// The midpoint's screen position, and the world point under it, before
	// the gesture.
	before := pinchWorldScreenPos(g, g.screenToWorldF(pinchCenterF))
	worldBefore := g.screenToWorldF(pinchCenterF)

	// Five frames of finger distance whose product is exactly 2: the first
	// three give 1.2 × 1.2 × 1.25 = 1.8, the last two 1 × (1/0.9) = 1.111…
	scales := []float64{1.2, 1.2, 1.25, 1.0, 1.0 / 0.9}
	product := 1.0
	for _, s := range scales {
		product *= s
		if ev := pinchSend(g, s, render.Point{}); !ev.Handled {
			t.Fatalf("pinch scale %v did not set Handled", s)
		}
	}
	if want := 2.0; math.Abs(product-want) > 1e-9 {
		t.Fatalf("setup: scales multiply to %v, want %v", product, want)
	}
	if got := g.Zoom; math.Abs(got-2) > 1e-9 {
		t.Errorf("zoom after scales multiplying to 2 = %v, want 2", got)
	}

	// The world point under Center must still map to (nearly) the same screen
	// pixel — the anchor invariant handleWheel holds for the cursor.
	worldAfter := g.screenToWorldF(pinchCenterF)
	if dx, dy := worldAfter.X-worldBefore.X, worldAfter.Y-worldBefore.Y; math.Abs(dx) > 1e-6 || math.Abs(dy) > 1e-6 {
		t.Errorf("world point under Center drifted by (%v, %v)", dx, dy)
	}
	after := pinchWorldScreenPos(g, worldBefore)
	if dx, dy := float64(after.X-before.X), float64(after.Y-before.Y); math.Abs(dx) > 1 || math.Abs(dy) > 1 {
		t.Errorf("Center moved %v px on screen, want < 1: before=%v after=%v", math.Hypot(dx, dy), before, after)
	}
}

// TestGraphPinchClampsZoom: a Scale that would take Zoom past MaxZoom stops at
// MaxZoom instead of overshooting.
func TestGraphPinchClampsZoom(t *testing.T) {
	g := pinchGraph(t)
	pinchSend(g, 100, render.Point{})
	if g.Zoom != g.MaxZoom {
		t.Errorf("zoom = %v after scale 100, want MaxZoom %v", g.Zoom, g.MaxZoom)
	}
	// The zoom-out clamp is the same code path: a scale that would go below
	// MinZoom stops there.
	pinchSend(g, 0.0001, render.Point{})
	if g.Zoom != g.MinZoom {
		t.Errorf("zoom = %v after scale 0.0001, want MinZoom %v", g.Zoom, g.MinZoom)
	}
}

// TestGraphPinchPans: a Scale of 1 changes no zoom, and a Pan of (50, 0) moves
// the content 50 px right — the fingers carry the canvas with them.
func TestGraphPinchPans(t *testing.T) {
	g := pinchGraph(t)
	n := g.Node("a")
	before := pinchWorldScreenPos(g, pointF{X: float64(n.X), Y: float64(n.Y)})

	ev := pinchSend(g, 1, render.Point{X: 50, Y: 0})
	if !ev.Handled {
		t.Error("pan-only pinch did not set Handled")
	}
	if g.Zoom != 1 {
		t.Errorf("zoom = %v after a scale-1 pinch, want 1", g.Zoom)
	}
	after := pinchWorldScreenPos(g, pointF{X: float64(n.X), Y: float64(n.Y)})
	if after.X-before.X != 50 {
		t.Errorf("node moved %d px right, want 50 (before=%v after=%v)", after.X-before.X, before, after)
	}
	if after.Y != before.Y {
		t.Errorf("node moved %d px vertically on a horizontal pan", after.Y-before.Y)
	}
	if g.PanX != -50 {
		t.Errorf("PanX = %v, want -50", g.PanX)
	}
}

// TestGraphCanceledUpSelectsNothing: a press on empty canvas starts a
// rubber-band, the drag widens it over a node, and a Canceled release ends the
// gesture without committing the selection — SelectedIDs is unchanged.
func TestGraphCanceledUpSelectsNothing(t *testing.T) {
	g := pinchGraph(t)
	if len(g.SelectedIDs()) != 0 {
		t.Fatalf("setup: %v already selected", g.SelectedIDs())
	}
	changed := 0
	g.SubscribeSelectionChanged(func([]string) { changed++ })

	// Press on empty canvas — the graph's own handler, the way the dispatcher
	// delivers a press whose target is the canvas — then drag across node "a"
	// (world 100,100 60×30), and cancel the release.
	g.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if g.interaction != isRubberBand {
		t.Fatalf("expected isRubberBand after a press on empty canvas, got %d", g.interaction)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: 200}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 200, Y: 200}, Canceled: true})

	if got := g.SelectedIDs(); len(got) != 0 {
		t.Errorf("canceled release selected %v, want nothing", got)
	}
	if changed != 0 {
		t.Errorf("canceled release published %d selection changes, want none", changed)
	}
	if g.interaction != isIdle {
		t.Errorf("interaction = %d after a canceled release, want isIdle (%d)", g.interaction, isIdle)
	}
}

// TestGraphCanceledUpKeepsMovedNode: a canceled release does not undo the
// gesture's work — a node the drag already moved stays where it reached, and
// the move is not published as a completed drag.
func TestGraphCanceledUpKeepsMovedNode(t *testing.T) {
	g := pinchGraph(t)
	n := g.Node("a")
	moves := 0
	g.SubscribeNodeMoved(func(NodeMoveEvent) { moves++ })

	// The press lands on the node's frame, the way the dispatcher delivers it.
	nodeFrameForTest(g, "a").OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 130, Y: 115}})
	if g.interaction != isDraggingNodes {
		t.Fatalf("expected isDraggingNodes after press on node body, got %d", g.interaction)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 160, Y: 145}})
	moved := render.Point{X: n.X, Y: n.Y}
	start := render.Point{X: 100, Y: 100}
	if moved == start {
		t.Fatal("setup: the drag moved nothing")
	}
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 180, Y: 145}, Canceled: true})

	got := render.Point{X: n.X, Y: n.Y}
	if got != moved {
		t.Errorf("node moved back to %v after a canceled release, want it to stay at %v", got, moved)
	}
	if moves != 0 {
		t.Errorf("canceled release published %d node moves, want none", moves)
	}
	if g.interaction != isIdle {
		t.Errorf("interaction = %d after a canceled release, want isIdle (%d)", g.interaction, isIdle)
	}
}
