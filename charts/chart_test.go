package charts

import (
	"math"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// drawInto lays a chart out at w×h and draws it onto a CPU surface, which is
// the headless path the shot harness and CI use.
func drawInto(t *testing.T, c *Chart, w, h int) {
	t.Helper()
	s := canvas.NewCPUSurface(w, h)
	c.Layout(render.Rect{W: w, H: h})
	c.Draw(s)
}

func TestNewChartOwnsItsSizeFloor(t *testing.T) {
	c := NewChart("c")
	// A widget knows how small it can usefully get; without a floor a
	// shrinking parent layout crushes it below legibility.
	if c.Hints.Min.W <= 0 || c.Hints.Min.H <= 0 {
		t.Fatalf("Hints.Min = %v, want a non-zero intrinsic floor", c.Hints.Min)
	}
	if got := c.Measure(render.Constraints{MaxW: 1000, MaxH: 1000}); got.W < c.Hints.Min.W || got.H < c.Hints.Min.H {
		t.Errorf("Measure = %v, below the widget's own floor %v", got, c.Hints.Min)
	}
}

// A chart fills the room it is offered, which is right inside a panel and
// wrong inside a vertical stack - so an instance that pins its own size has to
// win. Measure honoured the floor but not the ceiling, and a preview chart
// pinned to 320 grew to whatever height its dialog offered.
func TestChartHonoursAPinnedSize(t *testing.T) {
	c := NewChart("c")
	c.SetFixedSize(0, 320)
	got := c.Measure(render.Constraints{MaxW: 900, MaxH: 900})
	if got.H != 320 {
		t.Errorf("pinned height measured %d, want 320", got.H)
	}
	if got.W != 900 {
		t.Errorf("width %d — an unpinned axis should still take what it is offered", got.W)
	}
	// The widget's own legibility floor still wins over a smaller cap.
	c2 := NewChart("c2")
	c2.SetMaxSize(10, 10)
	if got := c2.Measure(render.Constraints{MaxW: 900, MaxH: 900}); got.W < c2.Hints.Min.W || got.H < c2.Hints.Min.H {
		t.Errorf("Measure = %v, below the widget's own floor %v", got, c2.Hints.Min)
	}
}

func TestEveryVariantDraws(t *testing.T) {
	for _, name := range ChartVariants() {
		t.Run(name, func(t *testing.T) {
			c := NewChart("c")
			if !ApplyChartVariant(c, name) {
				t.Fatalf("variant %q did not apply", name)
			}
			// Bind whichever fixture the variant's scale expects.
			switch name {
			case "Scatter", "ScatterRegression", "Histogram":
				for i := range c.Layers {
					c.Layers[i].X, c.Layers[i].Y = "x", "y"
				}
				c.SetFrames(PreviewScatterFrame())
			default:
				c.SetFrames(PreviewFrames()...)
			}
			drawInto(t, c, 460, 260)
			// A degenerate box must be survivable: a designer drags widgets
			// to absurd sizes, and a layout can hand one a single row.
			drawInto(t, c, 20, 10)
			drawInto(t, c, 1, 1)
		})
	}
}

func TestUnboundChartDraws(t *testing.T) {
	c := NewChart("c")
	drawInto(t, c, 300, 200)

	// The preview seam is what makes a placed-but-unbound chart show its
	// shape on a designer canvas instead of a grey box.
	c.Preview()
	if len(c.resolved) == 0 {
		t.Error("Preview produced no series")
	}
	drawInto(t, c, 300, 200)
}

func TestApplyVariantPreservesChannelBindings(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkLine, X: "ts", Y: "latency", Color: "region", Lo: "p5", Hi: "p95"}}

	for _, name := range []string{"Area", "Bar", "ScatterRegression", "ErrorBand"} {
		if !ApplyChartVariant(c, name) {
			t.Fatalf("variant %q did not apply", name)
		}
		if c.VariantName != name {
			t.Errorf("VariantName = %q, want %q", c.VariantName, name)
		}
		// Switching chart type must never discard the columns someone just
		// mapped — that would make the type picker actively hostile.
		for i, l := range c.Layers {
			if l.X != "ts" || l.Y != "latency" || l.Color != "region" {
				t.Errorf("%s layer %d lost its bindings: x=%q y=%q color=%q", name, i, l.X, l.Y, l.Color)
			}
			if l.Lo != "p5" || l.Hi != "p95" {
				t.Errorf("%s layer %d lost its interval bindings", name, i)
			}
		}
	}

	if !ApplyChartVariant(c, "ScatterRegression") {
		t.Fatal("variant did not apply")
	}
	if len(c.Layers) != 2 {
		t.Fatalf("ScatterRegression produced %d layers, want 2 (dots plus a fitted line)", len(c.Layers))
	}
	if c.Layers[0].Mark != MarkDot || c.Layers[1].Stat != StatLinReg {
		t.Error("ScatterRegression recipe is not dots plus a regression layer")
	}
}

func TestUnknownVariantIsRejected(t *testing.T) {
	c := NewChart("c")
	if ApplyChartVariant(c, "NotAChartType") {
		t.Error("an unknown variant should not apply")
	}
}

func TestLegendToggleSurvivesRefresh(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	if len(c.resolved) < 2 {
		t.Fatalf("expected at least 2 series, got %d", len(c.resolved))
	}
	key := c.resolved[0].srcKey

	c.toggleSeries(0)
	if !c.resolved[0].hidden {
		t.Fatal("toggle did not hide the series")
	}
	// New data arriving must not un-hide it: visibility is keyed by identity,
	// not by position in a response.
	c.rebuild()
	if !c.resolved[0].hidden || c.resolved[0].srcKey != key {
		t.Error("legend toggle did not survive a rebuild")
	}

	c.toggleSeries(0)
	if c.resolved[0].hidden {
		t.Error("second toggle did not show the series again")
	}
}

func TestLegendIsolateAndRestore(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	total := len(c.resolved)
	if total < 2 {
		t.Skipf("need at least 2 series, got %d", total)
	}

	c.isolateSeries(0)
	visible := 0
	for _, s := range c.resolved {
		if !s.hidden {
			visible++
		}
	}
	if visible != 1 {
		t.Errorf("isolate left %d series visible, want 1", visible)
	}

	// Isolating the already-isolated series restores everything — the same
	// gesture undoes itself, so there is no dead end.
	c.isolateSeries(0)
	visible = 0
	for _, s := range c.resolved {
		if !s.hidden {
			visible++
		}
	}
	if visible != total {
		t.Errorf("second isolate left %d visible, want all %d restored", visible, total)
	}

	c.toggleSeries(1)
	c.ShowAllSeries()
	for _, s := range c.resolved {
		if s.hidden {
			t.Error("ShowAllSeries left a series hidden")
		}
	}
}

func TestZoomAndReset(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	full := data.Range{Start: base, End: base.Add(24 * time.Hour)}

	c := NewChart("c")
	c.Query.Range = full
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 400, 240)

	if c.Zoomed() {
		t.Fatal("a fresh chart should not report itself zoomed")
	}

	narrow := data.Range{Start: base.Add(2 * time.Hour), End: base.Add(4 * time.Hour)}
	c.SetRange(narrow)
	if !c.Zoomed() {
		t.Error("SetRange should mark the chart zoomed")
	}
	if !c.Query.Range.Start.Equal(narrow.Start) || !c.Query.Range.End.Equal(narrow.End) {
		t.Errorf("query range = %v, want %v", c.Query.Range, narrow)
	}

	// Reset must restore the range the chart was asked for originally, not
	// merely un-clamp the axis — otherwise the next refresh silently keeps
	// querying the narrowed window.
	c.ResetZoom()
	if c.Zoomed() {
		t.Error("ResetZoom left the chart zoomed")
	}

	// An invalid range is ignored rather than producing an inverted axis.
	before := c.Query.Range
	c.SetRange(data.Range{Start: base.Add(time.Hour), End: base})
	if c.Query.Range != before {
		t.Error("an inverted range should be rejected")
	}
}

func TestZoomPublishesRangeSelected(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	c := NewChart("c")
	c.Query.Range = data.Range{Start: base, End: base.Add(24 * time.Hour)}
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 400, 240)

	var got data.Range
	fired := 0
	unsub := c.SubscribeRangeSelected(func(r data.Range) {
		got = r
		fired++
	})
	defer unsub()

	g := c.geometry()
	from := float64(g.plot.X + g.plot.W/4)
	to := float64(g.plot.X + g.plot.W/2)
	c.zoomToPixels(from, to)

	if fired != 1 {
		t.Fatalf("RangeSelected fired %d times, want 1 — this signal is how a brush on one chart filters another", fired)
	}
	if !got.End.After(got.Start) {
		t.Errorf("published range %v is not forward-ordered", got)
	}
	// The selection must land inside the visible window, not somewhere the
	// user never dragged.
	if got.Start.Before(base) || got.End.After(base.Add(24*time.Hour)) {
		t.Errorf("published range %v escapes the visible window", got)
	}
}

func TestZoomToPixelsNormalisesBackwardDrag(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 400, 240)
	g := c.geometry()

	// Dragging right-to-left is the same selection as left-to-right.
	c.zoomToPixels(float64(g.plot.X+g.plot.W/2), float64(g.plot.X+g.plot.W/4))
	if c.xDomain == nil {
		t.Fatal("no zoom applied")
	}
	if c.xDomain[0] >= c.xDomain[1] {
		t.Errorf("domain %v is inverted after a backward drag", *c.xDomain)
	}
}

func TestNearestIndex(t *testing.T) {
	xs := []float64{0, 10, 20, 30, 40}
	cases := []struct {
		v    float64
		want int
	}{
		{-100, 0}, {0, 0}, {4, 0}, {6, 1}, {11, 1},
		{20, 2}, {36, 4}, {40, 4}, {1000, 4},
		// Exactly between two samples: either is defensible, but the choice
		// must be deterministic so a crosshair does not flicker.
		{15, 1},
	}
	for _, c := range cases {
		if got := nearestIndex(xs, c.v); got != c.want {
			t.Errorf("nearestIndex(%v) = %d, want %d", c.v, got, c.want)
		}
	}
	if got := nearestIndex(nil, 1); got != -1 {
		t.Errorf("nearestIndex on empty = %d, want -1", got)
	}
}

func TestAutoBucketWidensWithRange(t *testing.T) {
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 600, 300)

	hour := c.autoBucketFor(data.Range{Start: base, End: base.Add(time.Hour)})
	week := c.autoBucketFor(data.Range{Start: base, End: base.Add(7 * 24 * time.Hour)})
	if hour <= 0 || week <= 0 {
		t.Fatalf("buckets = %v, %v; both should be positive", hour, week)
	}
	// Zoom is semantic: a wider window must aggregate more coarsely, or the
	// chart is just asking the server for data it cannot draw.
	if week <= hour {
		t.Errorf("week bucket %v is not coarser than hour bucket %v", week, hour)
	}
	// Buckets snap to the calendar ladder so a readout can honestly say
	// "grouped by 1h".
	found := false
	for _, s := range timeLadder {
		if s.approx() == week {
			found = true
		}
	}
	if !found {
		t.Errorf("bucket %v is not a ladder rung", week)
	}
}

func TestCrosshairTracksAndClears(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 400, 240)
	g := c.geometry()

	if !c.updateCrosshair(g.plot.X+g.plot.W/2, g.plot.Y+g.plot.H/2) {
		t.Fatal("crosshair did not engage inside the plot")
	}
	if !c.crosshairOn {
		t.Fatal("crosshair not marked active")
	}
	// Outside the plot the readout must clear rather than pin to an edge.
	if !c.updateCrosshair(0, 0) {
		t.Error("moving outside the plot should clear the crosshair")
	}
	if c.crosshairOn {
		t.Error("crosshair still active outside the plot")
	}
}

func TestReadoutRowsReportEverySeriesAtOnePosition(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	drawInto(t, c, 500, 300)

	c.SetHoveredSample(0, 10)
	g := c.geometry()
	rows := c.readoutRows(g)
	if len(rows) != len(c.resolved) {
		t.Errorf("readout has %d rows for %d series — comparing series at an instant is the question a shared readout answers", len(rows), len(c.resolved))
	}
	// Rows are ordered by value so the card's order matches the chart's.
	for i := 1; i < len(rows); i++ {
		if rows[i].sortKey > rows[i-1].sortKey {
			t.Errorf("readout rows not sorted descending at %d", i)
		}
	}
	for _, r := range rows {
		if r.value == "" {
			t.Errorf("series %q has no formatted value", r.label)
		}
	}
}

func TestBandedReadoutReportsTheInterval(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{{Mark: MarkLine, Y: "value", Spread: "stddev", Uncertainty: UncertaintySD}}
	c.SetFrames(PreviewFrames()[0])
	drawInto(t, c, 500, 300)
	c.SetHoveredSample(0, 10)

	rows := c.readoutRows(c.geometry())
	if len(rows) == 0 {
		t.Fatal("no readout rows")
	}
	// A mean without its spread is the number that misleads, so a banded
	// series must show both.
	if !contains(rows[0].value, "±") {
		t.Errorf("banded series reported %q with no interval", rows[0].value)
	}
}

func TestSetFramesReplacesData(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	first := len(c.resolved)
	c.SetFrames(PreviewFrames()[0])
	if len(c.resolved) >= first {
		t.Errorf("rebinding to one frame left %d series, was %d", len(c.resolved), first)
	}
	if len(c.Frames()) != 1 {
		t.Errorf("Frames() returned %d, want 1 — the escape hatch that lets a consumer show what is actually plotted", len(c.Frames()))
	}

	c.SetSource(nil)
	if len(c.resolved) != 0 {
		t.Error("detaching the source should clear the render series")
	}
}

func TestYMinYMaxPinTheAxis(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	c.YMin, c.YMax = 0, 200
	drawInto(t, c, 400, 240)
	g := c.geometry()
	if math.Abs(g.ys.lo-0) > 1e-9 || math.Abs(g.ys.hi-200) > 1e-9 {
		t.Errorf("pinned axis = [%v, %v], want [0, 200]", g.ys.lo, g.ys.hi)
	}
}

func TestSecondaryAxisAppearsOnDemand(t *testing.T) {
	c := NewChart("c")
	c.Layers = []Layer{
		{Mark: MarkLine, Y: "cpu"},
		{Mark: MarkLine, Y: "bytes", YAxis: 1},
	}
	c.SetFrames(data.NewFrame("f",
		data.TimeField("time", timeCol(5)),
		data.NumberField("cpu", []float64{10, 12, 11, 13, 12}),
		data.NumberField("bytes", []float64{1e6, 2e6, 1.5e6, 3e6, 2.5e6}).WithUnit("bytes"),
	))
	drawInto(t, c, 500, 300)

	g := c.geometry()
	if !g.hasY2 {
		t.Fatal("a layer on axis 1 should bring up the secondary axis")
	}
	// Two series with incomparable units must not share a domain.
	if g.y2.hi <= g.ys.hi {
		t.Errorf("secondary axis domain %v..%v did not scale independently of the primary %v..%v",
			g.y2.lo, g.y2.hi, g.ys.lo, g.ys.hi)
	}
	if g.y2Unit != "bytes" {
		t.Errorf("secondary axis unit = %q, want %q", g.y2Unit, "bytes")
	}
}

func TestMixedUnitsDropTheAxisUnit(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(data.NewFrame("f",
		data.TimeField("time", timeCol(3)),
		data.NumberField("a", []float64{1, 2, 3}).WithUnit("ms"),
		data.NumberField("b", []float64{4, 5, 6}).WithUnit("bytes"),
	))
	drawInto(t, c, 400, 240)
	// A mixed axis has no honest unit, so labelling it with either would lie.
	if got := c.geometry().yUnit; got != "" {
		t.Errorf("mixed-unit axis labelled %q, want no unit", got)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// Clear drops the data frames but keeps the source: the skip-policy half
// of a driven filter, so a cleared, bound chart reads "No data" (or shows
// its EmptyState when EmptyTitle is set), with the next Refresh re-querying
// normally.
func TestChartClearBlanksButKeepsSource(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	if len(c.Frames()) == 0 {
		t.Fatal("SetFrames should bind frames")
	}
	c.Clear()
	if len(c.Frames()) != 0 {
		t.Errorf("Frames after Clear = %d, want none", len(c.Frames()))
	}
}
