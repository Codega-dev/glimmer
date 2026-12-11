package graphs

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
)

// TestAutoArrange_PinnedNodeKeepsPosition pins the layered Pinned contract
// at the Graph level: the pinned node is neither moved nor reported moved,
// while the free nodes still arrange around it.
func TestAutoArrange_PinnedNodeKeepsPosition(t *testing.T) {
	g := NewGraph("g")
	_ = g.AddNode(graphMakeNode("a", 0, 0, 80, 40))
	_ = g.AddNode(graphMakeNode("pinned", 500, 500, 80, 40))
	_ = g.AddNode(graphMakeNode("c", 0, 0, 80, 40))
	_ = g.AddEdge(&GraphEdge{FromID: "a", ToID: "pinned"})
	_ = g.AddEdge(&GraphEdge{FromID: "pinned", ToID: "c"})
	_ = g.AddEdge(&GraphEdge{FromID: "a", ToID: "c"})

	moved := map[string]bool{}
	g.SubscribeNodeMoved(func(ev NodeMoveEvent) { moved[ev.NodeID] = true })

	g.AutoArrange(layered.Options{Pinned: map[string]bool{"pinned": true}})

	if n := g.nodeIdx["pinned"]; n.X != 500 || n.Y != 500 {
		t.Errorf("pinned node moved to (%d,%d), want (500,500)", n.X, n.Y)
	}
	if moved["pinned"] {
		t.Errorf("pinned node published a move event")
	}
	if !moved["a"] || !moved["c"] {
		t.Errorf("free nodes missing move events: %v", moved)
	}
	a, c := g.nodeIdx["a"], g.nodeIdx["c"]
	if a.X == 0 && a.Y == 0 && c.X == 0 && c.Y == 0 {
		t.Errorf("free nodes were not arranged (both still at origin)")
	}
}
