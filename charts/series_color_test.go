package charts

import (
	"image/color"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/data"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// withPrimary installs a minimal theme carrying a recognisable Primary. The
// charts package cannot import themes (themes registers chart variants,
// so it imports charts), and the palette matters here only as a value to
// compare against.
func withPrimary(t *testing.T, primary color.RGBA) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	th := &theme.Theme{Tokens: theme.Tokens{Primary: primary, Error: color.RGBA{0xB3, 0x26, 0x1E, 0xFF}}}
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	return th.Tokens
}

// bandedLayer is the shape a server-bucketed metric binds to: one value column
// with its spread alongside — the plugin-health chart's own configuration.
func bandedLayer() []Layer {
	return []Layer{{
		Mark: MarkLine, X: "time", Y: "value",
		Spread: "stddev", Uncertainty: UncertaintySD,
	}}
}

// A categorical palette earns its keep by telling several series apart. With
// one series there is nothing to tell apart, and a chart that ignores the
// theme's own accent just looks like it came from somewhere else.
func TestSingleSeriesTakesThePrimaryColour(t *testing.T) {
	tok := withPrimary(t, color.RGBA{0x67, 0x50, 0xA4, 0xFF})
	st := chartPaletteFor(theme.Active().Tokens)

	one := NewChart("one")
	one.Layers = bandedLayer()
	one.SetFrames(PreviewBandedFrame())
	one.Layout(render.Rect{W: 400, H: 200})
	if len(one.resolved) != 1 {
		t.Fatalf("resolved %d series, want 1", len(one.resolved))
	}
	if got := one.seriesColor(one.resolved[0], st, tok); got != tok.Primary {
		t.Errorf("single series painted %v, want the theme Primary %v", got, tok.Primary)
	}

	// Two series go back to the categorical ramp, which is what keeps them
	// distinguishable.
	many := NewChart("many")
	many.SetFrames(PreviewFrames()...)
	many.Layout(render.Rect{W: 400, H: 200})
	if len(many.resolved) != 2 {
		t.Fatalf("resolved %d series, want 2", len(many.resolved))
	}
	a := many.seriesColor(many.resolved[0], st, tok)
	b := many.seriesColor(many.resolved[1], st, tok)
	if a == b {
		t.Error("two series painted the same colour")
	}
	if a == tok.Primary {
		t.Error("a multi-series chart should use the categorical ramp, not Primary")
	}
	if a != theme.SeriesColor(0) {
		t.Errorf("slot 0 painted %v, want the categorical ramp %v", a, theme.SeriesColor(0))
	}
}

// A threshold rule is chrome. Adding one must not cost the chart its Primary,
// and the rule itself keeps the threshold colour.
func TestARuleDoesNotCountAsASecondSeries(t *testing.T) {
	tok := withPrimary(t, color.RGBA{0x67, 0x50, 0xA4, 0xFF})
	st := chartPaletteFor(theme.Active().Tokens)

	c := NewChart("c")
	c.Layers = append(bandedLayer(), Layer{Mark: MarkRule, Value: 80, Label: "SLO"})
	c.SetFrames(PreviewBandedFrame())
	c.Layout(render.Rect{W: 400, H: 200})

	var data, rule *series
	for i := range c.resolved {
		if c.resolved[i].layer.Mark == MarkRule {
			rule = &c.resolved[i]
		} else {
			data = &c.resolved[i]
		}
	}
	if data == nil || rule == nil {
		t.Fatalf("expected one data series and one rule, got %d series", len(c.resolved))
	}
	if got := c.seriesColor(*data, st, tok); got != tok.Primary {
		t.Errorf("data series painted %v, want Primary %v — a rule is not a second series", got, tok.Primary)
	}
	if got := c.seriesColor(*rule, st, tok); got == tok.Primary {
		t.Error("the rule took the data colour; it should paint as a threshold")
	}
}

// Hiding one of two series leaves one drawn, but the palette must not shuffle
// underneath the reader: the survivor keeps the colour it already had.
func TestHidingASeriesDoesNotRecolourTheSurvivor(t *testing.T) {
	tok := withPrimary(t, color.RGBA{0x67, 0x50, 0xA4, 0xFF})
	st := chartPaletteFor(theme.Active().Tokens)

	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	c.Layout(render.Rect{W: 400, H: 200})
	before := c.seriesColor(c.resolved[1], st, tok)

	c.toggleSeries(0)
	if !c.resolved[0].hidden {
		t.Fatal("precondition: series 0 should be hidden")
	}
	if got := c.seriesColor(c.resolved[1], st, tok); got != before {
		t.Errorf("the visible series changed from %v to %v when its neighbour was hidden", before, got)
	}
}

// twoPluginFrames mirrors the plugin-health shape: one frame per group, named
// by the group key, with the value column the server's aggregate produced.
func twoPluginFrames(t *testing.T) []data.Frame {
	t.Helper()
	times := make([]time.Time, 8)
	vals := make([]float64, 8)
	base := time.Date(2026, time.August, 27, 11, 0, 0, 0, time.UTC)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Minute)
		vals[i] = float64(10 + i)
	}
	return []data.Frame{
		data.NewFrame("mci", data.TimeField("time", times), data.NumberField("avg", vals)),
		data.NewFrame("search", data.TimeField("time", times), data.NumberField("avg", vals)),
	}
}

// The complaint this exists for: a dashboard's panels each coloured by
// position, so "search" was the accent colour on the panel where it was the
// only series and a categorical slot on the panel where mci had joined it.
// Sharing a scale makes the NAME carry the colour.
func TestSharedScaleMatchesColoursAcrossCharts(t *testing.T) {
	tok := withPrimary(t, color.RGBA{0x67, 0x50, 0xA4, 0xFF})
	st := chartPaletteFor(theme.Active().Tokens)
	scale := NewColorScale()

	// One panel sees both plugins.
	both := NewChart("both")
	both.Colors = scale
	both.Layers = []Layer{{Mark: MarkLine, X: "time", Y: "avg"}}
	both.SetFrames(twoPluginFrames(t)...)
	both.Layout(render.Rect{W: 400, H: 200})

	// The other sees only one of them — the state the CPU panel was in.
	alone := NewChart("alone")
	alone.Colors = scale
	alone.Layers = []Layer{{Mark: MarkLine, X: "time", Y: "avg"}}
	alone.SetFrames(twoPluginFrames(t)[1]) // just "search"
	alone.Layout(render.Rect{W: 400, H: 200})

	find := func(c *Chart, label string) series {
		t.Helper()
		for i := range c.resolved {
			if c.resolved[i].label == label {
				return c.resolved[i]
			}
		}
		t.Fatalf("chart %s has no series %q", c.ID(), label)
		return series{}
	}

	onBoth := both.seriesColor(find(both, "search"), st, tok)
	onAlone := alone.seriesColor(find(alone, "search"), st, tok)
	if onBoth != onAlone {
		t.Errorf("search is %v on one chart and %v on the other", onBoth, onAlone)
	}
	// And it is not simply that everything went Primary.
	if mci := both.seriesColor(find(both, "mci"), st, tok); mci == onBoth {
		t.Error("mci and search share a colour on the chart that shows both")
	}
}

// When the whole group only ever speaks about one series, the accent colour is
// still the right answer — the single-colour rule moves up to the scale rather
// than disappearing.
func TestSharedScaleWithOneSeriesStillTakesPrimary(t *testing.T) {
	tok := withPrimary(t, color.RGBA{0x67, 0x50, 0xA4, 0xFF})
	st := chartPaletteFor(theme.Active().Tokens)
	scale := NewColorScale()

	a := NewChart("a")
	a.Colors = scale
	a.Layers = []Layer{{Mark: MarkLine, X: "time", Y: "avg"}}
	a.SetFrames(twoPluginFrames(t)[1])
	a.Layout(render.Rect{W: 400, H: 200})

	b := NewChart("b")
	b.Colors = scale
	b.Layers = []Layer{{Mark: MarkLine, X: "time", Y: "avg"}}
	b.SetFrames(twoPluginFrames(t)[1])
	b.Layout(render.Rect{W: 400, H: 200})

	for _, c := range []*Chart{a, b} {
		if got := c.seriesColor(c.resolved[0], st, tok); got != tok.Primary {
			t.Errorf("%s painted %v, want Primary %v", c.ID(), got, tok.Primary)
		}
	}
}

// A slot is never re-issued: a series that shows up later takes the next free
// one rather than shuffling the colours a reader has already learned.
func TestColorScaleKeepsSlotsStable(t *testing.T) {
	scale := NewColorScale()
	scale.Assign([]string{"search"})
	first := scale.Slot("search")

	scale.Assign([]string{"mci", "wiki"})
	if got := scale.Slot("search"); got != first {
		t.Errorf("search moved from slot %d to %d when other series arrived", first, got)
	}
	// Later arrivals sort within their own batch, so one chart's set is
	// assigned deterministically.
	if scale.Slot("mci") >= scale.Slot("wiki") {
		t.Errorf("batch not assigned in sorted order: mci=%d wiki=%d", scale.Slot("mci"), scale.Slot("wiki"))
	}
	if scale.Len() != 3 {
		t.Errorf("scale holds %d series, want 3", scale.Len())
	}
}
