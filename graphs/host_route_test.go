package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// hostRouteGraph is two nodes and an edge with the route its host gave it.
func hostRouteGraph(t *testing.T, route []render.Point, at *render.Point) *Graph {
	t.Helper()
	g := NewGraph("g")
	for _, n := range []*GraphNode{graphMakeNode("a", 0, 0, 80, 60), graphMakeNode("b", 300, 200, 80, 60), graphMakeNode("c", 300, 0, 80, 60)} {
		if err := g.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}
	for _, e := range []*GraphEdge{
		{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "given", LabelPlacement: LabelOnLine, Route: route, LabelAt: at},
		{EdgeID: "f", FromID: "a", ToID: "c", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "found", LabelPlacement: LabelOnLine},
	} {
		if err := g.AddEdge(e); err != nil {
			t.Fatal(err)
		}
	}
	smokeTest(t, "Graph", g)
	g.avoidEdgeRoutes()
	return g
}

// TestHostRoute_DrawnAsGiven: an edge with a Route keeps it, with its label where
// LabelAt says, and the other edges are routed as if it were not there.
func TestHostRoute_DrawnAsGiven(t *testing.T) {
	route := []render.Point{{X: 40, Y: 60}, {X: 40, Y: 230}, {X: 300, Y: 230}}
	at := render.Point{X: 180, Y: 230}
	g := hostRouteGraph(t, route, &at)
	got := g.cachedRoutes["e"]
	if len(got) != len(route) {
		t.Fatalf("route %v, want %v", got, route)
	}
	for i, p := range route {
		if got[i] != (pointF{X: float64(p.X), Y: float64(p.Y)}) {
			t.Errorf("point %d at %v, want %v", i, got[i], p)
		}
	}
	want := g.WorldToScreen(at)
	if sp := g.edgeLabelSpots(g.avoidEdgeRoutes())["e"]; sp.At != (pointF{X: float64(want.X), Y: float64(want.Y)}) || sp.Hits != 0 {
		t.Errorf("label at %v with %d hits, want %v", sp.At, sp.Hits, want)
	}
	free := hostRouteGraph(t, nil, nil)
	a, b := g.cachedRoutes["f"], free.cachedRoutes["f"]
	if len(a) < 2 || len(b) < 2 {
		t.Fatalf("the other edge is not routed: %v %v", a, b)
	}
	if len(free.cachedRoutes["e"]) < 2 {
		t.Error("an edge without a Route is not routed")
	}
}

// TestHostRoute_LabelCountsWhatItCovers: a label its host puts on a node stays
// there, and the audit says so.
func TestHostRoute_LabelCountsWhatItCovers(t *testing.T) {
	at := render.Point{X: 40, Y: 30}
	g := hostRouteGraph(t, []render.Point{{X: 40, Y: 60}, {X: 40, Y: 230}, {X: 300, Y: 230}}, &at)
	if a := g.AuditRoutes(); a.LabelsOnNodes != 1 {
		t.Errorf("%+v, want one label on a node", a)
	}
}

// TestChromeSize_LeastExtentOfAGroup: ChromeW and ChromeH widen a group's chrome,
// never cut it short, and 0 leaves it at its members' extent.
func TestChromeSize_LeastExtentOfAGroup(t *testing.T) {
	chrome := func(w, h int) (world, screen render.Rect) {
		g := NewGraph("g")
		grp := graphMakeNode("grp", 0, 0, 60, 20)
		grp.ChromeW, grp.ChromeH = w, h
		in := graphMakeNode("in", 0, 40, 100, 50)
		in.ParentID = "grp"
		for _, n := range []*GraphNode{grp, in} {
			if err := g.AddNode(n); err != nil {
				t.Fatal(err)
			}
		}
		smokeTest(t, "Graph", g)
		return g.endpointRect(g.Node("grp")), g.frames["grp"].Bounds()
	}
	plain, drawn := chrome(0, 0)
	if same, _ := chrome(10, 10); same != plain {
		t.Errorf("a smaller least size changed the chrome: %v, was %v", same, plain)
	}
	wide, wideDrawn := chrome(plain.W+50, plain.H+30)
	if wide.W != plain.W+50 || wide.H != plain.H+30 || wide.X != plain.X || wide.Y != plain.Y {
		t.Errorf("chrome %v, want %v with 50 and 30 more", wide, plain)
	}
	if wideDrawn.W != drawn.W+50 || wideDrawn.H != drawn.H+30 {
		t.Errorf("drawn %v, want %v with 50 and 30 more", wideDrawn, drawn)
	}
}

// TestHeaderX_MovesTheHeaderAlone: a header further from the left leaves the chrome
// where it was, as wide as the header needs, and is drawn and steered round where
// the node's X says.
func TestHeaderX_MovesTheHeaderAlone(t *testing.T) {
	group := func(by int) (g *Graph, chrome, title, drawn, header render.Rect) {
		g = NewGraph("g")
		grp := graphMakeNode("grp", by, 0, 60, 20)
		grp.HeaderX = by
		grp.Widget = core.NewBaseWidget("title")
		in := graphMakeNode("in", 0, 40, 100, 50)
		in.ParentID = "grp"
		for _, n := range []*GraphNode{grp, in} {
			if err := g.AddNode(n); err != nil {
				t.Fatal(err)
			}
		}
		smokeTest(t, "Graph", g)
		title, ok := g.groupTitleRect(g.Node("grp"))
		if !ok {
			t.Fatal("the group has no title")
		}
		return g, g.endpointRect(g.Node("grp")), title, g.frames["grp"].Bounds(), g.frames["grp"].contentRect()
	}
	_, chrome, title, drawn, header := group(0)
	_, c, at, d, h := group(30)
	if c != chrome || d != drawn {
		t.Errorf("a header 30 further in changes the chrome: %v and %v, were %v and %v", c, d, chrome, drawn)
	}
	if at.X != title.X+30 || h.X != header.X+30 || at.Y != title.Y || h.Y != header.Y {
		t.Errorf("the header is at %v and drawn at %v, was at %v and %v", at, h, title, header)
	}
	if _, c, at, _, _ := group(90); c.X != chrome.X || c.W != chrome.W+50 || at.Right() > c.Right() {
		t.Errorf("a header past its members at %v in %v", at, c)
	}
}

// auditOf is the audit of two edges from a to b and a to c with the given routes.
func auditOf(t *testing.T, one, two []render.Point, label *render.Point) RouteAudit {
	t.Helper()
	g := hostRouteGraph(t, one, label)
	g.edges[1].Route = two
	mid := render.Point{X: (two[0].X + two[1].X) / 2, Y: (two[0].Y + two[1].Y) / 2}
	g.edges[1].LabelAt = &mid
	g.invalidateRoutes()
	return g.AuditRoutes()
}

// TestAudit_RoutesOverlappingCountsSharedNodes: two edges that leave one node
// on one line count, and so do two a couple of pixels apart; two that cross, or
// keep their distance, do not.
func TestAudit_RoutesOverlappingCountsSharedNodes(t *testing.T) {
	at := render.Point{X: 200, Y: 230}
	level := []render.Point{{X: 80, Y: 30}, {X: 300, Y: 30}}
	for _, c := range []struct {
		name string
		one  []render.Point
		want int
	}{
		{"on one line from the node they share", []render.Point{{X: 80, Y: 30}, {X: 200, Y: 30}, {X: 200, Y: 230}, {X: 300, Y: 230}}, 1},
		{"two pixels apart", []render.Point{{X: 80, Y: 32}, {X: 200, Y: 32}, {X: 200, Y: 230}, {X: 300, Y: 230}}, 1},
		{"a port apart", []render.Point{{X: 80, Y: 46}, {X: 200, Y: 46}, {X: 200, Y: 230}, {X: 300, Y: 230}}, 0},
		{"crossing", []render.Point{{X: 40, Y: 0}, {X: 40, Y: -20}, {X: 120, Y: -20}, {X: 120, Y: 230}, {X: 300, Y: 230}}, 0},
	} {
		if a := auditOf(t, c.one, level, &at); a.RoutesOverlapping != c.want {
			t.Errorf("%s: %d, want %d", c.name, a.RoutesOverlapping, c.want)
		}
	}
}

// TestAudit_LabelsOnOwnEndsAndBorders: a label over its own arrowhead counts, and
// one across a group's border.
func TestAudit_LabelsOnOwnEndsAndBorders(t *testing.T) {
	route := []render.Point{{X: 40, Y: 60}, {X: 40, Y: 230}, {X: 300, Y: 230}}
	level := []render.Point{{X: 80, Y: 30}, {X: 300, Y: 30}}
	onHead, clear := render.Point{X: 280, Y: 230}, render.Point{X: 170, Y: 230}
	if a := auditOf(t, route, level, &onHead); a.LabelsOnOwnEnds != 1 {
		t.Errorf("on the head: %+v", a)
	}
	if a := auditOf(t, route, level, &clear); a.LabelsOnOwnEnds != 0 || a.LabelsOnBorders != 0 {
		t.Errorf("clear: %+v", a)
	}
	g := hostRouteGraph(t, route, &clear)
	in := graphMakeNode("in", 190, 215, 40, 10)
	in.ParentID = "grp"
	for _, n := range []*GraphNode{graphMakeNode("grp", 190, 195, 30, 10), in} {
		if err := g.AddNode(n); err != nil {
			t.Fatal(err)
		}
	}
	g.relayout()
	if a := g.AuditRoutes(); a.LabelsOnBorders != 1 {
		t.Errorf("across a border: %+v", a)
	}
}
