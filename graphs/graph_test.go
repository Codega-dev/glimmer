package graphs

import (
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

const drawSize = 200

func smokeTest(t *testing.T, name string, w core.Widget) {
	t.Helper()
	natural := w.Measure(render.Constraints{MaxW: drawSize, MaxH: drawSize})
	if natural.W <= 0 || natural.H <= 0 {
		t.Fatalf("%s: expected non-zero natural size, got %+v", name, natural)
	}
	w.Layout(render.Rect{X: 0, Y: 0, W: drawSize, H: drawSize})
	if w.Bounds().IsEmpty() {
		t.Fatalf("%s: bounds empty after Layout", name)
	}
	img := ebiten.NewImage(drawSize, drawSize)
	w.Draw(gpu.NewEbitenSurface(img))
}

// graphMakeNode is a small helper used by every test that needs nodes — keeps
// the per-test setup short and consistent.
func graphMakeNode(id string, x, y, w, h int) *GraphNode {
	return &GraphNode{NodeID: id, X: x, Y: y, W: w, H: h}
}

func TestGraph_Smoke(t *testing.T) {
	g := NewGraph("g")
	if err := g.AddNode(graphMakeNode("a", 0, 0, 80, 40)); err != nil {
		t.Fatalf("add a: %v", err)
	}
	if err := g.AddNode(graphMakeNode("b", 200, 0, 80, 40)); err != nil {
		t.Fatalf("add b: %v", err)
	}
	if err := g.AddNode(graphMakeNode("c", 100, 200, 80, 40)); err != nil {
		t.Fatalf("add c: %v", err)
	}
	if err := g.AddEdge(&GraphEdge{FromID: "a", ToID: "b", Style: EdgeStraight}); err != nil {
		t.Fatalf("add edge a-b: %v", err)
	}
	if err := g.AddEdge(&GraphEdge{FromID: "b", ToID: "c", Style: EdgeOrthogonal}); err != nil {
		t.Fatalf("add edge b-c: %v", err)
	}
	smokeTest(t, "Graph", g)
}

func TestGraph_AddRemoveNode(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 50, 30))
	_ = g.AddNode(graphMakeNode("b", 100, 0, 50, 30))
	_ = g.AddEdge(&GraphEdge{FromID: "a", ToID: "b"})

	if g.Node("a") == nil {
		t.Fatalf("Node(a) should not be nil")
	}
	if err := g.AddNode(graphMakeNode("a", 0, 0, 0, 0)); err == nil {
		t.Fatalf("expected duplicate-id error")
	}

	g.RemoveNode("a")
	if g.Node("a") != nil {
		t.Fatalf("Node(a) should be nil after remove")
	}
	if len(g.Edges()) != 0 {
		t.Fatalf("removing a should cascade-delete the a-b edge, got %d edges", len(g.Edges()))
	}
}

// TestGraph_SetNodeWidget verifies that swapping a node's widget at runtime
// updates both the GraphNode reference and the frame's cached inner widget,
// and that the frame's measured size follows the new widget. Regression for
// "+ field" rebuild that grew the frame but kept rendering the old card.
func TestGraph_SetNodeWidget(t *testing.T) {
	g := NewGraph("g")
	first := testutil.NewFakeLeaf("first", 80, 40)
	_ = g.AddNode(&GraphNode{NodeID: "n", Widget: first})
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	gotW, gotH := nodeSize(g.Node("n"))
	if gotW != 80 || gotH != 40 {
		t.Fatalf("initial node size: want 80x40, got %dx%d", gotW, gotH)
	}

	second := testutil.NewFakeLeaf("second", 80, 120)
	g.SetNodeWidget("n", second)

	if g.Node("n").Widget != second {
		t.Fatalf("Node.Widget not swapped")
	}
	gotW, gotH = nodeSize(g.Node("n"))
	if gotW != 80 || gotH != 120 {
		t.Fatalf("post-swap node size: want 80x120, got %dx%d", gotW, gotH)
	}
	// The frame must hit-test into the new widget, not the old one.
	frameKids := g.frames["n"].Children()
	if len(frameKids) != 1 || frameKids[0] != second {
		t.Fatalf("frame children not rebuilt to {second}, got %v", frameKids)
	}
}

func TestGraph_AddRemoveEdge(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 50, 30))
	_ = g.AddNode(graphMakeNode("b", 100, 0, 50, 30))

	if err := g.AddEdge(&GraphEdge{FromID: "a", ToID: "missing"}); err == nil {
		t.Fatalf("expected error for unknown to-id")
	}
	if err := g.AddEdge(&GraphEdge{FromID: "missing", ToID: "b"}); err == nil {
		t.Fatalf("expected error for unknown from-id")
	}
	if err := g.AddEdge(&GraphEdge{FromID: "a", ToID: "b"}); err != nil {
		t.Fatalf("add edge: %v", err)
	}
	if len(g.Edges()) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(g.Edges()))
	}
	id := g.Edges()[0].EdgeID
	g.RemoveEdge(id)
	if len(g.Edges()) != 0 {
		t.Fatalf("expected 0 edges after remove, got %d", len(g.Edges()))
	}
}

// --- geometry ---------------------------------------------------------------

func TestRectExit(t *testing.T) {
	r := render.Rect{X: 0, Y: 0, W: 100, H: 100}
	c := pointF{X: 50, Y: 50}
	cases := []struct {
		name        string
		to          pointF
		wantOnSide  string
		expectXNear float64
		expectYNear float64
	}{
		{"right", pointF{X: 200, Y: 50}, "right", 100, 50},
		{"left", pointF{X: -200, Y: 50}, "left", 0, 50},
		{"top", pointF{X: 50, Y: -200}, "top", 50, 0},
		{"bottom", pointF{X: 50, Y: 200}, "bottom", 50, 100},
		{"top-right diag", pointF{X: 150, Y: -50}, "either", 100, 0}, // exits along diagonal
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			p := rectExit(r, c, tc.to)
			// p must be on the rect boundary.
			onBoundary := p.X == 0 || p.X == 100 || p.Y == 0 || p.Y == 100
			if !onBoundary {
				t.Fatalf("exit %v not on rect boundary", p)
			}
			// And inside the rect on the perpendicular axis.
			if p.X < -0.001 || p.X > 100.001 || p.Y < -0.001 || p.Y > 100.001 {
				t.Fatalf("exit %v outside rect", p)
			}
		})
	}
}

func TestOrthogonalSingleBend(t *testing.T) {
	// Wide horizontal separation — algorithm picks horizontal-first.
	a := render.Rect{X: 0, Y: 0, W: 50, H: 50}
	b := render.Rect{X: 300, Y: 100, W: 50, H: 50}
	pts := orthogonalPath(a, b)
	if len(pts) != 3 {
		t.Fatalf("expected 3-point path, got %d: %+v", len(pts), pts)
	}
	// Horizontal-first means: first leg horizontal, second leg vertical.
	if math.Abs(pts[0].Y-pts[1].Y) > 0.001 {
		t.Fatalf("first leg should be horizontal: %+v -> %+v", pts[0], pts[1])
	}
	if math.Abs(pts[1].X-pts[2].X) > 0.001 {
		t.Fatalf("second leg should be vertical: %+v -> %+v", pts[1], pts[2])
	}

	// Tall vertical separation — algorithm picks vertical-first.
	a = render.Rect{X: 0, Y: 0, W: 50, H: 50}
	b = render.Rect{X: 50, Y: 400, W: 50, H: 50}
	pts = orthogonalPath(a, b)
	if len(pts) != 3 {
		t.Fatalf("expected 3-point path, got %d", len(pts))
	}
	if math.Abs(pts[0].X-pts[1].X) > 0.001 {
		t.Fatalf("first leg should be vertical: %+v -> %+v", pts[0], pts[1])
	}
	if math.Abs(pts[1].Y-pts[2].Y) > 0.001 {
		t.Fatalf("second leg should be horizontal: %+v -> %+v", pts[1], pts[2])
	}
}

func TestBezierSampling(t *testing.T) {
	a := render.Rect{X: 0, Y: 0, W: 50, H: 50}
	b := render.Rect{X: 300, Y: 0, W: 50, H: 50}
	pts := bezierPath(a, b)
	if len(pts) != bezierSegments+1 {
		t.Fatalf("expected %d points, got %d", bezierSegments+1, len(pts))
	}
	// First and last points lie on each rect's exit border.
	if pts[0].X < float64(a.X) || pts[0].X > float64(a.X+a.W) ||
		pts[0].Y < float64(a.Y) || pts[0].Y > float64(a.Y+a.H) {
		// Endpoint is outside source rect — only acceptable on the boundary.
		// rectExit places it on the boundary; allow ±0.001 slack.
		if math.Abs(pts[0].X-float64(a.X+a.W)) > 0.001 &&
			math.Abs(pts[0].X-float64(a.X)) > 0.001 &&
			math.Abs(pts[0].Y-float64(a.Y+a.H)) > 0.001 &&
			math.Abs(pts[0].Y-float64(a.Y)) > 0.001 {
			t.Fatalf("start point %v not on source border", pts[0])
		}
	}
}

// --- AutoLayout -------------------------------------------------------------

// TestAutoLayout_DiamondDistinctNoOverlap exercises a 4-node
// diamond DAG (A→B, A→C, B→D, C→D). The earlier layered layout
// is gone — stress majorization places nodes wherever the graph
// metric pulls them, which doesn't have to align A above B/C. The
// invariants that survive the algorithm change: all four nodes
// land at distinct positions and no two cards overlap.
func TestAutoLayout_DiamondDistinctNoOverlap(t *testing.T) {
	g := NewGraph("g")
	for _, id := range []string{"A", "B", "C", "D"} {
		_ = g.AddNode(graphMakeNode(id, 0, 0, 60, 30))
	}
	_ = g.AddEdge(&GraphEdge{FromID: "A", ToID: "B"})
	_ = g.AddEdge(&GraphEdge{FromID: "A", ToID: "C"})
	_ = g.AddEdge(&GraphEdge{FromID: "B", ToID: "D"})
	_ = g.AddEdge(&GraphEdge{FromID: "C", ToID: "D"})

	g.AutoLayout()

	type pt struct{ X, Y int }
	seen := map[pt]string{}
	nodes := []*GraphNode{g.Node("A"), g.Node("B"), g.Node("C"), g.Node("D")}
	for _, n := range nodes {
		p := pt{n.X, n.Y}
		if other, ok := seen[p]; ok {
			t.Fatalf("nodes %q and %q share position (%d,%d)", n.NodeID, other, n.X, n.Y)
		}
		seen[p] = n.NodeID
	}
	for i := 0; i < len(nodes); i++ {
		for j := i + 1; j < len(nodes); j++ {
			a, b := nodes[i], nodes[j]
			if a.X < b.X+b.W && a.X+a.W > b.X && a.Y < b.Y+b.H && a.Y+a.H > b.Y {
				t.Fatalf("post-AutoLayout overlap: %q (%d,%d %dx%d) and %q (%d,%d %dx%d)",
					a.NodeID, a.X, a.Y, a.W, a.H, b.NodeID, b.X, b.Y, b.W, b.H)
			}
		}
	}
}

// TestAutoLayout_CycleNoCrash is the regression for the old
// cycle-removal pass: a pure cycle must produce a non-panicking
// layout with every node at a distinct position. Stress
// majorization handles cycles natively (no edge reversal needed)
// so the surviving assertion is structural: no panic, no
// stacking.
func TestAutoLayout_CycleNoCrash(t *testing.T) {
	g := NewGraph("g")
	for _, id := range []string{"A", "B", "C"} {
		_ = g.AddNode(graphMakeNode(id, 0, 0, 60, 30))
	}
	_ = g.AddEdge(&GraphEdge{FromID: "A", ToID: "B"})
	_ = g.AddEdge(&GraphEdge{FromID: "B", ToID: "C"})
	_ = g.AddEdge(&GraphEdge{FromID: "C", ToID: "A"})

	g.AutoLayout()

	type pt struct{ X, Y int }
	seen := map[pt]string{}
	for _, id := range []string{"A", "B", "C"} {
		n := g.Node(id)
		p := pt{n.X, n.Y}
		if other, ok := seen[p]; ok {
			t.Fatalf("cycle layout stacked %q on %q at (%d,%d)", id, other, n.X, n.Y)
		}
		seen[p] = id
	}
}

// --- interaction (handlers driven directly, dispatcher bypassed) ------------

// nodeFrameForTest returns the internal frame for a node id; used so tests
// can simulate clicks on a specific node without the full dispatcher.
func nodeFrameForTest(g *Graph, id string) *graphNodeFrame { return g.frames[id] }

func TestGraph_NodeDragMovesSelectedNode(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 100, 100, 60, 30))
	g.Layout(g.Bounds())

	moves := 0
	var lastID string
	g.SubscribeNodeMoved(func(ev NodeMoveEvent) { moves++; lastID = ev.NodeID })

	frame := nodeFrameForTest(g, "a")
	// Press inside the node body, away from any port handle.
	frame.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 130, Y: 115}})
	if g.interaction != isDraggingNodes {
		t.Fatalf("expected isDraggingNodes after press on node body, got %d", g.interaction)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 160, Y: 145}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 160, Y: 145}})

	// Cursor moved (+30, +30) screen, zoom=1 → node should follow exactly.
	n := g.Node("a")
	if n.X != 130 || n.Y != 130 {
		t.Fatalf("expected node at (130,130) after drag delta (30,30), got (%d,%d)", n.X, n.Y)
	}
	if moves != 1 || lastID != "a" {
		t.Fatalf("expected OnNodeMoved fired once for 'a', got moves=%d id=%q", moves, lastID)
	}
}

func TestGraph_RubberBandSelectsIntersectingNodes(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 10, 10, 50, 30))
	_ = g.AddNode(graphMakeNode("b", 100, 10, 50, 30))
	_ = g.AddNode(graphMakeNode("c", 10, 200, 50, 30))
	g.Layout(g.Bounds())

	selChanged := 0
	g.SubscribeSelectionChanged(func(_ []string) { selChanged++ })

	// Rubber-band over a (top-left) and b (top-right) but not c (far down).
	g.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if g.interaction != isRubberBand {
		t.Fatalf("expected isRubberBand, got %d", g.interaction)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: 80}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 200, Y: 80}})

	got := g.SelectedIDs()
	if len(got) != 2 {
		t.Fatalf("expected 2 selected (a,b), got %v", got)
	}
	want := map[string]bool{"a": true, "b": true}
	for _, id := range got {
		if !want[id] {
			t.Fatalf("unexpected selected id %q", id)
		}
	}
	if selChanged == 0 {
		t.Fatalf("expected OnSelectionChanged to fire")
	}
}

func TestGraph_PanMiddleDrag(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	g.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonMiddle, Pos: render.Point{X: 50, Y: 50}})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 80, Y: 70}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonMiddle, Pos: render.Point{X: 80, Y: 70}})

	// Cursor moved (+30, +20) screen — at zoom 1 pan should be -(30,20).
	if int(g.PanX) != -30 {
		t.Fatalf("expected PanX=-30, got %v", g.PanX)
	}
	if int(g.PanY) != -20 {
		t.Fatalf("expected PanY=-20, got %v", g.PanY)
	}
	if g.interaction != isIdle {
		t.Fatalf("expected isIdle after pan up, got %d", g.interaction)
	}
}

func TestGraph_ZoomKeepsCursorWorldFixed(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	// Place the cursor at a non-trivial point so the zoom-around-cursor
	// invariant is meaningful.
	cursor := render.Point{X: 100, Y: 100}
	worldBefore := g.ScreenToWorld(cursor)
	g.OnWheel(&core.WheelEvent{Pos: cursor, DY: 1})
	if g.Zoom <= 1.0 {
		t.Fatalf("expected zoom to increase past 1.0, got %v", g.Zoom)
	}
	worldAfter := g.ScreenToWorld(cursor)
	// World point under the cursor must remain the same (within rounding).
	if worldBefore != worldAfter {
		t.Fatalf("cursor world point should be invariant under wheel zoom: before=%v after=%v",
			worldBefore, worldAfter)
	}
}

func TestGraph_EdgeCreationViaPortHandle(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 50, 50, 60, 40))
	_ = g.AddNode(graphMakeNode("b", 250, 50, 60, 40))
	g.Layout(g.Bounds())

	// Mark 'a' as the hover target so the frame's port handles are active.
	g.hoverNodeID = "a"

	created := 0
	var fromGot, toGot string
	g.OnEdgeCreated = func(from, to string) bool {
		created++
		fromGot, toGot = from, to
		return true
	}

	frameA := nodeFrameForTest(g, "a")
	// Right port handle of frame a — center is at (frameA.Right()-handleInset, frameA.Y+H/2).
	handleCenter := render.Point{
		X: frameA.Bounds().Right() - handleInset(),
		Y: frameA.Bounds().Y + frameA.Bounds().H/2,
	}
	frameA.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: handleCenter})
	if g.interaction != isDraggingEdge {
		t.Fatalf("expected isDraggingEdge after handle press, got %d", g.interaction)
	}

	// Drag over node b's centre.
	bCenter := render.Point{X: 280, Y: 70}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: bCenter})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: bCenter})

	if created != 1 || fromGot != "a" || toGot != "b" {
		t.Fatalf("expected OnEdgeCreated(a,b) once, got created=%d from=%q to=%q",
			created, fromGot, toGot)
	}
	if len(g.Edges()) != 1 {
		t.Fatalf("expected 1 edge after drop, got %d", len(g.Edges()))
	}
}

func TestGraph_EdgeCreationRejected(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 50, 50, 60, 40))
	_ = g.AddNode(graphMakeNode("b", 250, 50, 60, 40))
	g.Layout(g.Bounds())
	g.hoverNodeID = "a"

	g.OnEdgeCreated = func(_, _ string) bool { return false }

	frameA := nodeFrameForTest(g, "a")
	handleCenter := render.Point{
		X: frameA.Bounds().Right() - handleInset(),
		Y: frameA.Bounds().Y + frameA.Bounds().H/2,
	}
	frameA.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: handleCenter})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 280, Y: 70}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 280, Y: 70}})

	if len(g.Edges()) != 0 {
		t.Fatalf("expected 0 edges when callback rejects, got %d", len(g.Edges()))
	}
}

func TestGraph_EscapeCancelsRubberBand(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 400})
	g.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if g.interaction != isRubberBand {
		t.Fatalf("expected isRubberBand")
	}
	g.OnKeyDown(&core.KeyEvent{Key: core.KeyEscape})
	if g.interaction != isIdle {
		t.Fatalf("expected isIdle after Escape, got %d", g.interaction)
	}
}

// --- hierarchical containment & auto-reparent --------------------------------

func TestGraph_ParentExpandsToFitChildren(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 600, H: 600})
	_ = g.AddNode(graphMakeNode("p", 100, 100, 80, 30))
	c := graphMakeNode("c", 200, 200, 60, 40)
	c.ParentID = "p"
	_ = g.AddNode(c)
	g.Layout(g.Bounds())

	pf := g.frames["p"]
	cf := g.frames["c"]
	// Parent's expanded bounds must fully enclose the child's bounds.
	if pf.Bounds().X > cf.Bounds().X || pf.Bounds().Right() < cf.Bounds().Right() ||
		pf.Bounds().Y > cf.Bounds().Y || pf.Bounds().Bottom() < cf.Bounds().Bottom() {
		t.Fatalf("parent bounds %v don't enclose child bounds %v", pf.Bounds(), cf.Bounds())
	}
	if !pf.containmentExpanded {
		t.Fatalf("parent should be containment-expanded once it has a child")
	}
}

func TestGraph_DragParentMovesAllDescendants(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 800})
	_ = g.AddNode(graphMakeNode("p", 100, 100, 80, 30))
	c1 := graphMakeNode("c1", 200, 200, 50, 30)
	c1.ParentID = "p"
	_ = g.AddNode(c1)
	c2 := graphMakeNode("c2", 300, 250, 50, 30)
	c2.ParentID = "p"
	_ = g.AddNode(c2)
	gc := graphMakeNode("gc", 320, 280, 30, 20)
	gc.ParentID = "c2"
	_ = g.AddNode(gc)
	g.Layout(g.Bounds())

	// Select parent and drag it. Use the parent frame's own header area
	// (top-left of the expanded chrome, where the inner widget renders) to
	// avoid the child frames in the chrome's middle.
	pf := g.frames["p"]
	pressPos := render.Point{X: pf.Bounds().X + 5, Y: pf.Bounds().Y + 5}
	pf.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pressPos})
	if g.interaction != isDraggingNodes {
		t.Fatalf("expected isDraggingNodes after press on parent header, got %d", g.interaction)
	}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: pressPos.X + 50, Y: pressPos.Y + 70}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: pressPos.X + 50, Y: pressPos.Y + 70}})

	// All four nodes should have shifted by exactly the same delta.
	dx, dy := g.Node("p").X-100, g.Node("p").Y-100
	if dx != 50 || dy != 70 {
		t.Fatalf("parent moved by (%d,%d), expected (50,70)", dx, dy)
	}
	for _, id := range []string{"c1", "c2", "gc"} {
		n := g.Node(id)
		want := render.Point{X: g.Node(id).X, Y: g.Node(id).Y}
		// Each child's delta from its original position must equal (dx, dy).
		switch id {
		case "c1":
			if n.X != 200+dx || n.Y != 200+dy {
				t.Fatalf("c1 moved to (%d,%d), expected (%d,%d)", n.X, n.Y, 200+dx, 200+dy)
			}
		case "c2":
			if n.X != 300+dx || n.Y != 250+dy {
				t.Fatalf("c2 moved to (%d,%d), expected (%d,%d)", n.X, n.Y, 300+dx, 250+dy)
			}
		case "gc":
			if n.X != 320+dx || n.Y != 280+dy {
				t.Fatalf("gc moved to (%d,%d), expected (%d,%d)", n.X, n.Y, 320+dx, 280+dy)
			}
		}
		_ = want
	}
}

func TestGraph_RemoveNodeCascadesToChildren(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("p", 0, 0, 50, 30))
	c := graphMakeNode("c", 0, 0, 50, 30)
	c.ParentID = "p"
	_ = g.AddNode(c)

	removed := []string{}
	g.SubscribeNodeRemoved(func(id string) { removed = append(removed, id) })

	g.RemoveNode("p")
	if g.Node("c") != nil {
		t.Fatalf("child c should also be removed when its parent is removed")
	}
	if len(removed) != 2 {
		t.Fatalf("OnNodeRemoved should fire twice (child then parent), got %d (%v)", len(removed), removed)
	}
	if removed[0] != "c" || removed[1] != "p" {
		t.Fatalf("expected leaf-first order [c, p], got %v", removed)
	}
}

func TestGraph_AutoReparentOnDragOutOfTenant(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 800})
	_ = g.AddNode(graphMakeNode("school", 100, 100, 200, 30))
	stud := graphMakeNode("student", 120, 140, 60, 30)
	stud.ParentID = "school"
	_ = g.AddNode(stud)
	g.Layout(g.Bounds())

	reparents := []string{}
	g.SubscribeNodeReparented(func(ev NodeReparentEvent) {
		reparents = append(reparents, ev.NodeID+":"+ev.OldParentID+"->"+ev.NewParentID)
	})

	// Drag the student far away from the school's chrome.
	sf := g.frames["student"]
	pressPos := render.Point{X: sf.Bounds().X + 5, Y: sf.Bounds().Y + 5}
	sf.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pressPos})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: pressPos.X + 500, Y: pressPos.Y + 400}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: pressPos.X + 500, Y: pressPos.Y + 400}})

	if g.Node("student").ParentID != "" {
		t.Fatalf("expected student to be top-level after drag-out, got ParentID=%q", g.Node("student").ParentID)
	}
	if len(reparents) != 1 || reparents[0] != "student:school->" {
		t.Fatalf("expected single OnNodeReparented(student, school, ''), got %v", reparents)
	}
}

func TestGraph_AutoReparentOnDragIntoTenant(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 800})
	_ = g.AddNode(graphMakeNode("school", 100, 100, 200, 30))
	// Give the school a child so it becomes containment-expanded.
	helper := graphMakeNode("helper", 120, 140, 50, 30)
	helper.ParentID = "school"
	_ = g.AddNode(helper)
	_ = g.AddNode(graphMakeNode("student", 600, 600, 60, 30))
	g.Layout(g.Bounds())

	sf := g.frames["student"]
	pressPos := render.Point{X: sf.Bounds().X + 5, Y: sf.Bounds().Y + 5}
	sf.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pressPos})
	// Drag into the middle of the school's chrome.
	pf := g.frames["school"]
	target := render.Point{X: pf.Bounds().X + pf.Bounds().W/2, Y: pf.Bounds().Y + pf.Bounds().H/2}
	g.OnMouseMove(&core.MouseMoveEvent{Pos: target})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: target})

	if g.Node("student").ParentID != "school" {
		t.Fatalf("expected student.ParentID=school after drag-in, got %q", g.Node("student").ParentID)
	}
}

func TestGraph_AutoReparentSkipsSelfAndDescendants(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 800})
	_ = g.AddNode(graphMakeNode("outer", 50, 50, 200, 30))
	inner := graphMakeNode("inner", 70, 100, 100, 30)
	inner.ParentID = "outer"
	_ = g.AddNode(inner)
	g.Layout(g.Bounds())

	// Drag the outer (with inner sliding along) — outer's centre should
	// ostensibly land inside its own descendant's chrome on some moves, but
	// auto-reparent must reject self/descendants to prevent cycles.
	of := g.frames["outer"]
	pressPos := render.Point{X: of.Bounds().X + 5, Y: of.Bounds().Y + 5}
	of.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pressPos})
	g.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: pressPos.X + 5, Y: pressPos.Y + 5}})
	g.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: pressPos.X + 5, Y: pressPos.Y + 5}})

	if g.Node("outer").ParentID != "" {
		t.Fatalf("outer should remain top-level (no self/descendant cycle), got ParentID=%q", g.Node("outer").ParentID)
	}
}

func TestSetNodeParent_RejectsCycle(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 50, 30))
	b := graphMakeNode("b", 0, 0, 50, 30)
	b.ParentID = "a"
	_ = g.AddNode(b)
	if err := g.SetNodeParent("a", "b"); err == nil {
		t.Fatalf("expected cycle rejection when parenting a under its descendant b")
	}
}

// --- markers, line styles, separator -----------------------------------------

func TestEdgeMarkerKindsAreDistinct(t *testing.T) {
	// The enum values must differ so callers can disambiguate.
	seen := map[EdgeMarker]bool{
		MarkerNone:           true,
		MarkerArrow:          true,
		MarkerOpenTriangle:   true,
		MarkerFilledTriangle: true,
		MarkerOpenDiamond:    true,
		MarkerFilledDiamond:  true,
	}
	if len(seen) != 6 {
		t.Fatalf("expected 6 distinct EdgeMarker values, got %d", len(seen))
	}
}

func TestPolylineLengthAndMidpoint(t *testing.T) {
	pts := []pointF{{0, 0}, {100, 0}, {100, 100}}
	if l := polylineLength(pts); l != 200 {
		t.Fatalf("expected length 200, got %v", l)
	}
	mid, _ := pointAtArcLength(pts, 100)
	if mid.X != 100 || mid.Y != 0 {
		t.Fatalf("expected midpoint at corner (100, 0), got %v", mid)
	}
}

func TestDashPattern(t *testing.T) {
	if d, g := dashPattern(LineSolid); d != 0 || g != 0 {
		t.Fatalf("solid should have no dash pattern, got %v/%v", d, g)
	}
	if d, _ := dashPattern(LineDashed); d <= 0 {
		t.Fatalf("dashed should have positive dash length")
	}
	if d, _ := dashPattern(LineDotted); d <= 0 {
		t.Fatalf("dotted should have positive dot length")
	}
}

func TestSeparator_Smoke(t *testing.T) {
	s := inputs.NewSeparator("sep")
	smokeTest(t, "Separator", s)
}

func TestGraph_OnNodeActivated(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})

	var got string
	g.SubscribeNodeActivated(func(id string) { got = id })

	frame := g.frames["a"]
	if frame == nil {
		t.Fatalf("frame missing")
	}
	if frame.OnDoubleClick == nil {
		t.Fatalf("OnDoubleClick not wired on frame")
	}
	frame.OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if got != "a" {
		t.Fatalf("OnNodeActivated called with %q, want %q", got, "a")
	}
}

// --- zoom render invariance --------------------------------------------------

// layoutRecorder is a minimal core.Widget that captures the rect it was last
// laid out at, plus the rects of any children added to it. Used by zoom tests
// to verify the wrapped widget is laid out at native dimensions regardless
// of graph zoom (so internal text/padding doesn't reflow when zooming).
type layoutRecorder struct {
	*core.BaseWidget
	naturalW, naturalH int
	lastLayout         render.Rect
	layoutCount        int
}

func newLayoutRecorder(id string, w, h int) *layoutRecorder {
	r := &layoutRecorder{
		BaseWidget: core.NewBaseWidget(id),
		naturalW:   w,
		naturalH:   h,
	}
	return r
}

func (r *layoutRecorder) Measure(c render.Constraints) render.Size {
	return r.ClampToHints(render.Size{W: r.naturalW, H: r.naturalH}, c)
}

func (r *layoutRecorder) Layout(rect render.Rect) {
	r.SetBounds(rect)
	r.lastLayout = rect
	r.layoutCount++
}

func (r *layoutRecorder) Draw(_ canvas.Surface) {}

// TestGraph_InnerWidgetLaidOutAtNativeSize verifies that the widget wrapped
// in a GraphNode is always Layout()'d with native (zoom=1) dimensions —
// not a zoom-scaled rect — so the widget's internal layout (text, padding,
// children) doesn't reflow when the graph zooms in or out.
//
// Without this guarantee, zooming out shrinks the widget's layout box and
// the widget reflows its content (label heights, paddings) inside the
// smaller rect — visible elements drift relative to the chrome and the
// "render identically, just scaled" property is lost.
func TestGraph_InnerWidgetLaidOutAtNativeSize(t *testing.T) {
	const nativeW, nativeH = 200, 120
	rec := newLayoutRecorder("rec", nativeW, nativeH)

	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	if err := g.AddNode(&GraphNode{NodeID: "n", X: 100, Y: 100, W: nativeW, H: nativeH, Widget: rec}); err != nil {
		t.Fatalf("add node: %v", err)
	}

	for _, z := range []float64{0.5, 1.0, 1.5, 2.0} {
		g.Zoom = z
		g.Layout(g.Bounds())
		if rec.lastLayout.W != nativeW || rec.lastLayout.H != nativeH {
			t.Errorf("zoom=%v: inner widget laid out at %dx%d, want %dx%d (native size — widget should not reflow under zoom)",
				z, rec.lastLayout.W, rec.lastLayout.H, nativeW, nativeH)
		}
	}
}

// TestGraph_FrameBoundsScaleWithZoom verifies the outer node frame's
// screen-space bounds DO scale with zoom: the frame is the visible footprint
// (used for hit-testing, selection chrome, port handles), and at zoom=2 a
// native-200×120 node should occupy 400×240 screen pixels.
func TestGraph_FrameBoundsScaleWithZoom(t *testing.T) {
	const nativeW, nativeH = 200, 120
	rec := newLayoutRecorder("rec", nativeW, nativeH)

	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	_ = g.AddNode(&GraphNode{NodeID: "n", X: 0, Y: 0, W: nativeW, H: nativeH, Widget: rec})

	cases := []struct {
		zoom         float64
		wantW, wantH int
	}{
		{0.5, 100, 60},
		{1.0, 200, 120},
		{2.0, 400, 240},
	}
	for _, tc := range cases {
		g.Zoom = tc.zoom
		g.Layout(g.Bounds())
		b := nodeFrameForTest(g, "n").Bounds()
		if b.W != tc.wantW || b.H != tc.wantH {
			t.Errorf("zoom=%v: frame bounds = %dx%d, want %dx%d (= zoom × native)",
				tc.zoom, b.W, b.H, tc.wantW, tc.wantH)
		}
	}
}

// TestGraph_FrameOriginFollowsWorldToScreen verifies that the node frame's
// screen origin matches g.WorldToScreen(node.X, node.Y) at every zoom level.
// This is the same invariant the cursor-anchored zoom relies on, applied to
// the visible node position.
func TestGraph_FrameOriginFollowsWorldToScreen(t *testing.T) {
	rec := newLayoutRecorder("rec", 100, 60)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	_ = g.AddNode(&GraphNode{NodeID: "n", X: 50, Y: 75, W: 100, H: 60, Widget: rec})

	for _, z := range []float64{0.5, 1.0, 2.0} {
		g.Zoom = z
		g.Layout(g.Bounds())
		want := g.WorldToScreen(render.Point{X: 50, Y: 75})
		got := nodeFrameForTest(g, "n").Bounds()
		if got.X != want.X || got.Y != want.Y {
			t.Errorf("zoom=%v: frame origin = (%d,%d), want WorldToScreen = (%d,%d)",
				z, got.X, got.Y, want.X, want.Y)
		}
	}
}

// TestGraph_NestedChildLayoutStableUnderZoom uses a small stretch-to-fit
// container to verify zoom invariance flows into the wrapped widget's
// descendants. Children stretch to fill the incoming rect's width, so a
// scaled-down rect would visibly produce smaller children. With native-size
// layout the children's sizes must be identical at every zoom level —
// proving the layout is computed once at native size and only scaled at
// draw time.
func TestGraph_NestedChildLayoutStableUnderZoom(t *testing.T) {
	box := newRecorderTree("box", 140, 80)
	box.addChild(newLayoutRecorder("a", 120, 30))
	box.addChild(newLayoutRecorder("b", 120, 30))

	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	_ = g.AddNode(&GraphNode{NodeID: "n", X: 50, Y: 50, W: 140, H: 80, Widget: box})

	g.Zoom = 1.0
	g.Layout(g.Bounds())
	refA := box.children[0].lastLayout
	refB := box.children[1].lastLayout

	for _, z := range []float64{0.5, 0.75, 1.5, 2.0} {
		g.Zoom = z
		g.Layout(g.Bounds())
		gotA := box.children[0].lastLayout
		gotB := box.children[1].lastLayout
		if gotA.W != refA.W || gotA.H != refA.H {
			t.Errorf("zoom=%v: child 'a' size = %dx%d, want native %dx%d (parent rect was scaled, children reflowed)",
				z, gotA.W, gotA.H, refA.W, refA.H)
		}
		if gotB.W != refB.W || gotB.H != refB.H {
			t.Errorf("zoom=%v: child 'b' size = %dx%d, want native %dx%d",
				z, gotB.W, gotB.H, refB.W, refB.H)
		}
	}
}

// recorderTree is a tiny vertical-stacking container used to verify that the
// wrapped widget's children don't reflow when the graph is zoomed. Children
// stretch to fill the incoming rect's width — the same pattern most real
// containers (Container, ScrollArea, etc.) follow — so a scaled rect would
// produce visibly smaller children.
type recorderTree struct {
	*core.BaseWidget
	naturalW, naturalH int
	children           []*layoutRecorder
}

func newRecorderTree(id string, w, h int) *recorderTree {
	return &recorderTree{
		BaseWidget: core.NewBaseWidget(id),
		naturalW:   w,
		naturalH:   h,
	}
}

func (r *recorderTree) addChild(c *layoutRecorder) {
	r.children = append(r.children, c)
}

func (r *recorderTree) Measure(c render.Constraints) render.Size {
	return r.ClampToHints(render.Size{W: r.naturalW, H: r.naturalH}, c)
}

func (r *recorderTree) Layout(rect render.Rect) {
	r.SetBounds(rect)
	y := rect.Y
	for _, ch := range r.children {
		ch.Layout(render.Rect{X: rect.X, Y: y, W: rect.W, H: ch.naturalH})
		y += ch.naturalH
	}
}

func (r *recorderTree) Draw(_ canvas.Surface) {}

// clickableLeaf is a layoutRecorder that also records click events.
// Used by TestGraph_HitTestReachesInnerWidget to prove the dispatcher's
// hit-test recurses into a wrapped widget's children at the right
// transformed coordinates.
type clickableLeaf struct {
	*layoutRecorder
	clicks int
}

func newClickableLeaf(id string, w, h int) *clickableLeaf {
	r := newLayoutRecorder(id, w, h)
	c := &clickableLeaf{layoutRecorder: r}
	r.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft {
			c.clicks++
			ev.Handled = true
		}
	}
	return c
}

// TestGraph_HitTestReachesInnerWidget verifies that a click landing inside
// a node's wrapped widget is routed all the way down to the wrapped
// widget's own click handler — not absorbed by the surrounding frame.
// Catches the regression where graph nodes silently dropped input meant
// for editable cards (table header rename, "+ field" buttons, etc.).
func TestGraph_HitTestReachesInnerWidget(t *testing.T) {
	leaf := newClickableLeaf("leaf", 100, 60)

	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	_ = g.AddNode(&GraphNode{NodeID: "n", X: 50, Y: 50, W: 100, H: 60, Widget: leaf})
	g.Zoom = 1.0
	g.Layout(g.Bounds())

	// Frame is at world (50,50) with zoom=1 → screen (50,50)..(150,110).
	// Click in the centre.
	frame := nodeFrameForTest(g, "n")
	cursor := render.Point{X: frame.Bounds().X + 30, Y: frame.Bounds().Y + 30}

	target := dispatch.HitTest(g, cursor)
	if target == nil {
		t.Fatalf("HitTest returned nil — cursor %v should hit something", cursor)
	}
	if target.ID() != "leaf" {
		t.Fatalf("HitTest returned %q, want %q (cursor inside wrapped widget should reach it)",
			target.ID(), "leaf")
	}

	// Simulate the dispatcher's bubble walk: fire OnMouseDown from target
	// up to root, stopping when handled.
	ev := &core.MouseEvent{Pos: cursor, Button: core.MouseButtonLeft}
	for w := target; w != nil; w = w.Parent() {
		if cb := w.Base().OnMouseDown; cb != nil {
			cb(ev)
		}
		if ev.Handled {
			break
		}
	}
	if leaf.clicks != 1 {
		t.Errorf("expected leaf.OnMouseDown to fire once, got %d", leaf.clicks)
	}
}

// TestGraph_RenderAtMultipleZoomsSucceeds is a smoke test that renders the
// same graph at several zoom levels without panicking. Catches regressions
// where a zoom-aware draw path mishandles nil cache images, zero-area
// offscreen buffers, or extreme zoom values clamped to MinZoom/MaxZoom.
func TestGraph_RenderAtMultipleZoomsSucceeds(t *testing.T) {
	rec := newLayoutRecorder("rec", 100, 60)
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	_ = g.AddNode(&GraphNode{NodeID: "n", X: 50, Y: 50, W: 100, H: 60, Widget: rec})

	for _, z := range []float64{g.MinZoom, 0.5, 1.0, 2.0, g.MaxZoom} {
		g.Zoom = z
		g.Layout(g.Bounds())
		img := ebiten.NewImage(600, 400)
		// A panic here would fail the test automatically.
		g.Draw(gpu.NewEbitenSurface(img))
	}
}

// --- EdgesVisible / position persistence / ZoomToFit -------------------------

func TestGraph_EdgesVisibleDefault(t *testing.T) {
	if g := NewGraph("g"); !g.EdgesVisible {
		t.Fatalf("NewGraph should default EdgesVisible=true")
	}
}

// TestGraph_EdgesVisibleToggle checks the flag is a pure display toggle:
// rendering with it off (and back on) doesn't panic and never mutates the
// edge model. (Pixel-level readback isn't available outside an ebiten game
// loop, so the gating itself is a one-line early return in drawEdges.)
func TestGraph_EdgesVisibleToggle(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: drawSize, H: drawSize})
	_ = g.AddNode(graphMakeNode("a", 10, 90, 30, 20))
	_ = g.AddNode(graphMakeNode("b", 160, 90, 30, 20))
	_ = g.AddEdge(&GraphEdge{FromID: "a", ToID: "b", Style: EdgeStraight, TargetMarker: MarkerArrow})

	for _, visible := range []bool{false, true} {
		g.EdgesVisible = visible
		g.Layout(g.Bounds())
		img := ebiten.NewImage(drawSize, drawSize)
		g.Draw(gpu.NewEbitenSurface(img)) // a panic here fails the test
		if len(g.Edges()) != 1 {
			t.Fatalf("EdgesVisible=%v changed the edge model: have %d edges, want 1", visible, len(g.Edges()))
		}
	}
}

// TestGraph_NodePositionsRoundTrip verifies the bulk persistence primitives:
// SetNodePositions applies by id, ignores unknown ids, does NOT publish
// NodeMoved (so a layout restore can't loop back into a save), and
// NodePositions returns an independent copy.
func TestGraph_NodePositionsRoundTrip(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 0, 0, 80, 40))
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 400})

	moved := 0
	g.SubscribeNodeMoved(func(NodeMoveEvent) { moved++ })

	g.SetNodePositions(map[string]render.Point{
		"a":       {X: 100, Y: 200},
		"b":       {X: 300, Y: 400},
		"missing": {X: 9, Y: 9},
	})

	if got := g.Node("a"); got.X != 100 || got.Y != 200 {
		t.Fatalf("node a = (%d,%d), want (100,200)", got.X, got.Y)
	}
	if got := g.Node("b"); got.X != 300 || got.Y != 400 {
		t.Fatalf("node b = (%d,%d), want (300,400)", got.X, got.Y)
	}
	if moved != 0 {
		t.Fatalf("SetNodePositions must not publish NodeMoved, got %d", moved)
	}

	pos := g.NodePositions()
	if pos["a"] != (render.Point{X: 100, Y: 200}) || pos["b"] != (render.Point{X: 300, Y: 400}) {
		t.Fatalf("NodePositions round-trip mismatch: %+v", pos)
	}
	if _, ok := pos["missing"]; ok {
		t.Fatalf("NodePositions returned an entry for an unknown id")
	}
	pos["a"] = render.Point{X: -1, Y: -1}
	if g.Node("a").X != 100 {
		t.Fatalf("NodePositions returned a live map; expected a defensive copy")
	}
}

// TestGraph_ZoomToFit frames spread-out nodes inside the viewport (inset by
// padding) and keeps zoom within the configured clamp.
func TestGraph_ZoomToFit(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	_ = g.AddNode(graphMakeNode("a", 0, 0, 100, 60))
	_ = g.AddNode(graphMakeNode("b", 900, 540, 100, 60))
	g.Layout(g.Bounds())

	g.ZoomToFit(20)

	if g.Zoom < g.MinZoom || g.Zoom > g.MaxZoom {
		t.Fatalf("zoom %v out of [%v,%v]", g.Zoom, g.MinZoom, g.MaxZoom)
	}
	gb := g.Bounds()
	for _, id := range []string{"a", "b"} {
		f := g.frames[id]
		if f == nil {
			t.Fatalf("frame %q missing", id)
		}
		fb := f.Bounds()
		if fb.X < gb.X || fb.Y < gb.Y || fb.Right() > gb.Right() || fb.Bottom() > gb.Bottom() {
			t.Errorf("node %q frame %+v not contained in graph bounds %+v after ZoomToFit", id, fb, gb)
		}
	}
}

func TestGraph_NodeActiveDefaultAndDraw(t *testing.T) {
	g := NewGraph("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: drawSize, H: drawSize})
	_ = g.AddNode(graphMakeNode("a", 20, 20, 80, 40))
	if g.Node("a").Active {
		t.Fatalf("GraphNode.Active should default false")
	}
	// An Active node draws its accent chrome without panicking.
	g.Node("a").Active = true
	g.Layout(g.Bounds())
	img := ebiten.NewImage(drawSize, drawSize)
	g.Draw(gpu.NewEbitenSurface(img))
}
