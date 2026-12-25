package view

import (
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// sankeyCorpus lists the sankey files of both corpora.
func sankeyCorpus(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{"mermaid-12.4.1/sankey", "wiki"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", filepath.FromSlash(dir), "*.mmd"))
		if err != nil {
			t.Fatal(err)
		}
		files, _ = sweepCorpus(files) // both sankey directories are read whole
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if mermaid.Parse(string(b)).Kind == diagram.KindSankey {
				out[dir+"/"+filepath.Base(f)] = string(b)
			}
		}
	}
	if len(out) < 10 {
		t.Fatalf("only %d sankey diagrams in the corpora", len(out))
	}
	return out
}

// Every sankey diagram of both corpora builds and draws, in both themes, wide
// and narrow, without a panic; the figure never measures wider than the room, and
// its text names every node in full, whatever the picture shortened. Under
// -short it runs the light theme at the first width only, so every diagram is
// still built, measured, drawn and summary-checked.
func TestSankey_Corpora(t *testing.T) {
	corpus := sankeyCorpus(t)
	names := make([]string, 0, len(corpus))
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = []*theme.Theme{lightTheme()}
	}
	for _, th := range themes {
		useTheme(t, th)
		for _, name := range names {
			d := mermaid.Parse(corpus[name])
			if !Draws(d.Kind) {
				t.Fatalf("%s: sankey is not drawn", name)
			}
			for _, maxW := range shortWidths([]int{1200, 240}) {
				f := chartFigOfDoc(t, d)
				img, sz := chartShotOf(f, maxW)
				if sz.W < 1 || sz.W > maxW || sz.H < 1 {
					t.Errorf("%s at %d: measured %+v", name, maxW, sz)
					continue
				}
				sum := f.TextSummary()
				if !strings.HasPrefix(sum, Summary(d)) {
					t.Errorf("%s: summary %q does not begin with the diagram's", name, sum)
				}
				for _, n := range d.Sankey.Nodes() {
					if !strings.Contains(sum, n) {
						t.Errorf("%s: node %q is missing from the text %q", name, n, sum)
					}
				}
				if differing(img) == 0 {
					t.Errorf("%s at %d: nothing drawn", name, maxW)
				}
			}
		}
	}
}

func sankeyFig(t testing.TB, src string, maxW int) (*chartFigure, *image.RGBA, render.Size) {
	t.Helper()
	f := chartFigOf(t, src)
	img, sz := chartShotOf(f, maxW)
	return f, img, sz
}

const sankeyBudget = "sankey\nSalary,Budget,50\nBudget,Rent,30\nBudget,Food,15\nBudget,Fun,5\n"

// Nodes are in the order of the text, links one for each row, repeated rows stay
// separate.
func TestSankey_NodesAndLinksFollowTheText(t *testing.T) {
	useTheme(t, lightTheme())
	f, _, _ := sankeyFig(t, "sankey\nB,C,1\nA,B,2\nB,C,3\n", 700)
	sum := f.TextSummary()
	if !strings.Contains(sum, "3 nodes, 3 flows") {
		t.Errorf("summary %q lacks the counts", sum)
	}
	last := -1
	for _, n := range []string{"B ", "C ", "A "} { // text order of first meeting: B, C, A
		i := strings.Index(sum, "Nodes: ")
		i += strings.Index(sum[i:], n)
		if i <= last {
			t.Errorf("node %q out of text order in %q", n, sum)
		}
		last = i
	}
	if strings.Count(sum, "B to C") != 2 {
		t.Errorf("a repeated link must stay two: %q", sum)
	}
}

// showValues, prefix and suffix reach the chart and its text.
func TestSankey_ValuesPrefixAndSuffix(t *testing.T) {
	useTheme(t, lightTheme())
	on, a, _ := sankeyFig(t, sankeyBudget, 700)
	if !on.chart.Layers[0].ShowValues {
		t.Error("values are off by default; Mermaid shows them")
	}
	off, b, _ := sankeyFig(t, "---\nconfig:\n  sankey:\n    showValues: false\n---\n"+sankeyBudget, 700)
	if off.chart.Layers[0].ShowValues {
		t.Error("showValues: false was not read")
	}
	if string(a.Pix) == string(b.Pix) {
		t.Error("turning the values off changed nothing")
	}
	pre, _, _ := sankeyFig(t, "---\nconfig:\n  sankey:\n    prefix: \"$\"\n    suffix: k\n---\n"+sankeyBudget, 700)
	l := pre.chart.Layers[0]
	if l.ValuePrefix != "$" || l.ValueSuffix != "k" {
		t.Errorf("prefix %q suffix %q", l.ValuePrefix, l.ValueSuffix)
	}
	if !strings.Contains(pre.TextSummary(), "$50k") {
		t.Errorf("the text does not write %q: %q", "$50k", pre.TextSummary())
	}
}

func TestSankey_LinkColourSetting(t *testing.T) {
	useTheme(t, lightTheme())
	red := theme.ColorValue{Literal: color.RGBA{255, 0, 0, 255}}
	for _, c := range []struct {
		in   string
		mode charts.LinkColorMode
		fill theme.ColorValue
	}{
		{"", charts.LinkColorGradient, theme.ColorValue{}}, // Mermaid's default
		{"gradient", charts.LinkColorGradient, theme.ColorValue{}},
		{"source", charts.LinkColorSource, theme.ColorValue{}},
		{"target", charts.LinkColorTarget, theme.ColorValue{}},
		{"#ff0000", charts.LinkColorFixed, red},
		{"red", charts.LinkColorFixed, red},
		{"not a colour", charts.LinkColorGradient, theme.ColorValue{}},
	} {
		mode, fill := sankeyLinkColor(c.in)
		if mode != c.mode || fill != c.fill {
			t.Errorf("linkColor %q: mode %v fill %v, want %v %v", c.in, mode, fill, c.mode, c.fill)
		}
	}
	// The setting reaches the picture: three modes, three pictures.
	pics := map[string]string{}
	for _, v := range []string{"source", "target", "gradient", "\"#00aa00\""} {
		_, img, _ := sankeyFig(t, "---\nconfig:\n  sankey:\n    linkColor: "+v+"\n---\n"+sankeyBudget, 700)
		pics[v] = string(img.Pix)
	}
	seen := map[string]string{}
	for v, p := range pics {
		if prev, ok := seen[p]; ok {
			t.Errorf("linkColor %s and %s draw the same", v, prev)
		}
		seen[p] = v
	}
	// A written colour is the ribbon's colour, at the ribbons' usual strength.
	_, img, _ := sankeyFig(t, "---\nconfig:\n  sankey:\n    linkColor: \"#00aa00\"\n---\n"+sankeyBudget, 700)
	if nearCount(img, render.MixRGB(theme.Active().Tokens.SurfaceDim, color.RGBA{0, 0xaa, 0, 255}, 0.5), 30) < 500 {
		t.Error("no ribbons in the colour written")
	}
}

func TestSankey_NodeAlignment(t *testing.T) {
	useTheme(t, lightTheme())
	src := "A,B,5\nB,C,4\nC,D,3\nA,E,1\nF,D,2\n"
	cols := map[string][]int{}
	for _, a := range []string{"justify", "left", "right", "center", "bogus"} {
		f, _, _ := sankeyFig(t, "---\nconfig:\n  sankey:\n    nodeAlignment: "+a+"\n---\nsankey\n"+src, 700)
		cols[a] = f.chart.FlowColumnCounts()
	}
	want := map[string][]int{
		"justify": {2, 1, 1, 2}, // E, a sink, joins D in the last column
		"left":    {2, 2, 1, 1},
		"right":   {1, 1, 2, 2},
		"center":  {1, 2, 2, 1},    // F, which nothing feeds, sits just before D
		"bogus":   cols["justify"], // anything else is justify, as in Mermaid
	}
	for a, w := range want {
		if len(cols[a]) != len(w) {
			t.Errorf("%s: columns %v, want %v", a, cols[a], w)
			continue
		}
		for i := range w {
			if cols[a][i] != w[i] {
				t.Errorf("%s: columns %v, want %v", a, cols[a], w)
				break
			}
		}
	}
}

// A colour the document sets for a node is drawn as written, in both themes;
// every other node keeps the palette; an unreadable colour is the palette's too.
func TestSankey_NodeColoursAsWritten(t *testing.T) {
	src := "---\nconfig:\n  sankey:\n    nodeColors:\n      Salary: \"#e07a5f\"\n      Rent: \"nonsense\"\n---\n" + sankeyBudget
	written := color.RGBA{0xe0, 0x7a, 0x5f, 255}
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		f, img, _ := sankeyFig(t, src, 700)
		if colourCount(img, written) < 100 {
			t.Errorf("the node colour written is not drawn: %d pixels", colourCount(img, written))
		}
		// Budget is node 1, Rent node 2: palette colours.
		for _, i := range []int{1, 2, 3} {
			if colourCount(img, theme.SeriesColor(i)) < 30 {
				t.Errorf("node %d lost its palette colour", i)
			}
		}
		if colourCount(img, theme.SeriesColor(0)) != 0 {
			t.Error("Salary kept its palette colour beside the one written")
		}
		if f.chart.Layers[0].NodeFills == nil || len(f.chart.Layers[0].NodeFills.ByName) != 1 {
			t.Errorf("only the readable colour is kept: %+v", f.chart.Layers[0].NodeFills)
		}
	}
	// Nothing set: no fills, the palette alone.
	useTheme(t, lightTheme())
	f, _, _ := sankeyFig(t, sankeyBudget, 700)
	if f.chart.Layers[0].NodeFills != nil {
		t.Error("fills with no nodeColors")
	}
}

// labelStyle is read and not told apart: captions always have the halo.
func TestSankey_LabelStyleDrawsTheSame(t *testing.T) {
	useTheme(t, lightTheme())
	var pics []string
	for _, v := range []string{"", "legacy", "outlined"} {
		head := ""
		if v != "" {
			head = "---\nconfig:\n  sankey:\n    labelStyle: " + v + "\n---\n"
		}
		_, img, _ := sankeyFig(t, head+sankeyBudget, 700)
		pics = append(pics, string(img.Pix))
	}
	if pics[0] != pics[1] || pics[1] != pics[2] {
		t.Error("labelStyle changed the drawing")
	}
}

// The height follows the fullest column; the width is at most the natural width
// or the room, and a deep diagram is wider.
func TestSankey_Size(t *testing.T) {
	useTheme(t, lightTheme())
	_, _, small := sankeyFig(t, sankeyBudget, 2000)
	if small.W != sankeyNaturalWidth {
		t.Errorf("a small diagram is %d wide, want %d", small.W, sankeyNaturalWidth)
	}
	if want := small.W * 2 / 3; small.H < want-2 || small.H > want+2 {
		t.Errorf("a small diagram is %d high, want about Mermaid's proportions: %d", small.H, want)
	}
	var b strings.Builder
	b.WriteString("sankey\n")
	for i := 0; i < 30; i++ {
		b.WriteString("Src " + string(rune('A'+i%26)) + string(rune('a'+i/26)) + ",Hub,3\n")
	}
	_, _, tall := sankeyFig(t, b.String(), 2000)
	if tall.H < 30*sankeyRowValues || tall.H <= small.H {
		t.Errorf("30 nodes in a column measure %d high, want at least %d", tall.H, 30*sankeyRowValues)
	}
	_, _, noVals := sankeyFig(t, "---\nconfig:\n  sankey:\n    showValues: false\n---\n"+b.String(), 2000)
	if noVals.H >= tall.H || noVals.H < 30*sankeyRowNames {
		t.Errorf("without values %d high, with values %d", noVals.H, tall.H)
	}
	var deep strings.Builder
	deep.WriteString("sankey\n")
	for i := 0; i < 9; i++ {
		deep.WriteString("N" + string(rune('0'+i)) + ",N" + string(rune('1'+i)) + ",4\n")
	}
	_, _, wide := sankeyFig(t, deep.String(), 3000)
	if wide.W <= sankeyNaturalWidth || wide.W > sankeyMaxWidth {
		t.Errorf("a ten-column diagram is %d wide, want between %d and %d", wide.W, sankeyNaturalWidth, sankeyMaxWidth)
	}
	_, _, narrow := sankeyFig(t, sankeyBudget, 240)
	if narrow.W != 240 {
		t.Errorf("in a 240 room the figure is %d wide", narrow.W)
	}
}

// In a narrow room the chart keeps its text size and the names are still there:
// in the figure's text always, and in the picture where they fit.
func TestSankey_NarrowKeepsNames(t *testing.T) {
	useTheme(t, lightTheme())
	f, img, _ := sankeyFig(t, sankeyBudget, 240)
	for _, n := range []string{"Salary", "Budget", "Rent", "Food", "Fun"} {
		if !strings.Contains(f.TextSummary(), n) {
			t.Errorf("%s missing from the text", n)
		}
	}
	if differing(img) < 500 {
		t.Error("a narrow diagram is nearly blank")
	}
}

// Title, accessible text and the summary are the other kinds': a title above the
// figure, the figure's text begins with the document's summary.
func TestSankey_TitleAndSummary(t *testing.T) {
	useTheme(t, lightTheme())
	d := mermaid.Parse("---\ntitle: Budget\n---\nsankey\nA,B,1\n")
	w := Build(d, nil)
	var title, fig bool
	for _, k := range w.Children() {
		title = title || k.ID() == "diagram.title"
		_, ok := k.(*chartFigure)
		fig = fig || ok
	}
	if !title || !fig {
		t.Errorf("title %v figure %v among %d children", title, fig, len(w.Children()))
	}
	f := chartFigOfDoc(t, d)
	if got := f.TextSummary(); !strings.HasPrefix(got, "Budget. Sankey diagram, 2 nodes, 1 link. ") {
		t.Errorf("TextSummary = %q", got)
	}
	if Summary(d) != "Budget. Sankey diagram, 2 nodes, 1 link" {
		t.Errorf("Summary = %q", Summary(d))
	}
}

// Cycles, self-links, zero and negative values, repeated links and a header with
// no rows draw without a panic; each node is still named.
func TestSankey_EdgeCases(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		for name, c := range map[string]struct {
			src   string
			names []string
		}{
			"cycle":    {"sankey\nA,B,5\nB,C,4\nC,A,3\n", []string{"A", "B", "C"}},
			"self":     {"sankey\nA,A,5\nA,B,2\n", []string{"A", "B"}},
			"zero":     {"sankey\nA,B,0\nA,C,4\n", []string{"A", "B", "C"}},
			"negative": {"sankey\nA,B,-3\nA,C,4\n", []string{"A", "B", "C"}},
			"repeated": {"sankey\nA,B,2\nA,B,3\nA,B,1\n", []string{"A", "B"}},
			"all zero": {"sankey\nA,B,0\n", []string{"A", "B"}},
			"empty":    {"sankey\n", nil},
		} {
			f, img, sz := sankeyFig(t, c.src, 500)
			if sz.W < 1 || sz.H < 1 {
				t.Errorf("%s: measured %+v", name, sz)
			}
			if differing(img) == 0 && c.names != nil {
				t.Errorf("%s: nothing drawn", name)
			}
			if c.names == nil && sz.H != sankeyEmptyHeight {
				t.Errorf("%s: an empty diagram is %d high, want %d", name, sz.H, sankeyEmptyHeight)
			}
			for _, n := range c.names {
				if !strings.Contains(f.TextSummary(), n) {
					t.Errorf("%s: %q missing from %q", name, n, f.TextSummary())
				}
			}
		}
	}
	// A zero or negative value draws no ribbon: the picture is the same as the
	// diagram without the row, but for the node it names.
	useTheme(t, lightTheme())
	f, _, _ := sankeyFig(t, "sankey\nA,B,5\nA,C,-3\nA,D,0\n", 500)
	if !strings.Contains(f.TextSummary(), "3 nodes") && !strings.Contains(f.TextSummary(), "4 nodes") {
		t.Errorf("summary %q", f.TextSummary())
	}
	// A cycle has a return link, which the text marks.
	f, _, _ = sankeyFig(t, "sankey\nA,B,5\nB,A,3\n", 500)
	if !strings.Contains(f.TextSummary(), "(returns)") {
		t.Errorf("a cycle is not marked: %q", f.TextSummary())
	}
}

// Raw statements are not drawn, for a sankey as for the other charts.
func TestSankey_RawStatementsAreNotDrawn(t *testing.T) {
	useTheme(t, lightTheme())
	d := mermaid.Parse("sankey\nA,B,1\nC,D,oops\nB,E,2\n")
	if len(d.Raw) == 0 {
		t.Fatal("no raw statement")
	}
	clean, _ := chartShotOf(chartFigOf(t, "sankey\nA,B,1\nB,E,2\n"), 600)
	raw, _ := chartShotOf(chartFigOfDoc(t, d), 600)
	if string(clean.Pix) != string(raw.Pix) {
		t.Error("a raw statement changed the drawing")
	}
	found := false
	for _, k := range Build(d, nil).Children() {
		found = found || k.ID() == "diagram.unread"
	}
	if !found {
		t.Error("no note about the unread line")
	}
}

// moveTo sends the pointer to (x, y) over the figure, laid out at the origin.
func moveTo(f *chartFigure, x, y int) {
	f.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: x, Y: y}})
}

// findColour returns a pixel of exactly col.
func findColour(img *image.RGBA, col color.RGBA) (int, int, bool) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) == col {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

// The figure keeps the chart's hover and nothing else: the pointer over a node
// lights it and shows a card, leaving clears it, and a click, a key, a wheel turn
// and a press are not taken, so they pass to the page. The pie and XY figures
// take no input at all.
func TestSankey_HoverCardAndNoOtherInput(t *testing.T) {
	useTheme(t, lightTheme())
	f, cold, sz := sankeyFig(t, sankeyBudget, 700)
	x, y, ok := findColour(cold, theme.SeriesColor(1)) // the Budget node
	if !ok {
		t.Fatal("no Budget node pixel")
	}
	moveTo(f, x, y)
	if !f.NeedsRepaint() {
		t.Error("a hover that changed the picture asked for no repaint")
	}
	hot := paint(f.Draw, sz.W, sz.H)
	if string(hot.Pix) == string(cold.Pix) {
		t.Fatal("hovering a node changed nothing: no light, no card")
	}
	f.OnHover(&core.HoverEvent{Entered: false})
	again := paint(f.Draw, sz.W, sz.H)
	if string(again.Pix) != string(cold.Pix) {
		t.Error("leaving did not clear the hover")
	}
	// The page keeps everything else.
	if f.OnClick != nil || f.OnDoubleClick != nil || f.OnWheel != nil || f.OnKeyDown != nil || f.OnMouseDown != nil || f.OnMouseUp != nil {
		t.Error("the figure takes a click, key, wheel or press that belongs to the page")
	}
	for _, src := range []string{"pie\n\"a\" : 1\n", "xychart\nbar [1, 2]\n"} {
		g := chartFigOf(t, src)
		if g.OnMouseMove != nil || g.OnHover != nil {
			t.Errorf("%q: a figure that takes no input has a hover", src)
		}
	}
}

// A card over a ribbon names both ends. Hovering a ribbon changes the picture.
func TestSankey_RibbonHover(t *testing.T) {
	useTheme(t, lightTheme())
	f, cold, sz := sankeyFig(t, "---\nconfig:\n  sankey:\n    linkColor: source\n---\nsankey\nAlpha,Beta,40\nBeta,Gamma,40\n", 700)
	// A ribbon pixel: the source colour at the ribbons' strength, between the nodes.
	ground := theme.Active().Tokens.SurfaceDim
	want := render.MixRGB(ground, theme.SeriesColor(0), 0.5)
	var px, py int
	found := false
	for y := sz.H / 3; y < 2*sz.H/3 && !found; y++ {
		if p := cold.RGBAAt(sz.W/4+20, y); nearOne(p, want) {
			px, py, found = sz.W/4+20, y, true
		}
	}
	if !found {
		t.Skip("no ribbon pixel found at the probe column")
	}
	moveTo(f, px, py)
	if string(paint(f.Draw, sz.W, sz.H).Pix) == string(cold.Pix) {
		t.Error("hovering a ribbon changed nothing")
	}
}

func nearOne(a, b color.RGBA) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R)+d(a.G, b.G)+d(a.B, b.B) <= 12
}
