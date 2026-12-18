// Package chartshots provides Chart shot factories for the widget-shots
// binary. Every scene is populated through deterministic sample data (the same
// core.Previewable seam the designer uses), so a PNG diff between two builds
// only ever shows a real rendering change and never the clock moving.
package chartshots

import (
	"fmt"
	"math"
	"time"

	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/numfmt"
	"github.com/ricochet2200/glimmer/stats"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one Chart scene: Name is the PNG filename (no extension),
// W×H the canvas size, Make the configured widget, and Desc/Expect the
// human-facing review notes. Every Chart scene uses the 460x420 canvas,
// because TestCanvasUniformPerWidget in scenes holds a widget's scenes to one
// size.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// chart builds a Chart of the named variant over the preview frames.
func chart(id, variant string) *charts.Chart {
	c := charts.NewChart(id)
	charts.ApplyChartVariant(c, variant)
	c.SetFrames(charts.PreviewFrames()...)
	return c
}

// arcChart builds a donut or pie over the preview fixture (five traffic
// channels), captioned "Visits", with sector hot hot (-1 for none).
func arcChart(id, variant string, hot int) *charts.Chart {
	c := charts.NewChart(id)
	charts.ApplyChartVariant(c, variant)
	c.Layers[0].Label = "Visits"
	c.Preview()
	c.SetArcHot(hot)
	return c
}

// scatter builds a Chart over the deterministic scatter cloud, binding the two
// numeric columns explicitly the way the wizard's channel step does.
func scatter(id, variant string) *charts.Chart {
	c := charts.NewChart(id)
	charts.ApplyChartVariant(c, variant)
	for i := range c.Layers {
		c.Layers[i].X = "x"
		c.Layers[i].Y = "y"
	}
	c.SetFrames(charts.PreviewScatterFrame())
	return c
}

// periodChart compares two 30-day series: "This period" solid and "Previous
// period" in the given stroke style.
func periodChart(id string, prev charts.StrokeStyle) *charts.Chart {
	const n = 30
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	times := make([]time.Time, n)
	now := make([]float64, n)
	old := make([]float64, n)
	for i := range times {
		times[i] = start.AddDate(0, 0, i)
		t := float64(i)
		now[i] = 120 + 20*math.Sin(t/4) + 2*t
		old[i] = 105 + 16*math.Cos(t/5) + 1.2*t
	}
	c := charts.NewChart(id)
	c.Layers = []charts.Layer{
		{Mark: charts.MarkLine, X: "time", Y: "now", Label: "This period"},
		{Mark: charts.MarkLine, X: "time", Y: "prev", Label: "Previous period", Stroke: prev},
	}
	c.SetFrames(
		data.NewFrame("now", data.TimeField("time", times), data.NumberField("now", now)),
		data.NewFrame("prev", data.TimeField("time", times), data.NumberField("prev", old)),
	)
	return c
}

// All returns every Chart shot.
func All() []Shot {
	return []Shot{
		{
			Name: "chart-timeseries", W: 460, H: 420,
			Make: func() core.Widget { return chart("chart-timeseries", "TimeSeries") },
			Desc: "Two-series time-series chart with value/time axes and a legend.",
			Expect: "Left gutter shows numeric y-tick labels; bottom shows time x-tick labels " +
				"with the date on a context line; two coloured lines; legend across the top.",
		},
		{
			Name: "chart-donut", W: 460, H: 420,
			Make: func() core.Widget { return arcChart("chart-donut", "Donut", -1) },
			Desc: "Donut of five traffic channels: the total and caption in the hole, a legend of value and percent.",
			Expect: "A ring of five sectors in series colours with 2px gaps between them; " +
				"\"1,289\" over \"Visits\" in the hole; legend rows right of the ring, " +
				"values and muted percents right-aligned in two columns.",
		},
		{
			Name: "chart-pie", W: 460, H: 420,
			Make: func() core.Widget { return arcChart("chart-pie", "Pie", -1) },
			Desc: "The same data as a pie: no hole, no centre text.",
			Expect: "A filled disc of five sectors separated by 2px gaps meeting near the centre; " +
				"the same legend as the donut.",
		},
		{
			Name: "chart-donut-hover", W: 460, H: 420,
			Make: func() core.Widget { return arcChart("chart-donut-hover", "Donut", 2) },
			Desc: "Donut with the Social sector hot: it grows, its legend row is pilled, and the readout card shows.",
			Expect: "The third sector stands one step proud of the ring; its legend row has a " +
				"hover pill; a card beside it reads Social and \"268 · 21%\".",
		},
		{
			Name: "chart-donut-narrow", W: 460, H: 420,
			Make: func() core.Widget {
				c := arcChart("chart-donut-narrow", "Donut", -1)
				c.SetFixedSize(200, 0)
				return c
			},
			Desc:   "A narrow donut: the ring would be too small beside the legend, so the legend goes below.",
			Expect: "The ring fills the width at the top, the legend rows centred below it.",
		},
		{
			Name: "chart-crosshair", W: 460, H: 420,
			Make: func() core.Widget {
				c := chart("chart-crosshair", "TimeSeries")
				c.SetHoveredSample(0, 22)
				return c
			},
			Desc: "Time series with the crosshair pinned and the shared readout showing.",
			Expect: "A dashed vertical rule with a ringed marker on each series, and a card " +
				"listing every series' value at that instant, sorted highest first, headed by the timestamp.",
		},
		{
			Name: "chart-dashed-comparison", W: 460, H: 420,
			Make: func() core.Widget {
				return periodChart("chart-dashed-comparison", charts.StrokeDashed)
			},
			Desc: "This period solid against the previous period dashed over 30 days, legend shown.",
			Expect: "The solid line reads as the measurement and the dashed one as a reference; " +
				"the previous period's legend key is a dashed line sample, not a dot.",
		},
		{
			Name: "chart-dotted-series", W: 460, H: 420,
			Make: func() core.Widget {
				return periodChart("chart-dotted-series", charts.StrokeDotted)
			},
			Desc: "This period solid against a dotted forecast-style series.",
			Expect: "The second series is a row of round dots evenly spaced along its path, " +
				"and its legend key is a dotted line sample.",
		},
		{
			Name: "chart-single-series", W: 460, H: 420,
			Make: func() core.Widget {
				c := charts.NewChart("chart-single-series")
				charts.ApplyChartVariant(c, "TimeSeries")
				c.Layers[0].X, c.Layers[0].Y = "time", "value"
				c.SetFrames(charts.PreviewBandedFrame())
				return c
			},
			Desc: "One series with no band — a single line over the preview frame.",
			Expect: "One series, no band, drawn in the theme's primary: a single " +
				"line with no translucent ribbon around it.",
		},
		{
			Name: "chart-shared-colors", W: 460, H: 420,
			Make: sharedColorPanels,
			Desc: "Two panels of the same plugins, sharing one colour scale.",
			Expect: "\"search\" is the SAME colour on both panels even though the upper one " +
				"shows it alone and the lower one shows it beside \"mci\". Colouring each panel " +
				"by position instead made a reader re-learn the key per panel.",
		},
		{
			Name: "chart-legend-hover", W: 460, H: 420,
			Make: func() core.Widget {
				c := chart("chart-legend-hover", "TimeSeries")
				c.SetLegendHot(1)
				return c
			},
			Desc: "The cursor resting on the second legend entry.",
			Expect: "That entry sits on a rounded hover state layer, so the key reads as the " +
				"control it is — clicking hides the series, double-clicking isolates it.",
		},
		{
			Name: "chart-time-range-picker", W: 460, H: 420,
			Make: func() core.Widget { return charts.NewTimeSpanPicker("chart-time-range-picker") },
			Desc: "The window selector that drives a chart's query range.",
			Expect: "A small segmented control — 15m / 1h / 6h / 24h / 7d — with 1h selected. " +
				"It holds a relative span, so a saved dashboard still means 'the last hour' tomorrow.",
		},
		{
			Name: "chart-area-stacked", W: 460, H: 420,
			Make: func() core.Widget { return chart("chart-area-stacked", "StackedArea") },
			Desc: "Stacked areas, top edge is the total.",
			Expect: "Two translucent filled bands stacked so the upper one rides on the lower; " +
				"each keeps its own line on top.",
		},
		{
			Name: "chart-errorband", W: 460, H: 420,
			Make: func() core.Widget {
				c := charts.NewChart("chart-errorband")
				charts.ApplyChartVariant(c, "ErrorBand")
				for i := range c.Layers {
					c.Layers[i].Y = "value"
					c.Layers[i].Spread = "stddev"
					c.Layers[i].Uncertainty = charts.UncertaintySD
				}
				c.SetFrames(charts.PreviewBandedFrame())
				return c
			},
			Desc: "A line wrapped in a ±1σ band derived from a bound spread column.",
			Expect: "One line with a translucent ribbon of the same hue above and below it, " +
				"widening where the spread column is larger.",
		},
		{
			Name: "chart-scatter", W: 460, H: 420,
			Make:   func() core.Widget { return scatter("chart-scatter", "Scatter") },
			Desc:   "Scatter over two numeric columns; no time axis.",
			Expect: "A cloud of filled dots with numeric ticks on both axes and no crosshair.",
		},
		{
			Name: "chart-scatter-regression", W: 460, H: 420,
			Make: func() core.Widget { return scatter("chart-scatter-regression", "ScatterRegression") },
			Desc: "Scatter with a least-squares fit and its 95% confidence band.",
			Expect: "The same dot cloud, plus a straight fitted line through it wrapped in a " +
				"translucent band that is narrowest at the middle and flares at both ends; " +
				"the legend entry carries r².",
		},
		{
			Name: "chart-histogram", W: 460, H: 420,
			Make: func() core.Widget {
				c := charts.NewChart("chart-histogram")
				charts.ApplyChartVariant(c, "Histogram")
				for i := range c.Layers {
					c.Layers[i].Y = "y"
					c.Layers[i].BinRule = stats.BinAuto
				}
				c.SetFrames(charts.PreviewScatterFrame())
				return c
			},
			Desc:   "Distribution of one column, bins chosen automatically.",
			Expect: "Adjacent bars of varying height meeting edge to edge, no legend.",
		},
		{
			Name: "chart-bar", W: 460, H: 420,
			Make: func() core.Widget {
				c := charts.NewChart("chart-bar")
				charts.ApplyChartVariant(c, "Bar")
				c.SetFrames(categoryFrame())
				return c
			},
			Desc:   "Bars over a categorical axis.",
			Expect: "Five evenly spaced bars with category names beneath them and a gutter between each.",
		},
		{
			Name: "chart-threshold", W: 460, H: 420,
			Make: func() core.Widget {
				c := chart("chart-threshold", "TimeSeries")
				c.AddLayer(charts.Layer{Mark: charts.MarkRule, Value: 80, Label: "SLO 80"})
				return c
			},
			Desc:   "Time series with a threshold rule.",
			Expect: "A dashed horizontal line across the plot at y=80, labelled 'SLO 80' at its right end.",
		},
		{
			Name: "chart-sparkline", W: 460, H: 420,
			Make:   func() core.Widget { return chart("chart-sparkline", "Sparkline") },
			Desc:   "Bare inline trend line for a table cell or summary tile.",
			Expect: "A single line filling the box edge to edge — no axes, no legend, no labels.",
		},
		{
			Name: "chart-log", W: 460, H: 420,
			Make: func() core.Widget {
				c := charts.NewChart("chart-log")
				c.YScale = charts.ScaleLog
				c.SetFrames(decadeFrame())
				return c
			},
			Desc:   "Logarithmic value axis across several decades.",
			Expect: "Y ticks at 1, 10, 100, 1000 (with 2× and 5× intermediates) evenly spaced; the curve reads as near-straight.",
		},
		{
			Name: "chart-empty-state", W: 460, H: 420,
			Make: func() core.Widget {
				return emptyResultChart("chart-empty-state")
			},
			Desc: "Time series over an empty result with EmptyTitle \"No data yet\", EmptyHint and EmptyAction set (EmptyIcon the default inbox).",
			Expect: "No axes, grid or \"No data\" text — just the panel. Centred in the chart: " +
				"the inbox glyph, bold \"No data yet\", the muted \"Connect a source to see the series here\" " +
				"and a Filled \"Connect source\" button with a leading plus.",
		},
		{
			Name: "chart-bar-time-axis", W: 460, H: 420,
			Make: func() core.Widget {
				const n = 10
				times := make([]time.Time, n)
				a := make([]float64, n)
				b := make([]float64, n)
				c := make([]float64, n)
				base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
				for i := 0; i < n; i++ {
					times[i] = base.AddDate(0, i, 0)
					t := float64(i)
					a[i] = 40 + 8*math.Sin(t/2)
					b[i] = 25 + 6*math.Cos(t/3)
					c[i] = 15 + 4*math.Sin(t/4+1)
				}
				fr := data.NewFrame("bars",
					data.TimeField("time", times),
					data.NumberField("a", a),
					data.NumberField("b", b),
					data.NumberField("c", c),
				)
				ch := charts.NewChart("chart-bar-time-axis")
				ch.Layers = []charts.Layer{
					{Mark: charts.MarkBar, X: "time", Y: "a", Label: "A"},
					{Mark: charts.MarkBar, X: "time", Y: "b", Label: "B"},
					{Mark: charts.MarkBar, X: "time", Y: "c", Label: "C"},
				}
				ch.SetFrames(fr)
				return ch
			},
			Desc:   "Three bar series over ten monthly timestamps on a time axis.",
			Expect: "Grouped bars sitting inside the plot, first and last bars not clipped.",
		},
		{
			Name: "chart-ytitle-legend", W: 460, H: 420,
			Make: func() core.Widget {
				const n = 7
				times := make([]time.Time, 12)
				series := make([][]float64, n)
				for s := range series {
					series[s] = make([]float64, 12)
				}
				base := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
				for i := 0; i < 12; i++ {
					times[i] = base.AddDate(0, i, 0)
					t := float64(i)
					for s := 0; s < n; s++ {
						series[s][i] = 20 + float64(s)*8 + 6*math.Sin(t/2+float64(s))
					}
				}
				layers := make([]charts.Layer, n)
				fields := []data.Field{data.TimeField("time", times)}
				for s := 0; s < n; s++ {
					name := fmt.Sprintf("s%d", s)
					fields = append(fields, data.NumberField(name, series[s]))
					layers[s] = charts.Layer{Mark: charts.MarkLine, X: "time", Y: name, Label: fmt.Sprintf("Series %d", s+1)}
				}
				ch := charts.NewChart("chart-ytitle-legend")
				ch.Layers = layers
				ch.YTitle = "Value"
				ch.SetFrames(data.NewFrame("series", fields...))
				return ch
			},
			Desc:   "Seven line series with a legend and a y-axis title.",
			Expect: "Legend across the top in two rows of entries, the y-axis title \"Value\" on its own line below the last legend row, seven coloured lines.",
		},
		{
			Name: "chart-currency-axis", W: 460, H: 420,
			Make: func() core.Widget {
				cats := []string{"Q1", "Q2", "Q3", "Q4", "Q5", "Q6"}
				n := len(cats)
				revenue := make([]float64, n)
				rate := make([]float64, n)
				for i := 0; i < n; i++ {
					revenue[i] = 1000 + float64(i)*500
					rate[i] = 0.1 + float64(i)*0.1
				}
				fr := data.NewFrame("sales",
					data.StringField("q", cats),
					data.NumberField("revenue", revenue).WithFormat(numfmt.Format{Kind: numfmt.KindCurrency, Decimals: 0}),
					data.NumberField("rate", rate).WithFormat(numfmt.Format{Kind: numfmt.KindPercent, Decimals: 0, FromFraction: true}),
				)
				c := charts.NewChart("chart-currency-axis")
				c.Layers = []charts.Layer{
					{Mark: charts.MarkBar, X: "q", Y: "revenue", Label: "Revenue"},
					{Mark: charts.MarkLine, X: "q", Y: "rate", Label: "Rate", YAxis: 1},
				}
				c.SetFrames(fr)
				return c
			},
			Desc:   "Bars in currency on the left axis and a fraction-percent line on the right.",
			Expect: "Left y ticks carry $, right y ticks carry %, bars and line share the categorical x axis.",
		},
	}
}

// emptyResultChart is a bound, loaded chart whose query returned nothing:
// layers naming the empty frame's columns, with the Empty* fields set so
// the owned EmptyState fills the chart.
func emptyResultChart(id string) *charts.Chart {
	c := charts.NewChart(id)
	charts.ApplyChartVariant(c, "TimeSeries")
	c.Layers[0].X, c.Layers[0].Y = "time", "value"
	c.EmptyTitle = "No data yet"
	c.EmptyHint = "Connect a source to see the series here"
	c.EmptyAction = "Connect source"
	c.SetFrames(data.NewFrame("empty",
		data.TimeField("time", nil),
		data.NumberField("value", nil),
	))
	return c
}

// categoryFrame is a small categorical fixture for the bar scene.
func categoryFrame() data.Frame {
	return data.NewFrame("by region",
		data.StringField("region", []string{"us-east", "us-west", "eu-west", "ap-south", "sa-east"}),
		data.NumberField("requests", []float64{420, 315, 268, 190, 96}),
	)
}

// decadeFrame spans four decades so the log scene has something to show.
func decadeFrame() data.Frame {
	const n = 40
	times := make([]time.Time, n)
	vals := make([]float64, n)
	base := time.Date(2026, time.March, 2, 9, 0, 0, 0, time.UTC)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Hour)
		// Roughly exponential growth, so a log axis straightens it out.
		vals[i] = 1.4 * float64(int(1)<<uint(i/4)) * (1 + float64(i%4)*0.18)
	}
	return data.NewFrame("throughput",
		data.TimeField("time", times),
		data.NumberField("value", vals),
	)
}

// sharedColorPanels stacks two charts over one ColorScale — the dashboard case
// where a series must read the same on every panel.
func sharedColorPanels() core.Widget {
	scale := charts.NewColorScale()
	panel := func(id string, frames ...data.Frame) *charts.Chart {
		c := charts.NewChart(id)
		charts.ApplyChartVariant(c, "TimeSeries")
		c.Colors = scale
		c.Layers[0].X, c.Layers[0].Y = "time", "avg"
		c.SetFrames(frames...)
		c.SetFixedSize(0, 170)
		return c
	}
	both := pluginFrames()
	box := inputs.NewContainer("chart-shared-colors")
	box.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(2)))
	// The lower panel resolves both plugins; the upper one only search. Which
	// panel is built first must not decide what colour search is.
	box.AddChild(panel("shared-alone", both[1]))
	box.AddChild(panel("shared-both", both...))
	return box
}

// pluginFrames is the plugin-health shape: one frame per group, named by the
// group key.
func pluginFrames() []data.Frame {
	const n = 24
	base := time.Date(2026, time.August, 27, 11, 0, 0, 0, time.UTC)
	times := make([]time.Time, n)
	big := make([]float64, n)
	small := make([]float64, n)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Minute)
		big[i] = 60 + 18*math.Sin(float64(i)/4)
		small[i] = 20 + 6*math.Cos(float64(i)/3)
	}
	return []data.Frame{
		data.NewFrame("mci", data.TimeField("time", times), data.NumberField("avg", small)),
		data.NewFrame("search", data.TimeField("time", times), data.NumberField("avg", big)),
	}
}
