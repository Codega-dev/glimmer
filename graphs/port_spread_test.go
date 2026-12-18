package graphs

import (
	"fmt"
	"math"
	"sort"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// inheritanceGraph is n children under one parent, each with an inheritance
// edge into the parent's bottom side.
func inheritanceGraph(n int, marker EdgeMarker) *Graph {
	g := NewGraph("g")
	g.SetBounds(render.Rect{W: 1200, H: 600})
	_ = g.AddNode(graphMakeNode("p", 100, 0, 400, 60))
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("c%d", i)
		_ = g.AddNode(graphMakeNode(id, 110+i*(340/n), 260, 40, 40))
		_ = g.AddEdge(&GraphEdge{EdgeID: "e" + id, FromID: id, ToID: "p", Style: EdgeOrthogonal, TargetMarker: marker})
	}
	g.Layout(g.Bounds())
	return g
}

// parentPorts is where each edge meets the parent, sorted along the side.
func parentPorts(g *Graph) []float64 {
	var xs []float64
	for id, pts := range g.avoidEdgeRoutes() {
		_ = id
		xs = append(xs, pts[len(pts)-1].X)
	}
	sort.Float64s(xs)
	return xs
}

func TestWideMarkers_PortsClearOnOneSide(t *testing.T) {
	for _, marker := range []EdgeMarker{MarkerOpenTriangle, MarkerFilledDiamond, MarkerOneOrMore, MarkerZeroOrMore, MarkerOne, MarkerZeroOrOne} {
		_, half := MarkerExtent(marker, 0)
		for _, n := range []int{2, 3, 6} {
			xs := parentPorts(inheritanceGraph(n, marker))
			if len(xs) != n {
				t.Fatalf("marker %d, %d edges: %d routes", marker, n, len(xs))
			}
			for i := 1; i < len(xs); i++ {
				if gap := xs[i] - xs[i-1]; gap < 2*half {
					t.Errorf("marker %d, %d edges: ports %d and %d are %.1f apart, markers are %.1f wide", marker, n, i-1, i, gap, 2*half)
				}
			}
		}
	}
}

func TestWideMarkers_RoutesStayOrthogonalAndOnTheSide(t *testing.T) {
	g := inheritanceGraph(6, MarkerOpenTriangle)
	p := g.Node("p")
	for id, pts := range g.avoidEdgeRoutes() {
		for i := 0; i+1 < len(pts); i++ {
			if pts[i].X != pts[i+1].X && pts[i].Y != pts[i+1].Y {
				t.Errorf("%s: segment %d is diagonal", id, i)
			}
		}
		end := pts[len(pts)-1]
		if end.X < float64(p.X) || end.X > float64(p.X+400) || math.Abs(end.Y-60) > 1.5 {
			t.Errorf("%s: ends at %v, off the parent's bottom side", id, end)
		}
	}
}

func TestWideMarkers_NarrowMarkersRouteAsBefore(t *testing.T) {
	// Arrowheads are narrow: the pass must leave their routes to the router.
	with := inheritanceGraph(3, MarkerArrow)
	base := map[string][]pointF{}
	for id, pts := range with.avoidEdgeRoutes() {
		base[id] = append([]pointF(nil), pts...)
	}
	with.invalidateRoutes()
	spreadOff := with.avoidEdgeRoutes()
	for id, pts := range spreadOff {
		for i := range pts {
			if pts[i] != base[id][i] {
				t.Fatalf("%s moved between identical runs", id)
			}
		}
	}
}

func TestEndLabelsClear_BesideTheirEndsAndClearOfEverything(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		g := NewGraph("g")
		g.SetBounds(render.Rect{W: 800, H: 600})
		bx, by := 0, 200
		if horizontal {
			bx, by = 300, 0
		}
		_ = g.AddNode(graphMakeNode("a", 100, 0, 120, 60))
		_ = g.AddNode(graphMakeNode("b", 100+bx, by+60, 120, 60))
		_ = g.AddNode(graphMakeNode("c", 100+bx, by+260, 120, 60))
		_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeOrthogonal,
			SourceMarker: MarkerFilledDiamond, TargetMarker: MarkerArrow,
			SourceLabel: "1", TargetLabel: "0..*", Label: "holds", LabelPlacement: LabelOnLine, EndLabelsClear: true})
		_ = g.AddEdge(&GraphEdge{EdgeID: "e2", FromID: "c", ToID: "b", Style: EdgeOrthogonal,
			TargetMarker: MarkerOpenTriangle, TargetLabel: "1..*", EndLabelsClear: true})
		g.Layout(g.Bounds())
		a := g.AuditEndLabels()
		if a.Labels != 3 {
			t.Fatalf("horizontal=%v: %d end labels, want 3", horizontal, a.Labels)
		}
		if a.OnLines+a.OnMarkers+a.OnNodes+a.OnLabels != 0 {
			t.Errorf("horizontal=%v: end labels meet something: %+v", horizontal, a)
		}
	}
}

func TestEndLabels_DefaultPlacementUnchanged(t *testing.T) {
	// An edge that does not ask for clear labels keeps the original spot: the
	// label is not in endSpots.
	g := NewGraph("g")
	g.SetBounds(render.Rect{W: 400, H: 400})
	_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 0, 200, 80, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetLabel: "1"})
	g.Layout(g.Bounds())
	if g.anyClearEndLabel() || len(g.endLabelSpots(g.avoidEdgeRoutes())) != 0 {
		t.Error("an edge without EndLabelsClear got a placed end label")
	}
}

// crowdedERGraph is n entities packed side by side under one parent, each with
// a relationship whose cardinality ends on the parent's bottom side. The
// children are narrow and 8 px apart, so left alone the ports crowd within a
// few pixels of one another, closer than a marker is wide.
func crowdedERGraph(n int, marker EdgeMarker) *Graph {
	g := NewGraph("g")
	g.SetBounds(render.Rect{W: 1200, H: 600})
	_ = g.AddNode(graphMakeNode("p", 100, 0, 400, 60))
	for i := 0; i < n; i++ {
		id := fmt.Sprintf("c%d", i)
		_ = g.AddNode(graphMakeNode(id, 200+i*14, 260, 6, 40))
		_ = g.AddEdge(&GraphEdge{EdgeID: "e" + id, FromID: id, ToID: "p", Style: EdgeOrthogonal, TargetMarker: marker})
	}
	g.Layout(g.Bounds())
	return g
}

// TestWideMarkers_CardinalitiesClearWhenRelationshipsCrowdASide: with 2, 3 and
// 6 relationships ending on one side of an entity, no two cardinality markers
// overlap or touch, whichever cardinality it is.
func TestWideMarkers_CardinalitiesClearWhenRelationshipsCrowdASide(t *testing.T) {
	for _, marker := range []EdgeMarker{MarkerOneOrMore, MarkerZeroOrMore, MarkerOne, MarkerZeroOrOne} {
		_, half := MarkerExtent(marker, 0)
		for _, n := range []int{2, 3, 6} {
			xs := parentPorts(crowdedERGraph(n, marker))
			if len(xs) != n {
				t.Fatalf("marker %d, %d edges: %d routes", marker, n, len(xs))
			}
			for i := 1; i < len(xs); i++ {
				if gap := xs[i] - xs[i-1]; gap < 2*half+portGap-0.5 {
					t.Errorf("marker %d, %d edges: ports %d and %d are %.1f apart, markers are %.1f wide", marker, n, i-1, i, gap, 2*half)
				}
			}
		}
	}
}

// facingERGraph is n relationships between two entities that face each other
// squarely, so every line runs straight and none has a lane to slide.
func facingERGraph(n int, marker EdgeMarker) *Graph {
	g := NewGraph("g")
	g.SetBounds(render.Rect{W: 1200, H: 600})
	_ = g.AddNode(graphMakeNode("p", 100, 0, 400, 60))
	_ = g.AddNode(graphMakeNode("c", 100, 260, 400, 60))
	for i := 0; i < n; i++ {
		_ = g.AddEdge(&GraphEdge{EdgeID: fmt.Sprintf("e%d", i), FromID: "c", ToID: "p", Style: EdgeOrthogonal, SourceMarker: marker, TargetMarker: marker, Width: 1})
	}
	g.Layout(g.Bounds())
	return g
}

// TestWideMarkers_StraightParallelRelationshipsKeepTheirMarkersApart: several
// relationships between two entities facing each other run side by side, and
// their cardinalities clear one another at both ends.
func TestWideMarkers_StraightParallelRelationshipsKeepTheirMarkersApart(t *testing.T) {
	for _, marker := range []EdgeMarker{MarkerOneOrMore, MarkerZeroOrMore, MarkerOne, MarkerZeroOrOne} {
		_, half := MarkerExtent(marker, 1)
		for _, n := range []int{2, 3, 6} {
			routes := facingERGraph(n, marker).avoidEdgeRoutes()
			if len(routes) != n {
				t.Fatalf("marker %d, %d edges: %d routes", marker, n, len(routes))
			}
			for _, end := range []int{0, 1} {
				var xs []float64
				for _, pts := range routes {
					xs = append(xs, pts[end*(len(pts)-1)].X)
				}
				sort.Float64s(xs)
				for i := 1; i < len(xs); i++ {
					if gap := xs[i] - xs[i-1]; gap < 2*half+portGap-0.5 {
						t.Errorf("marker %d, %d edges, end %d: ports %d and %d are %.1f apart, need %.1f", marker, n, end, i-1, i, gap, 2*half+portGap)
					}
				}
			}
		}
	}
}

// TestWideMarkers_RoutingUnchangedWithoutCardinalities: a graph with no
// cardinality marker asks the router for nothing extra.
func TestWideMarkers_RoutingUnchangedWithoutCardinalities(t *testing.T) {
	if d := cardinalityNudging(facingERGraph(3, MarkerOpenTriangle).edges); d != 0 {
		t.Errorf("a graph of triangles asks for nudging %.1f", d)
	}
	if d := cardinalityNudging(facingERGraph(3, MarkerNone).edges); d != 0 {
		t.Errorf("a graph with no markers asks for nudging %.1f", d)
	}
}

// TestAuditRoutes_CountsMarkersOnMarkers: the audit reports two ends whose
// markers overlap, and none for ports the spreading has cleared.
func TestAuditRoutes_CountsMarkersOnMarkers(t *testing.T) {
	for _, n := range []int{2, 3, 6} {
		g := inheritanceGraph(n, MarkerOpenTriangle)
		if got := g.AuditRoutes().MarkersOnMarkers; got != 0 {
			t.Errorf("%d inheritance edges into one side: %d marker overlaps, want none", n, got)
		}
	}
}

// TestMarkersOnMarkers_CountsOverlappingBoxes: two triangles whose tips are 4 px
// apart overlap; 40 px apart they do not; and two ends stacked on purpose
// (ExactDst into one node) are not counted.
func TestMarkersOnMarkers_CountsOverlappingBoxes(t *testing.T) {
	route := func(id string, x float64, exact bool) routeItem {
		e := &GraphEdge{EdgeID: id, ToID: "p", Width: 1, TargetMarker: MarkerOpenTriangle, ExactDst: exact}
		return routeItem{edge: e, pts: []pointF{{X: x, Y: 0}, {X: x, Y: 100}}}
	}
	if got := markersOnMarkers([]routeItem{route("a", 50, false), route("b", 54, false)}, 1); got != 1 {
		t.Errorf("tips 4 px apart: %d overlaps, want 1", got)
	}
	if got := markersOnMarkers([]routeItem{route("a", 50, false), route("b", 90, false)}, 1); got != 0 {
		t.Errorf("tips 40 px apart: %d overlaps, want 0", got)
	}
	if got := markersOnMarkers([]routeItem{route("a", 50, true), route("b", 54, true)}, 1); got != 0 {
		t.Errorf("stacked on purpose: %d overlaps, want 0", got)
	}
}
