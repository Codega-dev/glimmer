package charts

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestMarkFunnelRoundTrip(t *testing.T) {
	if MarkFunnel.String() != "funnel" {
		t.Errorf("MarkFunnel.String() = %q, want funnel", MarkFunnel.String())
	}
	if ParseMark("funnel") != MarkFunnel {
		t.Error("ParseMark(funnel) did not return MarkFunnel")
	}
}

func funnelFixture() series {
	return series{
		layer: Layer{Mark: MarkFunnel, X: "stage", Y: "count"},
		cats:  []string{"a", "b", "c"},
		xs:    []float64{0, 1, 2},
		ys:    []float64{100, 50, 0},
		dwell: []float64{math.NaN(), 3600, math.NaN()},
	}
}

func TestFunnelRowsProportionalWidths(t *testing.T) {
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 300}
	rows := funnelRows(funnelFixture(), plot)
	if len(rows) != 3 {
		t.Fatalf("rows = %d, want one per stage", len(rows))
	}
	width := func(r funnelRow) float64 {
		// Bottom width: the row's own share.
		return r.quad[2][0] - r.quad[3][0]
	}
	// Row heights tile the plot evenly.
	if rows[0].midY != 50 || rows[2].midY != 250 {
		t.Errorf("row midys = %v/%v, want 50/250", rows[0].midY, rows[2].midY)
	}
	// First row opens full width; widths shrink with the counts.
	if w := width(rows[0]); w != 600 {
		t.Errorf("first row width = %v, want the full plot", w)
	}
	if w := width(rows[1]); w != 300 {
		t.Errorf("second row width = %v, want half (50/100)", w)
	}
	// Zero counts read as a hairline, not nothing.
	if w := width(rows[2]); w <= 0 || w > 8 {
		t.Errorf("zero row width = %v, want a hairline", w)
	}
	// Trapezoid continuity: each row's top matches the previous bottom.
	for i := 1; i < len(rows); i++ {
		prev := math.Max(rows[i-1].quad[1][0], rows[i-1].quad[2][0]) - math.Min(rows[i-1].quad[0][0], rows[i-1].quad[3][0])
		_ = prev
		topW := rows[i].quad[1][0] - rows[i].quad[0][0]
		botPrev := rows[i-1].quad[2][0] - rows[i-1].quad[3][0]
		if math.Abs(topW-botPrev) > 1e-9 {
			t.Errorf("row %d top width %v != previous bottom %v: the flow breaks", i, topW, botPrev)
		}
	}
	// Centred on the plot.
	for i, r := range rows {
		cx := (r.quad[0][0] + r.quad[1][0] + r.quad[2][0] + r.quad[3][0]) / 4
		if math.Abs(cx-300) > 1e-9 {
			t.Errorf("row %d centre = %v, want plot centre 300", i, cx)
		}
	}
}

func TestFunnelRowsEmpty(t *testing.T) {
	if rows := funnelRows(series{}, render.Rect{W: 100, H: 100}); len(rows) != 0 {
		t.Errorf("empty series produced %d rows", len(rows))
	}
}

func TestFormatDwell(t *testing.T) {
	for in, want := range map[float64]string{
		math.NaN(): "",
		-5:         "",
		45:         "45s",
		90:         "1m 30s",
		72:         "1m 12s",
		4800:       "1h 20m",
		15000:      "4h 10m",
		3600:       "1h",
		108000:     "1d 6h",
		115200:     "1d 8h",
		194400:     "2d 6h",
		200000:     "2d 7h",
	} {
		if got := formatDwell(in); got != want {
			t.Errorf("formatDwell(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestFunnelCountText(t *testing.T) {
	if got := funnelCountText(227, math.NaN()); got != "227" {
		t.Errorf("count text = %q, want bare count without dwell", got)
	}
	if got := funnelCountText(25, 18000); got != "25 · 5h" {
		t.Errorf("count text = %q, want count plus dwell", got)
	}
}

func TestResolveFunnelCapturesDwell(t *testing.T) {
	fr := data.NewFrame("f",
		data.StringField("stage", []string{"a", "b"}),
		data.NumberField("count", []float64{10, 5}),
		data.NumberField("avgSecs", []float64{60, math.NaN()}),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{{Mark: MarkFunnel, X: "stage", Y: "count"}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	s := got[0]
	if len(s.cats) != 2 || s.cats[1] != "b" {
		t.Errorf("cats = %v, want the stage names", s.cats)
	}
	if len(s.ys) != 2 || s.ys[0] != 10 {
		t.Errorf("ys = %v, want the counts", s.ys)
	}
	if len(s.dwell) != 2 || s.dwell[0] != 60 || !math.IsNaN(s.dwell[1]) {
		t.Errorf("dwell = %v, want measured-or-NaN per stage", s.dwell)
	}
}

func TestResolveFunnelWithoutDwellColumn(t *testing.T) {
	fr := data.NewFrame("f",
		data.StringField("stage", []string{"a"}),
		data.NumberField("count", []float64{3}),
	)
	got := resolveFrames([]data.Frame{fr}, []Layer{{Mark: MarkFunnel, X: "stage", Y: "count"}}, nil)
	if len(got) != 1 {
		t.Fatalf("resolved %d series, want 1", len(got))
	}
	if len(got[0].dwell) != 1 || !math.IsNaN(got[0].dwell[0]) {
		t.Errorf("dwell = %v, want one NaN without the column", got[0].dwell)
	}
}

// funnelTestTheme installs the hand-built tokens funnel paint reads (the
// test binary carries no theme; the themes package would close an import
// cycle here) and restores the previous theme afterwards.
func funnelTestTheme(t *testing.T) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	opaque := func(r, g, b uint8) color.RGBA { return color.RGBA{R: r, G: g, B: b, A: 0xff} }
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4, Primary: opaque(80, 60, 180), Error: opaque(176, 0, 32),
		Warning: opaque(150, 110, 0), Outline: opaque(120, 120, 128),
		SurfaceVariant: opaque(230, 225, 235), Surface: opaque(250, 250, 252),
		OnPrimary: opaque(255, 255, 255), OnError: opaque(255, 255, 255),
		OnSurface: opaque(28, 27, 31), OnSurfaceVariant: opaque(73, 69, 79),
	}})
	return theme.Active().Tokens
}

// funnelBarGeometry mirrors paintFunnel's track layout: the bar origin and
// the full-entry width the track spans.
func funnelBarGeometry(tk theme.Tokens, plot render.Rect) (barX, barFull int) {
	gap := tk.Space(1)
	leftW := plot.W / 4
	if leftW < 120 {
		leftW = 120
	}
	if leftW > plot.W/3 {
		leftW = plot.W / 3
	}
	rightW := 0
	if plot.W >= 400 {
		rightW = 110
	}
	barX = plot.X + leftW + gap
	barFull = plot.W - leftW - rightW - 3*gap
	if barFull < 40 {
		barFull = plot.W - leftW - 2*gap
	}
	return barX, barFull
}

// A re-entered stage can dwarf the entry stage (227 against an entry of
// 16 reads "1418.8% of entry"). Its bar must fill the track and stop
// there — never paint past the track end — while the count and share keep
// the true number.
func TestFunnelBarWidthClamped(t *testing.T) {
	tk := funnelTestTheme(t)
	plot := render.Rect{X: 0, Y: 0, W: 600, H: 300}
	s := series{
		layer: Layer{Mark: MarkFunnel, X: "stage", Y: "count"},
		cats:  []string{"entry", "re-entered"},
		xs:    []float64{0, 1},
		ys:    []float64{16, 227},
		dwell: []float64{math.NaN(), math.NaN()},
	}
	const w, h = 600, 300
	surf := canvas.NewCPUSurface(w, h)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, w, h), ground)
	c := NewChart("funnel-clamp")
	c.paintFunnel(painter{s: surf}, geom{plot: plot}, s, color.RGBA{})

	barX, barFull := funnelBarGeometry(tk, plot)
	fills := []color.RGBA{sankeyPillarColor(tk, 0, 2), sankeyPillarColor(tk, 1, 2)}
	img := surf.Image()
	for _, fill := range fills {
		found := false
		right := 0
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if img.RGBAAt(x, y) == fill {
					found = true
					if x > right {
						right = x
					}
				}
			}
		}
		if !found {
			t.Errorf("no bar pixels in %v: the stage bar vanished", fill)
			continue
		}
		if right > barX+barFull-1 {
			t.Errorf("bar pixels reach x=%d, want nothing right of the track end %d", right, barX+barFull-1)
		}
	}
	// The clamped bar still fills the track to its end.
	big := fills[1]
	edge := false
	for y := 0; y < h && !edge; y++ {
		if img.RGBAAt(barX+barFull-1, y) == big {
			edge = true
		}
	}
	if !edge {
		t.Errorf("no %v pixel at the track end x=%d: the clamped bar should fill the track", big, barX+barFull-1)
	}
	// The captions keep the true numbers: the share line names a share
	// over 100%, so something painted in the left label column.
	captioned := false
	leftW := barX - plot.X - tk.Space(1)
	for y := 0; y < h && !captioned; y++ {
		for x := plot.X; x < plot.X+leftW; x++ {
			if img.RGBAAt(x, y) != ground {
				captioned = true
				break
			}
		}
	}
	if !captioned {
		t.Error("left label column is untouched ground: the share captions vanished")
	}
}

// Five stages in a 150px-high plot cannot all fit their floored slots.
// The gutters shrink first, and whatever still does not fit is clipped at
// the plot bottom: no stage fill or caption paints below it.
func TestFunnelStagesStayInPlot(t *testing.T) {
	funnelTestTheme(t)
	plot := render.Rect{X: 0, Y: 10, W: 600, H: 150}
	s := series{
		layer: Layer{Mark: MarkFunnel, X: "stage", Y: "count"},
		cats:  []string{"a", "b", "c", "d", "e"},
		xs:    []float64{0, 1, 2, 3, 4},
		ys:    []float64{100, 80, 60, 40, 20},
		dwell: []float64{math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()},
	}
	const w, h = 600, 200
	surf := canvas.NewCPUSurface(w, h)
	ground := color.RGBA{240, 240, 240, 255}
	surf.FillRect(image.Rect(0, 0, w, h), ground)
	c := NewChart("funnel-overflow")
	c.paintFunnel(painter{s: surf}, geom{plot: plot}, s, color.RGBA{})

	img := surf.Image()
	for y := plot.Y + plot.H; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.RGBAAt(x, y) != ground {
				t.Fatalf("pixel (%d,%d) = %v below the plot bottom %d, want untouched ground",
					x, y, img.RGBAAt(x, y), plot.Y+plot.H)
			}
		}
	}
}
