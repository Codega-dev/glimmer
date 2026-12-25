package view

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// chartFigOf builds src and returns the chart figure Build made for it.
func chartFigOf(t testing.TB, src string) *chartFigure {
	t.Helper()
	d := mermaid.Parse(src)
	return chartFigOfDoc(t, d)
}

func chartFigOfDoc(t testing.TB, d *diagram.Doc) *chartFigure {
	t.Helper()
	w := Build(d, nil)
	if f, ok := w.(*chartFigure); ok {
		return f
	}
	for _, k := range w.Children() {
		if f, ok := k.(*chartFigure); ok {
			return f
		}
	}
	t.Fatalf("Build gave %T for kind %s, want a chart figure", w, d.Kind)
	return nil
}

// chartShotOf lays f out in a room maxW wide, draws it on a CPU surface and
// returns the picture and the size it took.
func chartShotOf(f *chartFigure, maxW int) (*image.RGBA, render.Size) {
	sz := f.Measure(render.Constraints{MaxW: maxW})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	return paint(f.Draw, max(sz.W, 1), max(sz.H, 1)), sz
}

// colourCount counts the pixels of img that are exactly col.
func colourCount(img *image.RGBA, col color.RGBA) int {
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y) == col {
				n++
			}
		}
	}
	return n
}

// nearCount counts the pixels of img within tol (summed over the channels) of
// col: anti-aliased marks seldom have a pixel of exactly their colour.
func nearCount(img *image.RGBA, col color.RGBA, tol int) int {
	abs := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	n := 0
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if abs(p.R, col.R)+abs(p.G, col.G)+abs(p.B, col.B) <= tol {
				n++
			}
		}
	}
	return n
}

// differing counts the pixels of img that are not the colour of its corner,
// which is the chart's panel.
func differing(img *image.RGBA) int {
	panel := img.RGBAAt(img.Bounds().Dx()/2, 3)
	n := 0
	b := img.Bounds()
	for y := b.Min.Y + 8; y < b.Max.Y-8; y++ {
		for x := b.Min.X + 8; x < b.Max.X-8; x++ {
			if img.RGBAAt(x, y) != panel {
				n++
			}
		}
	}
	return n
}

// chartCorpus lists the pie and XY chart files of both corpora.
func chartCorpus(t testing.TB) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{"mermaid-12.4.1/pie", "mermaid-12.4.1/xychart", "wiki"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", filepath.FromSlash(dir), "*.mmd"))
		if err != nil {
			t.Fatal(err)
		}
		files, _ = sweepCorpus(files)
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if k := mermaid.Parse(string(b)).Kind; k == diagram.KindPie || k == diagram.KindXYChart {
				out[dir+"/"+filepath.Base(f)] = string(b)
			}
		}
	}
	if len(out) < corpusLeastOf(80, true) {
		t.Fatalf("only %d pie and XY charts in the corpora", len(out))
	}
	return out
}

// Every pie and XY chart of both corpora builds and draws, in both themes,
// wide and narrow, without a panic; the figure never measures wider than the
// room it is given, has a height, paints something, and says what it holds.
// Under -short it runs the light theme at the first width only, so every chart
// is still built, measured, drawn and summary-checked.
func TestCharts_Corpora(t *testing.T) {
	corpus := chartCorpus(t)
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
				t.Fatalf("%s: kind %s is not drawn", name, d.Kind)
			}
			for _, maxW := range shortWidths([]int{900, 240}) {
				f := chartFigOfDoc(t, d)
				img, sz := chartShotOf(f, maxW)
				if sz.W < 1 || sz.W > maxW || sz.H < 1 {
					t.Errorf("%s at %d: measured %+v", name, maxW, sz)
					continue
				}
				if f.TextSummary() != Summary(d) || f.TextSummary() == "" {
					t.Errorf("%s: summary %q", name, f.TextSummary())
				}
				ink := 0
				for i := 3; i < len(img.Pix); i += 4 {
					if img.Pix[i] != 0 {
						ink++
					}
				}
				if ink == 0 {
					t.Errorf("%s at %d: nothing drawn", name, maxW)
				}
			}
		}
	}
}

// Raw statements are not drawn: the chart is the same with or without them, and
// the view says how many lines it left out.
func TestCharts_RawStatementsAreNotDrawn(t *testing.T) {
	for _, c := range []struct{ clean, raw string }{
		{"pie\n\"a\" : 1\n\"b\" : 2\n", "pie\n\"a\" : 1\n\"a\" : 5\n\"b\" : 2\n"},
		{"xychart\nx-axis [a, b]\nbar [1, 2]\n", "xychart\nx-axis [a, b]\nbar [1, 2]\nbar [1, oops]\n"},
	} {
		d := mermaid.Parse(c.raw)
		if len(d.Raw) == 0 {
			t.Fatalf("%q has no raw statement", c.raw)
		}
		a, _ := chartShotOf(chartFigOf(t, c.clean), 600)
		b, _ := chartShotOf(chartFigOfDoc(t, d), 600)
		if string(a.Pix) != string(b.Pix) {
			t.Errorf("%q: a raw statement changed the drawing", c.raw)
		}
		w := Build(d, nil)
		found := false
		for _, k := range w.Children() {
			found = found || k.ID() == "diagram.unread"
		}
		if !found {
			t.Errorf("%q: no note about the unread line", c.raw)
		}
	}
}

// The chart is rebuilt for a new theme, and a figure measured for a narrow room
// then a wide one gives each its own chart.
func TestChartFigure_RebuildsForThemeAndWidth(t *testing.T) {
	useTheme(t, lightTheme())
	f := chartFigOf(t, "pie\n\"a\" : 1\n\"b\" : 2\n")
	_, _ = chartShotOf(f, 600)
	first := f.chart
	_, _ = chartShotOf(f, 600)
	if f.chart != first {
		t.Error("the chart was rebuilt with nothing changed")
	}
	useTheme(t, darkTheme())
	_, _ = chartShotOf(f, 600)
	if f.chart == first {
		t.Error("the chart was not rebuilt for the dark theme")
	}
	second := f.chart
	_, _ = chartShotOf(f, 300)
	if f.chart == second {
		t.Error("the chart was not rebuilt for a narrower room")
	}
}

// ── pie ─────────────────────────────────────────────────────────────────────

// pieAngles returns, for each of the first n palette colours, the clockwise
// angle from 12 o'clock of the centroid of its pixels in the ring (the pixels
// left of x < limit, which excludes the legend), and the pixel count.
func pieAngles(img *image.RGBA, n, limit int) (angles []float64, counts []int) {
	type acc struct{ x, y, n float64 }
	sums := make([]acc, n)
	var all acc
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < min(limit, img.Bounds().Dx()); x++ {
			p := img.RGBAAt(x, y)
			for i := range sums {
				if p == theme.SeriesColor(i) {
					sums[i].x += float64(x)
					sums[i].y += float64(y)
					sums[i].n++
					all.x += float64(x)
					all.y += float64(y)
					all.n++
				}
			}
		}
	}
	cx, cy := all.x/all.n, all.y/all.n
	for _, s := range sums {
		counts = append(counts, int(s.n))
		if s.n == 0 {
			angles = append(angles, math.NaN())
			continue
		}
		a := math.Atan2(s.x/s.n-cx, -(s.y/s.n - cy)) // 0 at the top, clockwise
		angles = append(angles, math.Mod(a+2*math.Pi, 2*math.Pi))
	}
	return
}

// Slices run clockwise from the top in the order of the text, each in the
// colour of its place in the text.
func TestPie_SlicesRunClockwiseFromTheTopInPaletteOrder(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		f := chartFigOf(t, "pie\n\"a\" : 30\n\"b\" : 30\n\"c\" : 30\n\"d\" : 30\n")
		img, sz := chartShotOf(f, 640)
		angles, counts := pieAngles(img, 4, sz.W/2)
		for i, a := range angles {
			if math.IsNaN(a) || counts[i] < 2000 {
				t.Fatalf("slice %d: %d pixels in its colour", i, counts[i])
			}
			// Quarter i is centred at 45, 135, 225, 315 degrees.
			if want := (float64(i)*90 + 45) * math.Pi / 180; math.Abs(a-want) > 0.15 {
				t.Errorf("slice %d centred at %.2f rad, want %.2f", i, a, want)
			}
		}
	}
}

// The percents are rounded one by one, as Mermaid rounds them, and a slice under
// one percent is not drawn but keeps its legend row.
func TestPie_PercentsAndSmallSlices(t *testing.T) {
	useTheme(t, lightTheme())
	for _, c := range []struct{ src, want string }{
		{"pie\n\"a\" : 1\n\"b\" : 1\n\"c\" : 1\n", "a 1 (33%), b 1 (33%), c 1 (33%)"},
		{"pie\n\"a\" : 1\n\"b\" : 7\n", "a 1 (13%), b 7 (88%)"},
		{"pie\n\"only\" : 5\n", "only 5 (100%)"},
		{"pie\n\"a\" : 900\n\"b\" : 4\n\"c\" : 96\n\"z\" : 0\n", "a 900 (90%), c 96 (10%)"},
	} {
		f := chartFigOf(t, c.src)
		_, _ = chartShotOf(f, 640)
		if got := f.chart.TextSummary(); !strings.Contains(got, c.want) {
			t.Errorf("%q: summary %q, want it to contain %q", c.src, got, c.want)
		}
	}
	// The small and zero slices keep their legend rows, and their colours stay
	// those of their place in the text.
	f := chartFigOf(t, "pie\n\"a\" : 900\n\"b\" : 4\n\"z\" : 0\n\"c\" : 96\n")
	img, sz := chartShotOf(f, 640)
	_, counts := pieAngles(img, 4, sz.W)
	if counts[2] == 0 || counts[2] > 400 { // a legend swatch, no slice
		t.Errorf("the zero slice's colour has %d pixels, want just its legend swatch", counts[2])
	}
	if counts[3] < 1000 {
		t.Errorf("the fourth slice has %d pixels in the colour of its place, want a slice of it", counts[3])
	}
}

// One slice fills the ring; all zeros leave the outline and the legend; no
// slices at all leave the outline.
func TestPie_EdgeCases(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		img, sz := chartShotOf(chartFigOf(t, "pie\n\"only\" : 3\n"), 640)
		if got, want := img.RGBAAt(sz.W/4, sz.H/2), theme.SeriesColor(0); got != want {
			t.Errorf("one slice: pixel %v at the middle of the ring, want %v", got, want)
		}
		zeros, zsz := chartShotOf(chartFigOf(t, "pie\n\"a\" : 0\n\"b\" : 0\n"), 640)
		if n := colourCount(zeros, theme.SeriesColor(0)); n == 0 || n > 400 {
			t.Errorf("all zeros: %d pixels in the first colour, want just the legend swatch", n)
		}
		if n := colourCount(zeros, theme.Active().Tokens.Outline); n < 100 {
			t.Errorf("all zeros: %d outline pixels", n)
		}
		if zsz.H < 100 {
			t.Errorf("all zeros: height %d", zsz.H)
		}
		empty, esz := chartShotOf(chartFigOf(t, "pie\n"), 640)
		if n := colourCount(empty, theme.Active().Tokens.Outline); n < 100 || esz.H < 100 {
			t.Errorf("no slices: %d outline pixels, height %d", n, esz.H)
		}
	}
}

// Thirty slices, tiny ones among them, and names longer than the room draw
// inside the room they are given.
func TestPie_ManyTinyAndLong(t *testing.T) {
	var b strings.Builder
	b.WriteString("pie showData\n")
	for i := 0; i < 30; i++ {
		b.WriteString("\"slice number " + string(rune('A'+i%26)) + string(rune('a'+i/26)) + "\" : " + []string{"1", "5", "200", "3"}[i%4] + "\n")
	}
	b.WriteString("\"" + strings.Repeat("a name far longer than any legend has room for ", 6) + "\" : 40\n")
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		for _, w := range []int{900, 400, 220} {
			f := chartFigOf(t, b.String())
			img, sz := chartShotOf(f, w)
			if sz.W > w || sz.H < 200 {
				t.Errorf("at %d: measured %+v", w, sz)
			}
			if img.Bounds().Dx() != sz.W {
				t.Errorf("image %v for size %+v", img.Bounds(), sz)
			}
		}
	}
}

// The settings the text carries reach the chart, and a value out of range is
// Mermaid's default.
func TestPie_Settings(t *testing.T) {
	useTheme(t, lightTheme())
	arc := func(settings, header string, w int) (charts.Layer, *charts.Chart) {
		f := chartFigOf(t, "---\nconfig:\n  pie:\n"+settings+"---\n"+header+"\n\"a\" : 1\n\"b\" : 2\n")
		_, _ = chartShotOf(f, w)
		return f.chart.Layers[0], f.chart
	}
	l, _ := arc("    donutHole: 0.5\n    textPosition: 0.3\n    legendPosition: left\n    highlightSlice: b\n", "pie showData", 700)
	if l.InnerRadius != 0.5 || l.Arc.LabelAt != 0.3 || l.Arc.Side != charts.LegendLeft || l.Arc.Highlight != "b" || l.Arc.Legend != charts.ArcLegendValue {
		t.Errorf("layer %+v", l)
	}
	for _, c := range []struct {
		settings string
		check    func(charts.Layer) bool
		what     string
	}{
		{"    donutHole: 0.95\n", func(l charts.Layer) bool { return l.InnerRadius == 0 }, "a hole past 0.9 is none"},
		{"    donutHole: -1\n", func(l charts.Layer) bool { return l.InnerRadius == 0 }, "a negative hole is none"},
		{"    textPosition: 0\n", func(l charts.Layer) bool { return l.Arc.LabelAt > 0 && l.Arc.LabelAt < 0.01 }, "position 0 is the centre, not unset"},
		{"    textPosition: 5\n", func(l charts.Layer) bool { return l.Arc.LabelAt == 1 }, "a position past the rim is the rim"},
		{"    textPosition: -2\n", func(l charts.Layer) bool { return l.Arc.LabelAt == 0.75 }, "a negative position is the default"},
		{"    highlightSlice: hover\n", func(l charts.Layer) bool { return l.Arc.Highlight == "" }, "hover pulls out nothing"},
		{"    legendPosition: sideways\n", func(l charts.Layer) bool { return l.Arc.Side == charts.LegendRight }, "an unknown side is the right"},
		{"", func(l charts.Layer) bool { return l.Arc.LabelAt == 0.75 && l.Arc.Legend == charts.ArcLegendNames }, "defaults"},
	} {
		if l, _ := arc(c.settings, "pie", 700); !c.check(l) {
			t.Errorf("%s: layer %+v", c.what, l)
		}
	}
	for _, side := range []struct {
		pos  string
		want charts.LegendSide
	}{{"top", charts.LegendTop}, {"bottom", charts.LegendBottom}, {"center", charts.LegendCenter}} {
		if l, _ := arc("    legendPosition: "+side.pos+"\n", "pie", 700); l.Arc.Side != side.want {
			t.Errorf("legendPosition %s gave side %v", side.pos, l.Arc.Side)
		}
	}
	// In a narrow room a legend at the side goes below the ring; top, bottom and
	// the centre stay.
	if l, _ := arc("", "pie", 300); l.Arc.Side != charts.LegendBottom {
		t.Errorf("narrow right legend: side %v, want bottom", l.Arc.Side)
	}
	if l, _ := arc("    legendPosition: left\n", "pie", 300); l.Arc.Side != charts.LegendBottom {
		t.Errorf("narrow left legend: side %v, want bottom", l.Arc.Side)
	}
	if l, _ := arc("    legendPosition: top\n", "pie", 300); l.Arc.Side != charts.LegendTop {
		t.Errorf("narrow top legend: side %v, want top", l.Arc.Side)
	}
}

// A pie takes its natural width at most, the height its ring and legend need,
// and in a narrow room a taller figure for the legend under the ring.
func TestPie_Size(t *testing.T) {
	useTheme(t, lightTheme())
	src := "pie\n\"Dogs\" : 386\n\"Cats\" : 85\n\"Rats\" : 15\n\"Rabbits\" : 40\n"
	wide := chartFigOf(t, src).Measure(render.Constraints{MaxW: 2000})
	if wide.W != pieNaturalWidth {
		t.Errorf("wide width %d, want %d", wide.W, pieNaturalWidth)
	}
	mid := chartFigOf(t, src).Measure(render.Constraints{MaxW: 500})
	narrow := chartFigOf(t, src).Measure(render.Constraints{MaxW: 260})
	if mid.W != 500 || narrow.W != 260 {
		t.Errorf("widths %d and %d, want the rooms given", mid.W, narrow.W)
	}
	if narrow.H <= mid.H {
		t.Errorf("narrow height %d not taller than %d: the legend should be under the ring", narrow.H, mid.H)
	}
	if wide.H < 300 || wide.H > 420 {
		t.Errorf("wide height %d, want about the ring's", wide.H)
	}
}

// ── XY chart ────────────────────────────────────────────────────────────────

func xyFig(t testing.TB, src string, w int) (*chartFigure, *image.RGBA) {
	t.Helper()
	f := chartFigOf(t, src)
	img, _ := chartShotOf(f, w)
	return f, img
}

// Series are layers in the order of their statements, bars and lines as written.
func TestXY_LayersFollowStatementOrder(t *testing.T) {
	useTheme(t, lightTheme())
	f, _ := xyFig(t, "xychart\nx-axis [a, b, c]\nbar \"one\" [1, 2, 3]\nline \"two\" [3, 2, 1]\nbar [2, 2, 2]\nline [1, 1, 1]\n", 700)
	var marks []charts.Mark
	var names []string
	var unlisted []bool
	for _, l := range f.chart.Layers {
		marks = append(marks, l.Mark)
		names = append(names, l.Label)
		unlisted = append(unlisted, l.NoLegend)
	}
	want := []charts.Mark{charts.MarkBar, charts.MarkLine, charts.MarkBar, charts.MarkLine}
	for i := range want {
		if marks[i] != want[i] {
			t.Fatalf("marks %v, want %v", marks, want)
		}
	}
	if names[0] != "one" || names[1] != "two" || names[2] != "" || !unlisted[2] || !unlisted[3] || unlisted[0] {
		t.Errorf("names %v unlisted %v", names, unlisted)
	}
}

// Several bar series stand side by side in their category in text order, so no
// series hides another: the first series' colour shows left of the second's in
// the same category, and both have as many pixels as bars of that width.
func TestXY_SeveralBarSeriesStandSideBySide(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		src := "xychart\nx-axis [a]\ny-axis 0 --> 10\nbar \"big\" [10]\nbar \"small\" [4]\n"
		_, img := xyFig(t, src, 400)
		big, small := theme.SeriesColor(0), theme.SeriesColor(1)
		nb, ns := colourCount(img, big), colourCount(img, small)
		if nb == 0 || ns == 0 {
			t.Fatalf("big %d small %d pixels", nb, ns)
		}
		// Equal widths, heights 10 and 4: the areas stand as 5 to 2.
		if ratio := float64(ns) / float64(nb); ratio < 0.3 || ratio > 0.5 {
			t.Errorf("small/big area %.2f, want about 0.4 for two bars side by side", ratio)
		}
		// Left to right: the big bar's pixels lie left of the small one's.
		var bx, sx float64
		var bn, sn int
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); x++ {
				switch img.RGBAAt(x, y) {
				case big:
					bx += float64(x)
					bn++
				case small:
					sx += float64(x)
					sn++
				}
			}
		}
		if bx/float64(bn) >= sx/float64(sn) {
			t.Error("the series are not in text order, left to right")
		}
	}
}

// A horizontal chart grows with its bar series so its bars stay readable.
func TestXY_HorizontalGrowsWithSeries(t *testing.T) {
	useTheme(t, lightTheme())
	one := chartFigOf(t, "xychart horizontal\nx-axis [a, b, c, d, e, f]\nbar [1, 2, 3, 4, 5, 6]\n").Measure(render.Constraints{MaxW: 700})
	four := chartFigOf(t, "xychart horizontal\nx-axis [a, b, c, d, e, f]\nbar [1, 2, 3, 4, 5, 6]\nbar [1, 2, 3, 4, 5, 6]\nbar [1, 2, 3, 4, 5, 6]\nbar [1, 2, 3, 4, 5, 6]\n").Measure(render.Constraints{MaxW: 700})
	if four.H <= one.H {
		t.Errorf("four series %d high, one series %d", four.H, one.H)
	}
}

// Lines are over every bar whatever the statement order, ringed in the panel
// colour where bars are; bars keep text order among themselves.
func TestXY_LinesOverBarsWithCasing(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		f, _ := xyFig(t, "xychart\nx-axis [a, b]\nline \"l\" [5, 5]\nbar \"b1\" [9, 9]\nbar \"b2\" [8, 8]\n", 600)
		if !f.chart.LinesOnTop || !f.chart.LineCasing {
			t.Error("lines are not drawn on top with a casing")
		}
		if f.chart.Layers[0].Mark != charts.MarkLine || f.chart.Layers[1].Label != "b1" || f.chart.Layers[2].Label != "b2" {
			t.Errorf("layers not in text order: %+v", f.chart.Layers)
		}
	}
}

// Orientation: the header's word, else the setting, else vertical.
func TestXY_Orientation(t *testing.T) {
	useTheme(t, lightTheme())
	for _, c := range []struct {
		src  string
		want bool
	}{
		{"xychart\nbar [1, 2]\n", false},
		{"xychart horizontal\nbar [1, 2]\n", true},
		{"xychart vertical\nbar [1, 2]\n", false},
		{"---\nconfig:\n  xyChart:\n    chartOrientation: horizontal\n---\nxychart\nbar [1, 2]\n", true},
		{"---\nconfig:\n  xyChart:\n    chartOrientation: horizontal\n---\nxychart vertical\nbar [1, 2]\n", false},
	} {
		f, _ := xyFig(t, c.src, 700)
		if f.chart.Horizontal != c.want {
			t.Errorf("%q: horizontal %v, want %v", c.src, f.chart.Horizontal, c.want)
		}
	}
	// A horizontal chart grows with its categories; a vertical one does not.
	cats := make([]string, 30)
	vals := make([]string, 30)
	for i := range cats {
		cats[i], vals[i] = "c"+string(rune('a'+i%26))+string(rune('a'+i/26)), "5"
	}
	body := "x-axis [" + strings.Join(cats, ", ") + "]\nbar [" + strings.Join(vals, ", ") + "]\n"
	few := chartFigOf(t, "xychart horizontal\nx-axis [a, b, c]\nbar [1, 2, 3]\n").Measure(render.Constraints{MaxW: 700})
	many := chartFigOf(t, "xychart horizontal\n"+body).Measure(render.Constraints{MaxW: 700})
	flat := chartFigOf(t, "xychart\n"+body).Measure(render.Constraints{MaxW: 700})
	if many.H <= few.H || flat.H != few.H {
		t.Errorf("heights: horizontal few %d many %d, vertical many %d", few.H, many.H, flat.H)
	}
}

// Axes: categories are bands; a range is linear unless a bar needs slots; a
// written y range is pinned, a derived one left to the chart.
func TestXY_AxesAndRanges(t *testing.T) {
	useTheme(t, lightTheme())
	nan := func(v float64) bool { return math.IsNaN(v) }
	f, _ := xyFig(t, "xychart\nx-axis \"Month\" [a, b]\ny-axis \"Total\" 5 --> 50\nline [1, 2]\n", 700)
	c := f.chart
	if c.XScale != charts.ScaleBand || c.XTitle != "Month" || c.YTitle != "Total" || c.YMin != 5 || c.YMax != 50 {
		t.Errorf("categories + written y: x %v titles %q %q y %v..%v", c.XScale, c.XTitle, c.YTitle, c.YMin, c.YMax)
	}
	f, _ = xyFig(t, "xychart\nx-axis 2000 --> 2010\nline [1, 5, 3]\n", 700)
	c = f.chart
	if c.XScale != charts.ScaleLinear || !nan(c.YMin) || !nan(c.YMax) {
		t.Errorf("range + derived y: x %v y %v..%v", c.XScale, c.YMin, c.YMax)
	}
	fr := c.Frames()[0]
	xf, _ := fr.Field("x0")
	if xf.Num(0) != 2000 || xf.Num(1) != 2005 || xf.Num(2) != 2010 {
		t.Errorf("derived x values %v %v %v, want 2000 2005 2010", xf.Num(0), xf.Num(1), xf.Num(2))
	}
	f, _ = xyFig(t, "xychart\nbar [3, 4, 5]\n", 700)
	c = f.chart
	xf, _ = c.Frames()[0].Field("x0")
	if c.XScale != charts.ScaleBand || xf.Kind.String() != "string" {
		t.Errorf("a bar on a derived x axis: scale %v, x field %v", c.XScale, xf.Kind)
	}
	cats := c.Frames()[0].Fields[0]
	if cats.Str(0) != "1" || cats.Str(2) != "3" {
		t.Errorf("derived categories %q %q %q, want 1 2 3", cats.Str(0), cats.Str(1), cats.Str(2))
	}
	// A line and a bar on a written range: slots named for the values.
	f, _ = xyFig(t, "xychart\nx-axis 1 --> 3\nbar [1, 2, 3]\nline [3, 2, 1]\n", 700)
	if f.chart.XScale != charts.ScaleBand {
		t.Errorf("bars on a range axis: scale %v, want bands", f.chart.XScale)
	}
}

// A series shorter than the categories stops, a longer one is cut to them, a
// single point draws, and negative values are kept.
func TestXY_SeriesLengthsOnePointAndNegatives(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		f, _ := xyFig(t, "xychart\nx-axis [a, b, c, d]\nbar \"short\" [1, 2]\nline \"long\" [1, 2, 3, 4, 5, 6]\nbar \"neg\" [-4, 3, -2, 1]\n", 700)
		frames := f.chart.Frames()
		if len(frames) != 3 {
			t.Fatalf("%d frames", len(frames))
		}
		y0, _ := frames[0].Field("y0")
		y1, _ := frames[1].Field("y1")
		y2, _ := frames[2].Field("y2")
		if frames[0].Len() != 4 || !math.IsNaN(y0.Num(2)) || !math.IsNaN(y0.Num(3)) || y0.Num(1) != 2 {
			t.Errorf("short series: len %d values %v %v %v", frames[0].Len(), y0.Num(1), y0.Num(2), y0.Num(3))
		}
		if frames[1].Len() != 4 || y1.Num(3) != 4 {
			t.Errorf("long series: len %d last %v, want cut to 4 / 4", frames[1].Len(), y1.Num(3))
		}
		if y2.Num(0) != -4 || y2.Num(2) != -2 {
			t.Errorf("negatives became %v %v", y2.Num(0), y2.Num(2))
		}
		// One point: a marker on a chart of its own.
		img, _ := chartShotOf(chartFigOf(t, "xychart\nx-axis [only]\nline [7]\n"), 500)
		if n := nearCount(img, theme.Active().Tokens.Primary, 60); n < 8 {
			t.Errorf("a single point drew %d pixels", n)
		}
	}
}

// A chart with no series draws its axes, the panel and no marks.
func TestXY_NoSeries(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		for _, src := range []string{"xychart\n", "xychart horizontal\ntitle \"Nothing\"\nx-axis [a, b]\n", "xychart\nbar []\n"} {
			f, img := xyFig(t, src, 500)
			if len(f.chart.Layers) != 0 {
				t.Errorf("%q: %d layers", src, len(f.chart.Layers))
			}
			if n := differing(img); n < 300 {
				t.Errorf("%q: %d pixels of axes and labels", src, n)
			}
			if nearCount(img, theme.Active().Tokens.Primary, 60) != 0 {
				t.Errorf("%q: marks without series", src)
			}
		}
	}
}

// Data labels, legend and title settings.
func TestXY_LabelsLegendAndTitleSettings(t *testing.T) {
	useTheme(t, lightTheme())
	cfg := func(settings string) string {
		return "---\nconfig:\n  xyChart:\n" + settings + "---\nxychart\ntitle \"T\"\nx-axis [a, b]\nbar \"B\" [1, 2]\nline \"L\" [3 \"x\", 4 \"y\"]\n"
	}
	f, _ := xyFig(t, cfg(""), 700)
	if f.chart.Layers[0].Values != charts.ValuesNone || f.chart.Layers[1].LabelBy == "" || !f.chart.ShowLegend {
		t.Errorf("defaults: %+v legend %v", f.chart.Layers, f.chart.ShowLegend)
	}
	f, _ = xyFig(t, cfg("    showDataLabel: true\n"), 700)
	if f.chart.Layers[0].Values != charts.ValuesInside || f.chart.Layers[1].Values != charts.ValuesNone {
		t.Errorf("showDataLabel: bar %v line %v, want inside and none", f.chart.Layers[0].Values, f.chart.Layers[1].Values)
	}
	f, _ = xyFig(t, cfg("    showDataLabel: true\n    showDataLabelOutsideBar: true\n"), 700)
	if f.chart.Layers[0].Values != charts.ValuesOutside {
		t.Errorf("outside: %v", f.chart.Layers[0].Values)
	}
	f, _ = xyFig(t, cfg("    showDataLabelOutsideBar: true\n"), 700)
	if f.chart.Layers[0].Values != charts.ValuesNone {
		t.Error("outside without showDataLabel wrote values")
	}
	f, _ = xyFig(t, cfg("    showLegend: false\n"), 700)
	if f.chart.ShowLegend {
		t.Error("showLegend false left the legend on")
	}
	// The line's point labels are the frame's text column.
	fr := f.chart.Frames()[1]
	lf, ok := fr.Field("l1")
	if !ok || lf.Str(0) != "x" || lf.Str(1) != "y" {
		t.Errorf("point labels %v", lf)
	}
	// The title is the document's, drawn by Build above the chart, unless the
	// setting turns it off.
	titled := func(src string) bool {
		for _, k := range Build(mermaid.Parse(src), nil).Children() {
			if k.ID() == "diagram.title" {
				return true
			}
		}
		return false
	}
	if !titled(cfg("")) || titled(cfg("    showTitle: false\n")) {
		t.Error("title shown or hidden wrongly")
	}
	if !titled("pie title P\n\"a\" : 1\n") {
		t.Error("a pie lost its title")
	}
}

// The figure takes at most Mermaid's 700 by 500, the room it is given when that
// is less, never under its minimum height, and keeps the aspect between.
func TestXY_Size(t *testing.T) {
	useTheme(t, lightTheme())
	src := "xychart\nx-axis [a, b]\nbar [1, 2]\n"
	for _, c := range []struct{ maxW, w, h int }{{2000, 700, 500}, {700, 700, 500}, {560, 560, 400}, {360, 360, 260}, {120, 120, 260}} {
		sz := chartFigOf(t, src).Measure(render.Constraints{MaxW: c.maxW})
		if sz.W != c.w || sz.H != c.h {
			t.Errorf("maxW %d: measured %+v, want %dx%d", c.maxW, sz, c.w, c.h)
		}
	}
	if sz := chartFigOf(t, src).Measure(render.Constraints{}); sz.W != 700 {
		t.Errorf("no limit: width %d, want 700", sz.W)
	}
}
