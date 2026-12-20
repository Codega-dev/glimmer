package graphs

import "testing"

// TestSelfLoop_RoutesRight: a self-edge leaves the right side and comes back
// to it, reaching out selfLoopOut units, for every edge style.
func TestSelfLoop_RoutesRight(t *testing.T) {
	for name, style := range map[string]EdgeStyle{"straight": EdgeStraight, "orthogonal": EdgeOrthogonal, "manhattan": EdgeManhattan} {
		t.Run(name, func(t *testing.T) {
			g := NewGraph("g")
			_ = g.AddNode(graphMakeNode("a", 100, 100, 80, 60))
			_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "a", Style: style, TargetMarker: MarkerArrow})
			r := routeOf(t, g, "e")
			if len(r) != 4 {
				t.Fatalf("loop route has %d points, want 4: %v", len(r), r)
			}
			if r[0].X != 180 || r[3].X != 180 {
				t.Errorf("loop ends at x=%v and %v, want the right side x=180", r[0].X, r[3].X)
			}
			if r[1].X != 180+selfLoopOut || r[2].X != 180+selfLoopOut {
				t.Errorf("loop reaches x=%v, want %d", r[1].X, 180+selfLoopOut)
			}
			if r[0].Y >= r[3].Y {
				t.Errorf("loop runs from y=%v to y=%v, want downward", r[0].Y, r[3].Y)
			}
			if r[0].Y < 100 || r[3].Y > 160 {
				t.Errorf("loop ends %v, %v leave the node's rows 100..160", r[0].Y, r[3].Y)
			}
			surf := drawnEdges(t, g)
			p := g.WorldToScreen(pointRender(180+selfLoopOut, 130))
			if !inkAt(surf, p.X-1, p.Y-3, p.X+1, p.Y+3) {
				t.Error("the loop's outer leg is not drawn")
			}
		})
	}
}

// TestSelfLoop_BetweenAnchors: with anchors the loop spans the two rows, and
// coinciding anchors still give a loop of minimum height. A named side moves
// the loop.
func TestSelfLoop_BetweenAnchors(t *testing.T) {
	g := NewGraph("g")
	directNode(g, "a", 100, 100, 80, 200, map[string]int{"from": 50, "to": 110, "same": 80}, false)
	_ = g.AddEdge(&GraphEdge{EdgeID: "span", FromID: "a", ToID: "a", FromAnchor: "from", ToAnchor: "to"})
	_ = g.AddEdge(&GraphEdge{EdgeID: "same", FromID: "a", ToID: "a", FromAnchor: "same", ToAnchor: "same"})
	_ = g.AddEdge(&GraphEdge{EdgeID: "left", FromID: "a", ToID: "a", FromSide: EdgeSideLeft})
	_ = g.AddEdge(&GraphEdge{EdgeID: "top", FromID: "a", ToID: "a", FromSide: EdgeSideTop})

	if r := routeOf(t, g, "span"); r[0].Y != 150 || r[3].Y != 210 {
		t.Errorf("anchored loop spans y=%v..%v, want 150..210", r[0].Y, r[3].Y)
	}
	if r := routeOf(t, g, "same"); r[3].Y-r[0].Y != selfLoopMinSpan || r[0].Y != 180 {
		t.Errorf("coinciding anchors: loop %v..%v, want %d tall from 180", r[0].Y, r[3].Y, selfLoopMinSpan)
	}
	if r := routeOf(t, g, "left"); r[0].X != 100 || r[1].X != 100-selfLoopOut {
		t.Errorf("left loop = %v, want it to leave x=100 for x=%d", r, 100-selfLoopOut)
	}
	if r := routeOf(t, g, "top"); r[0].Y != 100 || r[1].Y != 100-selfLoopOut || r[0].X >= r[3].X {
		t.Errorf("top loop = %v, want it to leave y=100 for y=%d", r, 100-selfLoopOut)
	}
}

// TestSelfLoop_FollowsNodeDuringDrag: with the router paused, a self-loop is
// computed on the spot rather than collapsing to a centre line.
func TestSelfLoop_FollowsNodeDuringDrag(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 100, 100, 80, 60))
	_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "a"})
	laidOut(g)
	pts := g.routeScreenPts(g.edges[0], nil)
	if len(pts) != 4 {
		t.Fatalf("live loop has %d points, want 4", len(pts))
	}
}
