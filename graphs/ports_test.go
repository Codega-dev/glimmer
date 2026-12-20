package graphs

import "testing"

// TestPorts_FromSideToSide: a named side pins an end to that side's midpoint,
// for routed and straight edges, and the route leaves outward.
func TestPorts_FromSideToSide(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 20, 20, 80, 40))
	_ = g.AddNode(graphMakeNode("b", 300, 200, 80, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "routed", FromID: "a", ToID: "b", Style: EdgeOrthogonal, FromSide: EdgeSideBottom, ToSide: EdgeSideTop})
	_ = g.AddEdge(&GraphEdge{EdgeID: "straight", FromID: "a", ToID: "b", Style: EdgeStraight, FromSide: EdgeSideTop, ToSide: EdgeSideLeft})
	_ = g.AddEdge(&GraphEdge{EdgeID: "half", FromID: "a", ToID: "b", Style: EdgeOrthogonal, ToSide: EdgeSideRight})

	r := routeOf(t, g, "routed")
	first, last := r[0], r[len(r)-1]
	if first.Y != 60 || first.X < 20 || first.X > 100 {
		t.Errorf("routed edge starts at %v, want on a's bottom side y=60", first)
	}
	if r[1].Y <= first.Y {
		t.Errorf("routed edge does not leave a's bottom downward: %v", r[:2])
	}
	if last.Y != 200 || last.X < 300 || last.X > 380 {
		t.Errorf("routed edge ends at %v, want on b's top side y=200", last)
	}
	if prev := r[len(r)-2]; prev.Y >= last.Y {
		t.Errorf("routed edge does not enter b's top downward: %v", r[len(r)-2:])
	}

	s := routeOf(t, g, "straight")
	if s[0].X != 60 || s[0].Y != 20 || s[1].X != 300 || s[1].Y != 220 {
		t.Errorf("straight edge = %v, want (60,20)->(300,220)", s)
	}

	h := routeOf(t, g, "half")
	if end := h[len(h)-1]; end.X != 380 || end.Y != 220 {
		t.Errorf("half-sided edge ends at %v, want b's right side (380,220)", end)
	}
}

// TestPorts_AnchorRowOnSide: a named left or right side keeps the anchor's
// row; top and bottom ignore it.
func TestPorts_AnchorRowOnSide(t *testing.T) {
	g := NewGraph("g")
	directNode(g, "a", 20, 20, 80, 100, map[string]int{"r": 70}, false)
	_ = g.AddNode(graphMakeNode("b", 300, 20, 80, 40))
	_ = g.AddEdge(&GraphEdge{EdgeID: "side", FromID: "a", ToID: "b", Style: EdgeOrthogonal, FromSide: EdgeSideRight, FromAnchor: "r"})
	_ = g.AddEdge(&GraphEdge{EdgeID: "bottom", FromID: "a", ToID: "b", Style: EdgeStraight, FromSide: EdgeSideBottom, FromAnchor: "r"})
	if r := routeOf(t, g, "side"); r[0].X != 100 || r[0].Y != 90 {
		t.Errorf("right-side edge starts at %v, want (100,90)", r[0])
	}
	if r := routeOf(t, g, "bottom"); r[0].Y != 120 || r[0].X != 60 {
		t.Errorf("bottom-side edge starts at %v, want (60,120)", r[0])
	}
}
