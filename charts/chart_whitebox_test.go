package charts

// White-box confirmations: each test targets one branch the code reading
// flagged. Tests that FAIL document a confirmed bug (see the requirement
// tickets); tests that pass close the path.

import (
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"
)

// Two MarkLine layers over one column (the Trend recipe) resolve to the same
// identity key, so one legend entry's switch drives both series.
func TestWhiteBoxTrendToggleFusesLayers(t *testing.T) {
	c := NewChart("wb-trend")
	ApplyChartVariant(c, "Trend")
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 500, 300)
	if len(c.resolved) < 2 {
		t.Fatalf("resolved %d series, want >= 2", len(c.resolved))
	}
	keys := map[string]int{}
	for _, s := range c.resolved {
		keys[s.srcKey]++
	}
	for k, n := range keys {
		if n > 1 {
			t.Errorf("srcKey %q shared by %d series: one toggle drives both", k, n)
		}
	}
	// Toggling the first entry must hide exactly one series.
	c.toggleSeries(0)
	hidden := 0
	for _, s := range c.resolved {
		if s.hidden {
			hidden++
		}
	}
	if hidden != 1 {
		t.Errorf("toggle hid %d series, want exactly 1", hidden)
	}
}

// An infinite value-axis pin must terminate tick generation instead of
// hanging the linear tick loop (v += step never advances from -Inf).
func TestWhiteBoxInfinitePinTerminates(t *testing.T) {
	done := make(chan []tick, 1)
	go func() { done <- linearTicks(math.Inf(-1), 100, 5, "") }()
	select {
	case ts := <-done:
		for _, tk := range ts {
			if math.IsInf(tk.value, 0) || math.IsNaN(tk.value) {
				t.Fatalf("tick at non-finite %v", tk.value)
			}
		}
	case <-time.After(5 * time.Second):
		t.Fatal("linearTicks(-Inf, 100) did not terminate: tick loop hangs on infinite domains")
	}
}

// expandDomain must stay finite for finite inputs and recover on the rest.
func TestWhiteBoxExpandDomainFinite(t *testing.T) {
	for _, c := range [][2]float64{
		{0, 0}, {7, 7}, {-5, 10}, {1e300, 1e300},
		{math.Inf(-1), 100}, {100, math.Inf(1)},
	} {
		lo, hi := expandDomain(c[0], c[1], 0.05)
		if math.IsNaN(lo) || math.IsNaN(hi) || lo > hi {
			t.Errorf("expandDomain(%v,%v) = (%v,%v)", c[0], c[1], lo, hi)
		}
	}
}

// floor(t) <= t for every ladder rung, including pre-1970 instants and both
// sides of a DST transition: a floor after t skips a tick or loops forever.
func TestWhiteBoxTimeFloorNeverAfter(t *testing.T) {
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip("tzdata unavailable")
	}
	stamps := []time.Time{
		time.Date(2026, 3, 8, 1, 30, 0, 0, ny), // spring-forward gap edge
		time.Date(2026, 3, 8, 3, 30, 0, 0, ny),
		time.Date(2026, 11, 1, 0, 30, 0, 0, ny), // fall-back fold
		time.Date(2026, 11, 1, 1, 30, 0, 0, ny),
		time.Unix(-1, 0).In(ny), // pre-1970
		time.Unix(-90000, 0).In(ny),
		time.Unix(0, 0).UTC(),
		time.Date(2026, 2, 29-28, 12, 0, 0, 0, time.UTC),
		time.Date(2024, 2, 29, 23, 59, 59, 0, time.UTC), // leap day
		time.Date(2026, 1, 31, 15, 4, 5, 0, time.UTC),   // month-end
		time.Date(2038, 1, 19, 3, 14, 7, 0, time.UTC),
	}
	for _, s := range timeLadder {
		for _, tm := range stamps {
			f := s.floor(tm.In(ny), ny)
			if f.After(tm) {
				t.Errorf("rung %+v floor(%v) = %v (after input)", s, tm, f)
			}
			// next() must strictly advance, or the tick loop spins.
			if n := s.next(f, ny); !n.After(f) {
				t.Errorf("rung %+v next(%v) = %v (no advance)", s, f, n)
			}
		}
	}
}

// Bars on a log axis: no rectangle may escape to NaN-derived integers.
func TestWhiteBoxBarLogRectsSane(t *testing.T) {
	mk := func(id string, ys []float64) *Chart {
		c := NewChart(id)
		ApplyChartVariant(c, "Bar")
		c.YScale = ScaleLog
		c.SetFrames(data.NewFrame("f",
			data.StringField("k", []string{"a", "b", "c", "d"}[:len(ys)]),
			data.NumberField("v", ys),
		))
		return c
	}
	for _, ys := range [][]float64{
		{1, 10, 100, 1000},
		{-5, -3, -1, -2}, // all below any log floor
		{0, 0, 0, 0},
		{-5, 0, 5, 50}, // straddling zero
	} {
		c := mk("wb-barlog", ys)
		drawInto(t, c, 500, 300)
		g := c.geometry()
		for _, s := range c.resolved {
			for _, r := range barRects(s, g.xs, g.ys, 0, 1, c.BarPad) {
				if r.X < -10 || r.Y < -10 || r.X+r.W > 510 || r.Y+r.H > 310 {
					t.Fatalf("ys=%v rect escapes plot: %+v", ys, r)
				}
			}
		}
	}
}

// Drag-zoom on a categorical axis is a no-op: no domain is set and nothing
// is published (category indices must never leak out as millisecond time
// ranges). A numeric axis zooms visually but still publishes nothing; only a
// temporal axis broadcasts its range.
func TestWhiteBoxBandZoomSilent(t *testing.T) {
	c := NewChart("wb-bandzoom")
	ApplyChartVariant(c, "Bar")
	if c.ZoomX {
		t.Fatal("Bar variant leaves drag-zoom on for a categorical axis")
	}
	c.SetFrames(data.NewFrame("f",
		data.StringField("region", []string{"a", "b", "c", "d", "e"}),
		data.NumberField("requests", []float64{5, 4, 3, 2, 1}),
	))
	drawInto(t, c, 500, 300)
	var ranges, zooms []data.Range
	unsubR := c.SubscribeRangeSelected(func(r data.Range) { ranges = append(ranges, r) })
	defer unsubR()
	unsubZ := c.SubscribeZoomChanged(func(r data.Range) { zooms = append(zooms, r) })
	defer unsubZ()
	c.ZoomX = true // force the gesture: the default is off, the path must still be safe
	c.zoomToPixels(100, 300)
	if len(ranges) != 0 || len(zooms) != 0 {
		t.Fatalf("band zoom published ranges=%v zooms=%v", ranges, zooms)
	}
	if c.Zoomed() {
		t.Fatal("band zoom set a domain that changes nothing")
	}

	lin := NewChart("wb-linzoom")
	ApplyChartVariant(lin, "Scatter")
	for i := range lin.Layers {
		lin.Layers[i].X, lin.Layers[i].Y = "x", "y"
	}
	lin.SetFrames(numFrame("f",
		[]float64{1, 2, 3, 4, 5}, []float64{1, 2, 3, 4, 5}))
	drawInto(t, lin, 500, 300)
	var linRanges []data.Range
	unsubL := lin.SubscribeRangeSelected(func(r data.Range) { linRanges = append(linRanges, r) })
	defer unsubL()
	lin.zoomToPixels(100, 300)
	if !lin.Zoomed() {
		t.Fatal("linear zoom set no domain")
	}
	if len(linRanges) != 0 {
		t.Fatalf("linear zoom published time ranges %v for index space", linRanges)
	}
}

// Infinite values must not leak into labels as "+InfT".
func TestWhiteBoxFormatValueInfinite(t *testing.T) {
	for _, v := range []float64{math.Inf(1), math.Inf(-1)} {
		if got := FormatValue(v, ""); got != "—" && (len(got) == 0 || got == "+InfT" || got == "-InfT" || got == "+Inf" || got == "-Inf") {
			t.Errorf("FormatValue(%v) = %q", v, got)
		}
	}
}
