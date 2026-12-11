package graphs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// staggeredChain builds n+1 nodes zig-zagging between two rows and n edges of
// style between neighbours. Each edge is a diagonal, which the orthogonal
// router can only solve with an elbow.
func staggeredChain(tb testing.TB, n int, style EdgeStyle) *Graph {
	tb.Helper()
	g := NewGraph("g")
	for i := 0; i <= n; i++ {
		if err := g.AddNode(graphMakeNode(fmt.Sprintf("n%d", i), i*120, (i%2)*160, 80, 40)); err != nil {
			tb.Fatal(err)
		}
	}
	for i := 0; i < n; i++ {
		if err := g.AddEdge(&GraphEdge{FromID: fmt.Sprintf("n%d", i), ToID: fmt.Sprintf("n%d", i+1), Style: style}); err != nil {
			tb.Fatal(err)
		}
	}
	return g
}

// BenchmarkRouteStraightEdges is one full route rebuild of a 50-edge graph
// whose edges are all EdgeStraight.
func BenchmarkRouteStraightEdges(b *testing.B) {
	g := staggeredChain(b, 50, EdgeStraight)
	g.Measure(render.Constraints{MaxW: drawSize, MaxH: drawSize})
	g.Layout(render.Rect{W: drawSize, H: drawSize})
	g.invalidateRoutes()
	if n := len(g.avoidEdgeRoutes()); n != 50 {
		b.Fatalf("routes = %d, want 50", n)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.invalidateRoutes()
		g.avoidEdgeRoutes()
	}
}
