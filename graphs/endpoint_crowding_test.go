package graphs

import (
	"math"
	"testing"
)

// TestWorkflowTerminalsKeepClearance guards the crowded-hub shape
// against regression: on a small workflow topology with a shared
// hub node (incoming tip and outgoing tails on one side), every
// pair of terminals on the same node must keep arrowhead clearance.
// This failed with a 0.0 coincidence — an incoming tip exactly under
// an outgoing tail — before the router fanned source and destination
// ends jointly. The property is layout-independent: whatever
// positions AutoLayout picks, the router owns terminal separation.
func TestWorkflowTerminalsKeepClearance(t *testing.T) {
	g := NewGraph("g")
	for _, id := range []string{"detected", "confirmed", "fix_proposed", "implemented", "dismissed"} {
		if err := g.AddNode(&GraphNode{NodeID: id, W: 170, H: 64}); err != nil {
			t.Fatalf("AddNode %s: %v", id, err)
		}
	}
	edges := []struct{ id, from, to string }{
		{"t1", "detected", "confirmed"},
		{"t2", "confirmed", "fix_proposed"},
		{"t3", "fix_proposed", "implemented"},
		{"t4", "confirmed", "dismissed"},
		{"t5", "detected", "dismissed"},
	}
	for _, e := range edges {
		if err := g.AddEdge(&GraphEdge{
			EdgeID: e.id, FromID: e.from, ToID: e.to,
			Style: EdgeOrthogonal, TargetMarker: MarkerArrow,
		}); err != nil {
			t.Fatalf("AddEdge %s: %v", e.id, err)
		}
	}
	g.AutoLayout()
	routes := g.avoidEdgeRoutes()
	if len(routes) != len(edges) {
		t.Fatalf("routed %d edges, want %d", len(routes), len(edges))
	}
	type term struct {
		edge, node string
		x, y       float64
	}
	var terms []term
	for _, e := range edges {
		r := routes[e.id]
		terms = append(terms,
			term{e.id, e.from, r[0].X, r[0].Y},
			term{e.id, e.to, r[len(r)-1].X, r[len(r)-1].Y},
		)
	}
	const wantClear = 10.0 // arrowhead width at the default stroke, plus margin
	for i := 0; i < len(terms); i++ {
		for j := i + 1; j < len(terms); j++ {
			if terms[i].node != terms[j].node {
				continue
			}
			d := math.Hypot(terms[i].x-terms[j].x, terms[i].y-terms[j].y)
			if d < wantClear {
				t.Errorf("node %s: terminals %s and %s %.1f apart, want >= %.0f",
					terms[i].node, terms[i].edge, terms[j].edge, d, wantClear)
			}
		}
	}
}
