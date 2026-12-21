package graphs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// closeColumn is a graph of two nodes one above the other with an arrow
// between them, close enough that the middle of the line is within a label's
// reach of the arrowhead. With label "" the edge has none.
func closeColumn(label string) *Graph {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 100, 40, 100, 40))
	_ = g.AddNode(graphMakeNode("b", 100, 110, 100, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeOrthogonal,
		TargetMarker: MarkerArrow, Label: label, LabelPlacement: LabelOnLine})
	return g
}

// TestMarker_DrawsOverItsOwnLabelBacking: a label on a short edge sits within
// reach of the arrowhead, and the backing it paints over the line must not hide
// the head: along the head's axis every pixel is dark, the arrow's ink, not the
// light canvas the backing is painted in.
func TestMarker_DrawsOverItsOwnLabelBacking(t *testing.T) {
	inkTheme(t, color.RGBA{A: 255})
	g := closeColumn("w")
	img := drawnEdges(t, g).Image()
	// The tip is on the top of b, at its centre column; the head reaches 9 px
	// back from it and is widest at its base.
	tipY, cx := 110, 150
	if sp, ok := g.labelSpots["e"]; !ok || sp.Box.Bottom() < tipY-6 {
		t.Fatalf("the label %v does not reach the head, so the test shows nothing", sp.Box)
	}
	for y := tipY - 8; y <= tipY-2; y++ {
		if p := img.RGBAAt(cx, y); p.R > 160 {
			t.Errorf("pixel (%d,%d) is %v: the head is hidden by the label's backing", cx, y, p)
		}
	}
}

// TestHeadRects_ReachBackFromEachTip: the box of an arrowhead runs from the tip
// back along the last stretch as far as the marker reaches, as wide as it is.
func TestHeadRects_ReachBackFromEachTip(t *testing.T) {
	e := &GraphEdge{EdgeID: "e", Width: 1, TargetMarker: MarkerArrow}
	r := routeItem{edge: e, pts: []pointF{{X: 50, Y: 0}, {X: 50, Y: 100}}}
	got := headRects(r, 1)
	inset, half := MarkerExtent(MarkerArrow, 1)
	if len(got) != 1 {
		t.Fatalf("%d boxes for one marker", len(got))
	}
	b := got[0]
	if b.Bottom() < 100 || b.Y > 100-int(inset) || b.W < int(2*half) || b.X > 50-int(half) {
		t.Errorf("box %v does not hold the head: tip (50,100), reach %.1f, half-width %.1f", b, inset, half)
	}
	if n := len(headRects(routeItem{edge: &GraphEdge{EdgeID: "n"}, pts: r.pts}, 1)); n != 0 {
		t.Errorf("an edge with no markers has %d head boxes", n)
	}
}

// TestPlaceLabels_StayOffTheirOwnArrowhead: on a short edge the middle of the
// line is within a label's reach of the head, and the label moves along the
// line to a spot clear of it when the line has one.
func TestPlaceLabels_StayOffTheirOwnArrowhead(t *testing.T) {
	e := &GraphEdge{EdgeID: "e", Width: 1, TargetMarker: MarkerArrow, Label: "w", LabelPlacement: LabelOnLine}
	r := routeItem{edge: e, pts: []pointF{{X: 50, Y: 0}, {X: 50, Y: 36}}, labelled: true}
	spots := placeEdgeLabels([]routeItem{r}, nil, 1)
	sp, ok := spots["e"]
	if !ok {
		t.Fatal("no spot for the label")
	}
	for _, h := range headRects(r, 1) {
		if !sp.Box.Intersect(h).IsEmpty() {
			t.Errorf("label box %v covers the arrowhead %v", sp.Box, h)
		}
	}
}

// crossedShortEdge is a short edge a->b with a label, and a vertical edge c->d
// added after it that crosses the middle of it: the label cannot get clear of
// the line.
func crossedShortEdge(withCrossing bool) *Graph {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 40, 150, 40, 40))
	_ = g.AddNode(graphMakeNode("b", 160, 150, 40, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e1", FromID: "a", ToID: "b", Style: EdgeStraight, TargetMarker: MarkerArrow, Label: "a long middle", LabelPlacement: LabelOnLine})
	if withCrossing {
		_ = g.AddNode(graphMakeNode("c", 100, 40, 40, 40))
		_ = g.AddNode(graphMakeNode("d", 100, 280, 40, 40))
		_ = g.AddEdge(&GraphEdge{EdgeID: "e2", FromID: "c", ToID: "d", Style: EdgeStraight})
	}
	return g
}

// TestEdgePaintOrder_LaterLinesNeverCoverAnEarlierLabel: the graph paints every
// line, then every label, then every marker, so an edge drawn after another
// cannot paint its line over the other's label: inside the label the picture is
// the one the label alone gives.
func TestEdgePaintOrder_LaterLinesNeverCoverAnEarlierLabel(t *testing.T) {
	inkTheme(t, color.RGBA{A: 255})
	alone, crossed := crossedShortEdge(false), crossedShortEdge(true)
	a, b := drawnEdges(t, alone), drawnEdges(t, crossed)
	sp, ok := crossed.labelSpots["e1"]
	if !ok {
		t.Fatal("no label spot")
	}
	box := sp.Box
	if box.X > 100 || box.Right() < 140 {
		t.Fatalf("the label %v does not sit under the crossing line, so the test shows nothing", box)
	}
	for y := box.Y + 3; y < box.Bottom()-3; y++ {
		for x := box.X + 3; x < box.Right()-3; x++ {
			if p, q := a.Image().RGBAAt(x, y), b.Image().RGBAAt(x, y); p != q {
				t.Fatalf("pixel (%d,%d) in the label is %v, %v without the later line: it painted over the label", x, y, q, p)
			}
		}
	}
}

func route(id string, label string, marker EdgeMarker, pts ...pointF) routeItem {
	e := &GraphEdge{EdgeID: id, Width: 1, TargetMarker: marker, Label: label, LabelPlacement: LabelOnLine}
	return routeItem{edge: e, pts: pts, labelled: label != ""}
}

// TestPlaceLabels_KeepAGapBetweenLabels: two labels on routes side by side are
// not placed touching, nor closer than the gap labels keep, and the audit's
// count of labels on labels includes two closer than that.
func TestPlaceLabels_KeepAGapBetweenLabels(t *testing.T) {
	a := route("a", "alpha", MarkerNone, pointF{X: 0, Y: 100}, pointF{X: 300, Y: 100})
	b := route("b", "beta", MarkerNone, pointF{X: 0, Y: 118}, pointF{X: 300, Y: 118})
	spots := placeEdgeLabels([]routeItem{a, b}, nil, 1)
	sa, sb := spots["a"].Box, spots["b"].Box
	if !sa.Intersect(inflate(sb, labelGapAt(1))).IsEmpty() {
		t.Errorf("labels %v and %v are closer than %d px", sa, sb, labelGapAt(1))
	}

	// The audit counts by the same rule: a hairline between two boxes is too
	// close, a full gap is not.
	one, two := render.Rect{X: 0, Y: 0, W: 40, H: 20}, render.Rect{X: 41, Y: 0, W: 40, H: 20}
	if !labelsTooClose(one, two, 1) {
		t.Error("boxes 1 px apart are not too close")
	}
	if far := (render.Rect{X: 40 + labelGapAt(1) + 1, Y: 0, W: 40, H: 20}); labelsTooClose(one, far, 1) {
		t.Error("boxes a full gap apart are too close")
	}
}

// TestPlaceLabels_OwnHeadNeverBeatsAClearSpot: a spot clear of the label's own
// arrowhead never wins over one that is clear of other lines. Here a foreign
// line crosses the start of a short route, and the only spots clear of it are
// the ones that reach the head: the label takes those, and sits on no line.
func TestPlaceLabels_OwnHeadNeverBeatsAClearSpot(t *testing.T) {
	own := route("own", "word", MarkerArrow, pointF{X: 0, Y: 100}, pointF{X: 60, Y: 100})
	foreign := route("foreign", "", MarkerNone, pointF{X: 20, Y: 40}, pointF{X: 20, Y: 160})
	sp := placeEdgeLabels([]routeItem{own, foreign}, nil, 1)["own"]
	if routeMeetsBox(foreign.pts, sp.Box) {
		t.Errorf("label %v sits on the foreign line to keep clear of its head", sp.Box)
	}
}

// TestPlaceLabels_PreferAStraightStretchToABend: a label does not sit where its
// backing hides a corner of its own route when a straight stretch is as clear.
// The corner here is a pixel outside the label's box at the arc-length midpoint,
// in the margin the backing paints, where the line would seem to break.
func TestPlaceLabels_PreferAStraightStretchToABend(t *testing.T) {
	w := measureLabel("bend", 1).w
	l := float64(206 + w) // the midpoint is (l+200)/2, and the box ends 1 px short of l
	r := route("e", "bend", MarkerArrow, pointF{X: 0, Y: 0}, pointF{X: l, Y: 0}, pointF{X: l, Y: 200})
	box := measureLabel("bend", 1).box(pointF{X: (l + 200) / 2, Y: 0}, LabelOnLine)
	if got := box.Right() + 1; float64(got) != l {
		t.Fatalf("the corner is at %v, %d from the box's end: the test is mis-set", l, got)
	}
	sp := placeEdgeLabels([]routeItem{r}, nil, 1)["e"]
	if sp.At.X == (l+200)/2 {
		t.Errorf("label stayed at the midpoint, with its backing over the corner at x=%v: box %v", l, sp.Box)
	}
	if v := r.pts[1]; sp.Box.X <= int(v.X) && int(v.X) <= sp.Box.Right()+1 && sp.Box.Y <= int(v.Y) && int(v.Y) <= sp.Box.Bottom() {
		t.Errorf("label %v covers the corner %v", sp.Box, v)
	}
}

// TestPlaceLabels_LoopLabelBesideTheLoop: a self-loop's label sits beside its
// outer leg, clear of the loop, when there is room.
func TestPlaceLabels_LoopLabelBesideTheLoop(t *testing.T) {
	loop := route("l", "retries", MarkerArrow, pointF{X: 100, Y: 60}, pointF{X: 130, Y: 60}, pointF{X: 130, Y: 90}, pointF{X: 100, Y: 90})
	loop.edge.LabelPlacement = LabelAbove
	sp := placeEdgeLabels([]routeItem{loop}, nil, 1)["l"]
	if sp.Box.X < 130 {
		t.Errorf("label %v is not beside the outer leg at x=130", sp.Box)
	}
	if routeMeetsBox(loop.pts, sp.Box) {
		t.Errorf("the loop runs through its label %v", sp.Box)
	}
}
