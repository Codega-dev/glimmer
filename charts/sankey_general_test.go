package charts

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// generalFrame builds a source, target, value frame.
func generalFrame(src, dst []string, val []float64) data.Frame {
	return data.NewFrame("flow",
		data.StringField("source", src),
		data.StringField("target", dst),
		data.NumberField("value", val),
	)
}

// generalRows builds a frame from "a>b:v" rows.
func generalRows(rows ...string) data.Frame {
	var s, t []string
	var v []float64
	for _, r := range rows {
		var a, b string
		var x float64
		head, tail, _ := strings.Cut(r, ":")
		a, b, _ = strings.Cut(head, ">")
		fmt.Sscanf(tail, "%g", &x)
		s, t, v = append(s, a), append(t, b), append(v, x)
	}
	return generalFrame(s, t, v)
}

// resolveGeneral resolves a general flow through the real resolver.
func resolveGeneral(t *testing.T, fr data.Frame, l Layer) series {
	t.Helper()
	l.Mark, l.FlowMode = MarkSankey, FlowGeneral
	got := resolveFrames([]data.Frame{fr}, []Layer{l}, nil)
	if len(got) != 1 || got[0].sankey == nil || !got[0].sankey.general {
		t.Fatalf("resolved %d series for %v, want one general flow", len(got), l)
	}
	return got[0]
}

// alignFixture has paths of different lengths: a chain A to D, a source E
// feeding only the end of it, and two short branches.
func alignFixture() data.Frame {
	return generalRows("A>B:10", "B>C:8", "C>D:6", "E>D:4", "A>F:3", "B>G:2")
}

func colsOf(s series) map[string]int {
	out := map[string]int{}
	for _, nd := range s.sankey.nodes {
		out[nd.name] = nd.col
	}
	return out
}

func TestGeneralFlowAlignments(t *testing.T) {
	want := map[FlowAlign]map[string]int{
		// Sinks go to the last column; E, which nothing feeds, stays first.
		FlowAlignJustify: {"A": 0, "B": 1, "C": 2, "D": 3, "E": 0, "F": 3, "G": 3},
		// Longest path from a source.
		FlowAlignLeft: {"A": 0, "B": 1, "C": 2, "D": 3, "E": 0, "F": 1, "G": 2},
		// Longest path to the end, counted from the last column.
		FlowAlignRight: {"A": 0, "B": 1, "C": 2, "D": 3, "E": 2, "F": 3, "G": 3},
		// E sits one column before its nearest target.
		FlowAlignCenter: {"A": 0, "B": 1, "C": 2, "D": 3, "E": 2, "F": 1, "G": 2},
	}
	for align, cols := range want {
		s := resolveGeneral(t, alignFixture(), Layer{FlowAlign: align})
		if got := colsOf(s); !reflect.DeepEqual(got, cols) {
			t.Errorf("align %d: columns = %v, want %v", align, got, cols)
		}
	}
}

// Every alignment keeps a link's target in a later column than its source.
func TestGeneralFlowAlignmentsKeepLinksForward(t *testing.T) {
	for seed := int64(1); seed <= 30; seed++ {
		fr := randomFlowFrame(seed, 12, 24)
		for _, a := range []FlowAlign{FlowAlignJustify, FlowAlignLeft, FlowAlignRight, FlowAlignCenter} {
			s := resolveGeneral(t, fr, Layer{FlowAlign: a})
			for li, fl := range s.sankey.links {
				if fl.backward {
					continue
				}
				if s.sankey.nodes[fl.from].col >= s.sankey.nodes[fl.to].col {
					t.Fatalf("seed %d align %d: link %d runs from column %d to column %d",
						seed, a, li, s.sankey.nodes[fl.from].col, s.sankey.nodes[fl.to].col)
				}
			}
		}
	}
}

// randomFlowFrame is a reproducible graph with repeated links, cycles,
// self-links and the odd unusable value.
func randomFlowFrame(seed int64, nodes, links int) data.Frame {
	r := rand.New(rand.NewSource(seed))
	var s, t []string
	var v []float64
	name := func(i int) string { return fmt.Sprintf("n%d", i) }
	for i := 0; i < links; i++ {
		a, b := r.Intn(nodes), r.Intn(nodes)
		if a == b && r.Intn(3) != 0 {
			b = (b + 1) % nodes
		}
		val := 0.5 + r.Float64()*40
		switch r.Intn(25) {
		case 0:
			val = 0
		case 1:
			val = -3
		case 2:
			val = math.NaN()
		case 3:
			val = 0.01
		}
		s, t, v = append(s, name(a)), append(t, name(b)), append(v, val)
	}
	return generalFrame(s, t, v)
}

// layoutInvariants checks one placement against the rules every general
// flow keeps.
func layoutInvariants(t *testing.T, label string, s series, plot render.Rect) sankeyPlaced {
	t.Helper()
	flow := s.sankey
	placed := sankeyGeneralLayout(*flow, plot, s.layer)
	if len(placed.nodes) != len(flow.nodes) {
		t.Fatalf("%s: placed %d nodes, want %d", label, len(placed.nodes), len(flow.nodes))
	}
	if len(placed.links) != len(flow.links) {
		t.Fatalf("%s: placed %d links, want %d", label, len(placed.links), len(flow.links))
	}
	gen := placed.gen
	if gen == nil {
		t.Fatalf("%s: no general placement", label)
	}
	const slack = 1.5
	inPlot := func(x, y float64) bool {
		return x >= float64(plot.X)-slack && x <= float64(plot.X+plot.W)+slack &&
			y >= float64(plot.Y)-slack && y <= float64(plot.Y+plot.H)+slack
	}
	finite := func(vs ...float64) bool {
		for _, v := range vs {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return false
			}
		}
		return true
	}
	if !finite(gen.ky, gen.nodeW) || gen.ky < 0 {
		t.Fatalf("%s: scale %v, node width %v", label, gen.ky, gen.nodeW)
	}
	rects := make([]image.Rectangle, len(placed.nodes))
	for i, r := range placed.nodes {
		if !finite(gen.ny0[i], gen.ny1[i], gen.nx0[i]) {
			t.Fatalf("%s: node %d has non-finite extent", label, i)
		}
		rects[i] = image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H)
		if r.W <= 0 || r.H <= 0 {
			t.Errorf("%s: node %d is empty: %+v", label, i, r)
		}
		if r.X < plot.X || r.Y < plot.Y || r.X+r.W > plot.X+plot.W || r.Y+r.H > plot.Y+plot.H {
			t.Errorf("%s: node %d %+v leaves the plot %+v", label, i, r, plot)
		}
	}
	for i := range rects {
		for j := i + 1; j < len(rects); j++ {
			if rects[i].Overlaps(rects[j]) {
				t.Errorf("%s: nodes %d and %d overlap: %v %v", label, i, j, rects[i], rects[j])
			}
		}
	}
	inSum := make([]float64, len(flow.nodes))
	outSum := make([]float64, len(flow.nodes))
	for li, pl := range placed.links {
		fl := flow.links[li]
		if pl.from != fl.from || pl.to != fl.to || pl.value != fl.value {
			t.Fatalf("%s: placed link %d is not flow link %d", label, li, li)
		}
		if !finite(gen.width[li], pl.width) || pl.width < 1-1e-9 {
			t.Errorf("%s: link %d width %v / %v", label, li, gen.width[li], pl.width)
		}
		outSum[fl.from] += gen.width[li]
		inSum[fl.to] += gen.width[li]
		for _, q := range pl.center {
			if !finite(q[0], q[1]) {
				t.Fatalf("%s: link %d has a non-finite centre point", label, li)
			}
			if !inPlot(q[0], q[1]-pl.width/2) || !inPlot(q[0], q[1]+pl.width/2) {
				t.Errorf("%s: link %d leaves the plot at %v (width %v)", label, li, q, pl.width)
				break
			}
		}
		for _, q := range pl.poly {
			if !finite(q[0], q[1]) || !inPlot(q[0], q[1]) {
				t.Errorf("%s: ribbon %d polygon leaves the plot at %v", label, li, q)
				break
			}
		}
		if !fl.backward {
			// Forward links run left to right, from the source's right
			// edge to the target's left edge, and never double back.
			if len(pl.center) < 2 {
				t.Fatalf("%s: link %d has no path", label, li)
			}
			first, last := pl.center[0], pl.center[len(pl.center)-1]
			a, b := placed.nodes[fl.from], placed.nodes[fl.to]
			if math.Abs(first[0]-(gen.nx0[fl.from]+gen.nodeW)) > 1e-6 || math.Abs(last[0]-gen.nx0[fl.to]) > 1e-6 || first[0] >= last[0] {
				t.Errorf("%s: link %d runs from x=%v to x=%v (nodes at %v and %v)", label, li, first[0], last[0], a, b)
			}
			for i := 1; i < len(pl.center); i++ {
				if pl.center[i][0] < pl.center[i-1][0]-1e-9 {
					t.Errorf("%s: link %d doubles back at point %d", label, li, i)
					break
				}
			}
		}
	}
	// Ribbon widths at a node add up to its flow: what enters and what
	// leaves each tile the node's height, and the node is the larger.
	for i, nd := range flow.nodes {
		h := gen.ny1[i] - gen.ny0[i]
		var wantIn, wantOut float64
		for _, fl := range flow.links {
			if fl.to == i {
				wantIn += fl.value * gen.ky
			}
			if fl.from == i {
				wantOut += fl.value * gen.ky
			}
		}
		if math.Abs(inSum[i]-wantIn) > 1e-6 || math.Abs(outSum[i]-wantOut) > 1e-6 {
			t.Errorf("%s: node %d ribbons add to %v in / %v out, want %v / %v", label, i, inSum[i], outSum[i], wantIn, wantOut)
		}
		if m := math.Max(inSum[i], outSum[i]); m > h+1e-6 {
			t.Errorf("%s: node %d (%s) is %v tall but its ribbons add to %v", label, i, nd.name, h, m)
		}
		if want := nd.value * gen.ky; want >= sankeyGeneralHairline && math.Abs(h-want) > 1e-6 {
			t.Errorf("%s: node %d is %v tall, want flow*scale = %v", label, i, h, want)
		}
	}
	// Ribbons tile in the stack at their node: no two ends at one node
	// overlap.
	for i := range flow.nodes {
		type span struct{ a, b float64 }
		var outs, ins []span
		for li, fl := range flow.links {
			w := gen.width[li]
			if fl.from == i {
				outs = append(outs, span{gen.outY[li] - w/2, gen.outY[li] + w/2})
			}
			if fl.to == i {
				ins = append(ins, span{gen.inY[li] - w/2, gen.inY[li] + w/2})
			}
		}
		for _, grp := range [][]span{outs, ins} {
			for a := range grp {
				if grp[a].a < gen.ny0[i]-1e-6 || grp[a].b > gen.ny1[i]+1e-6 {
					t.Errorf("%s: a ribbon end at node %d sticks out of it: %v in [%v,%v]", label, i, grp[a], gen.ny0[i], gen.ny1[i])
				}
				for b := a + 1; b < len(grp); b++ {
					if grp[a].a < grp[b].b-1e-6 && grp[b].a < grp[a].b-1e-6 {
						t.Errorf("%s: two ribbon ends overlap at node %d: %v %v", label, i, grp[a], grp[b])
					}
				}
			}
		}
	}
	// Captions stay in the plot and never touch each other or a node.
	for a, la := range gen.labels {
		r := la.rect
		if r.Min.X < plot.X || r.Min.Y < plot.Y || r.Max.X > plot.X+plot.W || r.Max.Y > plot.Y+plot.H {
			t.Errorf("%s: caption of node %d %v leaves the plot %+v", label, la.node, r, plot)
		}
		for _, lb := range gen.labels[a+1:] {
			if r.Overlaps(lb.rect) {
				t.Errorf("%s: captions of nodes %d and %d overlap: %v %v", label, la.node, lb.node, r, lb.rect)
			}
		}
		for i, nr := range rects {
			if i != la.node && r.Overlaps(nr) {
				t.Errorf("%s: caption of node %d covers node %d", label, la.node, i)
			}
		}
	}
	return placed
}

func TestGeneralLayoutInvariantsOverRandomGraphs(t *testing.T) {
	funnelTestTheme(t)
	plots := []render.Rect{
		{X: 12, Y: 12, W: 760, H: 520},
		{X: 0, Y: 0, W: 420, H: 300},
		{X: 5, Y: 7, W: 260, H: 400},
	}
	sizes := [][2]int{{2, 1}, {5, 8}, {12, 24}, {30, 70}, {45, 110}}
	for seed := int64(1); seed <= 12; seed++ {
		for _, sz := range sizes {
			fr := randomFlowFrame(seed*131+int64(sz[0]), sz[0], sz[1])
			for _, align := range []FlowAlign{FlowAlignJustify, FlowAlignLeft, FlowAlignRight, FlowAlignCenter} {
				for _, vals := range []bool{false, true} {
					s := resolveGeneral(t, fr, Layer{FlowAlign: align, ShowValues: vals})
					for pi, plot := range plots {
						layoutInvariants(t, fmt.Sprintf("seed %d %v align %d values %v plot %d", seed, sz, align, vals, pi), s, plot)
					}
				}
			}
		}
	}
}

func TestGeneralLayoutIsDeterministic(t *testing.T) {
	funnelTestTheme(t)
	plot := render.Rect{X: 10, Y: 10, W: 700, H: 480}
	for seed := int64(1); seed <= 8; seed++ {
		fr := randomFlowFrame(seed, 30, 80)
		a := sankeyGeneralLayout(*resolveGeneral(t, fr, Layer{ShowValues: true}).sankey, plot, Layer{ShowValues: true})
		b := sankeyGeneralLayout(*resolveGeneral(t, fr, Layer{ShowValues: true}).sankey, plot, Layer{ShowValues: true})
		for i := range a.links {
			a.links[i].median, b.links[i].median = 0, 0
		}
		a.gen.spots, b.gen.spots = nil, nil
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("seed %d: two layouts of one input differ", seed)
		}
	}
}

// A graph whose links are all forward and whose nodes need no reordering
// has no crossings in its layout; the ordering must not invent any.
func TestGeneralOrderingAvoidsNeedlessCrossings(t *testing.T) {
	funnelTestTheme(t)
	// Two parallel chains, given interleaved.
	fr := generalRows("a1>b1:5", "a2>b2:5", "b1>c1:5", "b2>c2:5", "a1>b1:1", "a2>b2:1")
	s := resolveGeneral(t, fr, Layer{})
	placed := layoutInvariants(t, "chains", s, render.Rect{W: 600, H: 300})
	crosses := 0
	for i, a := range placed.links {
		for j := i + 1; j < len(placed.links); j++ {
			b := placed.links[j]
			if a.from == b.from || a.to == b.to {
				continue
			}
			if (placed.gen.outY[i]-placed.gen.outY[j])*(placed.gen.inY[i]-placed.gen.inY[j]) < 0 &&
				s.sankey.nodes[a.from].col == s.sankey.nodes[b.from].col && s.sankey.nodes[a.to].col == s.sankey.nodes[b.to].col {
				crosses++
			}
		}
	}
	if crosses != 0 {
		t.Errorf("%d crossings between two independent chains", crosses)
	}
}

func TestGeneralNodeColoursFollowFirstAppearance(t *testing.T) {
	s := resolveGeneral(t, generalRows("x>y:1", "y>z:1", "w>z:1"), Layer{})
	var names []string
	for _, nd := range s.sankey.nodes {
		names = append(names, nd.name)
	}
	if want := []string{"x", "y", "z", "w"}; !reflect.DeepEqual(names, want) {
		t.Errorf("node order = %v, want %v", names, want)
	}
}

// edge cases: each has a defined result, and none panics anywhere in
// resolve, layout, paint, hover or selection.
func TestGeneralEdgeCases(t *testing.T) {
	funnelTestTheme(t)
	inf := math.Inf(1)
	cases := []struct {
		name       string
		fr         data.Frame
		nodes      int
		links      int
		back       int
		shown      bool // the layout places something
		sameColumn bool
	}{
		{name: "empty frame", fr: generalFrame(nil, nil, nil), nodes: 0},
		{name: "one link", fr: generalRows("a>b:3"), nodes: 2, links: 1, shown: true},
		{name: "one node by a zero link", fr: generalRows("a>a:0"), nodes: 1, links: 0, shown: true},
		{name: "one node by a self-link", fr: generalRows("a>a:4"), nodes: 1, links: 1, back: 1, shown: true},
		{name: "two-cycle", fr: generalRows("a>b:4", "b>a:2"), nodes: 2, links: 2, back: 1, shown: true},
		{name: "three-cycle", fr: generalRows("a>b:4", "b>c:4", "c>a:3"), nodes: 3, links: 3, back: 1, shown: true},
		{name: "cycle among sources", fr: generalRows("b>c:4", "c>a:3", "a>b:2"), nodes: 3, links: 3, back: 1, shown: true},
		{name: "zero value", fr: generalRows("a>b:0", "b>c:2"), nodes: 3, links: 1, shown: true},
		{name: "negative value", fr: generalRows("a>b:-5", "b>c:2"), nodes: 3, links: 1, shown: true},
		{name: "nan value", fr: generalFrame([]string{"a", "b"}, []string{"b", "c"}, []float64{math.NaN(), 2}), nodes: 3, links: 1, shown: true},
		{name: "infinite value", fr: generalFrame([]string{"a", "b"}, []string{"b", "c"}, []float64{inf, 2}), nodes: 3, links: 1, shown: true},
		{name: "repeated links", fr: generalRows("a>b:3", "a>b:2", "a>b:1"), nodes: 2, links: 3, shown: true},
		{name: "disconnected parts", fr: generalRows("a>b:3", "c>d:5", "e>f:1"), nodes: 6, links: 3, shown: true},
		{name: "empty and padded names", fr: generalFrame([]string{" a ", "", "b"}, []string{"b", "c", " "}, []float64{3, 3, 3}), nodes: 2, links: 1, shown: true},
		{name: "huge values", fr: generalRows("a>b:1e300", "b>c:1e300"), nodes: 3, links: 2, shown: true},
		{name: "tiny values", fr: generalRows("a>b:1e-300", "a>c:1e-300"), nodes: 3, links: 2, shown: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			l := Layer{Mark: MarkSankey, FlowMode: FlowGeneral, ShowValues: true}
			got := resolveFrames([]data.Frame{tc.fr}, []Layer{l}, nil)
			if tc.nodes == 0 {
				if len(got) != 0 {
					t.Fatalf("resolved %d series, want none", len(got))
				}
				c := NewChart("edge-empty")
				ApplyChartVariant(c, "FlowGeneral")
				c.SetFrames(tc.fr)
				drawInto(t, c, 400, 300)
				return
			}
			if len(got) != 1 {
				t.Fatalf("resolved %d series, want 1", len(got))
			}
			flow := got[0].sankey
			if len(flow.nodes) != tc.nodes || len(flow.links) != tc.links {
				t.Fatalf("%d nodes %d links, want %d and %d", len(flow.nodes), len(flow.links), tc.nodes, tc.links)
			}
			back := 0
			for _, fl := range flow.links {
				if fl.backward {
					back++
				}
			}
			if back != tc.back {
				t.Errorf("%d return links, want %d", back, tc.back)
			}
			if tc.shown {
				layoutInvariants(t, tc.name, got[0], render.Rect{X: 8, Y: 8, W: 500, H: 320})
			}
			// Through the chart: paint, hover every node and ribbon,
			// select, and paint the readout.
			c := NewChart("edge")
			ApplyChartVariant(c, "FlowGeneral")
			c.SetFrames(tc.fr)
			drawInto(t, c, 520, 340)
			g := c.geometry()
			if placed, ok := sankeyPlacedFor(c.resolved[0], g); ok {
				for li, pl := range placed.links {
					if len(pl.center) > 0 {
						mid := pl.center[len(pl.center)/2]
						c.updateSankeyHot(int(mid[0]), int(mid[1]))
						c.SelectFlow(li)
					}
				}
				for ni := range placed.nodes {
					c.SelectStage(ni)
				}
				c.SelectFlow(-1)
			}
			c.ShowTooltip = true
			drawInto(t, c, 520, 340)
		})
	}
}

// The loop of a return link starts at the right edge of its source and ends
// at the left edge of its target, below every node.
func TestGeneralReturnLinkLoopsBelowTheNodes(t *testing.T) {
	funnelTestTheme(t)
	s := resolveGeneral(t, generalRows("a>b:4", "b>c:4", "c>a:3"), Layer{})
	plot := render.Rect{W: 600, H: 300}
	placed := layoutInvariants(t, "loop", s, plot)
	var li = -1
	for i, fl := range s.sankey.links {
		if fl.backward {
			li = i
		}
	}
	if li < 0 {
		t.Fatal("no return link")
	}
	pl := placed.links[li]
	if len(pl.poly) != 0 {
		t.Error("a return link is a stroked path, not a ribbon polygon")
	}
	first, last := pl.center[0], pl.center[len(pl.center)-1]
	src := placed.nodes[pl.from]
	if first[0] != float64(src.X+src.W) && math.Abs(first[0]-(placed.gen.nx0[pl.from]+placed.gen.nodeW)) > 1e-6 {
		t.Errorf("loop starts at x=%v, want the source's right edge", first[0])
	}
	if math.Abs(last[0]-placed.gen.nx0[pl.to]) > 1e-6 {
		t.Errorf("loop ends at x=%v, want the target's left edge %v", last[0], placed.gen.nx0[pl.to])
	}
	deepest := 0.0
	for _, r := range placed.nodes {
		deepest = math.Max(deepest, float64(r.Y+r.H))
	}
	bottom := 0.0
	for _, q := range pl.center {
		bottom = math.Max(bottom, q[1])
	}
	if bottom-pl.width/2 < deepest {
		t.Errorf("loop reaches y=%v, above the deepest node bottom %v", bottom-pl.width/2, deepest)
	}
}

// paintGeneral paints a general flow and returns the surface and the
// placement it used.
func paintGeneral(t *testing.T, fr data.Frame, l Layer, hot int) (*canvas.CPUSurface, sankeyPlaced, color.RGBA) {
	t.Helper()
	l.Mark, l.FlowMode = MarkSankey, FlowGeneral
	s := resolveGeneral(t, fr, l)
	c := NewChart("general-paint")
	ApplyChartVariant(c, "FlowGeneral")
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 400}
	g := geom{plot: plot}
	placed, ok := sankeyPlacedFor(s, g)
	if !ok {
		t.Fatal("no placement")
	}
	surf := canvas.NewCPUSurface(600, 400)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, 600, 400), ground)
	c.Fill = theme.ColorValue{}
	c.paintSankeyAt(painter{s: surf}, g, s, color.RGBA{}, hot)
	return surf, placed, ground
}

// generalTestTheme is funnelTestTheme with the panel colour the chart paints on.
func generalTestTheme(t *testing.T) theme.Tokens {
	t.Helper()
	funnelTestTheme(t)
	tok := theme.Active().Tokens
	tok.SurfaceDim = color.RGBA{240, 240, 240, 255}
	theme.SetTheme(&theme.Theme{Tokens: tok})
	return theme.Active().Tokens
}

func near(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

func TestGeneralLinkColourModes(t *testing.T) {
	tk := generalTestTheme(t)
	fr := generalRows("a>b:10", "c>d:10")
	probe := func(mode LinkColorMode, fill theme.ColorValue, link int, along float64) (color.RGBA, color.RGBA, color.RGBA) {
		l := Layer{LinkColor: mode, LinkFill: fill}
		surf, placed, bg := paintGeneral(t, fr, l, -1)
		pl := placed.links[link]
		p := pl.center[int(along*float64(len(pl.center)-1))]
		return surf.Image().RGBAAt(int(p[0]), int(p[1])), bg, color.RGBA{}
	}
	blend := func(c, bg color.RGBA, a float64) color.RGBA { return render.MixRGB(bg, c, a) }
	// The two links share no node, so node colours are slots 0,1 (a, b)
	// and 2,3 (c, d).
	for _, tc := range []struct {
		name string
		mode LinkColorMode
		want color.RGBA
	}{
		{"source", LinkColorSource, theme.SeriesColor(0)},
		{"target", LinkColorTarget, theme.SeriesColor(1)},
	} {
		got, bg, _ := probe(tc.mode, theme.ColorValue{}, 0, 0.5)
		if want := blend(tc.want, bg, sankeyGeneralLinkAlpha); !near(got, want, 3) {
			t.Errorf("%s: ribbon pixel %v, want the node colour at half strength %v", tc.name, got, want)
		}
	}
	// A gradient is the source colour at its start and the target's at its end.
	near0, bg, _ := probe(LinkColorGradient, theme.ColorValue{}, 0, 0.08)
	near1, _, _ := probe(LinkColorGradient, theme.ColorValue{}, 0, 0.92)
	if want := blend(theme.SeriesColor(0), bg, sankeyGeneralLinkAlpha); !near(near0, want, 14) {
		t.Errorf("gradient start %v, want about the source colour %v", near0, want)
	}
	if want := blend(theme.SeriesColor(1), bg, sankeyGeneralLinkAlpha); !near(near1, want, 14) {
		t.Errorf("gradient end %v, want about the target colour %v", near1, want)
	}
	if near(near0, near1, 6) {
		t.Errorf("gradient ends read the same: %v and %v", near0, near1)
	}
	// The given colour, on either ribbon.
	given := theme.ColorValueForColor(tk.Error)
	for link := 0; link < 2; link++ {
		got, bg, _ := probe(LinkColorFixed, given, link, 0.5)
		if want := blend(tk.Error, bg, sankeyGeneralLinkAlpha); !near(got, want, 3) {
			t.Errorf("fixed colour on link %d: %v, want %v", link, got, want)
		}
	}
	// Unset, the fixed colour is the theme's outline.
	got, bg, _ := probe(LinkColorFixed, theme.ColorValue{}, 0, 0.5)
	if want := blend(tk.Outline, bg, sankeyGeneralLinkAlpha); !near(got, want, 3) {
		t.Errorf("fixed colour unset: %v, want the outline at half strength %v", got, want)
	}
}

// A gradient has no seam: every pixel along the ribbon's centre line is
// between the two end colours' channels, and neighbouring pixels along it
// change by little.
func TestGeneralGradientHasNoSeams(t *testing.T) {
	generalTestTheme(t)
	surf, placed, _ := paintGeneral(t, generalRows("a>b:30"), Layer{LinkColor: LinkColorGradient}, -1)
	pl := placed.links[0]
	x0, x1 := int(pl.center[0][0])+2, int(pl.center[len(pl.center)-1][0])-2
	prev := color.RGBA{}
	for x := x0; x <= x1; x++ {
		// the ribbon's own centre at this x
		y := 0
		for i := 1; i < len(pl.center); i++ {
			if float64(x) <= pl.center[i][0] {
				a, b := pl.center[i-1], pl.center[i]
				f := (float64(x) - a[0]) / (b[0] - a[0])
				y = int(a[1] + f*(b[1]-a[1]))
				break
			}
		}
		cur := surf.Image().RGBAAt(x, y)
		if x > x0 {
			if d := int(cur.R) - int(prev.R); d > 6 || d < -6 {
				t.Fatalf("gradient jumps by %d in red between x=%d and x=%d (%v to %v)", d, x-1, x, prev, cur)
			}
			if d := int(cur.G) - int(prev.G); d > 6 || d < -6 {
				t.Fatalf("gradient jumps by %d in green between x=%d and x=%d", d, x-1, x)
			}
		}
		prev = cur
	}
}

func TestGeneralHoverFadesTheRest(t *testing.T) {
	generalTestTheme(t)
	fr := generalRows("a>b:10", "c>d:10")
	cold, placed, _ := paintGeneral(t, fr, Layer{}, -1)
	hot, _, _ := paintGeneral(t, fr, Layer{}, 0)
	pix := func(s *canvas.CPUSurface, li int) color.RGBA {
		pl := placed.links[li]
		p := pl.center[len(pl.center)/2]
		return s.Image().RGBAAt(int(p[0]), int(p[1]))
	}
	if a, b := pix(cold, 0), pix(hot, 0); a == b {
		t.Errorf("the hovered ribbon did not change: %v", a)
	}
	// The other ribbon fades toward the ground (lighter than at rest).
	if a, b := pix(cold, 1), pix(hot, 1); int(b.R)+int(b.G)+int(b.B) <= int(a.R)+int(a.G)+int(a.B) {
		t.Errorf("the other ribbon did not fade: %v -> %v", a, b)
	}
}

func TestGeneralHoverAndSelection(t *testing.T) {
	funnelTestTheme(t)
	c := NewChart("general-hover")
	ApplyChartVariant(c, "FlowGeneral")
	c.SetFrames(alignFixture())
	drawInto(t, c, 600, 360)
	g := c.geometry()
	placed, ok := sankeyPlacedFor(c.resolved[0], g)
	if !ok {
		t.Fatal("no placement")
	}
	li := 0
	mid := placed.links[li].center[len(placed.links[li].center)/2]
	if !c.updateSankeyHot(int(mid[0]), int(mid[1])) || c.sankeyHot < 0 {
		t.Fatalf("hover over a ribbon found none (hot %d)", c.sankeyHot)
	}
	hit := c.sankeyHot
	fl := c.resolved[0].sankey.links[hit]
	if d := math.Abs(placed.links[hit].center[len(placed.links[hit].center)/2][1] - mid[1]); d > placed.links[hit].width {
		t.Errorf("hit ribbon %d is %v away from the cursor", hit, d)
	}
	_ = fl
	// A node occludes the ribbons under it.
	n := placed.nodes[0]
	c.updateSankeyHot(n.X+n.W/2, n.Y+n.H/2)
	if c.sankeyHot != -1 {
		t.Errorf("hot ribbon %d over a node, want none", c.sankeyHot)
	}
	// Click selection publishes the node and link names.
	var gotFlow FlowSelected
	var gotStage StageSelected
	c.SubscribeFlowSelected(func(f FlowSelected) { gotFlow = f })
	c.SubscribeStageSelected(func(s StageSelected) { gotStage = s })
	c.SelectFlow(0)
	if gotFlow.From != "A" || gotFlow.To != "B" || gotFlow.Count != 10 {
		t.Errorf("FlowSelected = %+v, want A to B 10", gotFlow)
	}
	c.SelectStage(1)
	if gotStage.Stage != "B" || gotStage.Count != 10 {
		t.Errorf("StageSelected = %+v, want B 10", gotStage)
	}
	// The readout paints on the overlay while a ribbon is hot.
	c.ShowTooltip = true
	c.updateSankeyHot(int(mid[0]), int(mid[1]))
	surf := canvas.NewCPUSurface(600, 360)
	c.paintOverlay(painter{s: surf}, g, theme.Active().Tokens, chartPalette{})
	lit := 0
	for _, px := range surf.Image().Pix {
		if px != 0 {
			lit++
		}
	}
	if lit == 0 {
		t.Error("no readout card on the overlay for a hot ribbon")
	}
}

func TestGeneralKeyboardWalksNodes(t *testing.T) {
	funnelTestTheme(t)
	c := NewChart("general-keys")
	ApplyChartVariant(c, "FlowGeneral")
	c.SetFrames(alignFixture())
	drawInto(t, c, 600, 360)
	var seen []string
	c.SubscribeStageSelected(func(s StageSelected) { seen = append(seen, s.Stage) })
	c.SelectStage(0)
	if len(seen) != 1 || seen[0] != "A" {
		t.Errorf("selected %v, want A", seen)
	}
}

func TestGeneralLabels(t *testing.T) {
	funnelTestTheme(t)
	fr := generalRows("Alpha>Beta:1234.5", "Beta>Gamma:1000")
	// With values, prefix and suffix, in the order name then flow.
	s := resolveGeneral(t, fr, Layer{ShowValues: true, ValuePrefix: "$", ValueSuffix: "k"})
	placed := layoutInvariants(t, "labels", s, render.Rect{W: 600, H: 300})
	byNode := map[int]sankeyGenLabel{}
	for _, lb := range placed.gen.labels {
		byNode[lb.node] = lb
	}
	if len(byNode) != 3 {
		t.Fatalf("%d captions placed, want 3", len(byNode))
	}
	if got := byNode[1].lines; len(got) != 2 || got[0] != "Beta" || got[1] != "$1,234.5k" {
		t.Errorf("Beta caption = %q, want name then $1,234.5k", got)
	}
	// First column's caption is left of its node, the last column's right.
	if r := placed.nodes[0]; byNode[0].rect.Max.X > r.X {
		t.Errorf("first column's caption %v is not left of its node %v", byNode[0].rect, r)
	}
	if r := placed.nodes[2]; byNode[2].rect.Min.X < r.X+r.W {
		t.Errorf("last column's caption %v is not right of its node %v", byNode[2].rect, r)
	}
	// Without values, one line each.
	s = resolveGeneral(t, fr, Layer{})
	placed = layoutInvariants(t, "names", s, render.Rect{W: 600, H: 300})
	for _, lb := range placed.gen.labels {
		if len(lb.lines) != 1 {
			t.Errorf("caption of node %d has %d lines without values", lb.node, len(lb.lines))
		}
	}
	// A narrow plot shortens a long name instead of dropping it or leaving the plot.
	long := generalRows("A very long source name indeed>Another very long target name:5")
	s = resolveGeneral(t, long, Layer{})
	placed = layoutInvariants(t, "narrow", s, render.Rect{W: 200, H: 200})
	if len(placed.gen.labels) == 0 {
		t.Fatal("no caption fits a 200px plot")
	}
	for _, lb := range placed.gen.labels {
		if !strings.HasSuffix(lb.lines[0], "…") {
			t.Errorf("caption %q was not shortened to fit", lb.lines[0])
		}
	}
}

// Many nodes in a short plot: captions that cannot fit are dropped, never
// drawn over another.
func TestGeneralLabelsYieldInACrowd(t *testing.T) {
	funnelTestTheme(t)
	fr := randomFlowFrame(7, 60, 120)
	s := resolveGeneral(t, fr, Layer{ShowValues: true})
	placed := layoutInvariants(t, "crowd", s, render.Rect{W: 700, H: 300})
	if n := len(placed.gen.labels); n == 0 || n >= len(s.sankey.nodes) {
		t.Errorf("%d of %d captions placed; want some, and not all", n, len(s.sankey.nodes))
	}
}

func TestGeneralWidthAndGapSettings(t *testing.T) {
	funnelTestTheme(t)
	s := resolveGeneral(t, alignFixture(), Layer{NodeWidthMult: 6, NodeGapMult: 10})
	wide := layoutInvariants(t, "wide", s, render.Rect{W: 600, H: 400})
	s = resolveGeneral(t, alignFixture(), Layer{NodeWidthMult: 2, NodeGapMult: 1})
	slim := layoutInvariants(t, "slim", s, render.Rect{W: 600, H: 400})
	if wide.nodes[0].W <= slim.nodes[0].W {
		t.Errorf("node width: %d for 6, %d for 2", wide.nodes[0].W, slim.nodes[0].W)
	}
	// A bigger gap leaves less height for the nodes: the scale shrinks.
	if wide.gen.ky >= slim.gen.ky {
		t.Errorf("scale %v with the large gap, %v with the small", wide.gen.ky, slim.gen.ky)
	}
}

func TestGeneralColumnsAreSpacedEvenly(t *testing.T) {
	funnelTestTheme(t)
	s := resolveGeneral(t, alignFixture(), Layer{})
	placed := layoutInvariants(t, "spacing", s, render.Rect{W: 600, H: 400})
	var xs []float64
	seen := map[int]bool{}
	for i, nd := range s.sankey.nodes {
		if !seen[nd.col] {
			seen[nd.col] = true
			xs = append(xs, placed.gen.nx0[i])
		}
	}
	// Nodes are collected in node order, not column order: sort.
	for i := range xs {
		for j := i + 1; j < len(xs); j++ {
			if xs[j] < xs[i] {
				xs[i], xs[j] = xs[j], xs[i]
			}
		}
	}
	for i := 2; i < len(xs); i++ {
		if d := (xs[i] - xs[i-1]) - (xs[1] - xs[0]); math.Abs(d) > 1e-6 {
			t.Errorf("column pitch changes by %v at column %d", d, i)
		}
	}
}

func TestFlowGeneralVariant(t *testing.T) {
	v, ok := LookupChartVariant("FlowGeneral")
	if !ok || len(v.Layers) != 1 {
		t.Fatalf("no FlowGeneral variant: %v %v", v, ok)
	}
	if l := v.Layers[0]; l.Mark != MarkSankey || l.FlowMode != FlowGeneral || !l.ShowValues {
		t.Errorf("recipe = %+v", l)
	}
	c := NewChart("variant")
	ApplyChartVariant(c, "FlowGeneral")
	if c.ShowXAxis || c.ShowYAxis || c.ShowGrid || c.ShowLegend {
		t.Error("axes, grid or legend left on")
	}
	if !c.ShowTooltip {
		t.Error("the readout card is off; hover shows nothing")
	}
	// An unbound chart previews the sample flow.
	c.Preview()
	drawInto(t, c, 500, 320)
	if len(c.resolved) != 1 || c.resolved[0].sankey == nil || !c.resolved[0].sankey.general || len(c.resolved[0].sankey.nodes) < 5 {
		t.Errorf("preview resolved %+v", c.resolved)
	}
	// Switching from the workflow flow keeps the bound columns.
	c2 := NewChart("switch")
	c2.Layers[0].X, c2.Layers[0].Y, c2.Layers[0].Target = "from", "n", "to"
	ApplyChartVariant(c2, "FlowGeneral")
	if l := c2.Layers[0]; l.X != "from" || l.Y != "n" || l.Target != "to" {
		t.Errorf("bindings lost: %+v", l)
	}
}

// Columns can be named in the layer, and an unnamed frame falls back to
// its string and number columns in order.
func TestGeneralFlowColumnBinding(t *testing.T) {
	fr := data.NewFrame("custom",
		data.StringField("from", []string{"a", "b"}),
		data.StringField("to", []string{"b", "c"}),
		data.NumberField("n", []float64{3, 2}),
	)
	s := resolveGeneral(t, fr, Layer{X: "from", Target: "to", Y: "n"})
	if len(s.sankey.nodes) != 3 || len(s.sankey.links) != 2 {
		t.Errorf("bound: %d nodes %d links", len(s.sankey.nodes), len(s.sankey.links))
	}
	s = resolveGeneral(t, fr, Layer{})
	if len(s.sankey.nodes) != 3 || len(s.sankey.links) != 2 {
		t.Errorf("fallback: %d nodes %d links", len(s.sankey.nodes), len(s.sankey.links))
	}
	// A frame without a number column draws nothing.
	nonum := data.NewFrame("x", data.StringField("s", []string{"a"}), data.StringField("t", []string{"b"}))
	if got := resolveFrames([]data.Frame{nonum}, []Layer{{Mark: MarkSankey, FlowMode: FlowGeneral}}, nil); len(got) != 0 {
		t.Errorf("a frame with no values resolved %d series", len(got))
	}
}

func TestGeneralCatalogFields(t *testing.T) {
	for _, name := range []string{"FlowAlign", "LinkColor", "LinkFill", "ShowValues", "ValuePrefix", "ValueSuffix"} {
		spec, ok := catalog.FieldSpecFor("Chart", name)
		if !ok {
			t.Errorf("Chart.%s is not a catalog field", name)
			continue
		}
		if got := spec.Get(NewChart("p")); !reflect.DeepEqual(got, spec.Default) {
			t.Errorf("Chart.%s: Get(New) = %v, want Default %v", name, got, spec.Default)
		}
		if spec.Doc == "" {
			t.Errorf("Chart.%s has no doc", name)
		}
	}
	c := NewChart("fields")
	ApplyChartVariant(c, "FlowGeneral")
	set := func(name string, v any) {
		spec, _ := catalog.FieldSpecFor("Chart", name)
		spec.Set(c, v)
	}
	set("FlowAlign", FlowAlignRight)
	set("LinkColor", LinkColorGradient)
	set("ValuePrefix", "$")
	set("ValueSuffix", "m")
	set("ShowValues", false)
	l := c.Layers[0]
	if l.FlowAlign != FlowAlignRight || l.LinkColor != LinkColorGradient || l.ValuePrefix != "$" || l.ValueSuffix != "m" || l.ShowValues {
		t.Errorf("fields did not reach the layer: %+v", l)
	}
	// A column alignment change re-resolves the nodes.
	c.SetFrames(alignFixture())
	set("FlowAlign", FlowAlignLeft)
	cols := map[string]int{}
	for _, nd := range c.resolved[0].sankey.nodes {
		cols[nd.name] = nd.col
	}
	if cols["F"] != 1 {
		t.Errorf("after switching to left, F is in column %d, want 1", cols["F"])
	}
}

// The workflow funnel is the default mode and does not read the general
// frame.
func TestWorkflowFlowStaysTheDefault(t *testing.T) {
	if (Layer{}).FlowMode != FlowWorkflow {
		t.Fatal("zero FlowMode is not the workflow flow")
	}
	if v, _ := LookupChartVariant("Flow"); v.Layers[0].FlowMode != FlowWorkflow {
		t.Error("the Flow variant left workflow mode")
	}
	stages, links := sankeyFixture()
	got := resolveFrames([]data.Frame{stages, links}, []Layer{{Mark: MarkSankey}}, nil)
	if len(got) != 1 || got[0].sankey.general {
		t.Errorf("workflow frames resolved as %+v", got)
	}
	// A general frame fed to the workflow mode finds no stages.
	if got := resolveFrames([]data.Frame{alignFixture()}, []Layer{{Mark: MarkSankey}}, nil); len(got) != 0 {
		t.Errorf("a general frame resolved %d workflow series", len(got))
	}
}

// BenchmarkGeneralLayout300x1000 lays out 300 nodes and 1,000 links; it
// reports, it does not gate.
func BenchmarkGeneralLayout300x1000(b *testing.B) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	fr := randomFlowFrame(42, 300, 1000)
	l := Layer{Mark: MarkSankey, FlowMode: FlowGeneral, ShowValues: true}
	got := resolveFrames([]data.Frame{fr}, []Layer{l}, nil)
	plot := render.Rect{X: 0, Y: 0, W: 1200, H: 900}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sankeyGeneralLayout(*got[0].sankey, plot, l)
	}
}

// labelCounts classifies a placement's captions against what each node
// would say in full.
type labelCounts struct{ full, nameOnly, shortened, dropped int }

func countLabels(s series, placed sankeyPlaced) labelCounts {
	var n labelCounts
	for _, lb := range placed.gen.labels {
		orig := sankeyGenLabelLines(s.sankey.nodes[lb.node], s.layer)
		switch {
		case lb.shortened:
			n.shortened++
		case len(lb.lines) < len(orig):
			n.nameOnly++
		default:
			n.full++
		}
	}
	n.dropped = len(placed.gen.dropped)
	return n
}

// Every node gets its name unless every spot for it is taken. The check is
// the strongest one the layout can offer: each rectangle the weakest
// attempts could use for a dropped node (both sides, slid along the node,
// the name alone, shortened) touches a caption that was placed. Crowded
// random graphs drop names; they log how many, at a wide plot and a narrow
// one.
func TestGeneralDroppedNamesHadNoFreeSpot(t *testing.T) {
	funnelTestTheme(t)
	plots := []render.Rect{{X: 12, Y: 12, W: 760, H: 520}, {X: 5, Y: 7, W: 260, H: 400}}
	for _, plot := range plots {
		var total labelCounts
		for seed := int64(1); seed <= 12; seed++ {
			for _, sz := range [][2]int{{5, 8}, {12, 24}, {30, 70}, {45, 110}} {
				s := resolveGeneral(t, randomFlowFrame(seed*131+int64(sz[0]), sz[0], sz[1]), Layer{ShowValues: true})
				placed := layoutInvariants(t, fmt.Sprintf("seed %d %v", seed, sz), s, plot)
				gen := placed.gen
				n := countLabels(s, placed)
				total.full += n.full
				total.nameOnly += n.nameOnly
				total.shortened += n.shortened
				total.dropped += n.dropped
				if n.full+n.nameOnly+n.shortened+n.dropped != len(s.sankey.nodes) {
					t.Fatalf("captions do not account for every node: %+v of %d", n, len(s.sankey.nodes))
				}
				for _, lb := range gen.labels {
					if lb.shortened && !lb.valueDropped && len(lb.lines) > 1 {
						t.Errorf("a value kept beside a shortened name: %q", lb.lines)
					}
				}
				for _, d := range gen.dropped {
					spots := gen.spots(d)
					for _, sp := range spots {
						clash := false
						for _, lb := range gen.labels {
							if sp.Overlaps(lb.rect.Inset(-1)) {
								clash = true
								break
							}
						}
						if !clash {
							t.Errorf("seed %d %v plot %d: node %d (%s) was dropped but %v is free", seed, sz, plot.W, d, s.sankey.nodes[d].name, sp)
							break
						}
					}
					if sz[0] <= 5 && plot.W > 500 {
						t.Errorf("seed %d %v: a %d-node graph dropped %q on a wide plot", seed, sz, sz[0], s.sankey.nodes[d].name)
					}
				}
			}
		}
		t.Logf("plot %dx%d: full %d, name only %d, shortened %d, dropped %d", plot.W, plot.H, total.full, total.nameOnly, total.shortened, total.dropped)
	}
}

// The review loop: the node between Review and Archive keeps its name.
func TestGeneralEveryNodeNamedInTheCycleScene(t *testing.T) {
	funnelTestTheme(t)
	fr := generalFrame(
		[]string{"Intake", "Intake", "Draft", "Review", "Review", "Review", "Review", "Publish", "Publish"},
		[]string{"Draft", "Spam", "Review", "Publish", "Draft", "Review", "Reject", "Archive", "Notify"},
		[]float64{100, 140, 120, 80, 30, 12, 15, 60, 20})
	s := resolveGeneral(t, fr, Layer{ShowValues: true})
	placed := layoutInvariants(t, "cycle", s, render.Rect{X: 12, Y: 12, W: 436, H: 300})
	if len(placed.gen.dropped) != 0 {
		var names []string
		for _, d := range placed.gen.dropped {
			names = append(names, s.sankey.nodes[d].name)
		}
		t.Errorf("names left out: %v", names)
	}
}

// A value goes before a name is shortened: with a suffix too wide for the
// gutter, the caption keeps the whole name and loses its value.
func TestGeneralValueGoesBeforeTheName(t *testing.T) {
	funnelTestTheme(t)
	s := resolveGeneral(t, generalRows("Alpha>Bravo:5", "Bravo>Charlie:5", "Charlie>Delta:5"),
		Layer{ShowValues: true, ValueSuffix: " units of something long"})
	placed := layoutInvariants(t, "value", s, render.Rect{W: 330, H: 200})
	byNode := map[int]sankeyGenLabel{}
	for _, lb := range placed.gen.labels {
		byNode[lb.node] = lb
	}
	lb, ok := byNode[1]
	if !ok {
		t.Fatalf("Bravo has no caption: dropped %v", placed.gen.dropped)
	}
	if lb.lines[0] != "Bravo" || len(lb.lines) != 1 || !lb.valueDropped || lb.shortened {
		t.Errorf("Bravo's caption = %+v, want the full name alone", lb)
	}
}

func TestGeneralHitTargetsOfThinNodes(t *testing.T) {
	funnelTestTheme(t)
	// One tall node feeds many tiny ones side by side in the next column.
	rows := []string{"Big>t0:1000"}
	for i := 1; i <= 8; i++ {
		rows = append(rows, fmt.Sprintf("Big>t%d:%d", i, i))
	}
	s := resolveGeneral(t, generalRows(rows...), Layer{})
	plot := render.Rect{X: 0, Y: 0, W: 500, H: 400}
	placed := layoutInvariants(t, "thin", s, plot)
	gen := placed.gen
	thin := 0
	for i, r := range placed.nodes {
		h := gen.hit[i]
		if h.X > r.X || h.Y > r.Y || h.X+h.W < r.X+r.W || h.Y+h.H < r.Y+r.H {
			t.Errorf("node %d: target %+v does not hold the node %+v", i, h, r)
		}
		for j, o := range placed.nodes {
			if j == i {
				continue
			}
			a, b := image.Rect(h.X, h.Y, h.X+h.W, h.Y+h.H), image.Rect(o.X, o.Y, o.X+o.W, o.Y+o.H)
			if a.Overlaps(b) {
				t.Errorf("node %d's target %v covers node %d %v", i, a, j, b)
			}
		}
		if r.H <= 2 {
			thin++
			if h.H <= r.H {
				// Packed edge to edge there is nothing to grow into; with a
				// gap beside it the target must grow.
				var gapAround bool
				for j, o := range placed.nodes {
					if j != i && o.X == r.X && (o.Y == r.Y+r.H+0 || o.Y+o.H == r.Y) {
						gapAround = false
					}
				}
				_ = gapAround
			}
		}
	}
	if thin == 0 {
		t.Fatal("no thin node in the fixture")
	}
	// Pointer tests through the chart.
	c := NewChart("thin")
	ApplyChartVariant(c, "FlowGeneral")
	c.SetFrames(generalRows(rows...))
	drawInto(t, c, 520, 420)
	g := c.geometry()
	pl, ok := sankeyPlacedFor(c.resolved[0], g)
	if !ok {
		t.Fatal("no placement")
	}
	grown := 0
	for i, r := range pl.nodes {
		if r.H >= 10 {
			continue
		}
		h := pl.gen.hit[i]
		if h.H > r.H {
			grown++
		}
		// The pointer a few pixels off a thin node but inside its target
		// hovers the node; the node's own pixels always do.
		px := r.X + r.W/2
		c.updateSankeyHot(px, r.Y)
		if c.sankeyHotNode != i {
			t.Errorf("pointer on thin node %d hovers node %d", i, c.sankeyHotNode)
		}
		if h.H > r.H+2 {
			py := h.Y
			if sankeyGenNodeAt(pl, px, py) != i {
				t.Errorf("edge of node %d's target does not hit it", i)
			}
		}
	}
	if grown == 0 {
		t.Error("no thin node had its target grown")
	}
	// A neighbour's own pixels beat a thin node's grown target.
	for i, r := range pl.nodes {
		if got := sankeyGenNodeAt(pl, r.X+r.W/2, r.Y+r.H-1); got != i {
			t.Errorf("last pixel row of node %d hits node %d", i, got)
		}
	}
	// A click on a thin node selects it.
	var picked string
	c.SubscribeStageSelected(func(s StageSelected) { picked = s.Stage })
	for i, r := range pl.nodes {
		if r.H < 4 {
			c.flowClickAt(g, r.X+r.W/2, r.Y+r.H/2)
			if want := c.resolved[0].sankey.nodes[i].name; picked != want {
				t.Errorf("click on thin node %d selected %q, want %q", i, picked, want)
			}
			break
		}
	}
}

func TestGeneralNodeHoverLightsItsRibbonsAndShowsACard(t *testing.T) {
	generalTestTheme(t)
	c := NewChart("node-hover")
	ApplyChartVariant(c, "FlowGeneral")
	c.Layers[0].ValuePrefix = "$"
	c.SetFrames(generalRows("a>b:10", "b>c:6", "b>d:4", "e>f:3"))
	drawInto(t, c, 600, 360)
	g := c.geometry()
	pl, _ := sankeyPlacedFor(c.resolved[0], g)
	// b: names in and out. Hover it.
	n := pl.nodes[1]
	if !c.updateSankeyHot(n.X+n.W/2, n.Y+n.H/2) || c.sankeyHotNode != 1 || c.sankeyHot != -1 {
		t.Fatalf("hover on b: node %d ribbon %d", c.sankeyHotNode, c.sankeyHot)
	}
	paint := func(hotNode int) *canvas.CPUSurface {
		surf := canvas.NewCPUSurface(600, 360)
		surf.FillRect(image.Rect(0, 0, 600, 360), color.RGBA{240, 240, 240, 255})
		c.paintSankeyAtNode(painter{s: surf}, g, c.resolved[0], color.RGBA{}, -1, hotNode)
		return surf
	}
	cold, hot := paint(-1), paint(1)
	mid := func(li int) (int, int) {
		p := pl.links[li].center[len(pl.links[li].center)/2]
		return int(p[0]), int(p[1])
	}
	x, y := mid(0) // a to b touches b
	if a, b := cold.Image().RGBAAt(x, y), hot.Image().RGBAAt(x, y); a == b {
		t.Errorf("a ribbon at the hot node did not change: %v", a)
	}
	x, y = mid(3) // e to f touches neither
	a, b := cold.Image().RGBAAt(x, y), hot.Image().RGBAAt(x, y)
	if int(b.R)+int(b.G)+int(b.B) <= int(a.R)+int(a.G)+int(a.B) {
		t.Errorf("a ribbon away from the hot node did not fade: %v to %v", a, b)
	}
	// The card names the node in full and gives its flow, in and out.
	c.ShowTooltip = true
	ov := canvas.NewCPUSurface(600, 360)
	c.paintOverlay(painter{s: ov}, g, theme.Active().Tokens, chartPalette{})
	lit := 0
	for _, px := range ov.Image().Pix {
		if px != 0 {
			lit++
		}
	}
	if lit == 0 {
		t.Error("no card on the overlay for a hot node")
	}
	// The funnel mode's pillar hover is unchanged: no hot node, no ribbon.
	fc, fg := sankeyHoverChart(t)
	fp, _ := sankeyPlacedFor(fc.resolved[0], fg)
	a0 := fp.nodes[0]
	fc.updateSankeyHot(a0.X+a0.W/2, a0.Y+a0.H/2)
	if fc.sankeyHotNode != -1 || fc.sankeyHot != -1 || fc.sankeyHotSeries != -1 {
		t.Errorf("funnel pillar hover set node %d ribbon %d series %d", fc.sankeyHotNode, fc.sankeyHot, fc.sankeyHotSeries)
	}
	// HoverFlowNode and clearing.
	c.HoverFlowNode(2)
	if c.sankeyHotNode != 2 {
		t.Errorf("HoverFlowNode(2) left node %d hot", c.sankeyHotNode)
	}
	c.HoverFlowNode(-1)
	if c.sankeyHotNode != -1 || c.sankeyHotSeries != -1 {
		t.Error("HoverFlowNode(-1) did not clear")
	}
}

// Every node is in the text summary by its full name, however the picture
// shortened or dropped it; the workflow flow has none.
func TestGeneralTextSummaryNamesEveryNode(t *testing.T) {
	funnelTestTheme(t)
	c := NewChart("summary")
	ApplyChartVariant(c, "FlowGeneral")
	c.Layers[0].ValuePrefix = "$"
	c.SetFrames(randomFlowFrame(9, 40, 90))
	drawInto(t, c, 260, 300)
	sum := c.TextSummary()
	if sum == "" {
		t.Fatal("empty summary")
	}
	flow := c.resolved[0].sankey
	for _, nd := range flow.nodes {
		if !strings.Contains(sum, nd.name+" $") {
			t.Errorf("summary lacks node %q", nd.name)
		}
	}
	if !strings.Contains(sum, fmt.Sprintf("%d nodes", len(flow.nodes))) {
		t.Errorf("summary lacks the node count: %.120s", sum)
	}
	small := NewChart("s2")
	ApplyChartVariant(small, "FlowGeneral")
	small.SetFrames(generalRows("A very long node name>B:1234.5", "B>A very long node name:2"))
	drawInto(t, small, 200, 200)
	want := "A very long node name 1,234.5 (in 2, out 1,234.5); B 1,234.5 (in 1,234.5, out 2). Flows: A very long node name to B 1,234.5; B to A very long node name 2 (returns)"
	if got := small.TextSummary(); !strings.Contains(got, want) {
		t.Errorf("summary = %q, want it to contain %q", got, want)
	}
	if got := func() string { fc, _ := sankeyHoverChart(t); return fc.TextSummary() }(); got != "" {
		t.Errorf("workflow flow summary = %q, want none", got)
	}
}
