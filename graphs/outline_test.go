package graphs

import (
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// diamondMetric reports how far p is from the diamond inscribed in r, in the
// diamond's own metric (0 on the outline, 1 on the box side).
func diamondMetric(r render.Rect, p pointF) float64 {
	cx, cy := float64(r.X)+float64(r.W)/2, float64(r.Y)+float64(r.H)/2
	return math.Abs(p.X-cx)/(float64(r.W)/2) + math.Abs(p.Y-cy)/(float64(r.H)/2)
}

// TestOutline_DiamondEndpoint: a routed edge into a diamond ends on the
// diamond, not on the box side, and stays orthogonal.
func TestOutline_DiamondEndpoint(t *testing.T) {
	g := NewGraph("g")
	directNode(g, "a", 20, 40, 60, 100, map[string]int{"r": 50}, false)
	directNode(g, "d", 300, 40, 100, 100, map[string]int{"q": 25}, true)
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "d", Style: EdgeOrthogonal, FromAnchor: "r", ToAnchor: "q", TargetMarker: MarkerArrow})
	r := routeOf(t, g, "e")
	end := r[len(r)-1]
	box := render.Rect{X: 300, Y: 40, W: 100, H: 100}
	if end.X <= 300 {
		t.Fatalf("route ends at x=%v, still on the box side 300", end.X)
	}
	// y = 65 is a quarter down the diamond: its left outline is at x=325.
	if math.Abs(end.X-325) > 0.01 || math.Abs(diamondMetric(box, end)-1) > 1e-6 {
		t.Errorf("route ends at %v, want (325,65) on the diamond", end)
	}
	if prev := r[len(r)-2]; prev.Y != end.Y {
		t.Errorf("last segment is not horizontal: %v -> %v", prev, end)
	}
	// A route that already ends on a tip stays put: the midpoint of the left
	// side is the diamond's tip.
	g2 := NewGraph("g")
	directNode(g2, "a", 20, 40, 60, 100, nil, false)
	directNode(g2, "d", 300, 40, 100, 100, nil, true)
	_ = g2.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "d", Style: EdgeOrthogonal})
	if r2 := routeOf(t, g2, "e"); r2[len(r2)-1].X > 300.5 {
		t.Errorf("tip-bound route moved off the tip: %v", r2[len(r2)-1])
	}
}

// TestOutline_StraightEndsOnOutline: a straight centre-to-centre edge between
// two diamonds ends on each outline.
func TestOutline_StraightEndsOnOutline(t *testing.T) {
	g := NewGraph("g")
	directNode(g, "a", 20, 40, 100, 100, nil, true)
	directNode(g, "b", 300, 240, 100, 100, nil, true)
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeStraight})
	if g.usesLegacyLine(g.edges[0]) {
		t.Fatal("an edge on shaped nodes must not use the box line")
	}
	r := routeOf(t, g, "e")
	if m := diamondMetric(render.Rect{X: 20, Y: 40, W: 100, H: 100}, r[0]); math.Abs(m-1) > 1e-6 {
		t.Errorf("start %v is off the outline (metric %v)", r[0], m)
	}
	if m := diamondMetric(render.Rect{X: 300, Y: 240, W: 100, H: 100}, r[1]); math.Abs(m-1) > 1e-6 {
		t.Errorf("end %v is off the outline (metric %v)", r[1], m)
	}
}

func TestSnapToOutline_NoHitKeepsPoint(t *testing.T) {
	poly := [][2]float64{{0, 0}, {10, 0}, {5, 10}}
	p := pointF{X: 100, Y: 100}
	if got := snapToOutline(poly, p, pointF{X: 1, Y: 0}); got != p {
		t.Errorf("a ray that misses moved the point to %v", got)
	}
}
