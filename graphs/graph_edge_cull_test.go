package graphs

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/render"
)

func TestPolylineScreenBounds(t *testing.T) {
	pts := []pointF{{X: 10, Y: 20}, {X: 50, Y: 5}, {X: 30, Y: 60}}
	// minX=10 minY=5 maxX=50 maxY=60, margin 4.
	got := polylineScreenBounds(pts, 4)
	want := render.Rect{X: 6, Y: 1, W: 48, H: 63}
	if got != want {
		t.Fatalf("polylineScreenBounds = %+v, want %+v", got, want)
	}
}

// TestGraph_EdgeHoverBBoxCullKeepsDetection guards the hover bbox cull: it must
// still detect the cursor sitting on an edge (not wrongly skip it), and report
// no hover when the cursor is far away (the case the cull short-circuits).
func TestGraph_EdgeHoverBBoxCullKeepsDetection(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 300, 0, 80, 40))
	if err := g.AddEdge(&GraphEdge{FromID: "a", ToID: "b", Style: EdgeOrthogonal}); err != nil {
		t.Fatalf("add edge: %v", err)
	}
	g.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	routes := g.avoidEdgeRoutes() // populates cachedRoutes + cachedRouteBounds
	var eid string
	for id := range routes {
		eid = id
	}
	if eid == "" || len(routes[eid]) < 2 {
		t.Skip("router produced no route for this fixture")
	}
	if _, ok := g.cachedRouteBounds[eid]; !ok {
		t.Fatal("cachedRouteBounds not populated alongside cachedRoutes")
	}

	// A vertex of the route lies exactly on the polyline. pan=0/zoom=1 makes
	// WorldToScreen an identity, so the screen point sits on the edge.
	v := routes[eid][len(routes[eid])/2]
	onEdge := g.WorldToScreen(render.Point{X: int(v.X), Y: int(v.Y)})
	g.updateEdgeHover(onEdge)
	if g.hoverEdgeID != eid {
		t.Fatalf("cursor on edge: hoverEdgeID=%q, want %q (bbox cull wrongly skipped it?)", g.hoverEdgeID, eid)
	}

	// Far outside every route's bounding box: the cull skips the distance walk
	// and no edge is hovered.
	g.updateEdgeHover(render.Point{X: 5000, Y: 5000})
	if g.hoverEdgeID != "" {
		t.Fatalf("cursor far from all edges: hoverEdgeID=%q, want empty", g.hoverEdgeID)
	}
}

// TestGraph_DrawWithEdgesPannedOffscreen exercises the edge draw-cull path:
// panning the whole diagram far out of view must not panic and must leave the
// edges culled (nothing to draw), i.e. the bbox/overlap guard runs cleanly.
func TestGraph_DrawWithEdgesPannedOffscreen(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 300, 0, 80, 40))
	_ = g.AddEdge(&GraphEdge{FromID: "a", ToID: "b", Style: EdgeOrthogonal})
	g.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	// Pan so the whole diagram sits far to the upper-left of the viewport.
	g.PanX, g.PanY = 100000, 100000
	g.Layout(g.Bounds())

	screen := gpu.NewEbitenSurface(ebiten.NewImage(400, 300))
	g.Draw(screen) // must not panic; edges are culled
}
