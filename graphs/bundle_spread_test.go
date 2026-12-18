package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// bundleGraph is a over b, w wide, with one edge for each label, one out of two
// the other way.
func bundleGraph(t *testing.T, w int, labels ...string) *Graph {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	g := nestedGraph(nestedSpec{id: "a", w: w, h: 40}, nestedSpec{id: "b", w: w, h: 40})
	for i, l := range labels {
		e := &GraphEdge{EdgeID: "e" + string(rune('0'+i)), FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: l, LabelPlacement: LabelOnLine}
		if i%2 == 1 {
			e.FromID, e.ToID = "b", "a"
		}
		_ = g.AddEdge(e)
	}
	o := NestedArrange{}
	o.Base.LayerSep = 160
	g.AutoArrangeNested(o)
	laidOut(g)
	return g
}

// The label of a line between two others sits between them, for three edges and
// for four; the lines stay straight, in order and on both nodes.
func TestBundle_MiddleLabelsFitBetweenTheirNeighbours(t *testing.T) {
	for _, labels := range [][]string{{"owns", "reviews it", "created by"}, {"owns", "reviews", "cancels", "returns"}} {
		g := bundleGraph(t, 220, labels...)
		if a := g.AuditRoutes(); a.Labels != len(labels) || a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes+a.MarkersOnMarkers > 0 {
			t.Errorf("%d edges: %+v", len(labels), a)
		}
		box := frameRect(t, g, "a")
		for _, e := range g.edges {
			pts := g.cachedRoutes[e.EdgeID]
			if len(pts) != 2 || pts[0].X != pts[1].X || pts[0].X <= float64(box.X) || pts[0].X >= float64(box.Right()) {
				t.Errorf("%s runs %v, off node %v or bent", e.EdgeID, pts, box)
			}
		}
	}
}

// A bundle that cannot fit its nodes, has no label between its outer lines or
// has only two lines is left as the router drew it.
func TestBundle_LeftAlone(t *testing.T) {
	for _, c := range []struct {
		name   string
		w      int
		labels []string
	}{
		{"too narrow", 60, []string{"owns", "a name much wider than the node", "by"}},
		{"no middle label", 220, []string{"owns", "", ""}},
		{"two lines", 220, []string{"owns them all", "reviews them"}},
	} {
		g := bundleGraph(t, c.w, c.labels...)
		before := map[string]float64{}
		g.cachedRoutes, g.cachedRouteBounds = g.routeAvoidEdges(g.edges)
		for id, pts := range g.cachedRoutes {
			before[id] = pts[0].X
		}
		// Which label is in the middle is the router's choice: with one
		// label only, put it on an outer line.
		if c.name == "no middle label" {
			lo := g.edges[0]
			for _, e := range g.edges {
				if before[e.EdgeID] < before[lo.EdgeID] {
					lo = e
				}
			}
			g.edges[0].Label = ""
			lo.Label = "owns"
		}
		g.spreadLabelledBundles()
		for id, pts := range g.cachedRoutes {
			if pts[0].X != before[id] {
				t.Errorf("%s: %s moved from %v to %v", c.name, id, before[id], pts[0].X)
			}
		}
	}
}

// Two edges between one pair of nodes that the router crossed are uncrossed,
// and their labels go beside their own lines, clear of everything.
func TestPartners_UncrossedWithLabelsBeside(t *testing.T) {
	a := &GraphEdge{EdgeID: "ab", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "pause", LabelPlacement: LabelOnLine}
	b := &GraphEdge{EdgeID: "ba", FromID: "b", ToID: "a", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "resume", LabelPlacement: LabelOnLine}
	g := nestedGraph(nestedSpec{id: "a", w: 80, h: 40}, nestedSpec{id: "b", w: 80, h: 40})
	_, _ = g.AddEdge(a), g.AddEdge(b)
	g.nodeIdx["a"].X, g.nodeIdx["a"].Y = 100, 0
	g.nodeIdx["b"].X, g.nodeIdx["b"].Y = 70, 97
	laidOut(g)
	// As the router can leave them: ab out of the right port of a and into the
	// left one of b, ba the other way round.
	g.cachedRoutes = map[string][]pointF{
		"ab": {{146, 40}, {146, 74}, {104, 74}, {104, 97}},
		"ba": {{116, 97}, {116, 62}, {134, 62}, {134, 40}},
	}
	g.cachedRouteBounds, g.routesDirty = map[string]render.Rect{}, false
	if n := countSegCrossings(g.cachedRoutes["ab"], g.cachedRoutes["ba"]); n != 1 {
		t.Fatalf("the fixture crosses %d times, want once", n)
	}
	g.uncrossPartners()
	ab, ba := g.cachedRoutes["ab"], g.cachedRoutes["ba"]
	if n := countSegCrossings(ab, ba); n != 0 {
		t.Errorf("still %d crossings: %v %v", n, ab, ba)
	}
	if ab[0].Y != 40 || ab[3].Y != 97 || ba[0].Y != 97 || ba[3].Y != 40 {
		t.Errorf("an end left its node: %v %v", ab, ba)
	}
	if a := g.AuditRoutes(); a.Labels != 2 || a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes+a.LabelsOnOwnEnds > 0 {
		t.Errorf("labels not clear: %+v", a)
	}
	// Uncrossed already: a second pass changes nothing.
	was := append([]pointF(nil), ab...)
	g.uncrossPartners()
	for i := range was {
		if g.cachedRoutes["ab"][i] != was[i] {
			t.Errorf("a second pass moved %v to %v", was, g.cachedRoutes["ab"])
		}
	}
}
