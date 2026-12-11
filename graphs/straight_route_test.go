package graphs

import (
	"reflect"
	"testing"
)

// TestStraightEdgeRoutesDoNotGrowWithEdgeCount: with only straight edges the
// router is never built (it would cost at least a shape per node and a
// connector per edge), and the lines share one backing array, so a full
// rebuild's allocations do not grow with the edge count. Only the result
// maps' own tables grow, by a handful across 150 extra edges.
func TestStraightEdgeRoutesDoNotGrowWithEdgeCount(t *testing.T) {
	allocs := func(n int) float64 {
		g := staggeredChain(t, n, EdgeStraight)
		smokeTest(t, "Graph", g)
		return testing.AllocsPerRun(20, func() {
			g.invalidateRoutes()
			g.avoidEdgeRoutes()
		})
	}
	// 150 extra edges: anything per-edge (a route slice, a router shape or
	// connector) would add 150 or more; the maps' tables add a few.
	if small, large := allocs(50), allocs(200); large-small >= 10 {
		t.Errorf("rebuilding 200 straight edges allocates %v per run, 50 allocate %v; the cost grows with the edge count", large, small)
	}
}

// TestStraightEdgesSkipRouter: an EdgeStraight edge's cached route is its
// plain world line, not a router polyline. routeScreenPts throws a router
// route away for straight edges, so routing them was pure cost; the cache
// still holds a line for hover, culling and edge widgets.
func TestStraightEdgesSkipRouter(t *testing.T) {
	g := staggeredChain(t, 50, EdgeStraight)
	smokeTest(t, "Graph", g) // lays out so frames exist
	g.invalidateRoutes()
	routes := g.avoidEdgeRoutes()
	if len(routes) != 50 {
		t.Fatalf("routes = %d, want 50 plain lines", len(routes))
	}
	for _, e := range g.edges {
		if got, want := routes[e.EdgeID], worldStraightRoute(g, e); !reflect.DeepEqual(got, want) {
			t.Errorf("edge %s route = %v, want the straight line %v", e.EdgeID, got, want)
		}
	}

	// Control: the same diagonals routed orthogonally come back from the
	// router with elbows, so the check above tells the two paths apart.
	o := staggeredChain(t, 50, EdgeOrthogonal)
	smokeTest(t, "Graph", o)
	o.invalidateRoutes()
	ortho := o.avoidEdgeRoutes()
	e := o.edges[0]
	if got := ortho[e.EdgeID]; len(got) < 3 || reflect.DeepEqual(got, worldStraightRoute(o, e)) {
		t.Errorf("orthogonal control route = %v, want a routed polyline with an elbow", got)
	}
}
