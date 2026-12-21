package graphs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// inkTheme is a theme whose tokens are all opaque, so what a test samples is
// what was painted: light canvas, dark text, a 4 px grid.
func inkTheme(t *testing.T, onSurface color.RGBA) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	tk := theme.Tokens{
		SpacingBase: 4, OnSurface: onSurface, Outline: color.RGBA{R: 120, G: 120, B: 120, A: 255},
		Surface:    color.RGBA{R: 250, G: 250, B: 250, A: 255},
		SurfaceDim: color.RGBA{R: 235, G: 235, B: 235, A: 255},
	}
	theme.SetTheme(&theme.Theme{Tokens: tk})
	return tk
}

// filledGroupGraph is a group "G" with a custom fill holding a and b with an
// edge a -> b labelled "go", and c outside it.
func filledGroupGraph(fill color.RGBA, edgeColor *color.RGBA) *Graph {
	g := nestedGraph(group("G", leaf("a"), leaf("b")), leaf("c"))
	g.nodeIdx["G"].ChromeFill = theme.LiteralColor(fill)
	_ = g.AddEdge(&GraphEdge{EdgeID: "ab", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "go", LabelPlacement: LabelOnLine, Color: edgeColor})
	_ = g.AddEdge(&GraphEdge{EdgeID: "ac", FromID: "a", ToID: "c", Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
	g.AutoArrangeNested(NestedArrange{GroupDirection: map[string]ArrangeDirection{"G": ArrangeLR}})
	return g
}

// The colour under a point is the canvas, then each group's chrome over it,
// outermost first: a custom fill is itself, a default group is the surface
// tone over what is below it.
func TestBackdropAt_StacksGroupChrome(t *testing.T) {
	tk := inkTheme(t, color.RGBA{A: 255})
	fill := color.RGBA{R: 200, G: 220, B: 255, A: 255}
	g := nestedGraph(group("O", group("I", leaf("a"))))
	g.nodeIdx["O"].ChromeFill = theme.LiteralColor(fill)
	g.AutoArrangeNested(NestedArrange{})
	laidOut(g)
	outside := render.Point{X: -50, Y: -50}
	if got := g.backdropAt(outside); got != render.Opaque(tk.SurfaceDim) {
		t.Errorf("outside any group %v, want the canvas %v", got, tk.SurfaceDim)
	}
	i, o := frameRect(t, g, "I"), frameRect(t, g, "O")
	inOuterOnly := render.Point{X: o.X + 2, Y: o.Bottom() - 2}
	if got := g.backdropAt(inOuterOnly); got != fill {
		t.Errorf("in the filled group %v, want its fill %v", got, fill)
	}
	inInner := render.Point{X: i.X + 3, Y: i.Bottom() - 3}
	want := render.Opaque(render.MixRGB(fill, render.Opaque(tk.Surface), float64(0xc0)/255))
	if got := g.backdropAt(inInner); got != want {
		t.Errorf("in the default group inside it %v, want the surface tone over the fill %v", got, want)
	}
}

// A label inside a group is backed with the group's fill, not the canvas.
func TestEdgeLabel_BackingIsTheGroupFill(t *testing.T) {
	inkTheme(t, color.RGBA{A: 255})
	fill := color.RGBA{R: 40, G: 120, B: 60, A: 255}
	g := filledGroupGraph(fill, nil)
	surf := drawGroup(g)
	spots := g.edgeLabelSpots(g.avoidEdgeRoutes())
	sp, ok := spots["ab"]
	if !ok {
		t.Fatal("no label spot")
	}
	// The corner of the backing, inside its padding and outside the text.
	x, y := sp.Box.X+labelClearance, sp.Box.Y+labelClearance
	if got := surf.Image().RGBAAt(x, y); got != fill {
		t.Errorf("label backing pixel %v at (%d,%d), want the group fill %v", got, x, y, fill)
	}
}

// An unstyled edge inside a group whose fill its theme colour cannot be read
// on is drawn in a tone that reads; one that leaves the group is not changed,
// and neither is a colour the document set.
func TestEdgeInk_ReadableInsideACustomFill(t *testing.T) {
	white := color.RGBA{R: 245, G: 245, B: 245, A: 255}
	inkTheme(t, white)
	light := color.RGBA{R: 235, G: 238, B: 250, A: 255}
	g := filledGroupGraph(light, nil)
	laidOut(g)
	routes := g.avoidEdgeRoutes()
	colourOf := func(id string, e *GraphEdge) color.RGBA {
		pts := g.routeScreenPts(e, routes)
		line, arrow, label := g.inkInGroup(e, pts, white, white, white)
		if arrow != line {
			t.Errorf("%s: arrowhead %v is not the line's %v", id, arrow, line)
		}
		_ = label
		return line
	}
	inside, leaving := g.edges[0], g.edges[1]
	if c := colourOf("ab", inside); render.ContrastRatio(c, light) < render.MarkContrastMin {
		t.Errorf("an edge inside the group is %v on %v: contrast %.2f", c, light, render.ContrastRatio(c, light))
	}
	if _, _, l := g.inkInGroup(inside, g.routeScreenPts(inside, routes), white, white, white); render.ContrastRatio(l, light) < render.TextContrastMin {
		t.Errorf("the label of an edge inside the group is %v on %v", l, light)
	}
	if c := colourOf("ac", leaving); c != white {
		t.Errorf("an edge that leaves the group changed to %v", c)
	}
	// A colour the document set always wins.
	set := color.RGBA{R: 250, G: 250, B: 250, A: 255}
	inside.Color = &set
	inside.LabelColor = theme.LiteralColor(set)
	l, a, lb := g.inkInGroup(inside, g.routeScreenPts(inside, routes), set, set, set)
	if l != set || a != set || lb != set {
		t.Errorf("a set colour changed: %v %v %v", l, a, lb)
	}
	// A theme colour that already reads is kept.
	dark := color.RGBA{A: 255}
	inside.Color, inside.LabelColor = nil, theme.ColorValue{}
	if l, _, lb := g.inkInGroup(inside, g.routeScreenPts(inside, routes), dark, dark, dark); l != dark || lb != dark {
		t.Errorf("a readable colour changed: %v %v", l, lb)
	}
}

// Drawn, the arrowhead and line inside the filled group read on it.
func TestEdgeInk_DrawnLineReadsOnTheFill(t *testing.T) {
	white := color.RGBA{R: 245, G: 245, B: 245, A: 255}
	inkTheme(t, white)
	light := color.RGBA{R: 235, G: 238, B: 250, A: 255}
	g := filledGroupGraph(light, nil)
	surf := drawGroup(g)
	pts := g.routeScreenPts(g.edges[0], g.avoidEdgeRoutes())
	mid, _ := pointAtArcLength(pts, polylineLength(pts)/2)
	// The line is one of the few pixels around the route's middle that is not
	// the group's fill; it must read on it.
	found := false
	for dy := -2; dy <= 2; dy++ {
		for dx := -2; dx <= 2; dx++ {
			c := surf.Image().RGBAAt(int(mid.X)+dx, int(mid.Y)+dy)
			if c != light && c.A == 255 && render.ContrastRatio(c, light) >= render.MarkContrastMin {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("no readable line pixel near the middle of %v", pts)
	}
}

// Two edges that join the same two nodes side by side each put their label on
// the outer side of their own line, clear of the other label and line.
func TestEdgeLabels_ParallelPairGoesOutward(t *testing.T) {
	inkTheme(t, color.RGBA{A: 255})
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 100, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 100, 200, 80, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "down", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "start", LabelPlacement: LabelOnLine})
	_ = g.AddEdge(&GraphEdge{EdgeID: "up", FromID: "b", ToID: "a", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "finish", LabelPlacement: LabelOnLine})
	laidOut(g)
	routes := g.avoidEdgeRoutes()
	spots := g.edgeLabelSpots(routes)
	xOf := func(id string) float64 {
		pts := routes[id]
		si, vert := longestSegment(pts)
		if si < 0 || !vert {
			t.Fatalf("%s: route %v has no vertical leg", id, pts)
		}
		return pts[si].X
	}
	left, right := "down", "up"
	if xOf(left) > xOf(right) {
		left, right = right, left
	}
	if xOf(left) == xOf(right) {
		t.Fatalf("the two lines share x=%v", xOf(left))
	}
	lb, rb := spots[left].Box, spots[right].Box
	if float64(lb.Right()) > xOf(left) {
		t.Errorf("%s's label %v is not left of its line at x=%v", left, lb, xOf(left))
	}
	if float64(rb.X) < xOf(right) {
		t.Errorf("%s's label %v is not right of its line at x=%v", right, rb, xOf(right))
	}
	if a := g.AuditRoutes(); a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes != 0 {
		t.Errorf("audit %+v", a)
	}
}

// Side-by-side edges that run left to right take their labels above the upper
// line and below the lower.
func TestEdgeLabels_ParallelPairGoesOutwardSideways(t *testing.T) {
	inkTheme(t, color.RGBA{A: 255})
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 100, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 300, 100, 80, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "fwd", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "go", LabelPlacement: LabelOnLine})
	_ = g.AddEdge(&GraphEdge{EdgeID: "back", FromID: "b", ToID: "a", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: "back", LabelPlacement: LabelOnLine})
	laidOut(g)
	routes := g.avoidEdgeRoutes()
	spots := g.edgeLabelSpots(routes)
	yOf := func(id string) float64 {
		pts := routes[id]
		si, vert := longestSegment(pts)
		if si < 0 || vert {
			t.Fatalf("%s: route %v has no horizontal leg", id, pts)
		}
		return pts[si].Y
	}
	up, down := "fwd", "back"
	if yOf(up) > yOf(down) {
		up, down = down, up
	}
	if yOf(up) == yOf(down) {
		t.Fatalf("the two lines share y=%v", yOf(up))
	}
	if float64(spots[up].Box.Bottom()) > yOf(up) {
		t.Errorf("%s's label %v is not above its line at y=%v", up, spots[up].Box, yOf(up))
	}
	if float64(spots[down].Box.Y) < yOf(down) {
		t.Errorf("%s's label %v is not below its line at y=%v", down, spots[down].Box, yOf(down))
	}
}

// With no room on the outer side, the label keeps the ordinary placement.
func TestEdgeLabels_NoOuterRoomFallsBack(t *testing.T) {
	inkTheme(t, color.RGBA{A: 255})
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 100, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 100, 200, 80, 40))
	// Obstacles right beside both lines.
	_ = g.AddNode(graphMakeNode("wl", 30, 80, 66, 60))
	_ = g.AddNode(graphMakeNode("wr", 190, 80, 66, 60))
	_ = g.AddEdge(&GraphEdge{EdgeID: "down", FromID: "a", ToID: "b", Style: EdgeOrthogonal, Label: "start", LabelPlacement: LabelOnLine})
	_ = g.AddEdge(&GraphEdge{EdgeID: "up", FromID: "b", ToID: "a", Style: EdgeOrthogonal, Label: "finish", LabelPlacement: LabelOnLine})
	laidOut(g)
	spots := g.edgeLabelSpots(g.avoidEdgeRoutes())
	if len(spots) != 2 {
		t.Fatalf("%d spots", len(spots))
	}
	for id, sp := range spots {
		if !sp.Box.Intersect(frameRect(t, g, "wl")).IsEmpty() && sp.Hits == 0 {
			t.Errorf("%s: a label that sits on a node reports no hits", id)
		}
	}
}
