package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// titledGroupGraph is a group whose title row lies on the straight line from
// a to b, with one member below the title, so the only thing in a straight
// route's way is the title text.
func titledGroupGraph(extraEdges bool) *Graph {
	g := NewGraph("g")
	g.SetBounds(render.Rect{W: 900, H: 500})
	_ = g.AddNode(&GraphNode{NodeID: "grp", Widget: inputs.NewLabel("t", "A group title"), X: 240, Y: 120, W: 140, H: 20, ZBack: true})
	_ = g.AddNode(&GraphNode{NodeID: "m", ParentID: "grp", X: 240, Y: 170, W: 80, H: 40})
	_ = g.AddNode(graphMakeNode("a", 20, 115, 60, 30))
	_ = g.AddNode(graphMakeNode("b", 560, 115, 60, 30))
	_ = g.AddEdge(&GraphEdge{EdgeID: "ab", FromID: "a", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
	if extraEdges {
		_ = g.AddEdge(&GraphEdge{EdgeID: "am", FromID: "a", ToID: "m", Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
		_ = g.AddEdge(&GraphEdge{EdgeID: "mb", FromID: "m", ToID: "b", Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
	}
	g.Layout(g.Bounds())
	return g
}

// TestGroupTitles_RoutesGoRoundThem: a line that could run straight through a
// group's title text goes round it, and the audit counts none.
func TestGroupTitles_RoutesGoRoundThem(t *testing.T) {
	for _, extra := range []bool{false, true} {
		g := titledGroupGraph(extra)
		title, ok := g.groupTitleRect(g.Node("grp"))
		if !ok {
			t.Fatal("the group has no title rectangle")
		}
		for id, pts := range g.avoidEdgeRoutes() {
			if routeMeetsBox(pts, title) {
				t.Errorf("extra=%v: %s runs through the title %v: %v", extra, id, title, pts)
			}
		}
		if a := g.AuditRoutes(); a.RoutesOnGroupTitles != 0 {
			t.Errorf("extra=%v: %d routes on a group title", extra, a.RoutesOnGroupTitles)
		}
	}
}

// TestGroupTitles_AuditCountsALineThroughATitle: the oracle itself sees a line
// through a title, so a zero above means something.
func TestGroupTitles_AuditCountsALineThroughATitle(t *testing.T) {
	g := titledGroupGraph(false)
	title, _ := g.groupTitleRect(g.Node("grp"))
	y := float64(title.Y + title.H/2)
	g.avoidEdgeRoutes()
	g.cachedRoutes["ab"] = []pointF{{X: 80, Y: y}, {X: 560, Y: y}}
	if a := g.AuditRoutes(); a.RoutesOnGroupTitles != 1 {
		t.Errorf("a line through the title counted %d times", a.RoutesOnGroupTitles)
	}
}

// TestGroupTitles_OnlyGroupsHaveOne: a node with no members, a frameless group
// and a group with no widget have no title rectangle.
func TestGroupTitles_OnlyGroupsHaveOne(t *testing.T) {
	g := titledGroupGraph(false)
	if _, ok := g.groupTitleRect(g.Node("m")); ok {
		t.Error("a leaf has a title")
	}
	g.Node("grp").Frameless = true
	if _, ok := g.groupTitleRect(g.Node("grp")); ok {
		t.Error("a frameless group has a title")
	}
	g.Node("grp").Frameless = false
	g.Node("grp").Widget = nil
	if _, ok := g.groupTitleRect(g.Node("grp")); ok {
		t.Error("a group with no widget has a title")
	}
}
