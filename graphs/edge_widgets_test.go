package graphs

import (
	"math"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestEdgeWidgetHitTestReachesInner pins the live-page failure where
// edge icons rendered but never received input: a press on the icon
// must reach the hosted control, not stop at the frame (a hit on the
// frame arms no DragSource, so drags silently never start while the
// icons look perfectly placed). The graph sits at a nonzero origin —
// as inside a page with side panels — so a frame-local cursor transform
// would visibly miss the screen-space subtree.
func TestEdgeWidgetHitTestReachesInner(t *testing.T) {
	leaf := newClickableLeaf("edgeleaf", 40, 20)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 100, Y: 80, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 220, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0, Widget: leaf}); err != nil {
		t.Fatalf("AddEdgeWidget: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(600, 600)
	g.Draw(gpu.NewEbitenSurface(img))

	f := g.edgeFrames["w1"]
	if f == nil {
		t.Fatal("no frame registered")
	}
	b := f.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("frame has no size: %+v", b)
	}
	cursor := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	target := dispatch.HitTest(g, cursor)
	if target == nil {
		t.Fatalf("HitTest returned nil — cursor %v should hit the edge widget", cursor)
	}
	if target.ID() != "edgeleaf" {
		t.Fatalf("HitTest returned %q, want %q (press on an edge icon must reach the hosted control, not the frame)",
			target.ID(), "edgeleaf")
	}
}

// TestEdgeWidgetPressSkipsRubberBand pins the badge-drag failure: a press
// landing inside an edge-widget frame must not start a rubber band (which
// painted a selection rect under every outcome-icon tear-off), while a
// press on empty background still does. The dnd DragLayer sees the press
// independently, so the badge keeps both its click and its drag.
func TestEdgeWidgetPressSkipsRubberBand(t *testing.T) {
	leaf := newClickableLeaf("edgeleaf", 40, 20)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 100, Y: 80, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 220, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0, Widget: leaf}); err != nil {
		t.Fatalf("AddEdgeWidget: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(600, 600)
	g.Draw(gpu.NewEbitenSurface(img))

	f := g.edgeFrames["w1"]
	if f == nil {
		t.Fatal("no frame registered")
	}
	b := f.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("frame has no size: %+v", b)
	}
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	onBadge := &core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: cx - 100, Y: cy - 80},
	}
	onBadge.ScreenPos = render.Point{X: cx, Y: cy}
	g.OnMouseDown(onBadge)
	if g.interaction != isIdle {
		t.Errorf("press on edge widget started %d, want idle (no rubber band)", g.interaction)
	}
	if !onBadge.Handled {
		t.Error("press on edge widget should be consumed")
	}
	// Control: empty background (graph-local 5,5, away from nodes) still
	// rubber-bands.
	onEmpty := &core.MouseEvent{
		Button: core.MouseButtonLeft,
		Pos:    render.Point{X: 5, Y: 5},
	}
	onEmpty.ScreenPos = render.Point{X: 105, Y: 85}
	g.OnMouseDown(onEmpty)
	if g.interaction != isRubberBand {
		t.Errorf("press on empty background started %d, want rubber band", g.interaction)
	}
}

// TestPointAtT pins route parameterization: endpoints, midpoint, and
// clamping. Degenerate polylines report themselves.
func TestPointAtT(t *testing.T) {
	if _, _, ok := pointAtT(nil, 0.5); ok {
		t.Error("empty polyline must report false")
	}
	pts := []pointF{{X: 0, Y: 0}, {X: 100, Y: 0}}
	if x, y, ok := pointAtT(pts, 0); !ok || x != 0 || y != 0 {
		t.Errorf("t=0 = (%v,%v,%v), want origin", x, y, ok)
	}
	if x, y, ok := pointAtT(pts, 1); !ok || x != 100 || y != 0 {
		t.Errorf("t=1 = (%v,%v,%v), want end", x, y, ok)
	}
	if x, y, ok := pointAtT(pts, 0.5); !ok || x != 50 || y != 0 {
		t.Errorf("t=0.5 = (%v,%v,%v), want midpoint", x, y, ok)
	}
	if x, _, ok := pointAtT(pts, 9); !ok || x != 100 {
		t.Errorf("t>1 must clamp to the end, got %v", x)
	}
	bent := []pointF{{X: 0, Y: 0}, {X: 100, Y: 0}, {X: 100, Y: 100}}
	if x, y, ok := pointAtT(bent, 0.5); !ok || x != 100 || y != 0 {
		t.Errorf("bent midpoint = (%v,%v), want the elbow (100,0)", x, y)
	}
}

// TestEdgeWidgetScalesWithZoom pins the world-space contract: an edge
// widget hosting a Button lays out at native size and composites at Zoom,
// so the frame's screen rect doubles from zoom 1 to zoom 2 — no host has
// to write IconSize, Gap or zoom arithmetic — and a click at the scaled
// position still reaches the button's handler through the frame's cursor
// bridge.
func TestEdgeWidgetScalesWithZoom(t *testing.T) {
	btn := inputs.NewButton("badge", "OK")
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 320, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0.5, Widget: btn}); err != nil {
		t.Fatalf("AddEdgeWidget: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(1200, 800)
	surf := gpu.NewEbitenSurface(img)
	g.Draw(surf)

	f := g.edgeFrames["w1"]
	if f == nil {
		t.Fatal("no frame registered")
	}
	nw, nh := f.scaled.nativeW, f.scaled.nativeH
	if nw <= 0 || nh <= 0 {
		t.Fatalf("frame has no cached native size: %dx%d", nw, nh)
	}
	b1 := f.Bounds()
	if b1.W != nw || b1.H != nh {
		t.Errorf("zoom=1 frame = %v, want native %dx%d (frame composites native size at Zoom)", b1, nw, nh)
	}
	if got := btn.Bounds(); got != (render.Rect{X: 0, Y: 0, W: nw, H: nh}) {
		t.Errorf("hosted button laid out at %v, want native rect (0,0,%d,%d)", got, nw, nh)
	}

	g.SetZoom(2)
	g.Draw(surf)
	b2 := f.Bounds()
	if b2.W != 2*b1.W || b2.H != 2*b1.H {
		t.Errorf("zoom=2 frame = %v, want double of zoom=1 %v (badges scale with the diagram)", b2, b1)
	}

	clicked := 0
	unsub := btn.SubscribeClicked(func() { clicked++ })
	defer unsub()
	d := dispatch.NewDispatcher()
	cursor := render.ScreenPoint{X: b2.X + b2.W/2, Y: b2.Y + b2.H/2}
	d.SimulateClick(g, core.MouseButtonLeft, cursor, core.Modifiers(0), time.Now())
	if clicked != 1 {
		t.Errorf("click at scaled centre reached the button %d times, want 1", clicked)
	}
}

// edgeFrameWorldRect maps a frame's screen bounds back to world space so
// clearance tests can compare against the world-space node rects. Sizes
// divide by Zoom (the tests below run at zoom 1, where this is exact).
func edgeFrameWorldRect(g *Graph, f *graphEdgeFrame) render.Rect {
	b := f.Bounds()
	tl := g.ScreenToWorld(render.Point{X: b.X, Y: b.Y})
	return render.Rect{
		X: tl.X, Y: tl.Y,
		W: int(math.Round(float64(b.W) / g.Zoom)),
		H: int(math.Round(float64(b.H) / g.Zoom)),
	}
}

// edgeNodeWorldRect returns node id's world rect (position plus effective
// size, matching the router's obstacle geometry).
func edgeNodeWorldRect(g *Graph, id string) render.Rect {
	n := g.nodeIdx[id]
	w, h := nodeSize(n)
	return render.Rect{X: n.X, Y: n.Y, W: w, H: h}
}

// TestEdgeWidgetClearanceKeepsOffNodes pins the deterministic seating: with
// Clearance > 0 the frame rect never overlaps either endpoint rect inflated
// by Clearance, and ten consecutive layout passes give identical rects —
// the same inputs seat the frame identically every frame, with no nudging.
func TestEdgeWidgetClearanceKeepsOffNodes(t *testing.T) {
	leaf := newClickableLeaf("badge", 40, 20)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 220, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0, Widget: leaf, Clearance: 12}); err != nil {
		t.Fatalf("AddEdgeWidget: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(400, 400)
	surf := gpu.NewEbitenSurface(img)
	first := render.Rect{}
	for i := 0; i < 10; i++ {
		g.Draw(surf)
		f := g.edgeFrames["w1"]
		if f == nil {
			t.Fatal("no frame registered")
		}
		b := f.Bounds()
		if i == 0 {
			first = b
			if b.W != 40 || b.H != 20 {
				t.Errorf("frame = %v, want native 40x20 at zoom 1", b)
			}
		} else if b != first {
			t.Fatalf("pass %d: frame moved %v -> %v with no input (placement must be a pure function of the live geometry)", i, first, b)
		}
		wr := edgeFrameWorldRect(g, f)
		for _, id := range []string{"a", "b"} {
			nr := edgeNodeWorldRect(g, id)
			if wr.Overlaps(inflateRect(nr, 12)) {
				t.Fatalf("pass %d: frame world rect %v overlaps node %q inflated by 12 (%v)", i, wr, id, inflateRect(nr, 12))
			}
		}
	}
}

// TestEdgeWidgetParallelPairSeparates pins same-pair queuing: two edge
// widgets on parallel edges between the same nodes never overlap each
// other — the later (by sorted ID) clears the earlier by Clearance.
func TestEdgeWidgetParallelPairSeparates(t *testing.T) {
	leaf1 := newClickableLeaf("badge1", 40, 20)
	leaf2 := newClickableLeaf("badge2", 40, 20)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 320, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	_ = g.AddEdge(&GraphEdge{EdgeID: "e2", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0.5, Widget: leaf1, Clearance: 8}); err != nil {
		t.Fatalf("AddEdgeWidget w1: %v", err)
	}
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w2", EdgeID: "e2", T: 0.5, Widget: leaf2, Clearance: 8}); err != nil {
		t.Fatalf("AddEdgeWidget w2: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(600, 400)
	surf := gpu.NewEbitenSurface(img)
	g.Draw(surf)
	w1 := edgeFrameWorldRect(g, g.edgeFrames["w1"])
	w2 := edgeFrameWorldRect(g, g.edgeFrames["w2"])
	if w1.Overlaps(w2) {
		t.Errorf("parallel badges overlap: w1=%v w2=%v (later frame must clear earlier by Clearance)", w1, w2)
	}
	for _, tc := range []struct {
		id string
		r  render.Rect
	}{{"w1", w1}, {"w2", w2}} {
		for _, nid := range []string{"a", "b"} {
			nr := edgeNodeWorldRect(g, nid)
			if tc.r.Overlaps(inflateRect(nr, 8)) {
				t.Errorf("%s world rect %v overlaps node %q inflated by 8", tc.id, tc.r, nid)
			}
		}
	}
}

// TestEdgeWidgetShortEdgeCentres pins the unsatisfiable fallback: on an
// edge too short for the badge to clear both inflated endpoints, the frame
// centres on the route midpoint — deterministically across draws.
func TestEdgeWidgetShortEdgeCentres(t *testing.T) {
	leaf := newClickableLeaf("badge", 40, 20)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 100, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0, Widget: leaf, Clearance: 12}); err != nil {
		t.Fatalf("AddEdgeWidget: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(400, 400)
	surf := gpu.NewEbitenSurface(img)
	first := render.Rect{}
	for i := 0; i < 10; i++ {
		g.Draw(surf)
		b := g.edgeFrames["w1"].Bounds()
		if i == 0 {
			first = b
		} else if b != first {
			t.Fatalf("pass %d: frame moved %v -> %v with no input", i, first, b)
		}
	}
	routes := g.avoidEdgeRoutes()
	mx, my, ok := pointAtT(routes["e1"], 0.5)
	if !ok {
		t.Fatal("no route for e1")
	}
	want := g.WorldToScreen(render.Point{X: int(math.Round(mx)), Y: int(math.Round(my))})
	got := render.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}
	if got != want {
		t.Errorf("short-edge badge centred at %v, want route midpoint %v", got, want)
	}
}
func edgeWidgetGraph(t *testing.T, widgetID string, w core.Widget) *Graph {
	t.Helper()
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 220, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: widgetID, EdgeID: "e1", T: 0, Widget: w}); err != nil {
		t.Fatalf("AddEdgeWidget: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(400, 400)
	g.Draw(gpu.NewEbitenSurface(img))
	return g
}

// TestInvalidateEdgeWidgetSize pins the invalidation contract: the frame
// caches the hosted widget's native size, so a widget that grows is NOT
// re-measured on the steady-state draw path — only InvalidateEdgeWidgetSize
// re-measures it (and re-seats the frame) on the next pass.
func TestInvalidateEdgeWidgetSize(t *testing.T) {
	rec := newLayoutRecorder("badge", 40, 20)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 220, 100, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0.5, Widget: rec}); err != nil {
		t.Fatalf("AddEdgeWidget: %v", err)
	}
	g.Layout(g.Bounds())
	img := ebiten.NewImage(400, 400)
	surf := gpu.NewEbitenSurface(img)
	g.Draw(surf)
	f := g.edgeFrames["w1"]
	if got := f.Bounds(); got.W != 40 || got.H != 20 {
		t.Fatalf("initial frame = %v, want native 40x20", got)
	}

	// Grow the widget with no invalidation: the next draws must NOT
	// re-measure — the frame holds its stale size.
	rec.naturalW, rec.naturalH = 80, 40
	g.Draw(surf)
	g.Draw(surf)
	if nw, nh := f.scaled.nativeW, f.scaled.nativeH; nw != 40 || nh != 20 {
		t.Fatalf("cached native = %dx%d after growth without invalidation, want stale 40x20", nw, nh)
	}
	if got := f.Bounds(); got.W != 40 || got.H != 20 {
		t.Fatalf("frame = %v after growth without invalidation, want stale 40x20", got)
	}

	// Unknown IDs are a safe no-op.
	g.InvalidateEdgeWidgetSize("missing")

	g.InvalidateEdgeWidgetSize("w1")
	g.Draw(surf)
	if nw, nh := f.scaled.nativeW, f.scaled.nativeH; nw != 80 || nh != 40 {
		t.Fatalf("cached native = %dx%d after invalidation, want re-measured 80x40", nw, nh)
	}
	if got := f.Bounds(); got.W != 80 || got.H != 40 {
		t.Errorf("frame = %v after invalidation, want re-seated 80x40", got)
	}
	if got := rec.lastLayout; got != (render.Rect{X: 0, Y: 0, W: 80, H: 40}) {
		t.Errorf("hosted widget laid out at %v, want native rect (0,0,80,40)", got)
	}
}

// TestEdgeWidgetValidation pins the API contract: nil, empty, duplicate,
// and unknown-edge attachments all fail instead of half-registering.
func TestEdgeWidgetValidation(t *testing.T) {
	g := NewGraph("g")
	if err := g.AddEdgeWidget(nil); err == nil {
		t.Error("nil widget must fail")
	}
	if err := g.AddEdgeWidget(&EdgeWidget{EdgeID: "nope"}); err == nil {
		t.Error("empty id must fail")
	}
	_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 200, 0, 80, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	leaf := core.NewBaseWidget("leaf")
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "nope", Widget: leaf}); err == nil {
		t.Error("unknown edge must fail")
	}
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", T: 0.5, Widget: leaf}); err != nil {
		t.Fatalf("valid attach: %v", err)
	}
	if err := g.AddEdgeWidget(&EdgeWidget{ID: "w1", EdgeID: "e1", Widget: leaf}); err == nil {
		t.Error("duplicate id must fail")
	}
	// Unknown removal is a safe no-op.
	g.RemoveEdgeWidget("missing")
	if len(g.edgeFrames) != 1 {
		t.Errorf("edgeFrames = %d, want the one valid widget", len(g.edgeFrames))
	}
}

// TestEdgeWidgetTracksRoute pins the core promise: the frame sits on the
// route near the source end, follows it when a node moves, and leaves
// with its edge on removal.
func TestEdgeWidgetTracksRoute(t *testing.T) {
	leaf := core.NewBaseWidget("leaf")
	leaf.SetMinSize(40, 20)
	g := edgeWidgetGraph(t, "w1", leaf)
	f := g.edgeFrames["w1"]
	if f == nil {
		t.Fatal("no frame registered")
	}
	b := f.Bounds()
	if b.W <= 0 || b.H <= 0 {
		t.Fatalf("frame has no size: %+v", b)
	}
	// Route a→b runs left to right around y≈115; t=0 sits at the source end.
	if b.X < 60 || b.X > 160 {
		t.Errorf("frame x = %d, want near the source end of the route", b.X)
	}
	before := b
	g.SetNodePosition("a", 20, 200)
	img := ebiten.NewImage(400, 400)
	g.Draw(gpu.NewEbitenSurface(img))
	after := f.Bounds()
	if after == before {
		t.Error("frame did not follow its route after the source node moved")
	}
	g.RemoveEdge("e1")
	if len(g.edgeFrames) != 0 {
		t.Error("edge removal must cascade to its widgets")
	}
	img2 := ebiten.NewImage(400, 400)
	g.Draw(gpu.NewEbitenSurface(img2)) // must not panic with no routes
}
