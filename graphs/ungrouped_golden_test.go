package graphs

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ricochet2200/ariadne/layered"
)

// ungroupedFixture is a graph with no groups: a cycle, a fan-out, a long edge,
// a disconnected pair, an anchored-free straight edge and a self-loop.
func ungroupedFixture() *Graph {
	g := NewGraph("g")
	sizes := map[string][2]int{"a": {80, 40}, "b": {120, 50}, "c": {80, 40}, "d": {100, 60}, "e": {80, 40}, "f": {90, 40}, "x": {80, 40}, "y": {80, 40}}
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "x", "y"} {
		_ = g.AddNode(graphMakeNode(id, 0, 0, sizes[id][0], sizes[id][1]))
	}
	for _, e := range [][2]string{{"a", "b"}, {"a", "c"}, {"b", "d"}, {"c", "d"}, {"d", "a"}, {"d", "e"}, {"a", "e"}, {"e", "f"}, {"x", "y"}} {
		_ = g.AddEdge(&GraphEdge{FromID: e[0], ToID: e[1], Style: EdgeOrthogonal})
	}
	_ = g.AddEdge(&GraphEdge{FromID: "b", ToID: "c", Style: EdgeStraight})
	_ = g.AddEdge(&GraphEdge{FromID: "f", ToID: "f", Style: EdgeOrthogonal})
	return g
}

// dumpUngrouped renders positions and every edge route as text.
func dumpUngrouped(g *Graph) string {
	laidOut(g)
	g.invalidateRoutes()
	routes := g.avoidEdgeRoutes()
	var b strings.Builder
	for _, n := range g.nodes {
		fmt.Fprintf(&b, "%s %d,%d\n", n.NodeID, n.X, n.Y)
	}
	for _, e := range g.edges {
		fmt.Fprintf(&b, "%s>%s", e.FromID, e.ToID)
		for _, p := range routes[e.EdgeID] {
			fmt.Fprintf(&b, " %.1f,%.1f", p.X, p.Y)
		}
		b.WriteString("\n")
	}
	return b.String()
}

// TestUngrouped_LayoutAndRoutesUnchanged pins what a graph with no groups
// looked like before nested arrange and group edges existed: node positions
// from AutoArrange and every routed edge. Regenerate only with a reason.
func TestUngrouped_LayoutAndRoutesUnchanged(t *testing.T) {
	g := ungroupedFixture()
	g.AutoArrange(layered.Options{})
	got := dumpUngrouped(g)
	if os.Getenv("DUMP_UNGROUPED") != "" {
		t.Logf("\n%s", got)
	}
	if got != ungroupedGolden {
		t.Errorf("ungrouped graph changed.\ngot:\n%s\nwant:\n%s", got, ungroupedGolden)
	}
}

// TestUngrouped_NestedArrangeMatchesAutoArrange pins that with no groups the
// top-down nested arrange is the flat one. (Left-to-right differs on purpose:
// see AutoArrangeNested.)
func TestUngrouped_NestedArrangeMatchesAutoArrange(t *testing.T) {
	a := ungroupedFixture()
	a.AutoArrange(layered.Options{})
	b := ungroupedFixture()
	b.AutoArrangeNested(NestedArrange{})
	if x, y := dumpUngrouped(a), dumpUngrouped(b); x != y {
		t.Errorf("nested differs from flat:\nflat:\n%s\nnested:\n%s", x, y)
	}
}

// ungroupedGolden was captured from the code before nested arrange existed.
const ungroupedGolden = `a 95,0
b 0,120
c 70,250
d 60,370
e 95,510
f 90,630
x 75,790
y 0,910
a>b 129.0,40.0 129.0,80.0 60.0,80.0 60.0,120.0
a>c 141.0,40.0 141.0,234.0 110.0,234.0 110.0,250.0
b>d 60.0,170.0 60.0,246.0 54.0,246.0 54.0,354.0 98.0,354.0 98.0,370.0
c>d 110.0,290.0 110.0,370.0
d>a 122.0,370.0 122.0,306.0 166.0,306.0 166.0,56.0 117.0,56.0 117.0,40.0
d>e 110.0,430.0 110.0,470.0 129.0,470.0 129.0,510.0
a>e 153.0,40.0 153.0,120.0 176.0,120.0 176.0,446.0 141.0,446.0 141.0,510.0
e>f 135.0,550.0 135.0,630.0
x>y 115.0,830.0 115.0,870.0 40.0,870.0 40.0,910.0
b>c 70.0,170.0 102.0,250.0
f>f 180.0,640.0 210.0,640.0 210.0,660.0 180.0,660.0
`
