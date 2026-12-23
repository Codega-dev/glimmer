package view

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// mindCorpus is every mindmap of both corpora, by file name.
func mindCorpus(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{"mermaid-12.4.1/mindmap", "mindmap-odd"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", filepath.FromSlash(dir), "*.mmd"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if d := mermaid.Parse(string(b)); d.Kind == diagram.KindMindmap {
				out[dir+"/"+filepath.Base(f)] = string(b)
			}
		}
	}
	if len(out) < 100 {
		t.Fatalf("only %d mindmaps in the corpora", len(out))
	}
	return out
}

// mindFigOf builds the figure of a source, whole.
func mindFigOf(t testing.TB, src string) *mindFigure {
	t.Helper()
	d := mermaid.Parse(src)
	if d.Kind != diagram.KindMindmap {
		t.Fatalf("kind %s", d.Kind)
	}
	return newMindFigure("t", d, Summary(d))
}

// anyInk reports whether img has a pixel that is not the colour of its corner,
// stopping at the first one: the same answer as differing(img) != 0, without
// walking a picture as tall as a thousand-node mindmap to the end.
func anyInk(img *image.RGBA) bool {
	panel := img.RGBAAt(img.Bounds().Dx()/2, 3)
	b := img.Bounds()
	for y := b.Min.Y + 8; y < b.Max.Y-8; y++ {
		for x := b.Min.X + 8; x < b.Max.X-8; x++ {
			if img.RGBAAt(x, y) != panel {
				return true
			}
		}
	}
	return false
}

// mindShot lays f out in maxW and paints it.
func mindShot(f *mindFigure, maxW int) (*image.RGBA, render.Size) {
	sz := f.Measure(render.Constraints{MaxW: maxW})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	return paint(f.Draw, max(sz.W, 1), max(sz.H, 1)), sz
}

// Every mindmap of both corpora builds and draws, in both themes, wide and narrow,
// without a panic; the figure never measures wider than the room, and its text
// holds the diagram's own. Under -short it runs the light theme at the first
// width only, so every diagram is still built, measured, drawn and checked.
func TestMindmap_Corpora(t *testing.T) {
	corpus := mindCorpus(t)
	names := make([]string, 0, len(corpus))
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	drawn := 0
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = []*theme.Theme{lightTheme()}
	}
	for _, th := range themes {
		useTheme(t, th)
		for _, name := range names {
			d := mermaid.Parse(corpus[name])
			if !Draws(d.Kind) {
				t.Fatalf("%s: a mindmap is not drawn", name)
			}
			for _, maxW := range shortWidths([]int{1200, 240}) {
				f := newMindFigure("t", d, Summary(d))
				img, sz := mindShot(f, maxW)
				if sz.W < 1 || sz.W > maxW || sz.H < 1 {
					t.Errorf("%s at %d: measured %+v", name, maxW, sz)
					continue
				}
				if f.zoom < mindMinZoom || f.zoom > 1 {
					t.Errorf("%s at %d: zoom %v", name, maxW, f.zoom)
				}
				if f.TextSummary() != Summary(d) {
					t.Errorf("%s: summary %q", name, f.TextSummary())
				}
				if len(d.Graph.Nodes) > 0 {
					drawn++
					if differing(img) == 0 {
						t.Errorf("%s at %d: nothing drawn", name, maxW)
					}
				}
				// The text of every default look reads on its box.
				p := newMindPainter(f, theme.Active().Tokens)
				for i, lk := range p.looks {
					if r := render.ContrastRatio(lk.text, lk.fill); r < render.TextContrastMin {
						t.Errorf("%s: node %d draws text at %.2f:1 on its fill", name, i, r)
					}
				}
			}
		}
	}
	if least := 200; (testing.Short() && drawn < least/2) || (!testing.Short() && drawn < least) {
		t.Errorf("only %d drawings", drawn)
	}
}

func TestMindmap_SummaryAndEmpty(t *testing.T) {
	useTheme(t, lightTheme())
	d := mermaid.Parse("mindmap\n  root\n    a\n    b\n")
	d.AccTitle, d.AccDescr, d.Title = "Acc", "Describes it", "Title"
	if got, want := Summary(d), "Title. Acc. Describes it. Mind map, 3 nodes, 2 edges"; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
	// With a title the widget is the title over the figure, as for every kind.
	w := Build(d, nil)
	kids := w.Children()
	if len(kids) != 2 {
		t.Fatalf("%d children", len(kids))
	}
	if l, ok := kids[0].(*inputs.Label); !ok || l.Text != "Title" {
		t.Errorf("first child %+v", kids[0])
	}
	if _, ok := kids[1].(*mindFigure); !ok {
		t.Errorf("second child %T", kids[1])
	}
	// A mindmap with no node is an empty figure that still measures and draws.
	f := mindFigOf(t, "mindmap\n")
	img, sz := mindShot(f, 400)
	if sz.W < 1 || sz.H < 1 || differing(img) != 0 {
		t.Errorf("empty: %+v", sz)
	}
	if Draws(diagram.KindMindmap) == false {
		t.Error("the mindmap is drawn")
	}
}

func TestMindmap_ColoursByBranchAndByDepth(t *testing.T) {
	useTheme(t, lightTheme())
	src := "mindmap\n  root\n    a\n      a1\n        a2\n    b\n      b1\n    c\n"
	f := mindFigOf(t, src)
	p := newMindPainter(f, theme.Active().Tokens)
	slot := map[string]int{}
	for i, nd := range f.nodes {
		slot[nd.model.Label.Raw] = p.slot(i)
	}
	if slot["a"] != slot["a1"] || slot["a"] != slot["a2"] || slot["b"] != slot["b1"] || slot["a"] == slot["b"] || slot["b"] == slot["c"] {
		t.Errorf("by branch: %v", slot)
	}
	// By depth, a depth has one colour across the branches.
	f = mindFigOf(t, "---\nconfig:\n  mindmap:\n    colorBy: depth\n---\n"+src)
	p = newMindPainter(f, theme.Active().Tokens)
	slot = map[string]int{}
	for i, nd := range f.nodes {
		slot[nd.model.Label.Raw] = p.slot(i)
	}
	if slot["a"] != slot["b"] || slot["a"] != slot["c"] || slot["a1"] != slot["b1"] || slot["a"] == slot["a1"] || slot["a1"] == slot["a2"] {
		t.Errorf("by depth: %v", slot)
	}
	// The branch's colour is on the picture: the pixels beside a first-level box.
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		f := mindFigOf(t, src)
		img, _ := mindShot(f, 1200)
		pp := newMindPainter(f, theme.Active().Tokens)
		seen := map[color.RGBA]bool{}
		for i := range f.nodes {
			if pp.f.lay.Nodes[i].Depth == 1 {
				r := f.lay.Nodes[i].Rect
				c := img.RGBAAt(r.X+3, r.Y+r.H/2)
				if c != pp.looks[i].fill && nearCount(img, pp.looks[i].fill, 6) == 0 {
					t.Errorf("node %d: no pixel of its fill %v (saw %v)", i, pp.looks[i].fill, c)
				}
				seen[pp.looks[i].fill] = true
			}
		}
		if len(seen) != 3 {
			t.Errorf("%d fills for three branches", len(seen))
		}
	}
}

func TestMindmap_FadesAndThinsWithDepth(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		f := mindFigOf(t, "mindmap\n  root\n    one[one]\n      two[two]\n        three[three]\n          four[four]\n            five[five]\n")
		p := newMindPainter(f, theme.Active().Tokens)
		page := theme.Active().Tokens.SurfaceDim
		// Each level is nearer the page than the one before it, from the second down.
		dist := func(c color.RGBA) float64 { return 1 - render.ContrastRatio(c, page)/21 }
		prev := -1.0
		for i := 2; i < len(f.nodes); i++ {
			d := dist(p.looks[i].fill)
			if d < prev {
				t.Errorf("depth %d is stronger than the level above it", i)
			}
			prev = d
		}
		for d := 1; d < 6; d++ {
			if branchWidth(d) > branchWidth(d-1) && d > 1 || branchWidth(d) < 1 {
				t.Errorf("branch width at depth %d is %v", d, branchWidth(d))
			}
		}
		if branchWidth(1) <= branchWidth(4) {
			t.Errorf("the branches do not thin: %v, %v", branchWidth(1), branchWidth(4))
		}
		// The outline thins too.
		if p.looks[1].strokeW <= p.looks[4].strokeW {
			t.Errorf("outline %v at depth 1, %v at depth 4", p.looks[1].strokeW, p.looks[4].strokeW)
		}
	}
}

func TestMindmap_Shapes(t *testing.T) {
	useTheme(t, lightTheme())
	f := mindFigOf(t, "mindmap\n  r((R))\n    a[A]\n    b(B)\n    c((C))\n    d))D((\n    e)E(\n    f{{F}}\n    g\n")
	want := map[string]diagram.Shape{"R": diagram.ShapeCircle, "A": diagram.ShapeRect, "B": diagram.ShapeRound, "C": diagram.ShapeCircle,
		"D": diagram.ShapeMindBang, "E": diagram.ShapeMindCloud, "F": diagram.ShapeHexagon, "g": diagram.ShapeRound}
	areas := map[string]int{}
	for _, nd := range f.nodes {
		label := nd.model.Label.Raw
		if nd.box.shape != want[label] {
			t.Errorf("%s draws as %q, want %q", label, nd.box.shape, want[label])
		}
		areas[label] = nd.box.Bounds().W
	}
	// A node with no shape is drawn plain: no outline.
	p := newMindPainter(f, theme.Active().Tokens)
	for i, nd := range f.nodes {
		switch label := nd.model.Label.Raw; label {
		case "g":
			if p.looks[i].strokeW != 0 {
				t.Errorf("a node with no shape has an outline of %v", p.looks[i].strokeW)
			}
		case "A", "B":
			if p.looks[i].strokeW == 0 {
				t.Errorf("%s has no outline", label)
			}
		}
	}
	// The bang and the cloud are drawn as outlines with more than a box's corners.
	for _, label := range []string{"D", "E"} {
		for _, nd := range f.nodes {
			if nd.model.Label.Raw == label {
				b := nd.box.Bounds()
				if g := nd.box.geometry(b.W, b.H); len(g.body) <= 8 {
					t.Errorf("%s has a body of %d points", label, len(g.body))
				}
			}
		}
	}
}

func TestMindmap_WrapsLongLabels(t *testing.T) {
	useTheme(t, lightTheme())
	long := strings.Repeat("word ", 40)
	f := mindFigOf(t, "mindmap\n  root\n    "+long+"\n    short\n")
	var longBox, shortBox render.Rect
	for _, nd := range f.nodes {
		switch strings.TrimSpace(nd.model.Label.Raw) {
		case strings.TrimSpace(long):
			longBox = nd.box.Bounds()
		case "short":
			shortBox = nd.box.Bounds()
		}
	}
	room := theme.Active().Tokens.Space(wrapMult)
	if longBox.W > room+2*theme.Active().Tokens.Space(nodePadXMult)+4 || longBox.H < 3*shortBox.H {
		t.Errorf("the long label is %dx%d, the short one %dx%d, wrap %d", longBox.W, longBox.H, shortBox.W, shortBox.H, room)
	}
	// A narrower maxNodeWidth wraps narrower, and a larger padding takes more room.
	g := mindFigOf(t, "---\nconfig:\n  mindmap:\n    maxNodeWidth: 100\n---\nmindmap\n  root\n    "+long+"\n")
	var narrow render.Rect
	for _, nd := range g.nodes {
		if strings.TrimSpace(nd.model.Label.Raw) == strings.TrimSpace(long) {
			narrow = nd.box.Bounds()
		}
	}
	if narrow.W >= longBox.W || narrow.H <= longBox.H {
		t.Errorf("at maxNodeWidth 100: %dx%d against %dx%d", narrow.W, narrow.H, longBox.W, longBox.H)
	}
	a := mindFigOf(t, "mindmap\n  root\n    x\n")
	b := mindFigOf(t, "---\nconfig:\n  mindmap:\n    padding: 30\n---\nmindmap\n  root\n    x\n")
	if a.nodes[1].box.Bounds().W >= b.nodes[1].box.Bounds().W {
		t.Errorf("padding 30 gives a box %d wide against %d", b.nodes[1].box.Bounds().W, a.nodes[1].box.Bounds().W)
	}
}

func TestMindmap_MarkdownLabels(t *testing.T) {
	useTheme(t, lightTheme())
	f := mindFigOf(t, "mindmap\n  root[\"`**bold** and *italic*\nsecond line`\"]\n")
	var bold, italic bool
	for _, ch := range f.nodes[0].box.label.Children() {
		if w, ok := ch.(*inputs.Label); ok && w.TextAttr != nil {
			bold = bold || w.TextAttr.Bold && w.Text == "bold"
			italic = italic || w.TextAttr.Italic && w.Text == "italic"
		}
	}
	if !bold || !italic {
		t.Errorf("bold %v italic %v", bold, italic)
	}
	if rows := len(f.nodes[0].box.label.rows); rows != 2 {
		t.Errorf("%d rows, want the two lines", rows)
	}
}

func TestMindmap_StylesAsTheOtherKindsReadThem(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		d := mermaid.Parse("mindmap\n  root\n    a\n    :::hot\n    b\n    :::unknown\n    c\n")
		d.Classes = map[string]*diagram.ClassDef{"hot": {Name: "hot", Style: diagram.ParseStyle("fill:#ff0000,stroke:#00ff00,stroke-width:3px,font-weight:bold")}}
		d.ClassOrder = []string{"hot"}
		d.Graph.Nodes[3].Style = diagram.ParseStyle("color:#123456")
		f := newMindFigure("t", d, "")
		p := newMindPainter(f, theme.Active().Tokens)
		a, b, c := p.looks[1], p.looks[2], p.looks[3]
		if a.fill != (color.RGBA{R: 255, A: 255}) || a.stroke != (color.RGBA{G: 255, A: 255}) || a.strokeW != 3 {
			t.Errorf("hot: %+v", a)
		}
		if a.text != inkOn(a.fill, theme.Active().Tokens) {
			t.Errorf("text on a custom fill is %v, not the readable ink", a.text)
		}
		if b.fill == a.fill {
			t.Errorf("a class the document does not define coloured a node")
		}
		if c.text != (color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 255}) {
			t.Errorf("an explicit color is drawn as written: %v", c.text)
		}
		for _, w := range f.nodes[1].box.label.Children() {
			if l, ok := w.(*inputs.Label); ok && l.TextAttr != nil && !l.TextAttr.Bold {
				t.Errorf("font-weight:bold was not applied to %q", l.Text)
			}
		}
	}
}

// An icon is kept and not drawn: the picture is the same with it and without it.
func TestMindmap_IconsAreKeptNotDrawn(t *testing.T) {
	useTheme(t, lightTheme())
	with := mindFigOf(t, "mindmap\n  root\n    a\n    ::icon(fa fa-book)\n    b\n")
	without := mindFigOf(t, "mindmap\n  root\n    a\n    b\n")
	if with.nodes[1].model.Mind.Icon != "fa fa-book" {
		t.Errorf("icon %q", with.nodes[1].model.Mind.Icon)
	}
	a, _ := mindShot(with, 800)
	b, _ := mindShot(without, 800)
	if string(a.Pix) != string(b.Pix) {
		t.Error("an icon changed the picture")
	}
}

// The same document draws the same pixels, and the other theme draws others.
func TestMindmap_DeterministicAndThemed(t *testing.T) {
	src := "mindmap\n  root((R))\n    a\n      a1\n    b[B]\n"
	useTheme(t, lightTheme())
	a, _ := mindShot(mindFigOf(t, src), 600)
	b, _ := mindShot(mindFigOf(t, src), 600)
	if string(a.Pix) != string(b.Pix) {
		t.Error("two builds differ")
	}
	// One figure, two themes: it repaints.
	f := mindFigOf(t, src)
	l, sz := mindShot(f, 600)
	theme.SetTheme(darkTheme())
	d := paint(f.Draw, sz.W, sz.H)
	if string(l.Pix) == string(d.Pix) {
		t.Error("a theme change repainted nothing")
	}
	theme.SetTheme(lightTheme())
	if again := paint(f.Draw, sz.W, sz.H); string(again.Pix) != string(l.Pix) {
		t.Error("going back to the first theme does not give its picture")
	}
}

func TestMindmap_FitsPansAndLeavesTheWheel(t *testing.T) {
	useTheme(t, lightTheme())
	src := "mindmap\n  root\n    " + strings.Repeat("a long branch with words in it ", 3) + "\n      " + strings.Repeat("another long label here ", 3) + "\n        " + strings.Repeat("deeper still and wide ", 3) + "\n"
	f := mindFigOf(t, src)
	natural := f.Measure(render.Constraints{})
	if natural.W != f.lay.Size.W || natural.H != f.lay.Size.H {
		t.Errorf("natural size %+v, layout %+v", natural, f.lay.Size)
	}
	// Room enough: no scaling, no pan, and the wheel is the page's.
	wide := f.Measure(render.Constraints{MaxW: natural.W + 100})
	f.Layout(render.Rect{W: wide.W, H: wide.H})
	if f.zoom != 1 || f.canPan() || f.CanScroll(render.Point{}, 5, 0) {
		t.Errorf("fits: zoom %v pan %v", f.zoom, f.canPan())
	}
	// Less room: it shrinks to fit, to half and no less, and pans for the rest.
	room := natural.W * 3 / 4
	sz := f.Measure(render.Constraints{MaxW: room})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	if sz.W > room || f.zoom >= 1 || f.zoom < mindMinZoom || f.canPan() != (float64(natural.W)*f.zoom > float64(room)+0.5) {
		t.Errorf("75%%: width %d of %d zoom %v", sz.W, room, f.zoom)
	}
	room = natural.W / 4
	sz = f.Measure(render.Constraints{MaxW: room})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	if f.zoom != mindMinZoom || !f.canPan() || !f.CanScroll(render.Point{}, 5, 0) || f.CanScroll(render.Point{}, 0, 5) {
		t.Errorf("25%%: zoom %v pan %v", f.zoom, f.canPan())
	}
	before := f.origin.X
	rx, ry := f.ScrollBy(40, 7)
	if f.origin.X >= before || rx != 0 || ry != 7 {
		t.Errorf("scroll by 40: origin %d to %d, rest %d,%d", before, f.origin.X, rx, ry)
	}
	f.ScrollBy(1_000_000, 0)
	if f.panX != f.maxPan() {
		t.Errorf("pan %v past the end %v", f.panX, f.maxPan())
	}
	f.ScrollBy(-1_000_000, 0)
	if f.panX != 0 {
		t.Errorf("pan %v before the start", f.panX)
	}
	if !f.ScrollsX() || f.ScrollsY() {
		t.Error("a mindmap pans sideways only")
	}
	// A drag pans it; a press that is not on a figure that can pan is left to the page.
	var ev core.MouseEvent
	ev.Button = core.MouseButtonLeft
	ev.Pos = render.Point{X: 50, Y: 20}
	f.mouseDown(&ev)
	if !f.pressed {
		t.Error("a press on a figure that pans did not start a drag")
	}
	f.mouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 10, Y: 20}})
	if f.panX == 0 {
		t.Error("the drag did not pan")
	}
	f.mouseUp(&ev)
	g := mindFigOf(t, "mindmap\n  root\n    a\n")
	sz = g.Measure(render.Constraints{MaxW: 800})
	g.Layout(render.Rect{W: sz.W, H: sz.H})
	ev.Handled = false
	g.mouseDown(&ev)
	if g.pressed || ev.Handled {
		t.Error("a press on a figure that cannot pan was taken")
	}
}

// A thousand nodes build, measure and draw in a moment.
func TestMindmap_ThousandNodes(t *testing.T) {
	useTheme(t, lightTheme())
	// A full run builds the tree it always has: a wide flat fan off the root,
	// 999 children of which every tenth has one child of its own. Its branches
	// each span the whole height of the picture, so it is laid out at 900 but
	// painted in a narrow room. Under -short the tree is forty branches of
	// twenty-four: more than a thousand nodes, but the branches are short, so
	// painting it costs what a picture of its width costs.
	var b strings.Builder
	b.WriteString("mindmap\n  root\n")
	if testing.Short() {
		for i := 0; i < 40; i++ {
			fmt.Fprintf(&b, "    branch %d\n", i)
			for j := 0; j < 24; j++ {
				fmt.Fprintf(&b, "      node %d\n", i*24+j)
			}
		}
	} else {
		for i := 0; i < 999; i++ {
			fmt.Fprintf(&b, "    node %d\n", i)
			if i%10 == 0 {
				fmt.Fprintf(&b, "      child of %d\n", i)
			}
		}
	}
	d := mermaid.Parse(b.String())
	start := time.Now()
	f := newMindFigure("t", d, "")
	built := time.Since(start)
	var sz render.Size
	if testing.Short() {
		var img *image.RGBA
		img, sz = mindShot(f, 900)
		if len(f.nodes) < 1000 || !anyInk(img) || sz.W > 900 {
			t.Errorf("%d nodes, %+v", len(f.nodes), sz)
		}
	} else {
		// Laid out at 900 to show it fits, but painted in a narrow room: what is
		// drawn is the whole picture at a smaller zoom, and a thousand-node picture
		// is 22520 px tall, so painting it at full width costs more than the test
		// is worth.
		sz = f.Measure(render.Constraints{MaxW: 900})
		if sz.W > 900 {
			t.Errorf("a thousand nodes measure %+v at 900", sz)
		}
		f.Layout(render.Rect{W: sz.W, H: sz.H})
		img, _ := mindShot(f, 240)
		if len(f.nodes) < 1000 || !anyInk(img) {
			t.Errorf("%d nodes, %+v", len(f.nodes), sz)
		}
	}
	if built > 3*time.Second {
		t.Errorf("building 1,000 nodes took %v", built)
	}
	t.Logf("%d nodes built in %v, drawn at %+v", len(f.nodes), built, sz)
}
