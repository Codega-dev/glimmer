package graphs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// framelessGraph is a composite C of two frameless, divided regions, each
// holding the leaves named by regions[i].
func framelessGraph(regions ...[]string) *Graph {
	var specs []nestedSpec
	for i, ids := range regions {
		var members []nestedSpec
		for _, id := range ids {
			members = append(members, leaf(id))
		}
		specs = append(specs, group("r"+string(rune('1'+i)), members...))
	}
	g := nestedGraph(group("C", specs...))
	for i := range regions {
		n := g.nodeIdx["r"+string(rune('1'+i))]
		n.Frameless, n.Divided = true, true
	}
	return g
}

// A frameless group reserves no header row: it is its members and the padding
// around them, and a framed one is taller by the header and its gap.
func TestFrameless_ReservesNoHeader(t *testing.T) {
	framed := nestedGraph(group("G", leaf("a")))
	framed.AutoArrangeNested(NestedArrange{})
	laidOut(framed)
	bare := nestedGraph(group("G", leaf("a")))
	bare.nodeIdx["G"].Frameless = true
	bare.AutoArrangeNested(NestedArrange{})
	laidOut(bare)

	fr, br := frameRect(t, framed, "G"), frameRect(t, bare, "G")
	if br.H >= fr.H {
		t.Errorf("frameless group %v is not shorter than the framed one %v", br, fr)
	}
	pad := theme.Active().Tokens.Space(framed.containerPaddingMult)
	a := frameRect(t, bare, "a")
	if br.H != a.H+2*pad || br.W != a.W+2*pad {
		t.Errorf("frameless chrome %v is not its member %v plus %d padding", br, a, pad)
	}
	if a.X-br.X != pad || a.Y-br.Y != pad {
		t.Errorf("member %v is not one padding inside %v", a, br)
	}
}

// A frameless group paints nothing of its own, not even its fill or border.
func TestFrameless_DrawsNoChrome(t *testing.T) {
	g := nestedGraph(group("G", leaf("a")))
	g.nodeIdx["G"].Frameless = true
	g.AutoArrangeNested(NestedArrange{})
	surf := drawGroup(g)
	r := frameRect(t, g, "G")
	bg := surf.Image().RGBAAt(r.X-5, r.Y-5)
	for _, p := range []render.Point{{X: r.X, Y: r.Y}, {X: r.X + 2, Y: r.Y + r.H/2}, {X: r.Right() - 1, Y: r.Bottom() - 1}, {X: r.X + r.W/2, Y: r.Y}} {
		if got := surf.Image().RGBAAt(p.X, p.Y); got != bg {
			t.Errorf("pixel %v is %v, want the canvas %v", p, got, bg)
		}
	}
}

// Frameless groups keep the contract of every group: members inside, siblings
// apart, even nested in a framed one and in every direction.
func TestFrameless_ContainmentAndNonOverlap(t *testing.T) {
	for _, dir := range []ArrangeDirection{ArrangeTB, ArrangeBT, ArrangeLR, ArrangeRL} {
		g := framelessGraph([]string{"a", "b"}, []string{"c"}, nil)
		g.edge("a", "b")
		g.AutoArrangeNested(NestedArrange{Direction: dir})
		checkContainment(t, g)
	}
}

// Regions with no edge between them follow the composite's flow, as any two
// unconnected nodes do: stacked in a top-down composite, and the divider
// between them is one horizontal line across the gap that spans them both.
func TestFrameless_DividerBetweenStackedRegions(t *testing.T) {
	g := framelessGraph([]string{"a", "b"}, []string{"c"})
	g.edge("a", "b")
	g.AutoArrangeNested(NestedArrange{})
	laidOut(g)
	r1, r2 := frameRect(t, g, "r1"), frameRect(t, g, "r2")
	if r1.Bottom() > r2.Y {
		t.Fatalf("regions are not stacked: %v %v", r1, r2)
	}
	if _, _, ok := g.dividerSegment("r1"); ok {
		t.Errorf("the first region has a divider")
	}
	a, b, ok := g.dividerSegment("r2")
	if !ok {
		t.Fatal("the second region has no divider")
	}
	if a.Y != b.Y {
		t.Errorf("divider %v-%v is not horizontal", a, b)
	}
	if a.Y < r1.Bottom() || a.Y > r2.Y {
		t.Errorf("divider y %d is not in the gap between %v and %v", a.Y, r1, r2)
	}
	// It runs on to the composite's own sides.
	c := frameRect(t, g, "C")
	if a.X != c.X || b.X != c.Right() {
		t.Errorf("divider %v-%v does not reach the composite %v", a, b, c)
	}
	// So it does when the host made the composite larger than its members.
	g.nodeIdx["C"].ChromeW, g.nodeIdx["C"].ChromeH = c.W+60, c.H+20
	laidOut(g)
	c = frameRect(t, g, "C")
	if a, b, _ := g.dividerSegment("r2"); a.X != c.X || b.X != c.Right() {
		t.Errorf("divider %v-%v does not reach the larger composite %v", a, b, c)
	}
}

// In a left-to-right composite the regions sit in a row, and each divider is
// a vertical line.
func TestFrameless_DividerBetweenRegionsInARow(t *testing.T) {
	g := framelessGraph([]string{"a"}, []string{"b"}, []string{"c"})
	g.AutoArrangeNested(NestedArrange{GroupDirection: map[string]ArrangeDirection{"C": ArrangeLR}})
	laidOut(g)
	n := 0
	for _, id := range []string{"r1", "r2", "r3"} {
		a, b, ok := g.dividerSegment(id)
		if !ok {
			continue
		}
		n++
		if a.X != b.X || a.Y >= b.Y {
			t.Errorf("%s: divider %v-%v is not vertical", id, a, b)
		}
	}
	if n != 2 {
		t.Errorf("%d dividers for three regions, want 2", n)
	}
}

// A node that is not Divided, or has no divided sibling, has no divider.
func TestFrameless_NoDividerWithoutDivided(t *testing.T) {
	g := framelessGraph([]string{"a"}, []string{"b"})
	g.nodeIdx["r2"].Divided = false
	g.AutoArrangeNested(NestedArrange{})
	laidOut(g)
	for _, id := range []string{"r1", "r2", "C", "a"} {
		if _, _, ok := g.dividerSegment(id); ok {
			t.Errorf("%s has a divider", id)
		}
	}
}

// The divider is drawn dashed: along its length some pixels are ink and some
// are not, and it never reaches into a region's members.
func TestFrameless_DividerIsDashed(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4, Outline: color.RGBA{R: 200, G: 30, B: 30, A: 255}}})
	g := framelessGraph([]string{"a", "b"}, []string{"c", "d"})
	g.AutoArrangeNested(NestedArrange{})
	surf := drawGroup(g)
	a, b, ok := g.dividerSegment("r2")
	if !ok {
		t.Fatal("no divider")
	}
	if a.Y != b.Y {
		t.Fatalf("divider %v-%v is not horizontal", a, b)
	}
	bg := surf.Image().RGBAAt(a.X+4, a.Y-3)
	on, off := 0, 0
	for x := a.X + 2; x < b.X-2; x++ {
		hit := false
		for dy := -1; dy <= 1; dy++ {
			if surf.Image().RGBAAt(x, a.Y+dy) != bg {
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
		t.Errorf("divider has %d inked and %d empty columns, want both", on, off)
	}
}

// A frameless group routes like any node: an edge between members of two
// regions still reaches both.
func TestFrameless_EdgesAcrossRegions(t *testing.T) {
	g := framelessGraph([]string{"a"}, []string{"b"})
	g.edge("a", "b")
	g.AutoArrangeNested(NestedArrange{})
	surf := drawnEdges(t, g)
	ra, rb := frameRect(t, g, "a"), frameRect(t, g, "b")
	if !inkAt(surf, min(ra.X, rb.X), min(ra.Y, rb.Y), max(ra.Right(), rb.Right()), max(ra.Bottom(), rb.Bottom())) {
		t.Errorf("no edge drawn between %v and %v", ra, rb)
	}
}

// phantomGraph is a frameless wrapper that holds a leaf a with a phantom p
// on its left (a hidden edge p -> a, left to right), and a leaf b outside it.
func phantomGraph() *Graph {
	g := nestedGraph(leaf("b"))
	_ = g.AddNode(&GraphNode{NodeID: "w", ZBack: true, Frameless: true})
	_ = g.AddNode(&GraphNode{NodeID: "p", ParentID: "w", W: 100, H: 40, Phantom: true})
	_ = g.AddNode(&GraphNode{NodeID: "a", ParentID: "w", W: 80, H: 40})
	_ = g.AddEdge(&GraphEdge{EdgeID: "pa", FromID: "p", ToID: "a", Style: EdgeOrthogonal, Hidden: true})
	g.AutoArrangeNested(NestedArrange{Direction: ArrangeLR})
	laidOut(g)
	return g
}

// A phantom takes room in the layout: it sits where a node would, left of a,
// and nothing else is laid out over it.
func TestPhantom_ReservesRoom(t *testing.T) {
	g := phantomGraph()
	p, a, b := frameRect(t, g, "p"), frameRect(t, g, "a"), frameRect(t, g, "b")
	if p.Right() > a.X {
		t.Errorf("phantom %v is not left of a %v", p, a)
	}
	if overlaps(p, b) || overlaps(p, a) {
		t.Errorf("phantom %v overlaps a %v or b %v", p, a, b)
	}
}

// A phantom is nothing else: its group's chrome and the diagram's bounds are
// the real members', and it is not an obstacle to an edge.
func TestPhantom_IsOnlyRoom(t *testing.T) {
	g := phantomGraph()
	p, a := frameRect(t, g, "p"), frameRect(t, g, "a")
	w := frameRect(t, g, "w")
	if !contains(w, a) || w.X > a.X || overlaps(w, p) {
		t.Errorf("wrapper %v is not just around a %v, clear of phantom %v", w, a, p)
	}
	g.RemoveNode("b") // the diagram's leftmost real content is now the wrapper
	laidOut(g)
	bounds, ok := g.contentBounds()
	if !ok || bounds.X < p.Right() || bounds.X > w.X {
		t.Errorf("content bounds %v do not start at the wrapper %v, but reach the phantom %v", bounds, w, p)
	}
	if g.endpointRect(g.nodeIdx["w"]).X != w.X {
		t.Errorf("endpoint rect of the wrapper %v differs from its chrome %v", g.endpointRect(g.nodeIdx["w"]), w)
	}
	for _, o := range g.labelObstacles() {
		if o == p {
			t.Errorf("the phantom is a label obstacle")
		}
	}
}
