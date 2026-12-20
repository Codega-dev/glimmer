package charts

import (
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// barFrame is one bar series over named categories.
func barFrame(name string, cats []string, vals ...float64) data.Frame {
	return data.NewFrame(name, data.StringField("c"+name, cats), data.NumberField("v"+name, vals))
}

// barChart is a chart of one bar layer per frame given, each over its own
// category and value columns.
func barChart(horizontal bool, frames ...data.Frame) *Chart {
	c := NewChart("bars")
	c.XScale = ScaleBand
	c.Horizontal = horizontal
	c.ShowCrosshair, c.ZoomX, c.ShowLegend, c.ShowGrid = false, false, false, false
	c.Layers = nil
	for _, fr := range frames {
		c.Layers = append(c.Layers, Layer{Mark: MarkBar, X: "c" + fr.Name, Y: "v" + fr.Name, Label: fr.Name})
	}
	c.SetFrames(frames...)
	return c
}

func TestPainterSwapTransposes(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		surf := canvas.NewCPUSurface(80, 80)
		red := color.RGBA{R: 255, A: 255}
		p := painter{s: surf, swap: true}
		// Passed as (position, value): a vertical run in mark space becomes a
		// horizontal one on the surface.
		p.line(10, 20, 10, 60, 3, red)
		p.rects([]render.Rect{{X: 40, Y: 5, W: 10, H: 30}}, red)
		img := surf.Image()
		if img.RGBAAt(40, 10) != red {
			t.Errorf("no ink at (40,10) for the transposed line: %v", img.RGBAAt(40, 10))
		}
		if img.RGBAAt(10, 55).A != 0 {
			t.Error("ink at the untransposed place (10,55)")
		}
		if got := img.RGBAAt(20, 45); got != red {
			t.Errorf("transposed rect missing at (20,45): %v", got)
		}
		if got := img.RGBAAt(45, 20); got == red {
			t.Errorf("untransposed rect ink at (45,20)")
		}
	})
}

func TestHorizontal_ScalesRunDownAndAcross(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		c := barChart(true, barFrame("a", []string{"one", "two", "three"}, 3, 9, 6))
		c.ShowXAxis, c.ShowYAxis = true, true
		renderChart(c, 480, 300)
		g := c.geometry()
		if g.xs.kind != ScaleBand || g.xs.px0 != float64(g.plot.Y) || g.xs.px1 != float64(g.plot.Y+g.plot.H) {
			t.Fatalf("position scale %+v does not run down the plot %v", g.xs, g.plot)
		}
		if g.ys.px0 != float64(g.plot.X) || g.ys.px1 != float64(g.plot.X+g.plot.W) {
			t.Fatalf("value scale %+v does not run across the plot %v", g.ys, g.plot)
		}
		if !(g.xs.bandCenter(0) < g.xs.bandCenter(1) && g.xs.bandCenter(1) < g.xs.bandCenter(2)) {
			t.Error("categories do not run top to bottom")
		}
		// The left gutter holds the widest category name.
		if need := render.MeasureUITextWidthSmall("three"); g.plot.X < need {
			t.Errorf("left gutter %d is narrower than the widest name %d", g.plot.X, need)
		}
		if len(g.xTicks) != 3 || len(g.yTicks) < 2 {
			t.Errorf("ticks: %d position, %d value", len(g.xTicks), len(g.yTicks))
		}
	})
}

// A horizontal bar grows rightward from the baseline to its value, and a negative
// one leftward.
func TestHorizontal_BarsGrowRightward(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		c := barChart(true, barFrame("a", []string{"p", "q", "r"}, 40, -20, 10))
		img := renderChart(c, 480, 300)
		g := c.geometry()
		tk := theme.Active().Tokens
		col := c.seriesColor(c.resolved[0], chartPaletteFor(tk), tk)
		zero := g.ys.project(0)
		for i, v := range []float64{40, -20, 10} {
			y := int(g.xs.bandCenter(i))
			end := g.ys.project(v)
			lo, hi := math.Min(zero, end), math.Max(zero, end)
			for x := int(lo) + 2; x < int(hi)-2; x += 3 {
				if img.RGBAAt(x, y) != col {
					t.Fatalf("bar %d: no bar colour at x=%d (bar spans %.0f to %.0f): %v", i, x, lo, hi, img.RGBAAt(x, y))
				}
			}
			for _, x := range []int{int(lo) - 6, int(hi) + 6} {
				if img.RGBAAt(x, y) == col {
					t.Errorf("bar %d: bar colour beyond its ends at x=%d", i, x)
				}
			}
		}
	})
}

// A line on a horizontal chart runs top to bottom through its points.
func TestHorizontal_LinesRunTopToBottom(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		c := NewChart("line")
		c.Horizontal, c.XScale = true, ScaleBand
		c.ShowLegend, c.ShowGrid, c.ShowCrosshair = false, false, false
		c.Layers = []Layer{{Mark: MarkLine, X: "c", Y: "v"}}
		c.SetFrames(data.NewFrame("f", data.StringField("c", []string{"a", "b", "c", "d"}), data.NumberField("v", []float64{1, 4, 2, 8})))
		img := renderChart(c, 480, 300)
		g := c.geometry()
		tk := theme.Active().Tokens
		col := c.seriesColor(c.resolved[0], chartPaletteFor(tk), tk)
		for i, v := range []float64{1, 4, 2, 8} {
			x, y := int(g.ys.project(v)), int(g.xs.bandCenter(i))
			found := false
			for dx := -2; dx <= 2 && !found; dx++ {
				for dy := -2; dy <= 2 && !found; dy++ {
					found = img.RGBAAt(x+dx, y+dy) == col
				}
			}
			if !found {
				t.Errorf("point %d (value %v) has no line ink near (%d,%d)", i, v, x, y)
			}
		}
	})
}

// Bar series stand side by side in their category, in layer order, vertical and
// horizontal; past the least width the bars spread over the slot, overlapping
// one another inside their own category and nothing outside it.
func TestGroupedBars(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		cats := []string{"a", "b"}
		for _, horizontal := range []bool{false, true} {
			c := barChart(horizontal, barFrame("one", cats, 10, 10), barFrame("two", cats, 4, 4))
			img := renderChart(c, 480, 300)
			g := c.geometry()
			tk := theme.Active().Tokens
			st := chartPaletteFor(tk)
			col0, col1 := c.seriesColor(c.resolved[0], st, tk), c.seriesColor(c.resolved[1], st, tk)
			lo, hi := g.xs.bandExtent(0)
			mid := (lo + hi) / 2
			val := g.ys.project(3)
			at := func(across float64) color.RGBA {
				if horizontal {
					return img.RGBAAt(int(val), int(across))
				}
				return img.RGBAAt(int(across), int(val))
			}
			if at(lo+(mid-lo)/2) != col0 || at(mid+(hi-mid)/2) != col1 {
				t.Errorf("horizontal=%v: series not side by side in text order: %v %v", horizontal, at(lo+(mid-lo)/2), at(mid+(hi-mid)/2))
			}
			// The shorter bar leaves the taller one visible beyond its end.
			beyond := g.ys.project(7)
			x, y := int(beyond), int(lo+(mid-lo)/2)
			if !horizontal {
				x, y = y, x
			}
			if img.RGBAAt(x, y) != col0 {
				t.Errorf("horizontal=%v: the first series is hidden: %v", horizontal, img.RGBAAt(x, y))
			}
		}
		// Many series: each bar keeps the least width, stays inside its category.
		cs := make([]string, 8)
		for i := range cs {
			cs[i] = string(rune('a' + i))
		}
		var frames []data.Frame
		for i := 0; i < 40; i++ {
			frames = append(frames, barFrame(string(rune('A'+i%26))+string(rune('a'+i/26)), cs, 1, 2, 3, 4, 5, 6, 7, 8))
		}
		c := barChart(false, frames...)
		renderChart(c, 480, 300)
		g := c.geometry()
		groups, idx := c.barGrouping()
		minW := theme.Active().Tokens.Space(0.75)
		for ci := range cs {
			lo, hi := g.xs.bandExtent(ci)
			for _, s := range c.resolved {
				rects, _ := barRectsIdx(s, g.xs, g.ys, idx[s.srcKey], groups, c.BarPad)
				r := rects[ci]
				if float64(r.X) < lo-1 || float64(r.X+r.W) > hi+1 {
					t.Fatalf("category %d: bar %v leaves its slot [%.1f, %.1f]", ci, r, lo, hi)
				}
				if r.W < minW-1 {
					t.Fatalf("bar %v narrower than the least width %d", r, minW)
				}
			}
		}
	})
}

// LinesOnTop paints lines over bars whatever the layer order; LineCasing rings
// a line in the panel colour where there are bars and only there.
func TestLinesOnTopAndCasing(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		mk := func(lineFirst bool) *Chart {
			c := NewChart("mix")
			c.XScale = ScaleBand
			c.ShowLegend, c.ShowGrid, c.ShowCrosshair, c.ZoomX = false, false, false, false
			bar := Layer{Mark: MarkBar, X: "cb", Y: "vb"}
			line := Layer{Mark: MarkLine, X: "cl", Y: "vl"}
			if lineFirst {
				c.Layers = []Layer{line, bar}
			} else {
				c.Layers = []Layer{bar, line}
			}
			cats := []string{"a", "b", "c"}
			c.SetFrames(
				data.NewFrame("b", data.StringField("cb", cats), data.NumberField("vb", []float64{10, 10, 10})),
				data.NewFrame("l", data.StringField("cl", cats), data.NumberField("vl", []float64{5, 5, 5})))
			return c
		}
		tk := theme.Active().Tokens
		st := chartPaletteFor(tk)
		probe := func(c *Chart) (color.RGBA, color.RGBA) {
			img := renderChart(c, 400, 240)
			g := c.geometry()
			y := int(g.ys.project(5))
			x := int(g.xs.bandCenter(1))
			var lc color.RGBA
			for _, s := range c.resolved {
				if s.layer.Mark == MarkLine {
					lc = c.seriesColor(s, st, tk)
				}
			}
			return img.RGBAAt(x, y), lc
		}
		c := mk(true)
		if got, lc := probe(c); got == lc {
			t.Log("a line first is already over the bar here:", got) // paint order alone would hide it
		}
		c = mk(true)
		c.LinesOnTop = true
		if got, lc := probe(c); got != lc {
			t.Errorf("LinesOnTop: pixel %v on the line, want its colour %v", got, lc)
		}
		// Casing: a pixel above the line is the panel colour, and only with bars.
		ground := c.Fill.Or(chartSurfaceFill(tk))
		cased := mk(false)
		cased.LinesOnTop, cased.LineCasing = true, true
		img := renderChart(cased, 400, 240)
		g := cased.geometry()
		x, y := int(g.xs.bandCenter(1))+15, int(g.ys.project(5)) // off the dot, on the line
		found := false
		for dy := -5; dy <= -1 && !found; dy++ {
			p := img.RGBAAt(x, y+dy)
			d := func(a, b uint8) int { return int(max(a, b) - min(a, b)) }
			found = d(p.R, ground.R)+d(p.G, ground.G)+d(p.B, ground.B) < 12 && p != img.RGBAAt(x, y+dy-6)
		}
		if !found {
			t.Error("no panel-coloured casing above the line where bars are")
		}
		plain := mk(false)
		plain.LinesOnTop = true
		a := renderChart(plain, 400, 240)
		bare := NewChart("l")
		bare.XScale = ScaleBand
		bare.ShowLegend, bare.ShowGrid, bare.ShowCrosshair, bare.ZoomX = false, false, false, false
		bare.Layers = []Layer{{Mark: MarkLine, X: "c", Y: "v"}}
		bare.SetFrames(data.NewFrame("f", data.StringField("c", []string{"a", "b"}), data.NumberField("v", []float64{1, 2})))
		b := renderChart(bare, 400, 240)
		bare.LineCasing = true
		bare.haveGeom = false
		bare.Repaint()
		c2 := renderChart(bare, 400, 240)
		if string(b.Pix) != string(c2.Pix) {
			t.Error("LineCasing changed a chart with no bars")
		}
		_ = a
	})
}

func TestFormatLabelValue(t *testing.T) {
	for _, c := range []struct {
		v    float64
		want string
	}{{0, "0"}, {5, "5"}, {-5, "-5"}, {1.5, "1.5"}, {42.96, "42.96"}, {0.1 + 0.2, "0.3"}, {11000, "11000"}, {-0.001, "0"}, {math.NaN(), ""}, {math.Inf(1), ""}, {1234567.891, "1234567.89"}} {
		if got := formatLabelValue(c.v); got != c.want {
			t.Errorf("formatLabelValue(%v) = %q, want %q", c.v, got, c.want)
		}
	}
}

// FullNumbers writes numeric tick labels in full, on either axis, leaving band
// ticks alone.
func TestFullNumbers(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		for _, horizontal := range []bool{false, true} {
			c := barChart(horizontal, barFrame("a", []string{"x", "y"}, 4000, 11000))
			renderChart(c, 600, 400)
			compact := false
			for _, tk := range c.geometry().yTicks {
				compact = compact || tk.label == "11k" || tk.label == "10k"
			}
			if !compact {
				t.Fatalf("horizontal=%v: default labels are not compact: %v", horizontal, c.geometry().yTicks)
			}
			c.FullNumbers = true
			c.haveGeom = false
			renderChart(c, 600, 400)
			g := c.geometry()
			full := false
			for _, tk := range g.yTicks {
				full = full || tk.label == "10000"
			}
			if !full {
				t.Errorf("horizontal=%v: value ticks %v, want 10000 written out", horizontal, g.yTicks)
			}
			if len(g.xTicks) != 2 || g.xTicks[0].label != "x" {
				t.Errorf("horizontal=%v: band ticks changed: %v", horizontal, g.xTicks)
			}
		}
	})
}

// Value labels: inside the end of a bar when they fit, beyond it when asked or
// when the bar is too short, never outside the plot; label text overrides the value.
func TestValueLabels(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		mk := func(horizontal bool, v ValueLabels, vals ...float64) (*Chart, *Chart) {
			cats := []string{"a", "b", "c"}[:len(vals)]
			plain := barChart(horizontal, barFrame("a", cats, vals...))
			lab := barChart(horizontal, barFrame("a", cats, vals...))
			lab.Layers[0].Values = v
			lab.SetLayers(lab.Layers)
			return plain, lab
		}
		diff := func(a, b *Chart, r render.Rect) int {
			ia, ib := renderChart(a, 480, 300), renderChart(b, 480, 300)
			n := 0
			for y := r.Y; y < r.Y+r.H; y++ {
				for x := r.X; x < r.X+r.W; x++ {
					if ia.RGBAAt(x, y) != ib.RGBAAt(x, y) {
						n++
					}
				}
			}
			return n
		}
		for _, horizontal := range []bool{false, true} {
			for _, mode := range []ValueLabels{ValuesInside, ValuesOutside} {
				plain, lab := mk(horizontal, mode, 40, 80, 20)
				renderChart(plain, 480, 300)
				g := plain.geometry()
				// The label of bar 1 (value 80) lies within a box around the bar's
				// end, inside the plot.
				end := g.ys.project(80)
				c := g.xs.bandCenter(1)
				var r render.Rect
				if horizontal {
					r = render.Rect{X: int(end) - 40, Y: int(c) - 12, W: 80, H: 24}
				} else {
					r = render.Rect{X: int(c) - 20, Y: int(end) - 30, W: 40, H: 60}
				}
				r = intersectRect(r, g.plot)
				if n := diff(plain, lab, r); n < 15 {
					t.Errorf("horizontal=%v mode=%d: only %d pixels changed around the bar end", horizontal, mode, n)
				}
				// Nothing is painted outside the plot's bar column, left of the axis.
				left := render.Rect{X: 0, Y: g.plot.Y, W: g.plot.X - 1, H: g.plot.H}
				if n := diff(plain, lab, left); n != 0 {
					t.Errorf("horizontal=%v mode=%d: %d pixels changed in the axis gutter", horizontal, mode, n)
				}
			}
		}
		// The top bar reaches the plot's top edge: an outside label could not
		// sit above it, so it is written inside.
		c := barChart(false, barFrame("a", []string{"a", "b"}, 10, 100))
		c.YMin, c.YMax = 0, 100
		c.Layers[0].Values = ValuesOutside
		c.SetLayers(c.Layers)
		renderChart(c, 480, 300)
		g := c.geometry()
		x := int(g.xs.bandCenter(1))
		above := 0
		img := renderChart(c, 480, 300)
		tk := theme.Active().Tokens
		for y := 0; y < g.plot.Y; y++ {
			for dx := -12; dx <= 12; dx++ {
				if img.RGBAAt(x+dx, y) == tk.OnSurface {
					above++
				}
			}
		}
		if above != 0 {
			t.Errorf("%d label pixels above the plot", above)
		}
	})
}

func intersectRect(a, b render.Rect) render.Rect {
	x0, y0 := max(a.X, b.X), max(a.Y, b.Y)
	x1, y1 := min(a.X+a.W, b.X+b.W), min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return render.Rect{}
	}
	return render.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// LabelBy writes a text column over line points; an empty string has no label.
func TestLabelByWritesTextOverPoints(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		mk := func(labels []string) *Chart {
			c := NewChart("lab")
			c.XScale = ScaleBand
			c.ShowLegend, c.ShowGrid, c.ShowCrosshair = false, false, false
			c.Layers = []Layer{{Mark: MarkLine, X: "c", Y: "v", LabelBy: "l"}}
			c.SetFrames(data.NewFrame("f", data.StringField("c", []string{"a", "b", "c"}),
				data.NumberField("v", []float64{5, 9, 3}), data.StringField("l", labels)))
			return c
		}
		none := mk([]string{"", "", ""})
		some := mk([]string{"", "peak", ""})
		a, b := renderChart(none, 400, 260), renderChart(some, 400, 260)
		g := some.geometry()
		x, y := int(g.xs.bandCenter(1)), int(g.ys.project(9))
		changed := func(cx, cy int) int {
			n := 0
			for yy := cy - 30; yy < cy; yy++ {
				for xx := cx - 20; xx <= cx+20; xx++ {
					if a.RGBAAt(xx, yy) != b.RGBAAt(xx, yy) {
						n++
					}
				}
			}
			return n
		}
		if changed(x, y) < 20 {
			t.Error("no label ink above the labelled point")
		}
		if n := changed(int(g.xs.bandCenter(0)), int(g.ys.project(5))); n != 0 {
			t.Errorf("%d pixels changed above the unlabelled point", n)
		}
	})
}

func TestNoLegendLeavesASeriesOutOfTheKey(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		c := barChart(false, barFrame("a", []string{"x"}, 1), barFrame("b", []string{"x"}, 2))
		c.Layers[1].NoLegend = true
		c.SetLayers(c.Layers)
		if got := c.legendSeries(); len(got) != 1 || got[0].label != "a" {
			t.Errorf("legend lists %d series, want only a", len(got))
		}
		c.ShowLegend = true
		c.haveGeom = false
		renderChart(c, 400, 260)
		if got := c.legendEntries(c.geometry()); len(got) != 1 {
			t.Errorf("legend entries %d, want 1", len(got))
		}
	})
}

// A value-axis title gets its own line above the axis, so it meets neither the
// legend nor the top tick label; a horizontal chart's position-axis title does
// the same and its value-axis title sits under the axis.
func TestAxisTitlesHaveTheirOwnRoom(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		line := render.UITextHeightSmall
		c := barChart(false, barFrame("a", []string{"x", "y"}, 1, 2))
		renderChart(c, 400, 260)
		base := c.geometry().plot.Y
		c.YTitle = "Revenue"
		c.haveGeom = false
		renderChart(c, 400, 260)
		if got := c.geometry().plot.Y - base; got < line {
			t.Errorf("vertical: plot moved down %d, want at least a line (%d)", got, line)
		}
		h := barChart(true, barFrame("a", []string{"x", "y"}, 1, 2))
		renderChart(h, 400, 260)
		g0 := h.geometry()
		h.XTitle, h.YTitle = "Quarter", "Revenue"
		h.haveGeom = false
		renderChart(h, 400, 260)
		g1 := h.geometry()
		if g1.plot.Y-g0.plot.Y < line {
			t.Errorf("horizontal: position title moved the plot %d, want a line", g1.plot.Y-g0.plot.Y)
		}
		if g0.plot.Y+g0.plot.H-(g1.plot.Y+g1.plot.H) < line {
			t.Errorf("horizontal: value title left %d under the axis, want a line", g0.plot.Y+g0.plot.H-(g1.plot.Y+g1.plot.H))
		}
		if g1.xTitleAt.Y >= g1.plot.Y || g1.yTitleAt.Y <= g1.plot.Y+g1.plot.H {
			t.Errorf("titles at %v and %v, want above and below the plot %v", g1.xTitleAt, g1.yTitleAt, g1.plot)
		}
	})
}

// A horizontal chart takes no crosshair, no point click and no drag-zoom.
func TestHorizontalHasNoCrosshairOrZoom(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		c := barChart(true, barFrame("a", []string{"x", "y"}, 1, 2))
		c.ShowCrosshair, c.ZoomX = true, true
		renderChart(c, 400, 260)
		g := c.geometry()
		if c.updateCrosshair(g.plot.X+20, g.plot.Y+20) || c.crosshairOn {
			t.Error("a horizontal chart set a crosshair")
		}
		if _, _, ok := c.nearestSample(g, float64(g.plot.X+20), float64(g.plot.Y+20)); ok {
			t.Error("a horizontal chart found a nearest sample")
		}
	})
}

// A category label gets the room its own text needs, up to the standard
// spacing: short names all show, long ones thin out.
func TestBandLabelsThinByTheirOwnWidth(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		short := []string{"jan", "feb", "mar", "apr", "may", "jun", "jul", "aug", "sep", "oct", "nov", "dec"}
		c := barChart(false, barFrame("a", short, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12))
		c.ShowXAxis = true
		renderChart(c, 640, 300)
		if n := len(c.geometry().xTicks); n != 12 {
			t.Errorf("%d of 12 short labels shown", n)
		}
		longNames := make([]string, 12)
		for i := range longNames {
			longNames[i] = "a rather long category name " + short[i]
		}
		l := barChart(false, barFrame("a", longNames, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12))
		l.ShowXAxis = true
		renderChart(l, 640, 300)
		if n := len(l.geometry().xTicks); n >= 12 || n < 2 {
			t.Errorf("%d of 12 long labels shown, want some dropped", n)
		}
	})
}
