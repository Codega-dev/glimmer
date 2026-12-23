package view

import (
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// blockCorpus is every block diagram of both corpora, by name.
func blockCorpus(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{"mermaid-12.4.1/block", "block-odd"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", filepath.FromSlash(dir), "*.mmd"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if d := mermaid.Parse(string(b)); d.Kind == diagram.KindBlock {
				out[dir+"/"+filepath.Base(f)] = string(b)
			}
		}
	}
	if len(out) < 250 {
		t.Fatalf("only %d block diagrams in the corpora", len(out))
	}
	return out
}

func blockNames(corpus map[string]string) []string {
	names := make([]string, 0, len(corpus))
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// blockAudit builds src, settles it at width 800 and audits its labels.
func blockAudit(t *testing.T, src string) (hits, labels int) {
	t.Helper()
	f := figureOf(t, mermaid.Parse(src), nil)
	settle(f, 800)
	a := f.graph.AuditRoutes()
	if a.LabelsOnLabels > 0 {
		t.Errorf("%d labels on another label (%+v)", a.LabelsOnLabels, a)
	}
	if a.RoutesOnGroupTitles > 0 {
		t.Errorf("%d lines through a group title (%+v)", a.RoutesOnGroupTitles, a)
	}
	return a.LabelsOnEdges + a.LabelsOnLabels + a.LabelsOnNodes, a.Labels
}

// blockLabelFallbacks are the block diagrams where a label still meets a line or
// a node, with how many labels do. Every other diagram has none.
var blockLabelFallbacks = map[string]int{}

// TestBlockLabels_ClearOfLinesAndLabels: across the block diagrams of both
// corpora, no label meets another label, a foreign line or a block, except in the
// diagrams blockLabelFallbacks lists, which may not get worse; and no line runs
// through the title of a nested block.
func TestBlockLabels_ClearOfLinesAndLabels(t *testing.T) {
	corpus := blockCorpus(t)
	labels, hitFiles, hits := 0, 0, 0
	for _, n := range blockNames(corpus) {
		got, l := blockAudit(t, corpus[n])
		labels += l
		if got > 0 {
			hitFiles++
			hits += got
		}
		if allowed := blockLabelFallbacks[n]; got > allowed {
			t.Errorf("%s: %d labels on lines, labels or blocks, %d allowed", n, got, allowed)
		}
	}
	t.Logf("%d labels in %d diagrams; %d diagrams with %d labels on a line or block", labels, len(corpus), hitFiles, hits)
}

// Every block diagram of both corpora builds and draws, in both themes, wide and
// narrow, without a panic; the figure never measures wider than the room (down to
// the zoom it pans below), has the blocks the model draws, and draws something.
// Under -short it runs the light theme at the first width only, so every diagram
// is still built, measured, drawn and summary-checked.
func TestBlockView_Corpora(t *testing.T) {
	corpus := blockCorpus(t)
	drawn := 0
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = []*theme.Theme{lightTheme()}
	}
	for _, th := range themes {
		useTheme(t, th)
		for _, name := range blockNames(corpus) {
			d := mermaid.Parse(corpus[name])
			if !Draws(d.Kind) {
				t.Fatalf("%s: a block diagram is not drawn", name)
			}
			shown := 0
			for _, n := range d.Graph.Nodes {
				if n.Block == nil || !n.Block.Space {
					shown++
				}
			}
			shown += len(d.Graph.Groups)
			f := figureOf(t, d, nil)
			for _, maxW := range shortWidths([]int{1200, 240}) {
				sz, ink := settle(f, maxW)
				if sz.W < 0 || sz.H < 0 || sz.W > maxW {
					t.Errorf("%s at %d: measured %+v", name, maxW, sz)
					continue
				}
				if f.TextSummary() != Summary(d) {
					t.Errorf("%s: summary %q", name, f.TextSummary())
				}
				// One graph node per block drawn; a nested block with blocks in it is a
				// group, and counts as one.
				if got := len(f.graph.Nodes()); got != shown {
					t.Errorf("%s: %d graph nodes for %d blocks", name, got, shown)
				}
				if shown > 0 {
					drawn++
					if !ink {
						t.Errorf("%s at %d: nothing drawn", name, maxW)
					}
				}
			}
		}
	}
	if least := 400; (testing.Short() && drawn < least/2) || (!testing.Short() && drawn < least) {
		t.Errorf("only %d drawings", drawn)
	}
}

func TestBlockView_SummaryAndEmpty(t *testing.T) {
	useTheme(t, lightTheme())
	d := mermaid.Parse("block-beta\n  columns 2\n  A space B\n  block:g\n    C\n  end\n  A --> B\n")
	d.Title, d.AccTitle, d.AccDescr = "Title", "Acc", "Describes it"
	if got, want := Summary(d), "Title. Acc. Describes it. Block diagram, 4 blocks, 1 edge"; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
	f := figureOf(t, mermaid.Parse("block-beta\n"), nil)
	if sz, ink := settle(f, 400); ink || sz.W < 0 {
		t.Errorf("empty: %+v %v", sz, ink)
	}
	if !strings.Contains(Summary(mermaid.Parse("block-beta\n  A\n")), "1 block,") {
		t.Errorf("one block: %q", Summary(mermaid.Parse("block-beta\n  A\n")))
	}
}

// What a block diagram holds is drawn: the cells of the layout are the graph's
// nodes, a nested block is a group with its blocks inside it, a space and a raw
// statement draw nothing, and an edge to a nested block meets the block.
func TestBlockView_GraphHoldsTheBlocks(t *testing.T) {
	useTheme(t, lightTheme())
	d := mermaid.Parse("block-beta\n  columns 3\n  A[\"a\"]:2 B\n  space C\n  block:g[\"G\"]:2\n    D E\n  end\n  F\n  block:empty\n    columns 2\n  end\n  A --> g\n  accTitle: raw\n")
	f := figureOf(t, d, nil)
	settle(f, 800)
	g := f.graph
	for _, id := range []string{"A", "B", "C", "F", "D", "E", "g", "empty"} {
		if g.Node(id) == nil {
			t.Errorf("no graph node %s", id)
		}
	}
	if g.Node("space:0") != nil {
		t.Error("a space is drawn")
	}
	if n := g.Node("D"); n == nil || n.ParentID != "g" {
		t.Errorf("D is in %+v", n)
	}
	if n := g.Node("g"); n == nil || !n.ZBack {
		t.Errorf("g is not a group frame: %+v", n)
	}
	// The empty nested block is a box, and has its own size on the grid.
	if n := g.Node("empty"); n == nil || n.W <= 0 || n.H <= 0 {
		t.Errorf("empty: %+v", n)
	}
	if len(g.Edges()) != 1 {
		t.Errorf("%d edges", len(g.Edges()))
	}
	// Nothing overlaps: the blocks of one row are apart.
	var rects []render.Rect
	for _, n := range g.Nodes() {
		if n.ZBack {
			continue
		}
		rects = append(rects, render.Rect{X: n.X, Y: n.Y, W: n.W, H: n.H})
	}
	for i := range rects {
		for j := i + 1; j < len(rects); j++ {
			if rects[i].Overlaps(rects[j]) {
				t.Errorf("blocks %v and %v overlap", rects[i], rects[j])
			}
		}
	}
	if unreadLines(d) != 1 {
		t.Errorf("%d unread lines", unreadLines(d))
	}
}

// A block arrow has a head on each side it points to, and none on the others;
// the outline stays inside its box and the label is inside the outline.
func TestBlockArrow_Geometry(t *testing.T) {
	const w, h, u = 160.0, 80.0, 4.0
	cases := []struct {
		dirs                     []string
		left, right, up, down    bool
		wantLeft, wantRight, top bool
	}{
		{[]string{"right"}, false, true, false, false, false, false, false},
		{[]string{"left"}, true, false, false, false, false, false, false},
		{[]string{"up"}, false, false, true, false, false, false, false},
		{[]string{"down"}, false, false, false, true, false, false, false},
		{[]string{"x"}, true, true, false, false, false, false, false},
		{[]string{"y"}, false, false, true, true, false, false, false},
		{[]string{"x", "down"}, true, true, false, true, false, false, false},
		{[]string{"right", "up"}, false, true, true, false, false, false, false},
		{nil, false, true, false, false, false, false, false},
	}
	for _, c := range cases {
		l, r, up, down := blockArrowSides(c.dirs)
		if l != c.left || r != c.right || up != c.up || down != c.down {
			t.Errorf("%v: sides %v %v %v %v", c.dirs, l, r, up, down)
		}
		g := blockArrowGeom(w, h, u, c.dirs)
		tip := func(x, y float64) bool {
			for _, p := range g.body {
				if p == [2]float64{x, y} {
					return true
				}
			}
			return false
		}
		if tip(w, h/2) != r || tip(0, h/2) != l || tip(w/2, 0) != up || tip(w/2, h) != down {
			t.Errorf("%v: tips right %v left %v up %v down %v", c.dirs, tip(w, h/2), tip(0, h/2), tip(w/2, 0), tip(w/2, h))
		}
		for _, p := range g.body {
			if p[0] < 0 || p[0] > w || p[1] < 0 || p[1] > h {
				t.Errorf("%v: point %v outside the box", c.dirs, p)
			}
		}
		if !pointInPoly(g.body, g.label[0], g.label[1]) {
			t.Errorf("%v: the label is outside the arrow", c.dirs)
		}
	}
	// Each head adds its depth to the size, and heads on one axis make the other axis taller.
	z := shapeSizing{tw: 40, th: 16, padX: 16, padY: 8, u: 4}
	bw, bh := z.boxW(), z.boxH()
	z.dirs = []string{"right"}
	if w1, h1 := blockArrowSize(z); w1 != bw+blockHeadDepth*4 || h1 != bh+2*blockHeadOver*4 {
		t.Errorf("right: %dx%d", w1, h1)
	}
	z.dirs = []string{"x"}
	if w2, _ := blockArrowSize(z); w2 != bw+2*blockHeadDepth*4 {
		t.Errorf("x: %d", w2)
	}
	z.dirs = []string{"x", "y"}
	if w3, h3 := blockArrowSize(z); w3 != bw+2*blockHeadDepth*4+2*blockHeadOver*4 || h3 != bh+2*blockHeadDepth*4+2*blockHeadOver*4 {
		t.Errorf("x y: %dx%d", w3, h3)
	}
}

// A block arrow node draws its label inside and edges end on its outline.
func TestBlockArrow_NodeDrawsAndOutlines(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		d := mermaid.Parse("block-beta\n  columns 3\n  L<[\"Go\"]>(left) M<[\"Both\"]>(x, down) R<[\"Come\"]>(right)\n")
		f := figureOf(t, d, nil)
		sz, ink := settle(f, 800)
		if !ink || sz.W < 100 {
			t.Fatalf("arrows draw nothing: %+v", sz)
		}
		n := f.graph.Node("M").Widget.(*shapeNode)
		if n.shape != diagram.ShapeBlockArrow || len(n.Outline(render.Rect{W: 100, H: 60})) < 8 {
			t.Errorf("M: %v, %d outline points", n.shape, len(n.Outline(render.Rect{W: 100, H: 60})))
		}
	}
}

func TestBlockStyle_DefaultClassOnlyForABlockWithNoClass(t *testing.T) {
	d := mermaid.Parse("block-beta\n  A B\n  classDef default fill:#f00\n  classDef hot stroke:#0f0\n  class B hot\n")
	a, b := nodeOf(d, "A"), nodeOf(d, "B")
	if st := blockStyle(d, a.Classes, a.Style); st.Fill == nil || st.Stroke != nil {
		t.Errorf("A: %+v", st)
	}
	if st := blockStyle(d, b.Classes, b.Style); st.Fill != nil || st.Stroke == nil {
		t.Errorf("B: %+v", st)
	}
	// Its own style is laid over both.
	own := diagram.ParseStyle("fill:#00f")
	if st := blockStyle(d, nil, own); st.Fill == nil || st.Fill.Resolve(theme.Active().Tokens).B != 0xff {
		t.Errorf("own style: %+v", st)
	}
}

func nodeOf(d *diagram.Doc, id string) *diagram.Node {
	for _, n := range d.Graph.Nodes {
		if n.ID == id {
			return n
		}
	}
	panic("no node " + id)
}

// A block's own colours are drawn as written, and the text on a fill the document
// set reads, in both themes.
func TestBlockView_StylesDrawnAsWritten(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		d := mermaid.Parse("block-beta\n  A[\"fill\"] B[\"plain\"]\n  style A fill:#ff0000,stroke:#00ff00,stroke-width:4px\n")
		f := figureOf(t, d, nil)
		sz := f.Measure(render.Constraints{MaxW: 800})
		f.Layout(render.Rect{W: sz.W, H: sz.H})
		img := paint(f.Draw, max(sz.W, 1), max(sz.H, 1))
		a := f.graph.Node("A")
		// (The graph is drawn at the zoom it settled at; one that fits is drawn at 1.)
		if f.graph.Zoom != 1 {
			t.Fatalf("zoom %v", f.graph.Zoom)
		}
		p := f.graph.WorldToScreen(render.Point{X: a.X + 6, Y: a.Y + a.H/2})
		if got := img.RGBAAt(p.X, p.Y); got.R < 240 || got.G > 20 || got.B > 20 {
			t.Errorf("the fill of A is %v", got)
		}
		w := a.Widget.(*shapeNode)
		lk := resolveLook(w.style, theme.Active().Tokens)
		if r := render.ContrastRatio(lk.text, lk.fill); r < render.TextContrastMin {
			t.Errorf("text on the fill reads at %.2f:1", r)
		}
		if lk.strokeW != 4 {
			t.Errorf("stroke width %v", lk.strokeW)
		}
	}
}

// A circle stays round in a wider cell, and the gap follows the document's padding.
func TestBlockView_CirclesStayRoundAndPaddingScalesTheGap(t *testing.T) {
	useTheme(t, lightTheme())
	f := figureOf(t, mermaid.Parse("block-beta\n  columns 2\n  C((\"c\")) W[\"A very wide block indeed\"]\n"), nil)
	settle(f, 800)
	if n := f.graph.Node("C"); n.W != n.H {
		t.Errorf("circle is %dx%d", n.W, n.H)
	}
	gap := func(src string) int {
		f := figureOf(t, mermaid.Parse(src), nil)
		settle(f, 800)
		a, b := f.graph.Node("A"), f.graph.Node("B")
		return b.X - (a.X + a.W)
	}
	base := gap("block-beta\n  A B\n")
	if want := theme.Active().Tokens.Space(blockGapMult); base != want {
		t.Errorf("default gap %d, want %d", base, want)
	}
	if wide := gap("---\nconfig:\n  block:\n    padding: 16\n---\nblock-beta\n  A B\n"); wide != 2*base {
		t.Errorf("padding 16 gap %d, want %d", wide, 2*base)
	}
	if edgy := gap("block-beta\n  A B\n  A --> B\n"); edgy != theme.Active().Tokens.Space(blockEdgeGapMult) {
		t.Errorf("gap with an edge %d", edgy)
	}
}

// An edge between two blocks with another between them is routed round it: no
// line crosses the middle block.
func TestBlockView_EdgeRoutesRoundBlocks(t *testing.T) {
	useTheme(t, lightTheme())
	f := figureOf(t, mermaid.Parse("block-beta\n  A B C\n  A --> C\n"), nil)
	sz := f.Measure(render.Constraints{MaxW: 800})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	img := paint(f.Draw, max(sz.W, 1), max(sz.H, 1))
	b := f.graph.Node("B")
	at := func(dx, y int) color.RGBA {
		p := f.graph.WorldToScreen(render.Point{X: b.X + dx, Y: y})
		return img.RGBAAt(p.X, p.Y)
	}
	fill := at(4, b.Y+b.H/2)
	if fill.A != 255 || fill == at(-6, b.Y+b.H/2) {
		t.Fatalf("B's fill is %v", fill)
	}
	for y := b.Y + 3; y < b.Y+b.H-3; y++ {
		if got := at(6, y); got != fill {
			t.Fatalf("a line crosses B at y=%d: %v over %v", y, got, fill)
		}
	}
}

// A labelled edge between neighbours has the room for its label: the gap is wide
// enough that the label is on neither block.
func TestBlockView_LabelledEdgeBetweenNeighbours(t *testing.T) {
	useTheme(t, lightTheme())
	for _, src := range []string{
		"block-beta\n  A B\n  A -- \"a rather long label\" --> B\n",
		"block-beta\n  columns 1\n  A\n  B\n  A -- \"a long label\" --> B\n",
		"block-beta\n  columns 2\n  A B\n  C D\n  A -- \"one\" --> B\n  A -- \"two\" --> C\n  D -- \"three\" --> B\n",
	} {
		hits, labels := blockAudit(t, src)
		if hits != 0 || labels == 0 {
			t.Errorf("%q: %d of %d labels on a line or block", src, hits, labels)
		}
	}
}
