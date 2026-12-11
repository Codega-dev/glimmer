package graphs

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
)

// TestSpineFanReservesCenter pins the backbone-center port reservation: on
// a spine hub splitting to a branch (fanShort: X→H→T backbone, H→R branch),
// the backbone link draws dead straight — every route point shares one X,
// which is the hub's center — while the branch exits off-center by at least
// the center clearance. Regression for the S-jogs in the workflow shot,
// where symmetric spreading knocked the backbone ports off-center.
func TestSpineFanReservesCenter(t *testing.T) {
	f := fanShort()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	routes := g.avoidEdgeRoutes()
	byID := map[string]*GraphNode{}
	for _, n := range g.Nodes() {
		byID[n.NodeID] = n
	}
	hw, _ := nodeSize(byID["H"])
	hcx := float64(byID["H"].X + hw/2)
	var spineID, branchID string
	for _, e := range g.Edges() {
		switch {
		case e.FromID == "H" && e.ToID == "T":
			spineID = e.EdgeID
		case e.FromID == "H" && e.ToID == "R":
			branchID = e.EdgeID
		}
	}
	if spineID == "" || branchID == "" {
		t.Fatal("fanShort fixture lost its H→T / H→R edges")
	}
	for _, p := range routes[spineID] {
		if d := p.X - routes[spineID][0].X; d < -0.5 || d > 0.5 {
			t.Errorf("backbone route wanders %.1f off its line", d)
		}
	}
	if d := routes[spineID][0].X - hcx; d < -0.5 || d > 0.5 {
		t.Errorf("backbone exits at %.0f, hub center %.0f — want exact center", routes[spineID][0].X, hcx)
	}
	if d := routes[branchID][0].X - hcx; d > -14 && d < 14 {
		t.Errorf("branch exits %.0f from center, want >= 14 clear of the backbone port", d)
	}
}

// TestSpineBackboneNeverFolds guards the backbone hard-coding in layered:
// a rework 2-cycle on the backbone (B ⇄ C with B→C the spine-forward edge)
// must break on the return arc, never fold the column. Nodes are added
// C-first so naive index-order DFS meets the spine edge while its target
// is on the stack — the exact shape that used to reverse the backbone and
// strand a spine node above its predecessor (Applied above Fix Approved in
// the bugs workflow). Assertions are relational, never exact coordinates:
// spine Y strictly increasing in backbone order, spine X centers equal
// (one straight column), and the off-spine terminal sharing C's row flanks
// it instead of piling on one side.
func TestSpineBackboneNeverFolds(t *testing.T) {
	g := NewGraph("backbone")
	for _, id := range []string{"C", "B", "A", "T"} {
		if err := g.AddNode(&GraphNode{NodeID: id, W: 120, H: 60}); err != nil {
			t.Fatalf("AddNode %s: %v", id, err)
		}
	}
	edges := []struct{ id, from, to string }{
		{"e1", "A", "B"},
		{"e2", "B", "C"},
		{"e3", "C", "B"}, // rework return on the backbone pair
		{"e4", "B", "T"}, // off-spine terminal off the hub
	}
	for _, e := range edges {
		if err := g.AddEdge(&GraphEdge{
			EdgeID: e.id, FromID: e.from, ToID: e.to,
			Style: EdgeOrthogonal, TargetMarker: MarkerArrow,
		}); err != nil {
			t.Fatalf("AddEdge %s: %v", e.id, err)
		}
	}
	g.AutoArrange(layered.Options{Spine: []string{"A", "B", "C"}})

	rectOf := map[string][4]int{}
	for _, n := range g.Nodes() {
		nw, nh := nodeSize(n)
		rectOf[n.NodeID] = [4]int{n.X, n.Y, nw, nh}
	}
	cx := func(id string) int { r := rectOf[id]; return r[0] + r[2]/2 }
	cy := func(id string) int { r := rectOf[id]; return r[1] + r[3]/2 }

	// Backbone rows run top to bottom in spine order.
	if !(cy("A") < cy("B") && cy("B") < cy("C")) {
		t.Errorf("spine Y centers = %d,%d,%d, want strictly increasing in backbone order",
			cy("A"), cy("B"), cy("C"))
	}
	// One straight column.
	if cx("A") != cx("B") || cx("B") != cx("C") {
		t.Errorf("spine X centers = %d,%d,%d, want equal (straight column)",
			cx("A"), cx("B"), cx("C"))
	}
	// Terminal shares C's row and flanks it.
	if rectOf["T"][1] != rectOf["C"][1] {
		t.Errorf("T.Y = %d, C.Y = %d, want same row", rectOf["T"][1], rectOf["C"][1])
	}
	if !(cx("T") < cx("C")) {
		t.Errorf("T center %d not left of C center %d, want flanked appendage", cx("T"), cx("C"))
	}
}
