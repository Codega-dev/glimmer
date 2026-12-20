package graphs

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// nestedSpec builds a graph from a nested outline: each entry is a node, with
// members when it is a group.
type nestedSpec struct {
	id      string
	w, h    int
	members []nestedSpec
}

func leaf(id string) nestedSpec { return nestedSpec{id: id, w: 80, h: 40} }

func group(id string, members ...nestedSpec) nestedSpec {
	return nestedSpec{id: id, w: 100, h: 24, members: members}
}

func addSpec(g *Graph, parent string, specs []nestedSpec) {
	for _, s := range specs {
		_ = g.AddNode(&GraphNode{NodeID: s.id, ParentID: parent, W: s.w, H: s.h, ZBack: len(s.members) > 0})
		addSpec(g, s.id, s.members)
	}
}

func nestedGraph(specs ...nestedSpec) *Graph {
	g := NewGraph("g")
	addSpec(g, "", specs)
	return g
}

func (g *Graph) edge(from, to string) {
	_ = g.AddEdge(&GraphEdge{FromID: from, ToID: to, Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
}

// frameRect is the drawn rectangle of node id after layout (zoom 1, no pan).
func frameRect(t *testing.T, g *Graph, id string) render.Rect {
	t.Helper()
	f := g.frames[id]
	if f == nil {
		t.Fatalf("no frame for %s", id)
	}
	return f.Bounds()
}

func contains(outer, inner render.Rect) bool {
	return inner.X >= outer.X && inner.Y >= outer.Y && inner.Right() <= outer.Right() && inner.Bottom() <= outer.Bottom()
}

func overlaps(a, b render.Rect) bool { return !a.Intersect(b).IsEmpty() }

// isAncestor reports whether anc is an ancestor of id.
func isAncestor(g *Graph, anc, id string) bool {
	for p := g.nodeIdx[id].ParentID; p != ""; p = g.nodeIdx[p].ParentID {
		if p == anc {
			return true
		}
	}
	return false
}

// checkContainment asserts every group encloses its members and no two
// unrelated nodes overlap.
func checkContainment(t *testing.T, g *Graph) {
	t.Helper()
	laidOut(g)
	for _, n := range g.nodes {
		if n.ParentID != "" {
			if o, i := frameRect(t, g, n.ParentID), frameRect(t, g, n.NodeID); !contains(o, i) {
				t.Errorf("%s %v not inside parent %s %v", n.NodeID, i, n.ParentID, o)
			}
		}
	}
	for i, a := range g.nodes {
		for _, b := range g.nodes[i+1:] {
			if isAncestor(g, a.NodeID, b.NodeID) || isAncestor(g, b.NodeID, a.NodeID) {
				continue
			}
			if ra, rb := frameRect(t, g, a.NodeID), frameRect(t, g, b.NodeID); overlaps(ra, rb) {
				t.Errorf("%s %v overlaps unrelated %s %v", a.NodeID, ra, b.NodeID, rb)
			}
		}
	}
}

func TestNested_ChildrenInsideParent(t *testing.T) {
	g := nestedGraph(
		group("outer",
			leaf("a"),
			group("mid",
				leaf("b"),
				group("inner", leaf("c"), leaf("d")),
			),
		),
		leaf("z"),
	)
	g.edge("a", "b")
	g.edge("b", "c")
	g.edge("c", "d")
	g.edge("d", "z")
	g.AutoArrangeNested(NestedArrange{})
	checkContainment(t, g)
	// Strictly nested: each level is bigger than what it holds.
	for _, p := range [][2]string{{"outer", "mid"}, {"mid", "inner"}, {"inner", "c"}} {
		if o, i := frameRect(t, g, p[0]), frameRect(t, g, p[1]); o.W <= i.W || o.H <= i.H {
			t.Errorf("%s %v is not larger than %s %v", p[0], o, p[1], i)
		}
	}
}

// randomNested builds a random forest of groups and leaves with random edges,
// including edges that end on groups.
func randomNested(r *rand.Rand) *Graph {
	g := NewGraph("g")
	n := 0
	var build func(parent string, depth int) []string
	var ids []string
	build = func(parent string, depth int) []string {
		var made []string
		for k := 0; k < 1+r.Intn(4); k++ {
			n++
			id := fmt.Sprintf("n%d", n)
			isGroup := depth < 3 && r.Intn(3) == 0
			w, h := 40+r.Intn(100), 24+r.Intn(50)
			_ = g.AddNode(&GraphNode{NodeID: id, ParentID: parent, W: w, H: h, ZBack: isGroup})
			ids = append(ids, id)
			made = append(made, id)
			if isGroup {
				build(id, depth+1)
			}
		}
		return made
	}
	build("", 0)
	for k := 0; k < len(ids)*3/2; k++ {
		a, b := ids[r.Intn(len(ids))], ids[r.Intn(len(ids))]
		if a == b || isAncestor(g, a, b) || isAncestor(g, b, a) {
			continue
		}
		g.edge(a, b)
	}
	return g
}

func TestNested_ContainmentAndNonOverlap_Random(t *testing.T) {
	dirs := []ArrangeDirection{ArrangeTB, ArrangeBT, ArrangeLR, ArrangeRL}
	for seed := int64(0); seed < 60; seed++ {
		for _, d := range dirs {
			r := rand.New(rand.NewSource(seed))
			g := randomNested(r)
			gd := map[string]ArrangeDirection{}
			for _, nd := range g.nodes {
				if len(g.childrenOf[nd.NodeID]) > 0 && r.Intn(2) == 0 {
					gd[nd.NodeID] = dirs[r.Intn(4)]
				}
			}
			g.AutoArrangeNested(NestedArrange{Direction: d, GroupDirection: gd})
			t.Run(fmt.Sprintf("seed%d/dir%d", seed, d), func(t *testing.T) { checkContainment(t, g) })
		}
	}
}

// chain adds a leaf chain a1 -> a2 -> ... under parent.
func chainSpecs(prefix string, n int) []nestedSpec {
	var out []nestedSpec
	for i := 1; i <= n; i++ {
		out = append(out, leaf(fmt.Sprintf("%s%d", prefix, i)))
	}
	return out
}

func chainEdges(g *Graph, prefix string, n int) {
	for i := 1; i < n; i++ {
		g.edge(fmt.Sprintf("%s%d", prefix, i), fmt.Sprintf("%s%d", prefix, i+1))
	}
}

func TestNested_Directions(t *testing.T) {
	for _, tc := range []struct {
		name string
		dir  ArrangeDirection
		axis func(r render.Rect) int // grows with the chain
		sign int
	}{
		{"TB", ArrangeTB, func(r render.Rect) int { return r.Y }, 1},
		{"BT", ArrangeBT, func(r render.Rect) int { return r.Y }, -1},
		{"LR", ArrangeLR, func(r render.Rect) int { return r.X }, 1},
		{"RL", ArrangeRL, func(r render.Rect) int { return r.X }, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := nestedGraph(group("G", chainSpecs("c", 3)...), leaf("after"))
			chainEdges(g, "c", 3)
			g.edge("G", "after")
			g.AutoArrangeNested(NestedArrange{Direction: tc.dir})
			checkContainment(t, g)
			prev := math.MinInt
			for _, id := range []string{"c1", "c2", "c3"} {
				v := tc.sign * tc.axis(frameRect(t, g, id))
				if v <= prev {
					t.Errorf("%s: chain does not advance along %s at %s", id, tc.name, id)
				}
				prev = v
			}
			// The group, then its successor, advance the same way.
			if tc.sign*tc.axis(frameRect(t, g, "after")) <= tc.sign*tc.axis(frameRect(t, g, "G")) {
				t.Errorf("after does not follow G in %s", tc.name)
			}
		})
	}
}

// BT and RL are TB and LR mirrored: the same layer order reversed.
func TestNested_BottomTopMirrors(t *testing.T) {
	build := func(dir ArrangeDirection) *Graph {
		g := nestedGraph(group("G", leaf("a"), leaf("b"), leaf("c")), leaf("z"))
		g.edge("a", "b")
		g.edge("a", "c")
		g.edge("b", "z")
		g.AutoArrangeNested(NestedArrange{Direction: dir})
		laidOut(g)
		return g
	}
	tb, bt := build(ArrangeTB), build(ArrangeBT)
	lr, rl := build(ArrangeLR), build(ArrangeRL)
	W := func(g *Graph, id string) render.Rect { return frameRect(t, g, id) }
	for _, id := range []string{"a", "b", "c", "z"} {
		// Same x and size under TB/BT; y mirrored about the diagram's middle.
		if W(tb, id).X != W(bt, id).X || W(tb, id).H != W(bt, id).H {
			t.Errorf("%s: BT is not TB mirrored vertically: %v vs %v", id, W(tb, id), W(bt, id))
		}
		if W(lr, id).Y != W(rl, id).Y || W(lr, id).W != W(rl, id).W {
			t.Errorf("%s: RL is not LR mirrored horizontally: %v vs %v", id, W(lr, id), W(rl, id))
		}
	}
	if !(W(tb, "a").Y < W(tb, "b").Y && W(bt, "a").Y > W(bt, "b").Y) {
		t.Errorf("BT should put a below b; TB above: tb %v %v bt %v %v", W(tb, "a"), W(tb, "b"), W(bt, "a"), W(bt, "b"))
	}
	if !(W(lr, "a").X < W(lr, "b").X && W(rl, "a").X > W(rl, "b").X) {
		t.Errorf("RL should put a right of b; LR left")
	}
}

// A group's own direction rules its members while the rest of the diagram
// keeps the top level's.
func TestNested_GroupDirectionLR(t *testing.T) {
	g := nestedGraph(
		leaf("top"),
		group("side", chainSpecs("s", 3)...),
		group("down", chainSpecs("d", 3)...),
	)
	chainEdges(g, "s", 3)
	chainEdges(g, "d", 3)
	g.edge("top", "s1")
	g.edge("top", "d1")
	g.AutoArrangeNested(NestedArrange{Direction: ArrangeTB, GroupDirection: map[string]ArrangeDirection{"side": ArrangeLR}})
	checkContainment(t, g)
	s1, s2, s3 := frameRect(t, g, "s1"), frameRect(t, g, "s2"), frameRect(t, g, "s3")
	if !(s1.X < s2.X && s2.X < s3.X) || s1.Y != s2.Y {
		t.Errorf("side group should run left to right on one row: %v %v %v", s1, s2, s3)
	}
	d1, d2, d3 := frameRect(t, g, "d1"), frameRect(t, g, "d2"), frameRect(t, g, "d3")
	if !(d1.Y < d2.Y && d2.Y < d3.Y) || d1.X != d2.X {
		t.Errorf("down group should run top to bottom in one column: %v %v %v", d1, d2, d3)
	}
	if frameRect(t, g, "top").Y >= frameRect(t, g, "side").Y {
		t.Errorf("top level is not top-down")
	}
}

// A group nested in an LR group inherits LR unless it names its own.
func TestNested_GroupDirectionInherited(t *testing.T) {
	g := nestedGraph(group("outer", group("inner", chainSpecs("c", 2)...)))
	chainEdges(g, "c", 2)
	g.AutoArrangeNested(NestedArrange{GroupDirection: map[string]ArrangeDirection{"outer": ArrangeLR}})
	laidOut(g)
	if c1, c2 := frameRect(t, g, "c1"), frameRect(t, g, "c2"); !(c1.X < c2.X && c1.Y == c2.Y) {
		t.Errorf("inner did not inherit LR: %v %v", c1, c2)
	}
}

// An edge between members of different groups orders the groups.
func TestNested_CrossBoundaryEdgeLifted(t *testing.T) {
	g := nestedGraph(
		group("G2", leaf("b")),
		group("G1", leaf("a")),
		group("G3", leaf("c")),
	)
	g.edge("a", "b")
	g.edge("b", "c")
	g.AutoArrangeNested(NestedArrange{})
	checkContainment(t, g)
	y := func(id string) int { return frameRect(t, g, id).Y }
	if !(y("G1") < y("G2") && y("G2") < y("G3")) {
		t.Errorf("group order does not follow the lifted edges: G1 %d G2 %d G3 %d", y("G1"), y("G2"), y("G3"))
	}
	if r := routeOf(t, g, g.edges[0].EdgeID); len(r) < 2 {
		t.Errorf("cross-group edge not routed")
	}
}

// onBorder reports whether p lies on r's outline (within a unit).
func onBorder(r render.Rect, p pointF) bool {
	near := func(a float64, b int) bool { return math.Abs(a-float64(b)) <= 1.5 }
	in := func(v float64, lo, hi int) bool { return v >= float64(lo)-1.5 && v <= float64(hi)+1.5 }
	return (near(p.X, r.X) || near(p.X, r.Right())) && in(p.Y, r.Y, r.Bottom()) ||
		(near(p.Y, r.Y) || near(p.Y, r.Bottom())) && in(p.X, r.X, r.Right())
}

func TestNested_EdgesToGroups(t *testing.T) {
	g := nestedGraph(
		leaf("src"),
		group("G", leaf("a"), leaf("b")),
		group("H", leaf("c")),
	)
	g.edge("a", "b")
	g.edge("src", "G") // into a group
	g.edge("G", "H")   // group to group
	g.edge("H", "src") // out of a group, back up
	g.AutoArrangeNested(NestedArrange{})
	checkContainment(t, g)
	laidOut(g)
	g.invalidateRoutes()
	routes := g.avoidEdgeRoutes()
	for _, e := range g.edges {
		r := routes[e.EdgeID]
		if len(r) < 2 {
			t.Fatalf("edge %s>%s has no route", e.FromID, e.ToID)
		}
		if g.isGroup(g.nodeIdx[e.FromID]) && !onBorder(frameRect(t, g, e.FromID), r[0]) {
			t.Errorf("edge %s>%s starts at %v, off %s's chrome %v", e.FromID, e.ToID, r[0], e.FromID, frameRect(t, g, e.FromID))
		}
		if g.isGroup(g.nodeIdx[e.ToID]) && !onBorder(frameRect(t, g, e.ToID), r[len(r)-1]) {
			t.Errorf("edge %s>%s ends at %v, off %s's chrome %v", e.FromID, e.ToID, r[len(r)-1], e.ToID, frameRect(t, g, e.ToID))
		}
	}
	// Moving a member reshapes the group, so edges on the group follow it.
	before := append([]pointF(nil), routes[g.edges[1].EdgeID]...)
	g.SetNodePosition("b", g.nodeIdx["b"].X+300, g.nodeIdx["b"].Y)
	laidOut(g)
	after := g.avoidEdgeRoutes()[g.edges[1].EdgeID]
	if len(after) < 2 || (len(before) == len(after) && before[len(before)-1] == after[len(after)-1]) {
		t.Errorf("edge into G did not follow G's chrome after a member moved: %v -> %v", before, after)
	}
	if !onBorder(frameRect(t, g, "G"), after[len(after)-1]) {
		t.Errorf("edge end %v is off G's chrome %v after the move", after[len(after)-1], frameRect(t, g, "G"))
	}
}

func TestNested_PinnedStay(t *testing.T) {
	g := nestedGraph(
		group("G", leaf("a"), leaf("b")),
		group("P", leaf("p1")),
		leaf("pin"),
	)
	g.edge("a", "b")
	g.edge("pin", "a")
	g.nodeIdx["pin"].X, g.nodeIdx["pin"].Y = 700, 500
	g.nodeIdx["P"].X, g.nodeIdx["P"].Y = 900, 100
	g.nodeIdx["p1"].X, g.nodeIdx["p1"].Y = 910, 150
	moved := map[string]bool{}
	g.SubscribeNodeMoved(func(ev NodeMoveEvent) { moved[ev.NodeID] = true })
	g.AutoArrangeNested(NestedArrange{Base: layered.Options{Pinned: map[string]bool{"pin": true, "P": true}}})
	for id, want := range map[string][2]int{"pin": {700, 500}, "P": {900, 100}, "p1": {910, 150}} {
		if n := g.nodeIdx[id]; n.X != want[0] || n.Y != want[1] {
			t.Errorf("%s moved to (%d,%d), want %v", id, n.X, n.Y, want)
		}
		if moved[id] {
			t.Errorf("%s published a move", id)
		}
	}
	if !moved["a"] || !moved["b"] || !moved["G"] {
		t.Errorf("free nodes not reported moved: %v", moved)
	}
	checkContainment(t, g)
}

func TestNested_Deterministic(t *testing.T) {
	dump := func() string {
		g := randomNested(rand.New(rand.NewSource(7)))
		g.AutoArrangeNested(NestedArrange{Direction: ArrangeLR})
		s := ""
		for _, n := range g.nodes {
			s += fmt.Sprintf("%s %d,%d;", n.NodeID, n.X, n.Y)
		}
		return s
	}
	first := dump()
	for i := 0; i < 5; i++ {
		if got := dump(); got != first {
			t.Fatalf("run %d differs:\n%s\n%s", i, first, got)
		}
	}
	// Arranging the same graph twice is stable too.
	g := randomNested(rand.New(rand.NewSource(7)))
	g.AutoArrangeNested(NestedArrange{})
	a := fmt.Sprint(g.nodes[0].X, g.nodes[len(g.nodes)-1].Y)
	g.AutoArrangeNested(NestedArrange{})
	if b := fmt.Sprint(g.nodes[0].X, g.nodes[len(g.nodes)-1].Y); a != b {
		t.Errorf("second arrange moved things: %s vs %s", a, b)
	}
}

// drawGroup draws g's nodes and returns the surface.
func drawGroup(g *Graph) *canvas.CPUSurface {
	laidOut(g)
	surf := canvas.NewCPUSurface(600, 400)
	g.Draw(surf)
	return surf
}

func TestChromeOverride_Draws(t *testing.T) {
	fill := color.RGBA{R: 0x20, G: 0x90, B: 0x30, A: 0xff}
	stroke := color.RGBA{R: 0xd0, G: 0x20, B: 0x20, A: 0xff}
	build := func(mod func(n *GraphNode)) (*Graph, render.Rect) {
		g := nestedGraph(group("G", leaf("a")))
		g.AutoArrangeNested(NestedArrange{})
		mod(g.nodeIdx["G"])
		surf := drawGroup(g)
		_ = surf
		return g, frameRect(t, g, "G")
	}
	at := func(g *Graph, x, y int) color.RGBA {
		surf := drawGroup(g)
		return surf.Image().RGBAAt(x, y)
	}
	// Plain chrome: fill is the translucent default, not the override.
	g0, r0 := build(func(n *GraphNode) {})
	// A point inside the chrome, left of the member, below the header.
	px, py := r0.X+3, r0.Bottom()-6
	if at(g0, px, py) == fill {
		t.Fatalf("default chrome already has the override colour")
	}
	g1, _ := build(func(n *GraphNode) { n.ChromeFill = theme.LiteralColor(fill) })
	if got := at(g1, px, py); got != fill {
		t.Errorf("ChromeFill: pixel %v, want %v", got, fill)
	}
	// The stroke: sample the top edge midway along it.
	g2, r2 := build(func(n *GraphNode) { n.ChromeStroke = theme.LiteralColor(stroke) })
	sx, sy := r2.X+r2.W/2, r2.Y
	found := false
	for dy := 0; dy <= 1 && !found; dy++ {
		found = at(g2, sx, sy+dy) == stroke
	}
	if !found {
		t.Errorf("ChromeStroke: no stroke pixel on the top edge, got %v", at(g2, sx, sy))
	}
	// Dashed: along the top edge some pixels carry the stroke and some do not.
	g3, r3 := build(func(n *GraphNode) { n.ChromeStroke = theme.LiteralColor(stroke); n.ChromeDash = true })
	surf := drawGroup(g3)
	on, off := 0, 0
	for x := r3.X + 12; x < r3.Right()-12; x++ {
		hit := false
		for dy := 0; dy <= 1; dy++ {
			if surf.Image().RGBAAt(x, r3.Y+dy) == stroke {
				hit = true
			}
		}
		if hit {
			on++
		} else {
			off++
		}
	}
	if on == 0 || off == 0 {
		t.Errorf("ChromeDash: top edge has %d stroked and %d empty columns, want both", on, off)
	}
	// Solid for comparison has no gaps.
	surf = drawGroup(g2)
	for x := r3.X + 12; x < r3.Right()-12; x++ {
		hit := false
		for dy := 0; dy <= 1; dy++ {
			if surf.Image().RGBAAt(x, r3.Y+dy) == stroke {
				hit = true
			}
		}
		if !hit {
			t.Errorf("solid stroke has a gap at x=%d", x)
			break
		}
	}
}

// TestNested_EdgeLabelsClearNodes asserts that, wherever the router leaves a
// clear stretch, no mid label's box meets a node box or a group's header.
func TestNested_EdgeLabelsClearNodes(t *testing.T) {
	checked, hit := 0, 0
	for seed := int64(0); seed < 60; seed++ {
		for _, d := range []ArrangeDirection{ArrangeTB, ArrangeLR} {
			g := randomNested(rand.New(rand.NewSource(seed)))
			for _, e := range g.edges {
				e.Label = "label"
				if seed%3 == 0 {
					e.LabelPlacement = LabelOnLine
				}
			}
			g.AutoArrangeNested(NestedArrange{Direction: d})
			laidOut(g)
			g.invalidateRoutes()
			routes := g.avoidEdgeRoutes()
			obs := g.labelObstacles()
			for _, e := range g.edges {
				r := routes[e.EdgeID]
				if len(r) < 2 {
					continue
				}
				checked++
				box := edgeLabelBox(edgeLabelAnchor(r, e.Label, e.LabelPlacement, obs), e.Label, e.LabelPlacement)
				for _, o := range obs {
					if overlaps(box, o) {
						hit++
						t.Errorf("seed %d dir %d: label of %s>%s %v meets box %v", seed, d, e.FromID, e.ToID, box, o)
						break
					}
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no labelled edges were checked")
	}
	t.Logf("%d labels checked", checked)
}

func TestEdgeLabelAnchor_MovesOffNode(t *testing.T) {
	route := []pointF{{X: 0, Y: 50}, {X: 300, Y: 50}}
	node := render.Rect{X: 120, Y: 30, W: 60, H: 40}
	if at := edgeLabelAnchor(route, "tick", LabelAbove, nil); at.X != 150 {
		t.Fatalf("without obstacles the label sits at the midpoint, got %v", at)
	}
	at := edgeLabelAnchor(route, "tick", LabelAbove, []render.Rect{node})
	if overlaps(edgeLabelBox(at, "tick", LabelAbove), node) {
		t.Errorf("label at %v still meets the node", at)
	}
}
