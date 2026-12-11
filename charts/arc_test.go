package charts

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// eachArcTheme runs fn under a light and a dark hand-built theme that also
// carries the Headline and Caption roles the donut centre reads (the themes
// package would close an import cycle here).
func eachArcTheme(t *testing.T, fn func(t *testing.T)) {
	eachTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		if tk.Surface.A != 0 && tk.Surface.R > 128 {
			tk.SurfaceDim = color.RGBA{R: 232, G: 230, B: 236, A: 255}
		} else {
			tk.SurfaceDim = color.RGBA{R: 38, G: 37, B: 43, A: 255}
		}
		tk.UITextStyles[theme.UITextStyleHeadline] = theme.TextStyle{Rem: 1.5, FontSize: 24, LineHeight: 30, Weight: 500}
		tk.UITextStyles[theme.UITextStyleCaption] = theme.TextStyle{Rem: 0.75, FontSize: 12, LineHeight: 16}
		theme.SetTheme(&theme.Theme{Tokens: tk})
		fn(t)
	})
}

func sheetFrame() data.Frame {
	return data.NewFrame("visits",
		data.StringField("channel", []string{"Direct", "Search", "Social", "Email", "Other"}),
		data.NumberField("visits", []float64{420, 315, 268, 190, 96}),
	)
}

func arcChart(variant string, fr data.Frame) *Chart {
	c := NewChart("arc")
	ApplyChartVariant(c, variant)
	c.Layers[0].Label = "Visits"
	c.ShowLegend = true
	c.SetFrames(fr)
	return c
}

func arcDist(a, b color.RGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}

func arcAt(img *image.RGBA, cx, cy, r, a float64) color.RGBA {
	x, y := arcPolar(cx, cy, r, a)
	return img.RGBAAt(int(math.Floor(x)), int(math.Floor(y)))
}

func TestArcSectorsFromCategories(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := arcChart("Donut", sheetFrame())
		renderChart(c, 480, 240)
		secs, total := c.arcSectors()
		vals := []float64{420, 315, 268, 190, 96}
		labels := []string{"Direct", "Search", "Social", "Email", "Other"}
		if len(secs) != 5 || total != 1289 {
			t.Fatalf("got %d sectors total %v", len(secs), total)
		}
		for i, s := range secs {
			if s.label != labels[i] {
				t.Errorf("sector %d label %q, want %q", i, s.label, labels[i])
			}
			want := vals[i] / total * 360
			if got := s.sweep * 180 / math.Pi; math.Abs(got-want) > 0.5 {
				t.Errorf("sector %d sweep %.2f°, want %.2f°", i, got, want)
			}
		}
	})
}

func TestArcSectorsFromSeries(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		mk := func(name string, v ...float64) data.Frame {
			xs := make([]float64, len(v))
			for i := range xs {
				xs[i] = float64(i)
			}
			return data.NewFrame(name, data.NumberField("i", xs), data.NumberField("v", v))
		}
		c := NewChart("arc")
		ApplyChartVariant(c, "Pie")
		c.Layers[0].Y = "v"
		c.SetFrames(mk("north", 1, 2, 3), mk("south", 4, math.NaN(), 6), mk("east", 10))
		renderChart(c, 480, 240)
		secs, total := c.arcSectors()
		if len(secs) != 3 || total != 26 {
			t.Fatalf("got %d sectors total %v, want 3 / 26", len(secs), total)
		}
		for i, want := range []struct {
			l string
			v float64
		}{{"north", 6}, {"south", 10}, {"east", 10}} {
			if secs[i].label != want.l || secs[i].value != want.v {
				t.Errorf("sector %d = %q %v, want %q %v", i, secs[i].label, secs[i].value, want.l, want.v)
			}
		}
	})
}

func TestArcSkipsNonPositive(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		fr := data.NewFrame("f",
			data.StringField("k", []string{"a", "b", "c", "d", "e"}),
			data.NumberField("v", []float64{10, 0, -5, math.NaN(), 30}),
		)
		c := arcChart("Donut", fr)
		renderChart(c, 480, 240)
		l := c.arcLayoutFor(c.geometry())
		if len(l.sectors) != 2 || l.total != 40 || len(l.rows) != 2 {
			t.Fatalf("sectors %d total %v rows %d, want 2 / 40 / 2", len(l.sectors), l.total, len(l.rows))
		}
		want := "Visits: total 40. a 10 (25%), e 30 (75%)."
		if got := c.TextSummary(); got != want {
			t.Errorf("summary %q, want %q", got, want)
		}
	})
}

func TestArcSeparatorsAreGaps(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		c := arcChart("Donut", sheetFrame())
		c.ShowLegend = false
		img := renderChart(c, 400, 300)
		l := c.arcLayoutFor(c.geometry())
		fill := c.Fill.Or(chartSurfaceFill(tk))
		rm := (l.ro + l.ri) / 2
		off := float64(tk.Space(1)) / rm
		for i := 1; i < len(l.sectors); i++ {
			b := l.sectors[i].start
			if d := arcDist(arcAt(img, l.cx, l.cy, rm, b), fill); d > 3 {
				t.Errorf("boundary %d: pixel is %d from the fill, want a gap", i, d)
			}
			if d := arcDist(arcAt(img, l.cx, l.cy, rm, b-off), theme.SeriesColor(i-1)); d > 6 {
				t.Errorf("before boundary %d: not sector colour (%d)", i, d)
			}
			if d := arcDist(arcAt(img, l.cx, l.cy, rm, b+off), theme.SeriesColor(i)); d > 6 {
				t.Errorf("after boundary %d: not sector colour (%d)", i, d)
			}
		}
		// One sector is a full ring.
		one := arcChart("Donut", data.NewFrame("f",
			data.StringField("k", []string{"only"}), data.NumberField("v", []float64{5})))
		one.ShowLegend = false
		img = renderChart(one, 400, 300)
		l = one.arcLayoutFor(one.geometry())
		for a := 0.0; a < 2*math.Pi; a += 0.3 {
			if d := arcDist(arcAt(img, l.cx, l.cy, (l.ro+l.ri)/2, a), theme.SeriesColor(0)); d > 6 {
				t.Fatalf("single sector has a gap at angle %.1f", a)
			}
		}
	})
}

func TestPieIsSameMark(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		pie := arcChart("Pie", sheetFrame())
		donut := arcChart("Donut", sheetFrame())
		if pie.Layers[0].Mark != MarkArc || donut.Layers[0].Mark != MarkArc || pie.Layers[0].InnerRadius != 0 {
			t.Fatal("Pie and Donut must both be MarkArc, Pie with no hole")
		}
		pie.ShowLegend, donut.ShowLegend = false, false
		pi := renderChart(pie, 400, 300)
		di := renderChart(donut, 400, 300)
		pl := pie.arcLayoutFor(pie.geometry())
		for i, s := range pl.sectors {
			if d := arcDist(arcAt(pi, pl.cx, pl.cy, pl.ro*0.3, s.start+s.sweep/2), theme.SeriesColor(i)); d > 6 {
				t.Errorf("pie sector %d is not inked near the centre", i)
			}
		}
		dl := donut.arcLayoutFor(donut.geometry())
		fill := donut.Fill.Or(chartSurfaceFill(tk))
		x, y := int(dl.cx), int(dl.cy+0.85*dl.ri)
		if arcDist(di.RGBAAt(x, y), fill) > 3 {
			t.Error("donut hole is inked below the text")
		}
	})
}

// inkIn reports the closest distance from any non-fill pixel in r to col.
func inkIn(img *image.RGBA, r image.Rectangle, fill, col color.RGBA) (found bool, closest int) {
	closest = 1 << 20
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if arcDist(p, fill) <= 30 {
				continue
			}
			found = true
			closest = min(closest, arcDist(p, col))
		}
	}
	return
}

// inkSpan is the number of rows from the first to the last non-fill row in r.
func inkSpan(img *image.RGBA, r image.Rectangle, fill color.RGBA) int {
	first, last := -1, -1
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if arcDist(img.RGBAAt(x, y), fill) > 30 {
				if first < 0 {
					first = y
				}
				last = y
				break
			}
		}
	}
	return last - first + 1
}

func TestDonutCentreTotalAndCaption(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		c := arcChart("Donut", sheetFrame())
		c.ShowLegend = false
		img := renderChart(c, 300, 200)
		l := c.arcLayoutFor(c.geometry())
		fill := c.Fill.Or(chartSurfaceFill(tk))
		hole := image.Rect(int(l.cx-0.7*l.ri), int(l.cy-0.7*l.ri), int(l.cx+0.7*l.ri), int(l.cy+0.7*l.ri))
		if f, d := inkIn(img, hole, fill, tk.OnSurface); !f || d > 20 {
			t.Errorf("no total ink in the hole (closest %d)", d)
		}
		if f, d := inkIn(img, hole, fill, tk.OnSurfaceVariant); !f || d > 20 {
			t.Errorf("no caption ink in the hole (closest %d)", d)
		}
		shortSpan := inkSpan(img, hole, fill)
		// A caption that cannot fit goes first; the total stays.
		c = NewChart("long")
		ApplyChartVariant(c, "Donut")
		c.Layers[0].Label = "Monthly active visitors across every channel"
		c.ShowLegend = false
		c.SetFrames(sheetFrame())
		img = renderChart(c, 300, 200)
		if long := inkSpan(img, hole, fill); long >= shortSpan-2 {
			t.Errorf("an oversized caption was drawn: ink spans %d rows, %d with the short caption", long, shortSpan)
		}
		if f, d := inkIn(img, hole, fill, tk.OnSurface); !f || d > 20 {
			t.Errorf("the total vanished with the caption (closest %d)", d)
		}
		// Too small for either: the hole stays clear.
		img = renderChart(c, 70, 70)
		l = c.arcLayoutFor(c.geometry())
		hole = image.Rect(int(l.cx-l.ri), int(l.cy-l.ri), int(l.cx+l.ri), int(l.cy+l.ri))
		if f, _ := inkIn(img, hole, fill, tk.OnSurface); f && l.ri > 0 {
			// the ring edge may touch the box corners; only the middle matters
			mid := image.Rect(int(l.cx-0.5*l.ri), int(l.cy-0.5*l.ri), int(l.cx+0.5*l.ri), int(l.cy+0.5*l.ri))
			if f2, _ := inkIn(img, mid, fill, tk.OnSurface); f2 {
				t.Error("a too-small donut still draws its total")
			}
		}
	})
}

func TestArcLegendPercentsSumTo100(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := arcChart("Pie", data.NewFrame("f",
			data.StringField("k", []string{"a", "b", "c"}),
			data.NumberField("v", []float64{1, 1, 1})))
		renderChart(c, 480, 240)
		l := c.arcLayoutFor(c.geometry())
		got := []string{l.rows[0].pct, l.rows[1].pct, l.rows[2].pct}
		if got[0] != "33%" || got[1] != "33%" || got[2] != "34%" {
			t.Errorf("percents %v, want 33 / 33 / 34", got)
		}
		c = arcChart("Pie", sheetFrame())
		renderChart(c, 480, 240)
		sum := 0
		for _, s := range c.arcLayoutFor(c.geometry()).sectors {
			sum += s.pct
		}
		if sum != 100 {
			t.Errorf("percents sum to %d", sum)
		}
	})
}

func TestArcLegendColumnsAligned(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		c := arcChart("Donut", sheetFrame())
		img := renderChart(c, 480, 240)
		l := c.arcLayoutFor(c.geometry())
		fill := c.Fill.Or(chartSurfaceFill(tk))
		gap4 := tk.Space(4)
		right := func(r render.Rect, x0, x1 int) int {
			best := -1
			for y := r.Y; y < r.Y+r.H; y++ {
				for x := x0; x < x1; x++ {
					if arcDist(img.RGBAAt(x, y), fill) > 60 {
						best = max(best, x)
					}
				}
			}
			return best
		}
		var pctMin = 1 << 20
		var vr, pr []int
		for _, row := range l.rows {
			vr = append(vr, right(row.rect, row.valueRight-gap4, row.valueRight+gap4/2))
			pr = append(pr, right(row.rect, row.valueRight+gap4/2+1, row.pctRight+gap4/2))
			f, d := inkIn(img, image.Rect(row.valueRight+gap4/2+1, row.rect.Y, row.pctRight+2, row.rect.Y+row.rect.H), fill, tk.OnSurfaceVariant)
			if !f {
				t.Fatal("no percent ink")
			}
			pctMin = min(pctMin, d)
		}
		for i := range vr {
			if vr[i] < 0 || pr[i] < 0 {
				t.Fatalf("row %d: missing ink (%d, %d)", i, vr[i], pr[i])
			}
			if math.Abs(float64(vr[i]-vr[0])) > 3 {
				t.Errorf("value right edges %v not aligned", vr)
			}
			if math.Abs(float64(pr[i]-pr[0])) > 2 {
				t.Errorf("percent right edges %v not aligned", pr)
			}
		}
		if pctMin > 25 {
			t.Errorf("percent ink is %d from OnSurfaceVariant, want muted", pctMin)
		}
	})
}

func TestArcLegendGapIsSpaceMultiple(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := arcChart("Donut", sheetFrame())
		renderChart(c, 480, 240)
		l := c.arcLayoutFor(c.geometry())
		tk := theme.Active().Tokens
		if !(l.legend.X > int(l.cx)) {
			t.Fatalf("expected legend beside ring at 480x240, got legend %+v centre (%v, %v)", l.legend, l.cx, l.cy)
		}
		if got, want := l.legend.X-int(math.Round(l.cx+l.ro)), tk.Space(8); got != want {
			t.Errorf("beside gap = %d, want tk.Space(8) = %d", got, want)
		}

		c = arcChart("Donut", sheetFrame())
		renderChart(c, 200, 480)
		l = c.arcLayoutFor(c.geometry())
		if !(l.legend.Y > int(l.cy)) {
			t.Fatalf("expected legend below ring at 200x480, got legend %+v centre (%v, %v)", l.legend, l.cx, l.cy)
		}
		if got, want := l.legend.Y-int(math.Round(l.cy+l.ro)), tk.Space(8); got != want {
			t.Errorf("below gap = %d, want tk.Space(8) = %d", got, want)
		}
	})
}

func TestArcHoverHighlightsSector(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		c := arcChart("Donut", sheetFrame())
		c.ShowTooltip = true
		before := renderChart(c, 480, 240)
		l := c.arcLayoutFor(c.geometry())
		s := l.sectors[2]
		mid := s.start + s.sweep/2
		rm := (l.ro + l.ri) / 2
		mx, my := arcPolar(l.cx, l.cy, rm, mid)
		c.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: int(mx), Y: int(my)}})
		if c.arcHot != 2 {
			t.Fatalf("hot sector %d, want 2", c.arcHot)
		}
		fill := c.Fill.Or(chartSurfaceFill(tk))
		probe := l.ro + float64(tk.Space(1))/2 + 0.5
		if d := arcDist(arcAt(before, l.cx, l.cy, probe, mid), fill); d > 3 {
			t.Fatal("precondition: outside the ring should be clear")
		}
		after := renderChart(c, 480, 240)
		if d := arcDist(arcAt(after, l.cx, l.cy, probe, mid), theme.SeriesColor(2)); d > 6 {
			t.Errorf("hot sector did not grow (%d from its colour)", d)
		}
		row := l.rows[2].rect
		px, py := row.X-2, row.Y+4
		if arcDist(before.RGBAAt(px, py), fill) > 3 || arcDist(after.RGBAAt(px, py), fill) <= 3 {
			t.Error("the hot sector's legend row got no hover pill")
		}
		r, _, ok := c.arcReadoutRow(l)
		if !ok || r.label != "Social" || r.value != "268 · 21%" {
			t.Errorf("readout row %+v, want Social / 268 · 21%%", r)
		}
		// The legend row itself makes the sector hot.
		c.arcHot = -1
		c.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: row.X + 2, Y: row.Y + 2}})
		if c.arcHot != 2 {
			t.Errorf("hovering the legend row made %d hot, want 2", c.arcHot)
		}
	})
}

func TestArcKeyboardCyclesSectors(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := arcChart("Donut", sheetFrame())
		renderChart(c, 480, 240)
		key := func(k core.Key) {
			ev := &core.KeyEvent{Key: k}
			c.OnKeyDown(ev)
			if !ev.Handled {
				t.Errorf("key %v not handled", k)
			}
		}
		key(core.KeyArrowRight)
		key(core.KeyArrowRight)
		if c.arcHot != 1 {
			t.Errorf("Right x2: hot %d, want 1", c.arcHot)
		}
		key(core.KeyEnd)
		if c.arcHot != 4 {
			t.Errorf("End: hot %d, want 4", c.arcHot)
		}
		key(core.KeyHome)
		if c.arcHot != 0 {
			t.Errorf("Home: hot %d, want 0", c.arcHot)
		}
		key(core.KeyEscape)
		if c.arcHot != -1 {
			t.Errorf("Escape: hot %d, want -1", c.arcHot)
		}
	})
}

func TestArcHidesAxes(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		c := arcChart("Pie", sheetFrame())
		c.ShowLegend = false
		c.ShowXAxis, c.ShowYAxis, c.ShowGrid, c.ShowCrosshair = true, true, true, true
		img := renderChart(c, 400, 300)
		g := c.geometry()
		l := c.arcLayoutFor(g)
		fill := c.Fill.Or(chartSurfaceFill(tk))
		for y := g.plot.Y; y < g.plot.Y+g.plot.H; y++ {
			for x := g.plot.X; x < g.plot.X+g.plot.W; x++ {
				if math.Hypot(float64(x)-l.cx, float64(y)-l.cy) > l.ro+2 && arcDist(img.RGBAAt(x, y), fill) > 3 {
					t.Fatalf("ink at (%d, %d) outside the ring: axis or grid drawn", x, y)
				}
			}
		}
		if len(g.xTicks) != 0 || len(g.yTicks) != 0 {
			t.Error("an arc chart computed axis ticks")
		}
	})
}

func TestArcTextSummary(t *testing.T) {
	eachArcTheme(t, func(t *testing.T) {
		c := arcChart("Donut", sheetFrame())
		renderChart(c, 480, 240)
		want := "Visits: total 1,289. Direct 420 (33%), Search 315 (24%), Social 268 (21%), Email 190 (15%), Other 96 (7%)."
		if got := c.TextSummary(); got != want {
			t.Errorf("summary\n got %q\nwant %q", got, want)
		}
		line := NewChart("line")
		line.SetFrames(PreviewFrames()...)
		if got := line.TextSummary(); got != "" {
			t.Errorf("a line chart's summary is %q, want empty", got)
		}
	})
}

func TestArcVariantsRegistered(t *testing.T) {
	have := map[string]bool{}
	for _, n := range catalog.Variants("Chart") {
		have[n] = true
	}
	for name, inner := range map[string]float64{"Donut": 0.68, "Pie": 0} {
		if !have[name] {
			t.Errorf("catalog.Variants(Chart) lacks %q", name)
		}
		c := NewChart("c")
		if !ApplyChartVariant(c, name) {
			t.Fatalf("ApplyChartVariant(%q) failed", name)
		}
		if len(c.Layers) != 1 || c.Layers[0].Mark != MarkArc || c.Layers[0].InnerRadius != inner {
			t.Errorf("%s layers = %+v", name, c.Layers)
		}
	}
	if ParseMark(MarkArc.String()) != MarkArc {
		t.Error("arc does not round-trip through String / ParseMark")
	}
}
