package charts

// Round-3 failing-first probes: the designer Preview() path no harness
// exercises, band-scale readout honesty, stacked/grouped bar slots, legend
// toggle sequences, and the time-span picker edges.

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// r3theme installs opaque tokens; the charts package cannot import
// themes, so pixel probes build tokens by hand.
func r3theme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	ink := color.RGBA{0x1A, 0x1C, 0x1E, 0xFF}
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary:   color.RGBA{0x67, 0x50, 0xA4, 0xFF},
		OnSurface: ink, OnSurfaceVariant: ink,
		SurfaceDim:       color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
		InverseSurface:   color.RGBA{0x31, 0x33, 0x33, 0xFF},
		InverseOnSurface: color.RGBA{0xFF, 0xFF, 0xFF, 0xFF},
		Outline:          ink, OutlineVariant: ink,
		SpacingBase: 4,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// inkFraction is the share of pixels that differ from the panel background:
// a chart showing its shape always paints axes, labels and marks.
func inkFraction(t *testing.T, c *Chart, w, h int) float64 {
	t.Helper()
	s := canvas.NewCPUSurface(w, h)
	c.Layout(render.Rect{W: w, H: h})
	c.Draw(s)
	img := s.Image()
	bg := img.At(5, 5)
	br, bgc, bb, _ := bg.RGBA()
	diff := 0
	total := w * h
	for y := 0; y < h; y += 2 {
		for x := 0; x < w; x += 2 {
			r, g, b, _ := img.At(x, y).RGBA()
			dr := int(r) - int(br)
			dg := int(g) - int(bgc)
			db := int(b) - int(bb)
			if dr*dr+dg*dg+db*db > 0x2000*0x2000 {
				diff++
			}
		}
	}
	return float64(diff) / float64(total/4)
}

// Every shipped variant must preview its shape in the designer: a fresh
// chart that renders blank reads as broken configuration.
func TestR3PreviewPerVariantNonBlank(t *testing.T) {
	r3theme(t)
	for _, v := range ChartVariants() {
		v := v
		t.Run(v, func(t *testing.T) {
			c := NewChart("r3-prev-" + v)
			if !ApplyChartVariant(c, v) {
				t.Fatalf("ApplyChartVariant(%q) failed", v)
			}
			c.Preview()
			if len(c.resolved) == 0 {
				t.Fatalf("%s preview resolved no series", v)
			}
			if f := inkFraction(t, c, 460, 300); f < 0.003 {
				t.Fatalf("%s preview paints blank (ink %.4f)", v, f)
			}
		})
	}
}

// A scatter preview must read as a cloud over two numerics, not as dots
// strung along epoch milliseconds.
func TestR3ScatterPreviewIsCloudShaped(t *testing.T) {
	r3theme(t)
	for _, v := range []string{"Scatter", "ScatterRegression", "Histogram"} {
		c := NewChart("r3-cloud-" + v)
		ApplyChartVariant(c, v)
		c.Preview()
		if len(c.resolved) == 0 {
			t.Fatalf("%s preview resolved nothing", v)
		}
		mx := math.Inf(-1)
		for _, s := range c.resolved {
			for _, x := range s.xs {
				if !math.IsNaN(x) && x > mx {
					mx = x
				}
			}
		}
		if mx > 1e6 {
			t.Fatalf("%s preview x reaches %v: epoch millis, not a cloud", v, mx)
		}
	}
}

// Band crosshair must report the hovered category's row, not row zero, and
// the rule must sit on that category's slot.
func TestR3BandReadoutFollowsCursor(t *testing.T) {
	r3theme(t)
	c := NewChart("r3-bandread")
	ApplyChartVariant(c, "Bar")
	c.SetFrames(data.NewFrame("f",
		data.StringField("region", []string{"a", "b", "c", "d", "e"}),
		data.NumberField("requests", []float64{10, 20, 30, 40, 50}),
	))
	drawInto(t, c, 500, 300)
	g := c.geometry()
	// Aim at the middle category's slot centre.
	slot := 2
	px := int(g.xs.bandCenter(slot))
	cross := c.local(render.Point{X: px, Y: g.plot.Y + 10})
	if !c.updateCrosshair(cross.X, cross.Y) {
		t.Fatal("crosshair refused a point inside the plot")
	}
	rows := c.readoutRows(g)
	if len(rows) != 1 {
		t.Fatalf("readout has %d rows, want 1", len(rows))
	}
	if rows[0].value != FormatValue(30, "") {
		t.Fatalf("readout over category c reports %q, want \"30\"", rows[0].value)
	}
	if head := c.readoutHeader(g); head != "c" {
		t.Fatalf("readout header %q, want category \"c\"", head)
	}
	rx := g.xs.project(c.crosshairX)
	if rx < float64(g.plot.X) || rx > float64(g.plot.X+g.plot.W) {
		t.Fatalf("crosshair rule at %v, outside the plot", rx)
	}
	// The rule must sit on the hovered slot, not drift elsewhere.
	if d := rx - g.xs.bandCenter(slot); d < -2 || d > 2 {
		t.Fatalf("rule at %v, slot centre %v", rx, g.xs.bandCenter(slot))
	}
}

// Clicks on bars resolve to the clicked category's sample: string
// coordinates read as NaN, so a purely numeric nearest-sample search skips
// every bar and point clicks never fire.
func TestR3BandClickTargetsSlot(t *testing.T) {
	c := NewChart("r3-bandclick")
	ApplyChartVariant(c, "Bar")
	c.SetFrames(data.NewFrame("f",
		data.StringField("region", []string{"a", "b", "c", "d", "e"}),
		data.NumberField("requests", []float64{10, 20, 30, 40, 50}),
	))
	drawInto(t, c, 500, 300)
	g := c.geometry()
	slot := 3
	px := g.xs.bandCenter(slot)
	py := g.ys.project(40) // aim at the bar for "d", not mid-plot
	si, idx, ok := c.nearestSample(g, px, py)
	if !ok {
		t.Fatal("no sample near a bar slot centre")
	}
	if got := c.resolved[si].cats[idx]; got != "d" {
		t.Fatalf("click over slot 3 hit category %q", got)
	}
}

// Stacked bars share no slot with grouped bars: they paint full-width while
// grouped singles split theirs.
func TestR3StackedBarsTakeFullSlot(t *testing.T) {
	base := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
	times := []time.Time{base, base.Add(time.Hour), base.Add(2 * time.Hour)}
	c := NewChart("r3-mixbar")
	c.Layers = []Layer{
		{Mark: MarkBar, Stack: StackNormal, X: "time", Y: "a"},
		{Mark: MarkBar, X: "time", Y: "b"},
		{Mark: MarkBar, X: "time", Y: "c"},
	}
	c.SetFrames(data.NewFrame("f",
		data.TimeField("time", times),
		data.NumberField("a", []float64{5, 6, 7}),
		data.NumberField("b", []float64{1, 2, 3}),
		data.NumberField("c", []float64{2, 1, 4}),
	))
	drawInto(t, c, 500, 300)
	g := c.geometry()
	groups, idx := c.barGrouping()
	if groups != 2 {
		t.Fatalf("grouping counted %d, want 2 plain series", groups)
	}
	var stackedW, groupedW int
	for _, s := range c.resolved {
		rects := barRects(s, g.xs, g.ys, idx[s.srcKey], groups, c.BarPad)
		if len(rects) == 0 {
			continue
		}
		if s.layer.Stack != StackNone {
			stackedW = rects[0].W
		} else {
			groupedW = rects[0].W
		}
	}
	if stackedW == 0 || groupedW == 0 {
		t.Fatalf("missing rects: stacked=%d grouped=%d", stackedW, groupedW)
	}
	if stackedW <= groupedW {
		t.Fatalf("stacked width %d <= grouped width %d: stacked bars squeezed into a group slot", stackedW, groupedW)
	}
}

// Legend toggle sequences: isolate is sticky per target, double isolate
// restores, and hiding everything keeps every toggle listed (reachable).
func TestR3LegendToggleSequences(t *testing.T) {
	mk := func() *Chart {
		c := NewChart("r3-seq")
		c.SetFrames(PreviewFrames()...)
		drawInto(t, c, 500, 300)
		return c
	}
	visible := func(c *Chart) int {
		n := 0
		for _, s := range c.resolved {
			if !s.hidden {
				n++
			}
		}
		return n
	}
	t.Run("isolate switches target", func(t *testing.T) {
		c := mk()
		if len(c.resolved) < 2 {
			t.Skip("need 2+ series")
		}
		c.isolateSeries(0)
		if visible(c) != 1 {
			t.Fatalf("isolate(0) leaves %d visible", visible(c))
		}
		c.isolateSeries(1)
		if visible(c) != 1 || c.resolved[1].hidden {
			t.Fatal("isolate(1) did not switch the sole visible series")
		}
	})
	t.Run("double isolate restores", func(t *testing.T) {
		c := mk()
		c.isolateSeries(0)
		c.isolateSeries(0)
		if visible(c) != len(c.resolved) {
			t.Fatalf("double isolate leaves %d of %d visible", visible(c), len(c.resolved))
		}
	})
	t.Run("hide-all keeps toggles listed", func(t *testing.T) {
		c := mk()
		for i := range c.resolved {
			c.toggleSeries(i)
		}
		if visible(c) != 0 {
			t.Fatalf("%d still visible", visible(c))
		}
		g := c.geometry()
		if got := len(c.legendEntries(g)); got != len(c.resolved) {
			t.Fatalf("legend lists %d of %d: hidden series lost its toggle", got, len(c.resolved))
		}
	})
}

// TimeSpanPicker edges: empty presets, unmatched spans, nil drive, and the
// drive path ending on the picked range rather than a stale reset.
func TestR3TimeSpanPickerEdges(t *testing.T) {
	t.Run("empty presets stay answerable", func(t *testing.T) {
		p := NewTimeSpanPickerWith("r3-empty", nil, time.Hour)
		if p.Span() != time.Hour {
			t.Fatalf("Span() = %v", p.Span())
		}
		r := p.Range()
		if !r.End.After(r.Start) {
			t.Fatalf("Range() = %v", r)
		}
		p.SetSpan(time.Hour) // must not panic
	})
	t.Run("unmatched span takes first and publishes", func(t *testing.T) {
		p := NewTimeSpanPicker("r3-first")
		var got []data.Range
		unsub := p.SubscribeRange(func(r data.Range) { got = append(got, r) })
		defer unsub()
		p.SetSpan(12345 * time.Second)
		if p.Span() != 15*time.Minute {
			t.Fatalf("Span() = %v, want first preset", p.Span())
		}
		if len(got) != 1 {
			t.Fatalf("%d publishes, want 1", len(got))
		}
	})
	t.Run("drive nil chart is a no-op", func(t *testing.T) {
		p := NewTimeSpanPicker("r3-nildrive")
		p.Drive(nil) // must not panic
	})
	t.Run("drive ends on the picked range", func(t *testing.T) {
		p := NewTimeSpanPicker("r3-drive")
		c := NewChart("r3-drv")
		c.SetFrames(PreviewFrames()...)
		drawInto(t, c, 500, 300)
		unsub := p.Drive(c)
		defer unsub()
		var zooms []data.Range
		unsubZ := c.SubscribeZoomChanged(func(r data.Range) { zooms = append(zooms, r) })
		defer unsubZ()
		p.SetSpan(6 * time.Hour)
		if len(zooms) == 0 {
			t.Fatal("no zoom event from a picker drive")
		}
		last := zooms[len(zooms)-1]
		if last.End.Sub(last.Start) != 6*time.Hour {
			t.Fatalf("drive ended on %v, want the picked 6h window", last)
		}
	})
}

// The readout header shows what the data resolves: minutes on hourly data,
// seconds on second-resolution data, a bare date on daily steps.
func TestReadoutHeaderHourlyHasNoSeconds(t *testing.T) {
	r3theme(t)
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	headerAt := func(step time.Duration, n int) string {
		t.Helper()
		ys := make([]float64, n)
		for i := range ys {
			ys[i] = float64(10 + i)
		}
		c := NewChart("r3-head")
		c.Location = time.UTC
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		c.SetFrames(timeFrame("f", base, step, ys))
		drawInto(t, c, 500, 300)
		c.SetHoveredSample(0, n/2)
		return c.readoutHeader(c.geometry())
	}
	if head := headerAt(time.Hour, 5); strings.Count(head, ":") != 1 {
		t.Errorf("hourly header %q shows seconds; want minute precision", head)
	}
	if head := headerAt(time.Second, 5); strings.Count(head, ":") != 2 {
		t.Errorf("second-resolution header %q hides the seconds", head)
	}
	if head := headerAt(24*time.Hour, 5); strings.Contains(head, ":") || !strings.Contains(head, "2026") {
		t.Errorf("daily header %q, want a bare '2 Mar 2026' date", head)
	}
}

// A sample on the plot's right edge paints its marker whole: the pixel just
// inside the marker radius past the edge carries the series colour (the tight
// line clip left it as backdrop), while past the marker's reach the gutter is
// untouched.
func TestChartEdgeMarkerNotClipped(t *testing.T) {
	r3theme(t)
	tk := theme.Active().Tokens
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	c := NewChart("r3-edge")
	c.Location = time.UTC
	c.Layers[0].X, c.Layers[0].Y = "time", "value"
	c.SetFrames(timeFrame("f", base, time.Hour, []float64{10, 90}))
	const w, h = 500, 300
	s := canvas.NewCPUSurface(w, h)
	c.Layout(render.Rect{W: w, H: h})
	c.Draw(s)
	g := c.geometry()
	if !rectValid(g.plot) {
		t.Fatal("no plot geometry")
	}
	dotR := spaceOr(tk, c.PointRadiusMult, 0.5)
	edge := g.plot.X + g.plot.W
	py := int(math.Round(g.ys.project(90)))
	img := s.Image()
	back := chartSurfaceFill(tk)
	seriesCol := tk.Primary // a lone series paints in Primary
	dist := func(a, b color.RGBA) float64 {
		dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
		return dr*dr + dg*dg + db*db
	}
	// Pixel centres: the radius-dotR disc centred on the edge covers centres
	// up to edge+dotR-0.5, so edge+dotR-1 is inked while the tangent column
	// edge+dotR is not reliably covered. Past the tight clip this column was
	// backdrop.
	px := edge + dotR - 1
	got := img.RGBAAt(px, py)
	if d, want := dist(got, seriesCol), dist(back, seriesCol); d >= want {
		t.Fatalf("pixel (%d,%d) = %v, no closer to the series colour than the backdrop: the edge marker is clipped", px, py, got)
	}
	if outside := img.RGBAAt(edge+dotR+2, py); outside != back {
		t.Errorf("pixel past the marker's reach = %v, want the untouched gutter %v", outside, back)
	}
}

// A threshold label keeps clear of its line: diffing against the same chart
// with an empty label isolates the label ink, whose lowest row must sit at
// least 3px above the line row.
func TestThresholdLabelClearOfLine(t *testing.T) {
	r3theme(t)
	// The rule paints in the theme's Error, which the shared test theme
	// leaves unset (transparent): pin it so the line and label leave ink.
	prev := theme.Active()
	tok := prev.Tokens
	tok.Error = color.RGBA{0xBA, 0x1A, 0x1A, 0xFF}
	theme.SetTheme(&theme.Theme{Tokens: tok})
	t.Cleanup(func() { theme.SetTheme(prev) })
	mk := func(id, label string) (*canvas.CPUSurface, geom) {
		c := NewChart(id)
		c.Location = time.UTC
		c.Layers = []Layer{{Mark: MarkRule, Value: 80, Label: label}}
		c.SetFrames(PreviewFrames()...)
		s := canvas.NewCPUSurface(500, 300)
		c.Layout(render.Rect{W: 500, H: 300})
		c.Draw(s)
		return s, c.geometry()
	}
	labelled, g := mk("r3-thr", "SLO 80")
	plain, _ := mk("r3-thr-plain", "")
	if !rectValid(g.plot) {
		t.Fatal("no plot geometry")
	}
	plainImg, labelledImg := plain.Image(), labelled.Image()
	// The rule's y comes from the geometry's value scale, not from a series.
	lineRow := int(g.ys.project(80))
	lowest, found := 0, false
	for x := g.plot.X; x < g.plot.X+g.plot.W; x++ {
		for y := g.plot.Y; y < g.plot.Y+g.plot.H; y++ {
			if labelledImg.RGBAAt(x, y) != plainImg.RGBAAt(x, y) {
				if !found || y > lowest {
					lowest, found = y, true
				}
			}
		}
	}
	if !found {
		t.Fatal("no label ink found in the plot")
	}
	if d := lineRow - lowest; d < 3 {
		t.Fatalf("label's lowest ink row %d is %dpx above the line row %d, want at least 3px clear", lowest, d, lineRow)
	}
	for y := lineRow - 3; y < lineRow; y++ {
		for x := g.plot.X; x < g.plot.X+g.plot.W; x++ {
			if labelledImg.RGBAAt(x, y) != plainImg.RGBAAt(x, y) {
				t.Fatalf("label ink at row %d, %dpx above the line row %d: clear space violated", y, lineRow-y, lineRow)
			}
		}
	}
}
