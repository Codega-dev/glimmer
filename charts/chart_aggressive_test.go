package charts

// Aggressive edge-case sweep over Chart: hostile data, hostile sizes,
// hostile configuration. Every case must draw without panicking and must
// leave the widget in a sane state. Cases that expose wrong (non-panic)
// behaviour assert the right behaviour so the failure names the bug.
//
// The sweep runs in parallel: every TestStress* function and every t.Run
// inside it calls t.Parallel() first. A case must therefore build its own
// Chart and must never call theme.SetTheme, dispatch.SetActiveDispatcher or
// mutate any other package-level state. A test that needs to do so belongs
// in another file, as a serial test.

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
)

// stressSizes is the spread of canvas sizes every stress case draws at,
// including below-minimum and extreme aspects.
var stressSizes = [][2]int{
	{500, 300}, {160, 96}, {40, 30}, {1, 1},
	{2000, 60}, {60, 2000}, {1200, 800},
}

// crowdedSizes returns the sizes the one-category 1000-row case draws at.
// Full mode draws every stress size. Short mode drops {1200, 800}: 1000
// translucent full-slot bars there is ~1.3s of CPU overdraw down the same
// paintBars path the 500x300 draw already covers, and the full-mode run that
// CI's go test performs still draws it.
func crowdedSizes(short bool) [][2]int {
	if !short {
		return stressSizes
	}
	out := make([][2]int, 0, len(stressSizes))
	for _, wh := range stressSizes {
		if wh == [2]int{1200, 800} {
			continue
		}
		out = append(out, wh)
	}
	return out
}

// drawAllSizes exercises one configured chart at every stress size, driving
// readout + overlay.
func drawAllSizes(t *testing.T, c *Chart) {
	t.Helper()
	drawSizes(t, c, stressSizes)
}

// drawSizes exercises one configured chart at the given sizes, driving
// readout + overlay.
func drawSizes(t *testing.T, c *Chart, sizes [][2]int) {
	t.Helper()
	for _, wh := range sizes {
		w, h := wh[0], wh[1]
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("draw at %dx%d panicked: %v", w, h, r)
				}
			}()
			drawInto(t, c, w, h)
			g := c.geometry()
			// Overlay + readout must never panic, even with no geometry.
			c.SetHoveredSample(0, 0)
			_ = c.readoutRows(g)
			c.crosshairOn = true
			_ = c.readoutRows(g)
			c.crosshairOn = false
		}()
	}
}

func numFrame(name string, xs []float64, ys []float64) data.Frame {
	return data.NewFrame(name,
		data.NumberField("x", xs),
		data.NumberField("y", ys),
	)
}

func timeFrame(name string, base time.Time, step time.Duration, ys []float64) data.Frame {
	times := make([]time.Time, len(ys))
	for i := range times {
		times[i] = base.Add(time.Duration(i) * step)
	}
	return data.NewFrame(name,
		data.TimeField("time", times),
		data.NumberField("value", ys),
	)
}

func TestStressEmptyAndMissing(t *testing.T) {
	t.Parallel()
	t.Run("no frames at all", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-empty")
		drawAllSizes(t, c)
	})
	t.Run("zero-row frame", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-zerorow")
		c.SetFrames(data.NewFrame("empty",
			data.NumberField("x", nil),
			data.NumberField("y", nil),
		))
		drawAllSizes(t, c)
	})
	t.Run("frame with no fields", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-nofields")
		c.SetFrames(data.NewFrame("bare"))
		drawAllSizes(t, c)
	})
	t.Run("layer binds columns that do not exist", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-missing")
		c.Layers[0].X, c.Layers[0].Y = "nope-x", "nope-y"
		c.SetFrames(PreviewFrames()...)
		drawAllSizes(t, c)
		if len(c.resolved) != 0 {
			t.Fatalf("missing columns resolved %d series, want 0", len(c.resolved))
		}
	})
	t.Run("nil layer list", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-nolayers")
		c.Layers = nil
		c.SetFrames(PreviewFrames()...)
		drawAllSizes(t, c)
	})
}

func TestStressDegenerateValues(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	mk := func(id string, ys []float64) *Chart {
		c := NewChart(id)
		c.SetFrames(timeFrame("f", base, time.Hour, ys))
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		return c
	}
	t.Run("single point", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-single", []float64{42}))
	})
	t.Run("two points", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-two", []float64{1, 2}))
	})
	t.Run("all NaN", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-nan", []float64{math.NaN(), math.NaN(), math.NaN()}))
	})
	t.Run("all +Inf", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-inf", []float64{math.Inf(1), math.Inf(1)}))
	})
	t.Run("mixed Inf and finite", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-mixinf", []float64{1, math.Inf(1), 3, math.Inf(-1), 5}))
	})
	t.Run("constant values zero range", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-const", []float64{7, 7, 7, 7, 7}))
	})
	t.Run("all zeros", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-zeros", []float64{0, 0, 0, 0}))
	})
	t.Run("huge magnitude", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-huge", []float64{1e300, -1e300, 1e299, 0, -1e299}))
	})
	t.Run("tiny magnitude", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-tiny", []float64{1e-300, 2e-300, -1e-300, 0}))
	})
	t.Run("unsorted timestamps", func(t *testing.T) {
		t.Parallel()
		fr := data.NewFrame("f",
			data.TimeField("time", []time.Time{
				base.Add(3 * time.Hour), base, base.Add(time.Hour),
			}),
			data.NumberField("value", []float64{3, 1, 2}),
		)
		c := NewChart("s-unsorted")
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		c.SetFrames(fr)
		drawAllSizes(t, c)
	})
	t.Run("duplicate timestamps", func(t *testing.T) {
		t.Parallel()
		fr := data.NewFrame("f",
			data.TimeField("time", []time.Time{base, base, base}),
			data.NumberField("value", []float64{1, 2, 3}),
		)
		c := NewChart("s-dupe")
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		c.SetFrames(fr)
		drawAllSizes(t, c)
	})
}

func TestStressScales(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	t.Run("log with zeros and negatives", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-logneg")
		c.YScale = ScaleLog
		c.SetFrames(timeFrame("f", base, time.Hour, []float64{0, -5, 10, 0, 100, -1, 1000}))
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		drawAllSizes(t, c)
	})
	t.Run("log with all non-positive", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-logallneg")
		c.YScale = ScaleLog
		c.SetFrames(timeFrame("f", base, time.Hour, []float64{0, -1, -100}))
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		drawAllSizes(t, c)
	})
	t.Run("symlog crossing zero", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-symlog")
		c.YScale = ScaleSymlog
		c.SetFrames(timeFrame("f", base, time.Hour, []float64{-1e6, -1, 0, 1, 1e6}))
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		drawAllSizes(t, c)
	})
	t.Run("pinned YMin greater than YMax", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-yminmax")
		c.YMin, c.YMax = 100, 0
		c.SetFrames(timeFrame("f", base, time.Hour, []float64{1, 2, 3}))
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		drawAllSizes(t, c)
	})
	t.Run("pinned YMin equals YMax", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-ymineq")
		c.YMin, c.YMax = 5, 5
		c.SetFrames(timeFrame("f", base, time.Hour, []float64{1, 2, 3}))
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		drawAllSizes(t, c)
	})
	t.Run("Y2 combo with one side empty", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-y2")
		c.Layers = append(c.Layers, Layer{Mark: MarkLine, YAxis: 1})
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		c.Layers[1].X, c.Layers[1].Y = "time", "missing-col"
		c.SetFrames(timeFrame("f", base, time.Hour, []float64{1, 2, 3, 4}))
		drawAllSizes(t, c)
	})
}

func TestStressEveryVariantOnHostileData(t *testing.T) {
	t.Parallel()
	nasty := []data.Frame{
		numFrame("n", []float64{0, 0, 0}, []float64{0, 0, 0}),
		numFrame("m", []float64{math.NaN(), 1}, []float64{math.NaN(), 1}),
	}
	for _, v := range ChartVariants() {
		v := v
		t.Run("variant "+v, func(t *testing.T) {
			t.Parallel()
			c := NewChart("s-var-" + v)
			if !ApplyChartVariant(c, v) {
				t.Fatalf("ApplyChartVariant(%q) failed", v)
			}
			// Point layers at numeric columns where the recipe left them blank.
			for i := range c.Layers {
				if c.Layers[i].Mark == MarkSankey || c.Layers[i].Mark == MarkFunnel {
					continue
				}
				if c.Layers[i].X == "" {
					c.Layers[i].X = "x"
				}
				if c.Layers[i].Y == "" && c.Layers[i].Mark != MarkRule {
					c.Layers[i].Y = "y"
				}
			}
			c.SetFrames(nasty...)
			drawAllSizes(t, c)
		})
	}
}

func TestStressRegressionEdgeCases(t *testing.T) {
	t.Parallel()
	mk := func(id string, xs, ys []float64) *Chart {
		c := NewChart(id)
		ApplyChartVariant(c, "ScatterRegression")
		for i := range c.Layers {
			c.Layers[i].X, c.Layers[i].Y = "x", "y"
		}
		c.SetFrames(numFrame("f", xs, ys))
		return c
	}
	t.Run("single point regression", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-reg1", []float64{1}, []float64{2}))
	})
	t.Run("vertical line xs constant", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-regvert", []float64{5, 5, 5}, []float64{1, 2, 3}))
	})
	t.Run("all NaN regression", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-regnan",
			[]float64{math.NaN(), math.NaN()}, []float64{math.NaN(), math.NaN()}))
	})
	t.Run("two point regression", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-reg2", []float64{0, 1}, []float64{0, 1}))
	})
}

func TestStressHistogramEdgeCases(t *testing.T) {
	t.Parallel()
	mk := func(id string, ys []float64) *Chart {
		c := NewChart(id)
		ApplyChartVariant(c, "Histogram")
		for i := range c.Layers {
			c.Layers[i].Y = "y"
		}
		c.SetFrames(numFrame("f",
			[]float64{1, 2, 3, 4, 5}[:len(ys)], ys))
		return c
	}
	t.Run("constant column", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-hconst", []float64{3, 3, 3, 3, 3}))
	})
	t.Run("single value", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-hsingle")
		ApplyChartVariant(c, "Histogram")
		for i := range c.Layers {
			c.Layers[i].Y = "y"
		}
		c.SetFrames(numFrame("f", []float64{1}, []float64{9}))
		drawAllSizes(t, c)
	})
	t.Run("all NaN", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-hnan", []float64{math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()}))
	})
}

func TestStressFunnel(t *testing.T) {
	t.Parallel()
	stages := func(id string, counts []float64) *Chart {
		names := make([]string, len(counts))
		for i := range names {
			names[i] = string(rune('A' + i))
		}
		c := NewChart(id)
		ApplyChartVariant(c, "Funnel")
		for i := range c.Layers {
			c.Layers[i].X, c.Layers[i].Y = "stage", "count"
		}
		c.SetFrames(data.NewFrame("stages",
			data.StringField("stage", names),
			data.NumberField("count", counts),
		))
		return c
	}
	t.Run("empty", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, stages("s-funempty", nil))
	})
	t.Run("single stage", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, stages("s-funsingle", []float64{10}))
	})
	t.Run("zero counts", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, stages("s-funzero", []float64{0, 0, 0}))
	})
	t.Run("growing downstream inventory not cohort", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, stages("s-fungrow", []float64{5, 50, 10}))
	})
	t.Run("negative and NaN counts", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, stages("s-funneg", []float64{10, -3, math.NaN(), 4}))
	})
	t.Run("fifty stages", func(t *testing.T) {
		t.Parallel()
		counts := make([]float64, 50)
		for i := range counts {
			counts[i] = float64(50 - i)
		}
		drawAllSizes(t, stages("s-fun50", counts))
	})
}

func TestStressSankey(t *testing.T) {
	t.Parallel()
	stagesFrame := func() data.Frame {
		return data.NewFrame("funnel",
			data.StringField("stage", []string{"open", "review", "done"}),
			data.NumberField("count", []float64{10, 6, 4}),
			data.StringField("stateId", []string{"open", "review", "done"}),
		)
	}
	linksFrame := func() data.Frame {
		return data.NewFrame("funnel-links",
			data.StringField("from", []string{"open", "review", "ghost"}),
			data.StringField("to", []string{"review", "done", "done"}),
			data.NumberField("count", []float64{6, 4, 99}),
		)
	}
	mk := func(id string, frames ...data.Frame) *Chart {
		c := NewChart(id)
		ApplyChartVariant(c, "Sankey")
		c.SetFrames(frames...)
		return c
	}
	t.Run("no frames", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-sanempty"))
	})
	t.Run("stages without links", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-sannolinks", stagesFrame()))
	})
	t.Run("links naming unknown stage", func(t *testing.T) {
		t.Parallel()
		drawAllSizes(t, mk("s-san ghost", stagesFrame(), linksFrame()))
	})
	t.Run("zero inventory everywhere", func(t *testing.T) {
		t.Parallel()
		z := data.NewFrame("funnel",
			data.StringField("stage", []string{"a", "b"}),
			data.NumberField("count", []float64{0, 0}),
			data.StringField("stateId", []string{"a", "b"}),
		)
		drawAllSizes(t, mk("s-sanzero", z))
	})
}

func TestStressCrowding(t *testing.T) {
	t.Parallel()
	t.Run("sixty series palette and readout cap", func(t *testing.T) {
		t.Parallel()
		base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
		var frames []data.Frame
		for i := 0; i < 60; i++ {
			ys := []float64{float64(i), float64(i + 1), float64(i + 2)}
			frames = append(frames, timeFrame("s", base, time.Hour, ys))
		}
		c := NewChart("s-60")
		c.SetFrames(frames...)
		drawInto(t, c, 500, 300)
		g := c.geometry()
		c.crosshairOn = true
		rows := c.readoutRows(g)
		if len(rows) > maxReadoutRows {
			t.Fatalf("readout has %d rows, cap is %d", len(rows), maxReadoutRows)
		}
		drawAllSizes(t, c)
	})
	t.Run("all series hidden", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-allhidden")
		c.SetFrames(PreviewFrames()...)
		drawInto(t, c, 500, 300)
		for _, s := range c.resolved {
			c.hiddenKeys[s.srcKey] = true
		}
		c.Refresh()
		drawAllSizes(t, c)
	})
	t.Run("thousand rows in one category", func(t *testing.T) {
		t.Parallel()
		n := 1000
		cats := make([]string, n)
		vals := make([]float64, n)
		for i := range cats {
			cats[i] = "cat"
			vals[i] = float64(i % 7)
		}
		c := NewChart("s-1000cat")
		ApplyChartVariant(c, "Bar")
		c.SetFrames(data.NewFrame("f",
			data.StringField("region", cats),
			data.NumberField("requests", vals),
		))
		drawSizes(t, c, crowdedSizes(testing.Short()))
	})
	t.Run("thousand categories on band axis", func(t *testing.T) {
		t.Parallel()
		n := 1000
		cats := make([]string, n)
		vals := make([]float64, n)
		for i := range cats {
			cats[i] = "cat" + strconv.Itoa(i)
			vals[i] = float64(i % 7)
		}
		c := NewChart("s-1000cat-distinct")
		ApplyChartVariant(c, "Bar")
		c.SetFrames(data.NewFrame("f",
			data.StringField("region", cats),
			data.NumberField("requests", vals),
		))
		drawAllSizes(t, c)
		if kind := c.geometry().xs.kind; kind != ScaleBand {
			t.Fatalf("x scale kind = %v, want ScaleBand", kind)
		}
		if len(c.resolved) != 1 || c.resolved[0].len() != n {
			t.Fatalf("resolved %d series, want exactly one of %d samples", len(c.resolved), n)
		}
	})
	t.Run("hundred thousand points decimation", func(t *testing.T) {
		t.Parallel()
		n := 100000
		ys := make([]float64, n)
		for i := range ys {
			ys[i] = math.Sin(float64(i) / 50)
		}
		c := NewChart("s-100k")
		c.SetFrames(timeFrame("f", time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), time.Second, ys))
		c.Layers[0].X, c.Layers[0].Y = "time", "value"
		drawInto(t, c, 500, 300)
	})
}

func TestStressInteractionGuards(t *testing.T) {
	t.Parallel()
	t.Run("SetRange degenerate windows are no-ops", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-range")
		c.SetFrames(PreviewFrames()...)
		drawInto(t, c, 500, 300)
		base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
		c.SetRange(data.Range{Start: base, End: base})
		if c.Zoomed() {
			t.Fatalf("equal-end range zoomed the chart")
		}
		c.SetRange(data.Range{Start: base.Add(time.Hour), End: base})
		if c.Zoomed() {
			t.Fatalf("inverted range zoomed the chart")
		}
	})
	t.Run("SetHoveredSample out of range never arms crosshair", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-hover")
		c.SetFrames(PreviewFrames()...)
		drawInto(t, c, 500, 300)
		c.SetHoveredSample(-1, 0)
		c.SetHoveredSample(999, 0)
		c.SetHoveredSample(0, -1)
		c.SetHoveredSample(0, 1<<30)
		// Out-of-range pins must not arm the overlay; drawing must hold.
		drawInto(t, c, 500, 300)
	})
	t.Run("rule-only chart", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-ruleonly")
		c.Layers = []Layer{{Mark: MarkRule, Value: 80, Label: "SLO"}}
		c.SetFrames(PreviewFrames()...)
		drawAllSizes(t, c)
	})
	t.Run("zero-size layout", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-zero")
		c.SetFrames(PreviewFrames()...)
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("zero-size layout panicked: %v", r)
				}
			}()
			c.Layout(render.Rect{W: 0, H: 0})
			g := c.geometry()
			_ = c.readoutRows(g)
		}()
	})
	t.Run("stacked bar with negatives and NaN", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-stackneg")
		ApplyChartVariant(c, "StackedBar")
		c.SetFrames(data.NewFrame("f",
			data.StringField("k", []string{"a", "b", "c", "d"}),
			data.NumberField("v", []float64{5, -3, math.NaN(), 2}),
		))
		drawAllSizes(t, c)
	})
	t.Run("bar with negative values", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-barneg")
		ApplyChartVariant(c, "Bar")
		c.SetFrames(data.NewFrame("f",
			data.StringField("k", []string{"a", "b", "c"}),
			data.NumberField("v", []float64{-5, 3, -2}),
		))
		drawAllSizes(t, c)
	})
	t.Run("percent area with all-zero slice", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-pctzero")
		ApplyChartVariant(c, "PercentArea")
		base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
		times := []time.Time{base, base.Add(time.Hour)}
		c.SetFrames(data.NewFrame("f",
			data.TimeField("time", times),
			data.NumberField("a", []float64{0, 0}),
			data.NumberField("b", []float64{0, 0}),
		))
		drawAllSizes(t, c)
	})
	t.Run("very long labels and titles", func(t *testing.T) {
		t.Parallel()
		c := NewChart("s-long")
		long := ""
		for len(long) < 600 {
			long += "long label text "
		}
		c.Title, c.XTitle, c.YTitle = long, long, long
		c.SetFrames(PreviewFrames()...)
		drawAllSizes(t, c)
	})
}
