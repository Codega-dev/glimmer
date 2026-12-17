package graphs

import "testing"

// TestStraight_NotDashed: a solid EdgeStraight edge draws unbroken. It used
// to be dashed, because the draw path treated the straight line as a failed
// route.
func TestStraight_NotDashed(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 20, 100, 60, 40))
	_ = g.AddNode(graphMakeNode("b", 300, 100, 60, 40))
	w := 2
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeStraight, Width: w})
	surf := drawnEdges(t, g)
	sp := g.WorldToScreen(pointRender(80, 120))
	ep := g.WorldToScreen(pointRender(300, 120))
	img := surf.Image()
	for x := sp.X + 1; x < ep.X-1; x++ {
		if img.RGBAAt(x, sp.Y).A == 0 && img.RGBAAt(x, sp.Y-1).A == 0 {
			t.Fatalf("gap in a solid straight edge at x=%d", x)
		}
	}
	// A dashed edge still dashes: the style is honoured, not erased.
	g.edges[0].Line = LineDashed
	dashed := drawnEdges(t, g)
	gaps := 0
	for x := sp.X + 1; x < ep.X-1; x++ {
		if dashed.Image().RGBAAt(x, sp.Y).A == 0 && dashed.Image().RGBAAt(x, sp.Y-1).A == 0 {
			gaps++
		}
	}
	if gaps == 0 {
		t.Error("a dashed straight edge drew without gaps")
	}
}

// TestStraight_HonoursAnchors: a straight edge between row-anchored nodes
// runs from the anchor row on the side facing the other node, so two
// messages in a sequence diagram sit level, and the plain centre line is not
// used.
func TestStraight_HonoursAnchors(t *testing.T) {
	g := NewGraph("g")
	directNode(g, "a", 20, 20, 60, 200, map[string]int{"r": 90}, false)
	directNode(g, "b", 300, 20, 60, 200, map[string]int{"r": 90, "q": 150}, false)
	_ = g.AddEdge(&GraphEdge{EdgeID: "level", FromID: "a", ToID: "b", Style: EdgeStraight, FromAnchor: "r", ToAnchor: "r"})
	_ = g.AddEdge(&GraphEdge{EdgeID: "slant", FromID: "a", ToID: "b", Style: EdgeStraight, FromAnchor: "r", ToAnchor: "q"})
	_ = g.AddEdge(&GraphEdge{EdgeID: "back", FromID: "b", ToID: "a", Style: EdgeStraight, FromAnchor: "q", ToAnchor: "r"})
	_ = g.AddEdge(&GraphEdge{EdgeID: "half", FromID: "a", ToID: "b", Style: EdgeStraight, FromAnchor: "r"})

	laidOut(g)
	if g.usesLegacyLine(g.edges[0]) {
		t.Fatal("an anchored straight edge must not use the centre-to-centre line")
	}
	r := routeOf(t, g, "level")
	if r[0].X != 80 || r[0].Y != 110 || r[1].X != 300 || r[1].Y != 110 {
		t.Errorf("level route = %v, want (80,110)->(300,110)", r)
	}
	if s := routeOf(t, g, "slant"); s[0].Y != 110 || s[1].Y != 170 {
		t.Errorf("slant route = %v, want rows 110 then 170", s)
	}
	// Right to left: leaves b's left side, enters a's right side.
	if b := routeOf(t, g, "back"); b[0].X != 300 || b[0].Y != 170 || b[1].X != 80 || b[1].Y != 110 {
		t.Errorf("back route = %v, want (300,170)->(80,110)", b)
	}
	// One anchored end: the other faces it at its midpoint.
	if h := routeOf(t, g, "half"); h[0].Y != 110 || h[1].X != 300 || h[1].Y != 120 {
		t.Errorf("half-anchored route = %v, want (80,110)->(300,120)", h)
	}

	// Drawn: ink along the anchor row, none on the centre line.
	surf := drawnEdges(t, g)
	mid := g.WorldToScreen(pointRender(190, 110))
	if !inkAt(surf, mid.X-2, mid.Y-1, mid.X+2, mid.Y+1) {
		t.Error("no ink on the anchor row")
	}
}

// TestStraight_PlainUnchanged: a plain straight edge keeps the centre-to-
// centre line and the legacy path.
func TestStraight_PlainUnchanged(t *testing.T) {
	g := staggeredChain(t, 3, EdgeStraight)
	laidOut(g)
	for _, e := range g.edges {
		if !g.usesLegacyLine(e) {
			t.Errorf("plain straight edge %s left the legacy line", e.EdgeID)
		}
	}
}
