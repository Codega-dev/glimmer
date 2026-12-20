package graphs

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
)

// TestHiddenEdge_LaidOutNotDrawn: a hidden edge still separates its ends in
// AutoArrange, but nothing draws and the router gives it no route.
func TestHiddenEdge_LaidOutNotDrawn(t *testing.T) {
	build := func(hidden bool) *Graph {
		g := NewGraph("g")
		_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
		_ = g.AddNode(graphMakeNode("b", 0, 0, 80, 40))
		_ = g.AddEdge(&GraphEdge{EdgeID: "e", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Hidden: hidden})
		laidOut(g)
		g.AutoArrange(layered.Options{})
		return g
	}
	g := build(true)
	a, b := g.Node("a"), g.Node("b")
	if a.X == b.X && a.Y == b.Y {
		t.Fatal("AutoArrange left the hidden edge's ends on top of each other")
	}
	if _, ok := g.avoidEdgeRoutes()["e"]; ok {
		t.Error("a hidden edge was routed")
	}
	surf := drawnEdges(t, g)
	if inkAt(surf, 0, 0, 599, 399) {
		t.Error("a hidden edge drew")
	}
	// Control: the same graph with the edge visible draws.
	v := build(false)
	if !inkAt(drawnEdges(t, v), 0, 0, 599, 399) {
		t.Error("control: the visible edge drew nothing")
	}
	// Hidden is also invisible to hover and to the incremental router.
	g.dirtyNodes = map[string]bool{"a": true}
	if got := g.affectedEdges(); len(got) != 0 {
		t.Errorf("a hidden edge is affected by a move: %v", got)
	}
}
