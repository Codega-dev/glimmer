package charts

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// useStrokeTheme installs a hand-built Light or Dark theme (the themes package
// would close an import cycle here) and restores the previous one.
func useStrokeTheme(t *testing.T, dark bool) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	op := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	tk := theme.Tokens{
		SpacingBase: 4, BaseFontSize: 18,
		Primary: op(80, 60, 180), Error: op(176, 0, 32),
		Warning: op(150, 110, 0), Outline: op(120, 120, 128),
		SurfaceVariant: op(230, 225, 235), Surface: op(250, 250, 252),
		OnPrimary: op(255, 255, 255), OnError: op(255, 255, 255),
		OnSurface: op(28, 27, 31), OnSurfaceVariant: op(73, 69, 79),
	}
	if dark {
		tk.Primary = op(200, 190, 255)
		tk.SurfaceVariant = op(60, 58, 66)
		tk.Surface = op(20, 20, 24)
		tk.OnSurface = op(230, 225, 230)
		tk.OnSurfaceVariant = op(200, 195, 205)
	}
	tk.UITextStyles[theme.UITextStyleBody] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20}
	tk.UITextStyles[theme.UITextStyleLabel] = theme.TextStyle{Rem: 0.8125, FontSize: 15, LineHeight: 19}
	theme.SetTheme(&theme.Theme{Tokens: tk})
	return theme.Active().Tokens
}

// strokeChart builds a chart of two lines over 30 days: "a" solid and "b" in
// the given style.
func strokeChart(second StrokeStyle, legend bool) *Chart {
	const n = 30
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	times := make([]time.Time, n)
	a := make([]float64, n)
	b := make([]float64, n)
	for i := range times {
		times[i] = start.AddDate(0, 0, i)
		a[i] = 100 + 10*math.Sin(float64(i)/4)
		b[i] = 40 + 10*math.Cos(float64(i)/5)
	}
	c := NewChart("stroke")
	c.ShowGrid, c.ShowLegend = false, legend
	c.MaxDots = 1 // no sample markers: the test reads the stroke alone
	c.Layers = []Layer{
		{Mark: MarkLine, X: "time", Y: "a", Label: "This period"},
		{Mark: MarkLine, X: "time", Y: "b", Label: "Previous period", Stroke: second},
	}
	c.SetFrames(data.NewFrame("f",
		data.TimeField("time", times),
		data.NumberField("a", a),
		data.NumberField("b", b),
	))
	return c
}

func renderChart(c *Chart, w, h int) *image.RGBA {
	s := canvas.NewCPUSurface(w, h)
	c.Layout(render.Rect{W: w, H: h})
	c.Draw(s)
	return s.Image()
}

// runSamples walks series i's projected runs at half-pixel steps and returns
// the lengths (px) of the ink stretches and the number of ground samples.
func runSamples(t *testing.T, c *Chart, img *image.RGBA, i int) (blobs []float64, ground int) {
	t.Helper()
	tk := theme.Active().Tokens
	g := c.geometry()
	s := c.resolved[i]
	pr := projectSeries(s, g.xs, g.yFor(s.yAxis))
	col := c.seriesColor(s, chartPaletteFor(tk), tk)
	bg := c.Fill.Or(chartSurfaceFill(tk))
	dist := func(a, b color.RGBA) float64 {
		return math.Abs(float64(a.R)-float64(b.R)) + math.Abs(float64(a.G)-float64(b.G)) + math.Abs(float64(a.B)-float64(b.B))
	}
	full := dist(col, bg)
	for _, run := range pr.runs {
		cur := 0.0
		for k := 1; k < len(run); k++ {
			x0, y0, x1, y1 := run[k-1][0], run[k-1][1], run[k][0], run[k][1]
			l := math.Hypot(x1-x0, y1-y0)
			for d := 0.0; d < l; d += 0.5 {
				x, y := x0+(x1-x0)*d/l, y0+(y1-y0)*d/l
				px := img.RGBAAt(int(math.Floor(x)), int(math.Floor(y)))
				switch dd := dist(px, bg); {
				case dd > 0.4*full:
					cur += 0.5
				case dd < 0.1*full:
					ground++
					if cur > 0 {
						blobs = append(blobs, cur)
					}
					cur = 0
				}
			}
		}
		if cur > 0 {
			blobs = append(blobs, cur)
		}
	}
	return blobs, ground
}

func eachTheme(t *testing.T, fn func(t *testing.T)) {
	for _, dark := range []bool{false, true} {
		name := "light"
		if dark {
			name = "dark"
		}
		t.Run(name, func(t *testing.T) {
			useStrokeTheme(t, dark)
			fn(t)
		})
	}
}

func TestStrokeStyleWords(t *testing.T) {
	for _, s := range []StrokeStyle{StrokeSolid, StrokeDashed, StrokeDotted} {
		if got := ParseStrokeStyle(s.String()); got != s {
			t.Errorf("round trip of %v gave %v", s, got)
		}
	}
	if ParseStrokeStyle("wavy") != StrokeSolid || ParseStrokeStyle("") != StrokeSolid {
		t.Error("unknown stroke name should parse as solid")
	}
}

func TestDashedSeriesLeavesGaps(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		c := strokeChart(StrokeDashed, false)
		img := renderChart(c, 460, 300)
		if _, ground := runSamples(t, c, img, 0); ground != 0 {
			t.Errorf("solid series has %d ground samples along its run", ground)
		}
		blobs, ground := runSamples(t, c, img, 1)
		if ground == 0 || len(blobs) < 5 {
			t.Errorf("dashed series: %d ground samples, %d dashes; want gaps between ink", ground, len(blobs))
		}
	})
}

func TestDottedSeriesDrawsDots(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		c := strokeChart(StrokeDotted, false)
		img := renderChart(c, 460, 300)
		tk := theme.Active().Tokens
		lineW := float64(spaceOr(tk, c.LineWidthMult, 0.5))
		blobs, ground := runSamples(t, c, img, 1)
		if ground == 0 || len(blobs) < 8 {
			t.Fatalf("dotted series: %d ground samples, %d dots", ground, len(blobs))
		}
		for _, b := range blobs {
			if b > lineW+2 {
				t.Errorf("ink blob %.1fpx long, want dots no longer than %.1f", b, lineW+2)
			}
		}
	})
}

func TestSolidStrokeIsToday(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		unset := renderChart(strokeChart(0, true), 460, 300)
		solid := renderChart(strokeChart(StrokeSolid, true), 460, 300)
		if string(unset.Pix) != string(solid.Pix) {
			t.Error("Stroke: StrokeSolid renders differently from the unset field")
		}

		c := strokeChart(StrokeSolid, false)
		renderChart(c, 460, 300)
		g := c.geometry()
		s := c.resolved[1]
		pr := projectSeries(s, g.xs, g.yFor(s.yAxis))
		col := color.RGBA{10, 120, 60, 255}
		paint := func(f func(p painter)) *image.RGBA {
			sf := canvas.NewCPUSurface(460, 300)
			f(painter{s: sf})
			return sf.Image()
		}
		viaLine := paint(func(p painter) { p.paintLine(pr, 2, StrokeSolid, col) })
		direct := paint(func(p painter) {
			for _, run := range pr.runs {
				p.polyline(run, 2, col)
			}
		})
		if string(viaLine.Pix) != string(direct.Pix) {
			t.Error("a solid paintLine differs from a direct polyline paint of the same runs")
		}
	})
}

func TestLegendSwatchMatchesStroke(t *testing.T) {
	eachTheme(t, func(t *testing.T) {
		tk := theme.Active().Tokens
		dashed := strokeChart(StrokeDashed, true)
		plain := strokeChart(StrokeSolid, true)
		imgD := renderChart(dashed, 460, 300)
		imgP := renderChart(plain, 460, 300)
		ed := dashed.legendEntries(dashed.geometry())
		ep := plain.legendEntries(plain.geometry())
		if len(ed) != 2 || len(ep) != 2 {
			t.Fatalf("legend entries: %d and %d, want 2", len(ed), len(ep))
		}
		// The solid first entry keeps its dot, pixel for pixel.
		r := ed[0].rect
		if ed[0].rect != ep[0].rect {
			t.Fatalf("solid entry moved: %v vs %v", ed[0].rect, ep[0].rect)
		}
		for y := r.Y; y < r.Y+r.H; y++ {
			for x := r.X; x < r.X+r.W; x++ {
				if imgD.RGBAAt(x, y) != imgP.RGBAAt(x, y) {
					t.Fatalf("solid legend entry differs at (%d,%d)", x, y)
				}
			}
		}
		if ed[1].rect.W <= ep[1].rect.W {
			t.Errorf("dashed entry width %d, want wider than the dot entry %d", ed[1].rect.W, ep[1].rect.W)
		}
		// The dashed swatch holds ink and ground along its centre line.
		r = ed[1].rect
		y := r.Y + render.UICapHeightSmall()/2
		bg := dashed.Fill.Or(chartSurfaceFill(tk))
		ink, ground := 0, 0
		for x := r.X; x < r.X+tk.Space(4); x++ {
			if imgD.RGBAAt(x, y) == bg {
				ground++
			} else {
				ink++
			}
		}
		if ink == 0 || ground == 0 {
			t.Errorf("swatch centre line has %d ink and %d ground pixels, want both", ink, ground)
		}
	})
}
