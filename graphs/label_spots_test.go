package graphs

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// routeOf is a labelled route item for the placement tests.
func labelRouteOf(id, label string, placement EdgeLabelPlacement, pts ...pointF) routeItem {
	return routeItem{
		edge:     &GraphEdge{EdgeID: id, Label: label, LabelPlacement: placement},
		pts:      pts,
		labelled: label != "",
	}
}

// boxesMeet reports whether two spots' boxes overlap.
func boxesMeet(a, b render.Rect) bool { return !a.Intersect(b).IsEmpty() }

func TestPlaceEdgeLabels_ClearRouteKeepsMidpoint(t *testing.T) {
	r := labelRouteOf("a", "tick", LabelAbove, pointF{X: 0, Y: 50}, pointF{X: 300, Y: 50})
	sp := placeEdgeLabels([]routeItem{r}, nil, 1)["a"]
	if sp.At != (pointF{X: 150, Y: 50}) || sp.Hits != 0 {
		t.Errorf("clear route: spot %+v, want the midpoint with no hits", sp)
	}
}

// A label whose midpoint lies on another edge slides to a stretch that clears it.
func TestPlaceEdgeLabels_AvoidsOtherEdge(t *testing.T) {
	a := labelRouteOf("a", "tick", LabelOnLine, pointF{X: 0, Y: 50}, pointF{X: 300, Y: 50})
	b := labelRouteOf("b", "", LabelAbove, pointF{X: 150, Y: 0}, pointF{X: 150, Y: 100})
	sp := placeEdgeLabels([]routeItem{a, b}, nil, 1)["a"]
	if sp.Hits != 0 || routeMeetsBox(b.pts, sp.Box) {
		t.Errorf("label at %v (box %v) still meets the crossing edge", sp.At, sp.Box)
	}
	if sp.At.Y != 50 || sp.At.X < 14 || sp.At.X > 286 {
		t.Errorf("label left its own route: %v", sp.At)
	}
}

// Two labels whose midpoints coincide end up in disjoint boxes.
func TestPlaceEdgeLabels_AvoidsOtherLabel(t *testing.T) {
	a := labelRouteOf("a", "first label", LabelOnLine, pointF{X: 0, Y: 50}, pointF{X: 400, Y: 50})
	b := labelRouteOf("b", "second one", LabelOnLine, pointF{X: 0, Y: 56}, pointF{X: 400, Y: 56})
	spots := placeEdgeLabels([]routeItem{a, b}, nil, 1)
	if boxesMeet(spots["a"].Box, spots["b"].Box) {
		t.Errorf("label boxes meet: %v and %v", spots["a"].Box, spots["b"].Box)
	}
}

func TestPlaceEdgeLabels_AvoidsNode(t *testing.T) {
	a := labelRouteOf("a", "tick", LabelAbove, pointF{X: 0, Y: 50}, pointF{X: 300, Y: 50})
	node := render.Rect{X: 120, Y: 30, W: 60, H: 40}
	sp := placeEdgeLabels([]routeItem{a}, []render.Rect{node}, 1)["a"]
	if boxesMeet(sp.Box, node) {
		t.Errorf("label box %v meets the node", sp.Box)
	}
}

// Where nothing is clear the label takes the least overlap and says so, and
// an Above label then draws over a backing so it stays readable.
func TestPlaceEdgeLabels_LeastOverlapKeepsLabelReadable(t *testing.T) {
	// A short route with a crossing edge on every side of its midpoint.
	a := labelRouteOf("a", "a long label here", LabelAbove, pointF{X: 100, Y: 50}, pointF{X: 160, Y: 50})
	var rs = []routeItem{a}
	for i, x := range []float64{110, 125, 140, 150} {
		rs = append(rs, labelRouteOf(fmt.Sprint("x", i), "", LabelAbove, pointF{X: x, Y: 0}, pointF{X: x, Y: 100}))
	}
	sp := placeEdgeLabels(rs, nil, 1)["a"]
	if sp.Hits == 0 {
		t.Fatalf("expected an unavoidable overlap, got spot %+v", sp)
	}
	if sp.At.Y != 50 || sp.At.X < 100 || sp.At.X > 160 {
		t.Errorf("spot %v is off its route", sp.At)
	}
	// Drawn over a backing, the label's box has the backing's colour away
	// from the glyphs; without it the crossing lines would show through.
	surf := canvas.NewCPUSurface(300, 120)
	line := color.RGBA{R: 200, A: 255}
	for _, x := range []float64{110, 125, 140, 150} {
		render.DrawAALine(surf, x, 0, x, 100, 1, line)
	}
	backing := color.RGBA{B: 255, A: 255}
	drawEdgeLabelScaled(surf, sp.At, "a long label here", LabelAbove, color.RGBA{A: 255}, backing, 1, true)
	px := surf.Image().RGBAAt(sp.Box.X+sp.Box.W/2, sp.Box.Y+1)
	if px != backing {
		t.Errorf("pixel inside the label box is %v, want the backing %v", px, backing)
	}
}

func TestPlaceEdgeLabels_Deterministic(t *testing.T) {
	g := flatRandom(rand.New(rand.NewSource(5)))
	g.AutoArrange(layered.Options{})
	laidOut(g)
	g.AuditRoutes()
	routes := g.labelRoutes(g.avoidEdgeRoutes(), true, nil)
	obs := g.labelObstacles()
	one, two := placeEdgeLabels(routes, obs, 1), placeEdgeLabels(routes, obs, 1)
	for id, s := range one {
		if two[id] != s {
			t.Errorf("edge %s placed at %v then %v", id, s, two[id])
		}
	}
}

// flatRandom is a random connected graph of 5 to 14 nodes with a label on
// every edge: a spanning tree plus a few extra edges.
func flatRandom(r *rand.Rand) *Graph {
	g := NewGraph("g")
	n := 5 + r.Intn(10)
	for i := 0; i < n; i++ {
		_ = g.AddNode(&GraphNode{NodeID: fmt.Sprintf("n%d", i), W: 60 + r.Intn(60), H: 30 + r.Intn(20)})
	}
	words := []string{"yes", "no", "retry later", "ok", "on timeout, give up", "a"}
	add := func(a, b int) {
		g.edge(fmt.Sprintf("n%d", a), fmt.Sprintf("n%d", b))
		g.edges[len(g.edges)-1].Label = words[r.Intn(len(words))]
	}
	for i := 1; i < n; i++ {
		add(r.Intn(i), i)
	}
	for k := 0; k < n/3; k++ {
		if a, b := r.Intn(n), r.Intn(n); a != b {
			add(a, b)
		}
	}
	return g
}

// legacyAudit counts what the old placement left: every label at the
// arc-length midpoint or the nearest spot clear of nodes, as drawn before
// labels knew about edges, at scale 1.
func legacyAudit(g *Graph) RouteAudit {
	avoid := g.avoidEdgeRoutes()
	routes := g.labelRoutes(avoid, true, nil)
	obstacles := g.labelObstacles()
	boxes := make([]render.Rect, len(routes))
	var a RouteAudit
	for i, r := range routes {
		if !r.labelled {
			continue
		}
		at := edgeLabelAnchor(r.pts, r.edge.Label, r.edge.LabelPlacement, obstacles)
		boxes[i] = edgeLabelBox(at, r.edge.Label, r.edge.LabelPlacement)
	}
	for i, r := range routes {
		if !r.labelled {
			continue
		}
		a.Labels++
		for j, o := range routes {
			if j != i && routeMeetsBox(o.pts, boxes[i]) {
				a.LabelsOnEdges++
				break
			}
		}
		for _, o := range obstacles {
			if boxesMeet(boxes[i], o) {
				a.LabelsOnNodes++
				break
			}
		}
		for j := i + 1; j < len(routes); j++ {
			if routes[j].labelled && boxesMeet(boxes[i], boxes[j]) {
				a.LabelsOnLabels++
			}
		}
	}
	return a
}

func (a *RouteAudit) add(b RouteAudit) {
	a.Labels += b.Labels
	a.LabelsOnEdges += b.LabelsOnEdges
	a.LabelsOnLabels += b.LabelsOnLabels
	a.LabelsOnNodes += b.LabelsOnNodes
	a.SharedSegments += b.SharedSegments
}

// TestRandomGraphs_LabelsClearOfEdgesAndLabels measures, over 200 random flat
// graphs and 120 random nested ones, how many labels still sit on another edge,
// another label or a node, and how many edges share a stretch of line, against
// the placement and router before this change. The residue is labels longer
// than the corridor they sit in, and parallel lanes closer than a label is tall.
func TestRandomGraphs_LabelsClearOfEdgesAndLabels(t *testing.T) {
	var flatBefore, flatAfter, nestBefore, nestAfter RouteAudit
	measure := func(g *Graph) (before, after RouteAudit) {
		laidOut(g)
		routeSeparation = false
		g.invalidateRoutes()
		before = legacyAudit(g)
		before.SharedSegments = g.AuditRoutes().SharedSegments
		routeSeparation = true
		g.invalidateRoutes()
		return before, g.AuditRoutes()
	}
	t.Cleanup(func() { routeSeparation = true })
	for seed := int64(0); seed < 200; seed++ {
		g := flatRandom(rand.New(rand.NewSource(seed)))
		g.AutoArrange(layered.Options{})
		b, a := measure(g)
		flatBefore.add(b)
		flatAfter.add(a)
	}
	for seed := int64(0); seed < 60; seed++ {
		for _, d := range []ArrangeDirection{ArrangeTB, ArrangeLR} {
			g := randomNested(rand.New(rand.NewSource(seed)))
			for _, e := range g.edges {
				e.Label = "label"
			}
			g.AutoArrangeNested(NestedArrange{Direction: d})
			b, a := measure(g)
			nestBefore.add(b)
			nestAfter.add(a)
		}
	}
	t.Logf("flat   before %+v", flatBefore)
	t.Logf("flat   after  %+v", flatAfter)
	t.Logf("nested before %+v", nestBefore)
	t.Logf("nested after  %+v", nestAfter)

	// Flat graphs: labels on edges at least halve, label-on-label nearly
	// vanish, no label on a node, and no two edges share a segment.
	if flatAfter.LabelsOnEdges*2 > flatBefore.LabelsOnEdges+flatBefore.LabelsOnEdges/10 {
		t.Errorf("flat: %d labels on edges after, %d before: want at most about half", flatAfter.LabelsOnEdges, flatBefore.LabelsOnEdges)
	}
	if flatAfter.LabelsOnEdges > flatAfter.Labels/10 {
		t.Errorf("flat: %d of %d labels still on an edge, budget is a tenth", flatAfter.LabelsOnEdges, flatAfter.Labels)
	}
	if flatAfter.LabelsOnLabels > 20 || flatAfter.LabelsOnNodes != 0 || flatAfter.SharedSegments != 0 {
		t.Errorf("flat after: %+v, want label-on-label <= 20, none on a node, no shared segments", flatAfter)
	}
	// Nested graphs are denser (long edges into groups); a measured residue
	// of shared lanes remains where both ends are ports that cannot slide.
	if nestAfter.LabelsOnEdges*3 > nestBefore.LabelsOnEdges*2 || nestAfter.LabelsOnLabels > 20 || nestAfter.LabelsOnNodes != 0 {
		t.Errorf("nested: after %+v, before %+v", nestAfter, nestBefore)
	}
	if nestAfter.SharedSegments > 20 || nestAfter.SharedSegments*3 > nestBefore.SharedSegments {
		t.Errorf("nested: %d shared segments after, %d before", nestAfter.SharedSegments, nestBefore.SharedSegments)
	}
}

func TestEdgeScale(t *testing.T) {
	g := NewGraph("g")
	for _, c := range []struct{ zoom, want float64 }{{0, 1}, {2, 1}, {1, 1}, {0.85, 0.85}, {0.7, 0.7}, {0.6, 0.6}, {0.5, edgeScaleFloor}, {0.1, edgeScaleFloor}} {
		g.Zoom = c.zoom
		if got := g.edgeScale(); got != c.want {
			t.Errorf("zoom %v: edgeScale %v, want %v", c.zoom, got, c.want)
		}
	}
	for _, c := range []struct {
		w    int
		k    float64
		want int
	}{{2, 1, 2}, {2, 0.7, 1}, {4, 0.7, 3}, {4, 0.6, 2}, {1, 0.6, 1}, {6, 0.6, 4}} {
		if got := scaledEdgeWidth(c.w, c.k); got != c.want {
			t.Errorf("scaledEdgeWidth(%d, %v) = %d, want %d", c.w, c.k, got, c.want)
		}
	}
}

// edgeInk is what one drawn edge shows at a zoom: how thick its line is, how
// tall its arrowhead is, and how wide its label is.
type edgeInk struct{ line, head, label float64 }

// drawnInk draws a thick, labelled, arrowed edge between two nodes at zoom and
// measures it. The label sits above the line, so its ink is the rows over it.
func drawnInk(t *testing.T, zoom float64) edgeInk {
	t.Helper()
	g := NewGraph("g")
	_ = g.AddNode(&GraphNode{NodeID: "a", X: 0, Y: 0, W: 80, H: 40})
	_ = g.AddNode(&GraphNode{NodeID: "b", X: 400, Y: 0, W: 80, H: 40})
	ink := color.RGBA{A: 255}
	_ = g.AddEdge(&GraphEdge{
		EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeOrthogonal, Width: 4,
		Color: &ink, TargetMarker: MarkerArrow, Label: "Label", LabelPlacement: LabelAbove, LabelColor: theme.LiteralColor(ink),
	})
	g.Zoom = zoom
	surf := drawnEdges(t, g)
	img := surf.Image()
	lineY := int(math.Round(20 * zoom))
	cover := func(x, y0, y1 int) float64 {
		s := 0.0
		for y := y0; y <= y1; y++ {
			s += float64(img.RGBAAt(x, y).A) / 255
		}
		return s
	}
	var out edgeInk
	// Line: a column well clear of the label and the head.
	out.line = cover(int(120*zoom), 0, 399)
	// Head: the tallest column of ink within 40 px of the target's left side.
	tipX := int(math.Round(400 * zoom))
	for x := tipX - 40; x < tipX; x++ {
		out.head = math.Max(out.head, cover(x, 0, 399))
	}
	// Label: ink over the line, between the nodes' ends and clear of the head.
	minX, maxX := math.MaxInt32, -1
	for x := int(100 * zoom); x < int(300*zoom); x++ {
		for y := 0; y < lineY-4; y++ {
			if img.RGBAAt(x, y).A > 64 {
				minX, maxX = min(minX, x), max(maxX, x)
			}
		}
	}
	if maxX >= minX {
		out.label = float64(maxX - minX + 1)
	}
	return out
}

// TestEdgeDrawingScalesWithZoom: at zoom 1 an edge draws as it always did; at
// 0.7 and 0.5 its line, arrowhead and label shrink together by the edge scale
// (the zoom, never below the floor), so they stay in proportion to the nodes.
func TestEdgeDrawingScalesWithZoom(t *testing.T) {
	full := drawnInk(t, 1)
	if full.line < 3.5 || full.head < 6 || full.label < 20 {
		t.Fatalf("zoom 1 draws too little to measure: %+v", full)
	}
	prev := full
	for _, zoom := range []float64{0.7, 0.5} {
		k := math.Max(zoom, edgeScaleFloor)
		got := drawnInk(t, zoom)
		t.Logf("zoom %v (scale %v): %+v, full %+v", zoom, k, got, full)
		wantLine := math.Max(1, math.Round(4*k))
		if math.Abs(got.line-wantLine) > 0.7 {
			t.Errorf("zoom %v: line is %.1f px thick, want %v", zoom, got.line, wantLine)
		}
		if math.Abs(got.head-full.head*k) > 2 {
			t.Errorf("zoom %v: arrowhead is %.1f px tall, want about %.1f", zoom, got.head, full.head*k)
		}
		if math.Abs(got.label-full.label*k) > 3 {
			t.Errorf("zoom %v: label is %.0f px wide, want about %.0f", zoom, got.label, full.label*k)
		}
		if got.line >= prev.line || got.head >= prev.head || got.label >= prev.label {
			t.Errorf("zoom %v: %+v is not smaller than %+v", zoom, got, prev)
		}
		prev = got
	}
}
