package charts

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// These tests encode the package's stated invariants. They are deliberately
// behavioural rather than structural: an invariant asserted by reading the
// code is an invariant that quietly stops holding.

// Invariant: every mark is painted inside the plot rect, so no series can
// paint into the axis gutters or beyond the widget's bounds however far it is
// zoomed. Verified by drawing onto a surface larger than the widget and
// asserting the surrounding margin is untouched.
func TestMarksNeverEscapeTheWidget(t *testing.T) {
	const (
		margin = 24
		w, h   = 320, 200
	)
	for _, name := range ChartVariants() {
		t.Run(name, func(t *testing.T) {
			c := NewChart("clip")
			if !ApplyChartVariant(c, name) {
				t.Fatalf("variant %q did not apply", name)
			}
			switch name {
			case "Scatter", "ScatterRegression", "Histogram":
				for i := range c.Layers {
					c.Layers[i].X, c.Layers[i].Y = "x", "y"
				}
				c.SetFrames(PreviewScatterFrame())
			default:
				c.SetFrames(PreviewFrames()...)
			}

			surf := canvas.NewCPUSurface(w+2*margin, h+2*margin)
			// A distinctive ground makes any stray pixel obvious.
			ground := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xFF}
			surf.FillRect(image.Rect(0, 0, w+2*margin, h+2*margin), ground)

			c.Layout(render.Rect{X: margin, Y: margin, W: w, H: h})
			// Force an extreme zoom so the data runs far outside the plot;
			// an unclipped painter would smear across the margin.
			c.xDomain = &[2]float64{-1e12, 1e12}
			c.haveGeom = false
			c.SetCrosshairAt(0)
			c.Draw(surf)

			img := surf.Image()
			widget := image.Rect(margin, margin, margin+w, margin+h)
			bounds := img.Bounds()
			for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
				for x := bounds.Min.X; x < bounds.Max.X; x++ {
					if (image.Point{X: x, Y: y}).In(widget) {
						continue
					}
					r, g, b, a := img.At(x, y).RGBA()
					got := color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
					if got != ground {
						t.Fatalf("pixel (%d,%d) outside the widget was painted %v, want the untouched ground %v", x, y, got, ground)
					}
				}
			}
		})
	}
}

// Invariant: a chart never draws more samples than its plot has room for, and
// the default decimation keeps each bucket's extremes so no spike is lost.
//
// The spike assertion is the load-bearing half. A shape-preserving reducer
// looks smoother but can drop exactly the outlier a monitoring chart exists to
// show, which is why min/max is the default and why this is tested rather than
// assumed.
func TestDecimationHonoursBudgetAndKeepsSpikes(t *testing.T) {
	const n = 100_000
	xs := make([]float64, n)
	ys := make([]float64, n)
	for i := range xs {
		xs[i] = float64(i)
		ys[i] = 50 + math.Sin(float64(i)/900)*2
	}
	const spikeAt = 61_237
	const spikeVal = 9999.0
	ys[spikeAt] = spikeVal

	s := series{layer: Layer{Mark: MarkLine}, xs: xs, ys: ys}
	for _, budget := range []int{64, 256, 2048} {
		got := decimateSeries(s, budget)
		if got.len() > budget {
			t.Errorf("budget %d produced %d samples", budget, got.len())
		}
		found := false
		for _, v := range got.ys {
			if v == spikeVal {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("budget %d lost the spike at index %d — min/max decimation exists precisely so a one-sample outlier survives", budget, spikeAt)
		}
		// x must stay ascending, or the crosshair's binary search breaks.
		for i := 1; i < got.len(); i++ {
			if got.xs[i] < got.xs[i-1] {
				t.Fatalf("budget %d produced non-ascending x at %d", budget, i)
			}
		}
	}

	// Under budget, nothing is touched.
	small := series{layer: Layer{Mark: MarkLine}, xs: xs[:100], ys: ys[:100]}
	if decimateSeries(small, 1000).len() != 100 {
		t.Error("a series under budget should pass through untouched")
	}
}

// Decimation must carry every parallel channel, or a band drifts away from the
// line it bounds — a wrong chart that still looks plausible.
func TestDecimationKeepsChannelsAligned(t *testing.T) {
	const n = 5000
	xs := make([]float64, n)
	ys := make([]float64, n)
	los := make([]float64, n)
	his := make([]float64, n)
	for i := range xs {
		xs[i] = float64(i)
		ys[i] = float64(i % 97)
		los[i] = ys[i] - 5
		his[i] = ys[i] + 5
	}
	s := series{layer: Layer{Mark: MarkLine}, xs: xs, ys: ys, los: los, his: his}
	got := decimateSeries(s, 200)

	if len(got.los) != got.len() || len(got.his) != got.len() {
		t.Fatalf("band lengths %d/%d against %d samples", len(got.los), len(got.his), got.len())
	}
	for i := range got.xs {
		if math.Abs((got.his[i]-got.los[i])-10) > 1e-9 {
			t.Fatalf("band width at %d is %v, want 10 — the band drifted off its line", i, got.his[i]-got.los[i])
		}
		if got.los[i] != got.ys[i]-5 {
			t.Fatalf("band no longer brackets its sample at %d", i)
		}
	}
}

// A fitted or smoothed layer is about its curve, not its extremes, so it takes
// the shape-preserving reducer instead.
func TestSmoothedLayersUseShapePreservingDecimation(t *testing.T) {
	if !useShapePreserving(series{layer: Layer{Stat: StatLinReg}}) {
		t.Error("a regression should decimate for shape")
	}
	if !useShapePreserving(series{layer: Layer{Stat: StatRolling}}) {
		t.Error("a rolling mean should decimate for shape")
	}
	if useShapePreserving(series{layer: Layer{Stat: StatNone}}) {
		t.Error("raw measured data must keep its extremes")
	}
}

// Invariant: a series keeps its palette slot and its legend visibility across
// refreshes. Asserted end-to-end through the widget, since that is where a
// refresh actually happens.
func TestSeriesIdentitySurvivesRefresh(t *testing.T) {
	src := data.StaticFrames(PreviewFrames()...)
	c := NewChart("c")
	c.SetSource(src)
	if len(c.resolved) < 2 {
		t.Fatalf("expected at least 2 series, got %d", len(c.resolved))
	}

	keys := make([]string, len(c.resolved))
	slots := make([]int, len(c.resolved))
	for i, s := range c.resolved {
		keys[i], slots[i] = s.srcKey, s.colorIdx
	}
	c.toggleSeries(1)

	c.Refresh()
	if len(c.resolved) != len(keys) {
		t.Fatalf("series count changed across refresh: %d then %d", len(keys), len(c.resolved))
	}
	for i, s := range c.resolved {
		if s.srcKey != keys[i] {
			t.Errorf("series %d key changed across refresh: %q then %q", i, keys[i], s.srcKey)
		}
		if s.colorIdx != slots[i] {
			t.Errorf("series %d recoloured across refresh: slot %d then %d", i, slots[i], s.colorIdx)
		}
	}
	if !c.resolved[1].hidden {
		t.Error("a refresh un-hid a series the reader had toggled off")
	}
}

// Invariant: the last good frame survives a failed query, so a transient
// server error blanks nothing.
func TestFailedQueryKeepsTheLastGoodFrame(t *testing.T) {
	src := &flakyFrames{frames: PreviewFrames()}
	c := NewChart("c")
	c.SetSource(src)
	before := len(c.resolved)
	if before == 0 {
		t.Fatal("no series after the first successful query")
	}

	src.fail = true
	c.Refresh()
	if len(c.resolved) != before {
		t.Errorf("a failed query changed the render set: %d then %d — the chart should keep painting its last good frame", before, len(c.resolved))
	}
}

// flakyFrames serves frames until told to fail.
type flakyFrames struct {
	frames  []data.Frame
	fail    bool
	changes core.Publisher[data.Change[data.Frame]]
}

func (f *flakyFrames) Changes() *core.Publisher[data.Change[data.Frame]] { return &f.changes }

func (f *flakyFrames) QueryFrames(_ data.SeriesQuery, done func([]data.Frame, error)) {
	if f.fail {
		done(nil, errFlaky{})
		return
	}
	done(f.frames, nil)
}

type errFlaky struct{}

func (errFlaky) Error() string { return "transient" }

var _ data.FrameSource = (*flakyFrames)(nil)

// Invariant: a resolved series' parallel channels are all the same length, so
// the renderer can walk indices without per-channel bounds checks.
func TestResolvedChannelsAreAligned(t *testing.T) {
	fr := data.NewFrame("f",
		data.TimeField("time", timeCol(20)),
		data.NumberField("v", make([]float64, 20)),
	)
	for _, unc := range []Uncertainty{
		UncertaintySD, UncertaintySEM, UncertaintyCI,
		UncertaintyPI, UncertaintyMinMax, UncertaintyIQR, UncertaintyP5P95,
	} {
		got := resolveFrames([]data.Frame{fr}, []Layer{{Mark: MarkLine, Y: "v", Uncertainty: unc}}, nil)
		for _, s := range got {
			if len(s.xs) != len(s.ys) {
				t.Errorf("%v: xs %d vs ys %d", unc, len(s.xs), len(s.ys))
			}
			if len(s.los) != len(s.his) {
				t.Errorf("%v: los %d vs his %d", unc, len(s.los), len(s.his))
			}
			if len(s.los) > 0 && len(s.los) != len(s.xs) {
				t.Errorf("%v: band %d against %d samples", unc, len(s.los), len(s.xs))
			}
		}
	}
}

// A chart bound to an empty or degenerate frame must draw its explanation
// rather than panic — the designer canvas is full of these.
func TestDegenerateDataDraws(t *testing.T) {
	cases := map[string][]data.Frame{
		"no frames":     nil,
		"empty frame":   {data.NewFrame("f")},
		"no rows":       {data.NewFrame("f", data.TimeField("t", nil), data.NumberField("v", nil))},
		"single sample": {data.NewFrame("f", data.TimeField("t", timeCol(1)), data.NumberField("v", []float64{5}))},
		"all NaN": {data.NewFrame("f",
			data.TimeField("t", timeCol(3)),
			data.NumberField("v", []float64{math.NaN(), math.NaN(), math.NaN()}))},
		"flat series": {data.NewFrame("f",
			data.TimeField("t", timeCol(5)),
			data.NumberField("v", []float64{7, 7, 7, 7, 7}))},
	}
	for name, frames := range cases {
		t.Run(name, func(t *testing.T) {
			c := NewChart("c")
			c.SetFrames(frames...)
			drawInto(t, c, 300, 180)
			// Hovering a degenerate chart must be survivable too.
			c.updateCrosshair(150, 90)
			drawInto(t, c, 300, 180)
		})
	}
}

// A chart whose time range collapses to an instant still has to render.
func TestZeroSpanRangeDraws(t *testing.T) {
	now := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	c := NewChart("c")
	c.SetFrames(data.NewFrame("f",
		data.TimeField("t", []time.Time{now, now, now}),
		data.NumberField("v", []float64{1, 2, 3}),
	))
	drawInto(t, c, 300, 180)
}
