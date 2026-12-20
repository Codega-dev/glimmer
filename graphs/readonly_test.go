package graphs

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// figureOfWidth builds a Figure-mode graph whose two nodes span spanW world
// units (so the content is spanW plus the fit padding on each side), measures
// it at maxW and lays it out in the measured size.
func figureOfWidth(t *testing.T, spanW, maxW int) (*Graph, render.Size) {
	t.Helper()
	g := NewGraph("fig")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		t.Fatal(err)
	}
	_ = g.AddNode(graphMakeNode("a", 0, 0, 100, 60))
	_ = g.AddNode(graphMakeNode("b", spanW-100, 80, 100, 60))
	_ = g.AddEdge(&GraphEdge{FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
	sz := g.Measure(render.Constraints{MaxW: maxW})
	g.Layout(render.Rect{W: sz.W, H: sz.H})
	return g, sz
}

func figurePad() int { return theme.Active().Tokens.Space(fitPadMult) }

func TestFigureVariantPinsReadOnlyAndFit(t *testing.T) {
	g := NewGraph("g")
	if err := catalog.ApplyVariant(g, "Graph", "Figure"); err != nil {
		t.Fatal(err)
	}
	if !g.ReadOnly || !g.FitWidth || g.ShowGrid || g.EdgeLabelsOnHover || g.Focusable {
		t.Fatalf("Figure: ReadOnly=%v FitWidth=%v ShowGrid=%v EdgeLabelsOnHover=%v Focusable=%v",
			g.ReadOnly, g.FitWidth, g.ShowGrid, g.EdgeLabelsOnHover, g.Focusable)
	}
	if err := catalog.ApplyVariant(g, "Graph", "Standard"); err != nil {
		t.Fatal(err)
	}
}

func TestReadOnly_NoDragNoSelectNoEdge(t *testing.T) {
	g := NewGraph("g")
	g.SetReadOnly(true)
	g.WaypointsEditable = true // must stay inert under ReadOnly
	g.SetBounds(render.Rect{W: 400, H: 400})
	fixed := graphMakeNode("c", 250, 250, 100, 80)
	fixed.FixedChrome = true
	_ = g.AddNode(graphMakeNode("a", 50, 50, 60, 40))
	_ = g.AddNode(graphMakeNode("b", 250, 50, 60, 40))
	_ = g.AddNode(fixed)
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	g.Layout(g.Bounds())

	moves, resizes, edgesMade, selections := 0, 0, 0, 0
	g.SubscribeNodeMoved(func(NodeMoveEvent) { moves++ })
	g.SubscribeNodeResized(func(NodeResizeEvent) { resizes++ })
	g.SubscribeSelectionChanged(func([]string) { selections++ })
	g.SubscribeEdgeWaypointsChanged(func(EdgeWaypointsEvent) { edgesMade++ })
	g.OnEdgeCreated = func(string, string) bool { edgesMade++; return true }

	g.hoverNodeID = "a"
	fa := nodeFrameForTest(g, "a")
	left := core.MouseButtonLeft

	// Press on the node body, drag, release.
	fa.OnMouseDown(&core.MouseEvent{Button: left, Pos: render.Point{X: 80, Y: 70}})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: 200}})
	g.OnMouseUp(&core.MouseEvent{Button: left, Pos: render.Point{X: 200, Y: 200}})
	if n := g.Node("a"); n.X != 50 || n.Y != 50 {
		t.Errorf("node moved to (%d,%d)", n.X, n.Y)
	}
	// Press on the right port handle and drop on b.
	h := render.Point{X: fa.Bounds().Right() - handleInset(), Y: fa.Bounds().Y + fa.Bounds().H/2}
	fa.OnMouseDown(&core.MouseEvent{Button: left, Pos: h})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 280, Y: 70}})
	g.OnMouseUp(&core.MouseEvent{Button: left, Pos: render.Point{X: 280, Y: 70}})
	// Resize corner of the fixed-chrome node.
	fc := nodeFrameForTest(g, "c")
	corner := render.Point{X: fc.Bounds().Right() - 2, Y: fc.Bounds().Bottom() - 2}
	fc.OnMouseDown(&core.MouseEvent{Button: left, Pos: corner})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: corner.X + 50, Y: corner.Y + 50}})
	g.OnMouseUp(&core.MouseEvent{Button: left, Pos: corner})
	// Rubber band on the empty canvas, shift-click, programmatic select.
	ev := &core.MouseEvent{Button: left, Pos: render.Point{X: 10, Y: 300}}
	g.OnMouseDown(ev)
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 390, Y: 390}})
	g.OnMouseUp(&core.MouseEvent{Button: left, Pos: render.Point{X: 390, Y: 390}})
	fa.OnMouseDown(&core.MouseEvent{Button: left, Pos: render.Point{X: 80, Y: 70}, Modifiers: core.ModShift})
	g.OnMouseUp(&core.MouseEvent{Button: left, Pos: render.Point{X: 80, Y: 70}})
	g.SetSelected("a", true)
	// Alt+click on the edge route and Delete.
	g.OnMouseDown(&core.MouseEvent{Button: left, Pos: render.Point{X: 180, Y: 70}, Modifiers: core.ModAlt})
	g.OnMouseUp(&core.MouseEvent{Button: left, Pos: render.Point{X: 180, Y: 70}})
	g.OnKeyDown(&core.KeyEvent{Key: core.KeyDelete})
	g.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})

	if g.interaction != isIdle {
		t.Errorf("interaction = %d, want idle", g.interaction)
	}
	if moves+resizes+edgesMade+selections != 0 {
		t.Errorf("events fired: moves=%d resizes=%d edges/waypoints=%d selections=%d", moves, resizes, edgesMade, selections)
	}
	if len(g.Edges()) != 1 || len(g.Nodes()) != 3 {
		t.Errorf("model changed: %d edges, %d nodes", len(g.Edges()), len(g.Nodes()))
	}
	if len(g.Edges()[0].Waypoints) != 0 {
		t.Errorf("waypoint added")
	}
	if ids := g.SelectedIDs(); len(ids) != 0 {
		t.Errorf("selected %v", ids)
	}
	if n := g.Node("c"); n.W != 100 || n.H != 80 {
		t.Errorf("fixed node resized to %dx%d", n.W, n.H)
	}
}

func TestReadOnly_WheelNotHandled(t *testing.T) {
	g := NewGraph("g")
	g.SetReadOnly(true)
	g.SetBounds(render.Rect{W: 400, H: 400})
	ev := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: 1}
	g.OnWheel(ev)
	if ev.Handled || g.Zoom != 1 {
		t.Errorf("wheel: handled=%v zoom=%v, want unhandled and zoom 1", ev.Handled, g.Zoom)
	}
	if g.CanScroll(render.Point{}, 0, 5) {
		t.Errorf("a figure must leave vertical scrolling to the page")
	}
	// The editable graph still takes the wheel.
	e := NewGraph("e")
	e.SetBounds(render.Rect{W: 400, H: 400})
	ev2 := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: 1}
	e.OnWheel(ev2)
	if !ev2.Handled || e.Zoom <= 1 {
		t.Errorf("editable graph wheel: handled=%v zoom=%v", ev2.Handled, e.Zoom)
	}
}

func TestFitWidth_MeasureScales(t *testing.T) {
	pad := figurePad()
	span := 1200 - 2*pad // content is exactly 1200 wide
	g, sz := figureOfWidth(t, span, 600)
	content, _ := g.contentBounds()
	if content.W != 1200 {
		t.Fatalf("content width = %d, want 1200", content.W)
	}
	if g.Zoom != 0.5 {
		t.Errorf("Zoom = %v, want 0.5", g.Zoom)
	}
	if sz.W != 600 || sz.H != int(math.Ceil(float64(content.H)/2)) {
		t.Errorf("Measure = %dx%d, want 600x%d (half the content height)", sz.W, sz.H, int(math.Ceil(float64(content.H)/2)))
	}
}

func TestFitWidth_Widths(t *testing.T) {
	pad := figurePad()
	span := 1000 - 2*pad
	cases := []struct {
		maxW     int
		wantZoom float64
		wantW    int
	}{
		{2000, 1, 1000}, // wider than the content: never scaled up
		{1000, 1, 1000}, // exact fit
		{800, 0.8, 800}, // scaled down to the width
		{600, 0.6, 600}, // scaled down further
		{500, 0.5, 500}, // exactly the floor
		{300, 0.5, 300}, // below the floor: keeps 0.5, width capped at MaxW
		{0, 1, 1000},    // unconstrained: natural size
	}
	for _, c := range cases {
		g, sz := figureOfWidth(t, span, c.maxW)
		if math.Abs(g.Zoom-c.wantZoom) > 1e-9 || sz.W != c.wantW {
			t.Errorf("MaxW %d: zoom=%v W=%d, want zoom=%v W=%d", c.maxW, g.Zoom, sz.W, c.wantZoom, c.wantW)
		}
		content, _ := g.contentBounds()
		wantH := int(math.Ceil(float64(content.H) * c.wantZoom))
		if sz.H != wantH {
			t.Errorf("MaxW %d: H=%d, want %d (full height at the fit zoom)", c.maxW, sz.H, wantH)
		}
	}
}

func TestFitWidth_NeverScalesUp(t *testing.T) {
	g, sz := figureOfWidth(t, 200, 900)
	content, _ := g.contentBounds()
	if g.Zoom != 1 || sz.W != content.W || sz.H != content.H {
		t.Errorf("zoom=%v size=%v content=%v: a small figure keeps natural size", g.Zoom, sz, content)
	}
	// And the 480 px cap is gone: a tall figure shows at full height.
	tall := NewGraph("t")
	tall.SetReadOnly(true)
	tall.FitWidth = true
	_ = tall.AddNode(graphMakeNode("a", 0, 0, 100, 60))
	_ = tall.AddNode(graphMakeNode("b", 0, 1500, 100, 60))
	if h := tall.Measure(render.Constraints{MaxW: 800}).H; h < 1500 {
		t.Errorf("tall figure height = %d, want it uncapped (>= 1500)", h)
	}
}

func TestFitWidth_FloorPans(t *testing.T) {
	pad := figurePad()
	g, sz := figureOfWidth(t, 1200-2*pad, 400)
	if g.Zoom != 0.5 || sz.W != 400 {
		t.Fatalf("zoom=%v W=%d, want 0.5 and 400", g.Zoom, sz.W)
	}
	content, _ := g.contentBounds()
	startPan := g.PanX
	if int(startPan) != content.X {
		t.Fatalf("initial PanX = %v, want the content's left edge %d", startPan, content.X)
	}
	if !g.CanScroll(render.Point{}, 10, 0) || g.CanScroll(render.Point{}, 0, 10) {
		t.Fatalf("overflowing figure: want horizontal scroll only")
	}
	// Left-drag pans: dragging 100 px left moves the view 200 world units right.
	g.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 300, Y: 5}})
	if g.interaction != isPanning {
		t.Fatalf("left press on an overflowing figure should pan, got %d", g.interaction)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: 5}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 200, Y: 5}})
	if math.Abs(g.PanX-(startPan+200)) > 1e-9 {
		t.Errorf("PanX = %v, want %v", g.PanX, startPan+200)
	}
	if g.interaction != isIdle {
		t.Errorf("interaction = %d after release", g.interaction)
	}
	// Clamped at the right edge.
	g.ScrollBy(100000, 0)
	maxPan := float64(content.X+content.W) - float64(sz.W)/g.Zoom
	if math.Abs(g.PanX-maxPan) > 1e-9 {
		t.Errorf("PanX = %v after over-scroll, want clamp %v", g.PanX, maxPan)
	}
	g.ScrollBy(-100000, 0)
	if g.PanX != float64(content.X) {
		t.Errorf("PanX = %v after reverse over-scroll, want %d", g.PanX, content.X)
	}
	// A figure that fits has nothing to pan: presses stay unhandled.
	f, _ := figureOfWidth(t, 300, 900)
	ev := &core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}}
	f.OnMouseDown(ev)
	if ev.Handled || f.interaction != isIdle || f.CanScroll(render.Point{}, 10, 0) {
		t.Errorf("fitting figure: handled=%v interaction=%d", ev.Handled, f.interaction)
	}
}

func TestFitWidth_CentersContentThatFits(t *testing.T) {
	g := NewGraph("g")
	g.SetReadOnly(true)
	g.FitWidth = true
	_ = g.AddNode(graphMakeNode("a", 0, 0, 100, 60))
	g.Layout(render.Rect{W: 500, H: 200})
	content, _ := g.contentBounds()
	left := g.WorldToScreen(render.Point{X: content.X, Y: content.Y}).X
	right := 500 - g.WorldToScreen(render.Point{X: content.X + content.W, Y: content.Y}).X
	if d := left - right; d < -1 || d > 1 {
		t.Errorf("content not centred: left margin %d, right margin %d", left, right)
	}
}

func TestEditableGraph_Unchanged(t *testing.T) {
	g := NewGraph("g")
	if g.ReadOnly || g.FitWidth || !g.Focusable {
		t.Fatalf("defaults: ReadOnly=%v FitWidth=%v Focusable=%v", g.ReadOnly, g.FitWidth, g.Focusable)
	}
	_ = g.AddNode(graphMakeNode("a", 0, 0, 2000, 2000))
	if sz := g.Measure(render.Constraints{MaxW: 100}); sz.W != 100 || sz.H != 300 {
		t.Errorf("Measure = %v, want the fixed 400x300 clamped to MaxW (100x300)", sz)
	}
	if sz := g.Measure(render.Constraints{}); sz.W != 400 || sz.H != 300 {
		t.Errorf("Measure = %v, want 400x300", sz)
	}
	g.Layout(render.Rect{W: 500, H: 500})
	if g.Zoom != 1 || g.PanX != 0 || g.PanY != 0 {
		t.Errorf("Layout moved the viewport: zoom=%v pan=(%v,%v)", g.Zoom, g.PanX, g.PanY)
	}
	// Selection, wheel and a left press on empty canvas keep working.
	g.SetSelected("a", true)
	if len(g.SelectedIDs()) != 1 {
		t.Errorf("SetSelected refused on the editable graph")
	}
	if !g.CanScroll(render.Point{}, 0, 5) {
		t.Errorf("editable graph canvas must keep reporting scrollable")
	}
	g.ClearSelection()
	g.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 450, Y: 450}})
	if g.interaction != isRubberBand {
		t.Errorf("left press on empty canvas: interaction=%d, want rubber band", g.interaction)
	}
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 450, Y: 450}})
}

func TestReadOnly_NoNodeContextMenu(t *testing.T) {
	for _, ro := range []bool{false, true} {
		g := NewGraph("g")
		g.SetReadOnly(ro)
		g.SetBounds(render.Rect{W: 400, H: 400})
		_ = g.AddNode(graphMakeNode("a", 50, 50, 60, 40))
		g.Layout(g.Bounds())
		menus := 0
		g.SubscribeNodeContextMenu(func(NodeContextMenuEvent) { menus++ })
		nodeFrameForTest(g, "a").OnContextMenu(&core.MouseEvent{Button: core.MouseButtonRight, Pos: render.Point{X: 80, Y: 70}})
		if want := map[bool]int{false: 1, true: 0}[ro]; menus != want {
			t.Errorf("ReadOnly=%v: %d context-menu events, want %d", ro, menus, want)
		}
	}
}
