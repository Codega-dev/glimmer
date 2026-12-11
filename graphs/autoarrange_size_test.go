package graphs

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
)

// TestAutoArrange_NoOverlapWithMeasuredWidgets exercises the
// failure mode that the garnish UML page was hitting: GraphNodes
// constructed with W=0/H=0 (so the auto-arrange layout must
// fall back to Widget.Measure) plus widgets whose intrinsic
// sizes vary across nodes. The previous behaviour was for the
// Measure call to under-report each widget's actual rendered
// size, so hola placed them at positions that produced visual
// overlap when rendered.
//
// Setup: 8 nodes, each a vertical-layout BaseWidget with a
// SetMinSize matching its intended size. Some narrow, some wide.
// Auto-arrange and assert no NodePos overlap.
func TestAutoArrange_NoOverlapWithMeasuredWidgets(t *testing.T) {
	g := NewGraph("g")
	sizes := []struct {
		id   string
		w, h int
	}{
		{"ApiKeys", 380, 220},
		{"GroupTemplates", 200, 120},
		{"OAuthIdentities", 360, 240},
		{"Plans", 320, 140},
		{"Folders", 360, 200},
		{"Groups", 280, 120},
		{"RolePermissions", 280, 200},
		{"Users", 320, 200},
	}
	for _, sz := range sizes {
		w := core.NewBaseWidget(sz.id)
		w.SetLayout(layout.NewVerticalLayout(0))
		w.SetMinSize(sz.w, sz.h)
		// GraphNode.W/H left at zero so the AutoArrange path
		// calls Widget.Measure.
		_ = g.AddNode(&GraphNode{NodeID: sz.id, Widget: w})
	}
	_ = g.AddEdge(&GraphEdge{FromID: "Folders", ToID: "Groups"})
	_ = g.AddEdge(&GraphEdge{FromID: "RolePermissions", ToID: "Groups"})

	g.AutoArrange(layered.Options{ReverseEdges: true})

	// Collect post-arrange world positions and verify no overlap.
	for i := 0; i < len(g.nodes); i++ {
		a := g.nodes[i]
		aw, ah := nodeSize(a)
		for j := i + 1; j < len(g.nodes); j++ {
			b := g.nodes[j]
			bw, bh := nodeSize(b)
			if a.X < b.X+bw && a.X+aw > b.X && a.Y < b.Y+bh && a.Y+ah > b.Y {
				t.Errorf("post-AutoArrange overlap: %q (%d,%d %dx%d) and %q (%d,%d %dx%d)",
					a.NodeID, a.X, a.Y, aw, ah, b.NodeID, b.X, b.Y, bw, bh)
			}
		}
	}
}
