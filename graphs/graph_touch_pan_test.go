package graphs

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// newGraphTouchPage builds the page a graph swipe is tested on: a plain
// container that scrolls vertically (OverflowY Auto) and stacks its children,
// mirroring the scrolling page a Graph is embedded in.
func newGraphTouchPage(id string, kids ...core.Widget) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerPlain)
	c.OverflowX = inputs.OverflowVisible
	c.OverflowY = inputs.OverflowAuto
	for _, k := range kids {
		c.AddChild(k)
	}
	return c
}

func newGraphTouchEnv(t *testing.T) (*dispatch.Dispatcher, *dispatch.ScriptInput) {
	t.Helper()
	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	d.AttachDragLayer(dnd.NewController())
	return d, si
}

// graphTouchPoints is every point the gesture's touch steps visit.
func graphTouchPoints(g testutil.Gesture) []render.Point {
	var pts []render.Point
	for _, s := range g.Steps {
		if s.Kind == testutil.GestureTouch {
			pts = append(pts, render.Point{X: s.X, Y: s.Y})
		}
	}
	return pts
}

// runGraphTouchGesture runs g through a fresh dispatcher and checks the
// hit-test property on every frame for every point the touch steps visit.
func runGraphTouchGesture(t *testing.T, root core.Widget, w, h int, g testutil.Gesture) {
	t.Helper()
	d, si := newGraphTouchEnv(t)
	pts := graphTouchPoints(g)
	observe := func(frame testutil.Frame) {
		testutil.AssertHitTestProperty(t, frame.Root, pts, dispatch.HitTest)
	}
	for _, p := range testutil.RunGesture(t, root, w, h, g, observe, d, si) {
		t.Error(p)
	}
}

// TestGraphSwipePansGraph scripts a 60 px swipe up over empty canvas: the
// finger passes the slop on frame 1 (within TouchHoldFrames, so the press is
// never delivered), rests 5 frames still, then lifts. The rest makes the
// average of the pan's last 5 frame deltas (0, 0), so no fling starts and the
// offset read after the lift is exactly the finger distance. The Graph is the
// nearest Scroller of the touch, so the enclosing OverflowY Auto container —
// made scrollable by a tail leaf taller than the viewport — must not move.
func TestGraphSwipePansGraph(t *testing.T) {
	g := NewGraph("swipe-graph")
	// Zoom 1: a change of PanY in world units equals the finger distance in pixels.
	g.Zoom = 1
	if err := g.AddNode(&GraphNode{
		NodeID: "swipe-node",
		Widget: testutil.NewFakeLeaf("swipe-node-widget", 100, 40),
		X:      20, Y: 20, W: 100, H: 40,
	}); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
	page := newGraphTouchPage("swipe-page", g, testutil.NewFakeLeaf("swipe-page-tail", 100, 300))

	page.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	page.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})

	frame := g.frames["swipe-node"]
	if frame == nil {
		t.Fatal("node frame missing after layout")
	}
	before := frame.Bounds()

	downs, ups := 0, 0
	origDown := g.OnMouseDown
	g.OnMouseDown = func(ev *core.MouseEvent) {
		downs++
		if origDown != nil {
			origDown(ev)
		}
	}
	origUp := g.OnMouseUp
	g.OnMouseUp = func(ev *core.MouseEvent) {
		ups++
		if origUp != nil {
			origUp(ev)
		}
	}

	gesture := testutil.Gesture{Steps: []testutil.Step{
		{Kind: testutil.GestureTouch, ID: 1, X: 150, Y: 150},
		{Kind: testutil.GestureTouch, ID: 1, X: 150, Y: 90},
		{Kind: testutil.GestureWait, Frames: 5},
		{Kind: testutil.GestureLift, ID: 1},
	}}
	runGraphTouchGesture(t, page, 240, 200, gesture)

	if g.PanX != 0 || g.PanY != 60 {
		t.Fatalf("Pan after 60 px swipe = (%v, %v), want (0, 60)", g.PanX, g.PanY)
	}
	if _, y := page.ScrollOffset(); y != 0 {
		t.Fatalf("enclosing container OffsetY after the swipe = %d, want 0", y)
	}
	after := frame.Bounds()
	if after.Y != before.Y-60 || after.X != before.X || after.W != before.W || after.H != before.H {
		t.Fatalf("node frame moved from %+v to %+v, want exactly 60 px up", before, after)
	}
	if downs != 0 || ups != 0 {
		t.Fatalf("graph mouse events during the pan: down=%d up=%d, want 0/0", downs, ups)
	}
	for _, n := range g.nodes {
		if n.Selected {
			t.Fatalf("node %q was selected by a pan swipe", n.NodeID)
		}
	}
	if g.interaction != isIdle {
		t.Fatalf("interaction state after the pan = %v, want isIdle", g.interaction)
	}
}

// TestGraphScrollByZeroZoom checks the mouse pan's zero guard holds in
// ScrollBy: a Zoom of 0 must not panic, divide by zero into NaN, or leak the
// raw delta — the guard falls back to zoom 1.
func TestGraphScrollByZeroZoom(t *testing.T) {
	g := NewGraph("zero-zoom-graph")
	if err := g.AddNode(&GraphNode{
		NodeID: "zero-zoom-node",
		Widget: testutil.NewFakeLeaf("zero-zoom-node-widget", 60, 30),
		X:      10, Y: 10, W: 60, H: 30,
	}); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
	g.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	g.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	g.Zoom = 0

	restX, restY := g.ScrollBy(10, -10)
	if restX != 0 || restY != 0 {
		t.Fatalf("ScrollBy(10, -10) at Zoom 0 returned (%d, %d), want (0, 0)", restX, restY)
	}
	if math.IsNaN(g.PanX) || math.IsNaN(g.PanY) {
		t.Fatalf("ScrollBy at Zoom 0 produced NaN pan (%v, %v)", g.PanX, g.PanY)
	}
	if g.PanX != 10 || g.PanY != -10 {
		t.Fatalf("Pan after Zoom-0 ScrollBy(10, -10) = (%v, %v), want (10, -10)", g.PanX, g.PanY)
	}
}

// TestGraphScrollByZeroChangesNothing checks the core.Scroller zero invariants
// on the Graph: ScrollBy(0, 0) returns (0, 0) and changes nothing (no pan, no
// relayout), and CanScroll(at, 0, 0) is false while every direction scrolls.
func TestGraphScrollByZeroChangesNothing(t *testing.T) {
	g := NewGraph("zero-pan-graph")
	if err := g.AddNode(&GraphNode{
		NodeID: "zero-pan-node",
		Widget: testutil.NewFakeLeaf("zero-pan-node-widget", 100, 40),
		X:      20, Y: 20, W: 100, H: 40,
	}); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
	g.Measure(render.Constraints{MaxW: 240, MaxH: 200})
	g.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
	g.ScrollBy(3, 4)

	frame := g.frames["zero-pan-node"]
	if frame == nil {
		t.Fatal("node frame missing after layout")
	}
	beforeX, beforeY := g.PanX, g.PanY
	beforeBounds := frame.Bounds()

	restX, restY := g.ScrollBy(0, 0)
	if restX != 0 || restY != 0 {
		t.Fatalf("ScrollBy(0, 0) returned (%d, %d), want (0, 0)", restX, restY)
	}
	if g.PanX != beforeX || g.PanY != beforeY {
		t.Fatalf("ScrollBy(0, 0) changed pan from (%v, %v) to (%v, %v)", beforeX, beforeY, g.PanX, g.PanY)
	}
	if after := frame.Bounds(); after != beforeBounds {
		t.Fatalf("ScrollBy(0, 0) changed node frame bounds from %+v to %+v", beforeBounds, after)
	}

	at := render.Point{X: 120, Y: 100}
	if g.CanScroll(at, 0, 0) {
		t.Fatal("CanScroll(at, 0, 0) = true, want false")
	}
	for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if !g.CanScroll(at, d[0], d[1]) {
			t.Fatalf("CanScroll(at, %d, %d) = false, want true", d[0], d[1])
		}
	}
}
