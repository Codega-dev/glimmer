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

// scatter3D builds a Scatter3D over its preview cloud, with axes or as a cloud
// at one scale.
func scatter3D(id string, axes bool) *charts.Scatter3D {
	s := charts.NewScatter3D(id)
	s.ShowAxes, s.EqualScale = axes, !axes
	s.ColorBy, s.LabelBy = "region", "name"
	s.SetFrames(charts.PreviewCloudFrame())
	return s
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
			Name: "scatter3d-axes", W: 460, H: 420,
			Make: func() core.Widget { return scatter3D("scatter3d-axes", true) },
			Desc: "Three groups of points in a ruled box.",
			Expect: "Only the back walls are ruled; tick labels and the names x, y and z stand along the " +
				"box's outline without touching the points; near points are larger and stronger than far ones.",
		},
		{
			Name: "scatter3d-cloud", W: 460, H: 420,
			Make: func() core.Widget {
				s := scatter3D("scatter3d-cloud", false)
				s.SetMarkers(charts.SphereMarker{X: 58, Y: 22, Z: 3, Radius: 9, Label: "Query"})
				s.Select(s.RowsWithin(58, 22, 3, 9))
				return s
			},
			Desc:   "Points alone at one scale, a sphere marker, and the points inside it selected.",
			Expect: "No walls or axes; a translucent sphere captioned Query; the ringed points are the ones in it.",
		},
		{
			Name: "scatter3d-readout", W: 460, H: 420,
			Make: func() core.Widget {
				s := scatter3D("scatter3d-readout", true)
				s.SetHovered(20)
				return s
			},
			Desc:   "One point hovered: it is ringed and read out.",
			Expect: "A card with the point's name, its group and its x, y and z, clear of the point.",
		},
		{
			Name: "scatter3d-ramp", W: 460, H: 420,
			Make: func() core.Widget {
				s := charts.NewScatter3D("scatter3d-ramp")
				s.Title = "Weight by place"
				s.ColorBy, s.SizeBy = "weight", "weight"
				s.SetFrames(charts.PreviewCloudFrame())
				return s
			},
			Desc:   "Colour and size by a numeric column.",
			Expect: "One hue from faint to strong, keyed by a ramp between the lowest and highest value; larger points are stronger.",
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
			Name: "chart-flow-general-basic", W: 460, H: 420,
			Make: func() core.Widget { return generalFlow("chart-flow-general-basic", siteFlowFrame(), nil) },
			Desc: "General flow of site visits: sources into a landing page, then browsing, sign-up, the cart and the exits, ribbons coloured by source.",
			Expect: "Four source nodes on the left feed Landing; sinks such as Bounce and Purchase sit in the last " +
				"column however short their path; each node's name sits beside it with its flow underneath, " +
				"left of the first column and right of the last; ribbons are translucent in the source's colour " +
				"and every ribbon end tiles its node.",
		},
		{
			Name: "chart-flow-general-alignments", W: 460, H: 420,
			Make: func() core.Widget { return flowGrid("chart-flow-general-alignments", alignmentPanels()) },
			Desc: "The same four-column graph under the four alignments.",
			Expect: "Justify: the nodes nothing leaves (D, F, G) in the last column, E in the first. Left: every node at " +
				"its longest path from a source, so F and G sit early and E stays first. Right: every node as close to the " +
				"end as its targets allow, so E sits beside D. Center: E, which nothing feeds, sits one column before D.",
		},
		{
			Name: "chart-flow-general-colours", W: 460, H: 420,
			Make: func() core.Widget { return flowGrid("chart-flow-general-colours", colourPanels()) },
			Desc: "The four ribbon colourings: source, target, gradient and one given colour.",
			Expect: "Source and target panels use the nodes' palette colours at the same strength; the gradient " +
				"panel blends each ribbon from its source's colour to its target's with no seams; the fixed panel " +
				"draws every ribbon in the theme's primary colour.",
		},
		{
			Name: "chart-flow-general-values", W: 460, H: 420,
			Make: func() core.Widget {
				return generalFlow("chart-flow-general-values", thousands(siteFlowFrame()), func(c *charts.Chart) {
					c.Layers[0].LinkColor = charts.LinkColorGradient
					c.Layers[0].ValuePrefix = "$"
					c.Layers[0].ValueSuffix = "k"
				})
			},
			Desc:   "Values with a prefix and a suffix, ribbons as gradients.",
			Expect: "Each name has its flow under it written like $10.2k; ribbons blend between node colours.",
		},
		{
			Name: "chart-flow-general-hover", W: 460, H: 420,
			Make: func() core.Widget {
				c := generalFlow("chart-flow-general-hover", siteFlowFrame(), nil)
				c.SelectFlow(5)
				return c
			},
			Desc:   "One ribbon pinned: it lights up, ribbons and nodes it does not touch fade.",
			Expect: "The pinned ribbon is strong in its source colour; its two nodes keep their colour; everything else is a quiet tint.",
		},
		{
			Name: "chart-flow-general-node-hover", W: 460, H: 420,
			Make: func() core.Widget {
				c := generalFlow("chart-flow-general-node-hover", siteFlowFrame(), nil)
				c.HoverFlowNode(8)
				return c
			},
			Desc: "The pointer on the Cart node: its ribbons light up, the rest fade, and a card names the node with its flow, what enters and what leaves.",
			Expect: "Cart's three ribbons are strong, the nodes at their far ends keep their colour, everything else is a quiet tint; " +
				"a card to the right of Cart reads Cart, Flow 3,300, In 3,300, Out 3,300.",
		},
		{
			Name: "chart-flow-general-dense", W: 460, H: 420,
			Make: func() core.Widget {
				return generalFlow("chart-flow-general-dense", denseFlowFrame(), func(c *charts.Chart) {
					c.Layers[0].ShowValues = false
					c.SetFixedSize(430, 390)
				})
			},
			Desc: "A generated graph of twenty-odd nodes and fifty links in five columns.",
			Expect: "Every node and ribbon stays inside the panel; no two nodes overlap; captions that cannot fit beside " +
				"their node without touching another are left out rather than drawn over it.",
		},
		{
			Name: "chart-flow-general-narrow", W: 460, H: 420,
			Make: func() core.Widget {
				c := generalFlow("chart-flow-general-narrow", siteFlowFrame(), nil)
				c.SetFixedSize(220, 0)
				return c
			},
			Desc:   "The site flow at 220px: label margins shrink and long names shorten with an ellipsis.",
			Expect: "All ribbons and nodes still fit; names are shortened to the room beside their node; nothing leaves the panel.",
		},
		{
			Name: "chart-flow-general-cycle", W: 460, H: 420,
			Make: func() core.Widget { return generalFlow("chart-flow-general-cycle", cycleFlowFrame(), nil) },
			Desc: "A flow with a return link and a self-link.",
			Expect: "Links that close a cycle, and the link from Review to itself, loop under the nodes " +
				"from the right edge of their source into the left edge of their target; the rest reads left to right.",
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
			Name: "chart-not-connected", W: 460, H: 420,
			Make: func() core.Widget {
				c := charts.NewChart("chart-not-connected")
				charts.ApplyChartVariant(c, "TimeSeries")
				c.Title = "Throughput"
				return c
			},
			Desc: "An unbound TimeSeries chart with a title: no source is bound.",
			Expect: "Only the panel and the title — centred in the chart, \"Not connected to data\" in the muted " +
				"face. No axes, grid, legend or series.",
		},
		{
			Name: "chart-no-data", W: 460, H: 420,
			Make: func() core.Widget {
				c := charts.NewChart("chart-no-data")
				charts.ApplyChartVariant(c, "TimeSeries")
				c.Title = "Throughput"
				c.SetFrames()
				return c
			},
			Desc: "A TimeSeries chart bound with SetFrames() and EmptyTitle left empty: the query returned nothing.",
			Expect: "Only the panel and the title — centred in the chart, \"No data\" in the muted " +
				"face. No axes, grid, legend or series.",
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

// generalFlow builds a FlowGeneral chart over one frame of source, target
// and value rows; tune adjusts the layer.
func generalFlow(id string, fr data.Frame, tune func(*charts.Chart)) *charts.Chart {
	c := charts.NewChart(id)
	charts.ApplyChartVariant(c, "FlowGeneral")
	if tune != nil {
		tune(c)
	}
	c.SetFrames(fr)
	return c
}

// flowGrid lays four titled panels out two by two.
func flowGrid(id string, panels []*charts.Chart) core.Widget {
	sp := theme.Active().Tokens.Space(2)
	box := inputs.NewContainer(id)
	box.SetLayout(layout.NewVerticalLayout(sp))
	for r := 0; r < len(panels); r += 2 {
		row := inputs.NewContainer(id + "-row")
		row.SetLayout(layout.NewHorizontalLayout(sp))
		for _, c := range panels[r : r+2] {
			c.SetFixedSize(190, 148)
			row.AddChild(c)
		}
		box.AddChild(row)
	}
	return box
}

// alignmentPanels is one graph under each alignment.
func alignmentPanels() []*charts.Chart {
	var out []*charts.Chart
	for _, a := range []struct {
		name  string
		align charts.FlowAlign
	}{
		{"Justify", charts.FlowAlignJustify}, {"Left", charts.FlowAlignLeft},
		{"Right", charts.FlowAlignRight}, {"Center", charts.FlowAlignCenter},
	} {
		a := a
		c := generalFlow("align-"+a.name, alignFlowFrame(), func(c *charts.Chart) {
			c.Layers[0].FlowAlign = a.align
			c.Layers[0].ShowValues = false
			c.Title = a.name
		})
		out = append(out, c)
	}
	return out
}

// colourPanels is one graph under each ribbon colouring.
func colourPanels() []*charts.Chart {
	var out []*charts.Chart
	tk := theme.Active().Tokens
	for _, m := range []struct {
		name string
		mode charts.LinkColorMode
	}{
		{"Source", charts.LinkColorSource}, {"Target", charts.LinkColorTarget},
		{"Gradient", charts.LinkColorGradient}, {"Fixed", charts.LinkColorFixed},
	} {
		m := m
		out = append(out, generalFlow("colour-"+m.name, energyFlowFrame(), func(c *charts.Chart) {
			c.Layers[0].LinkColor = m.mode
			c.Layers[0].LinkFill = theme.ColorValueForColor(tk.Primary)
			c.Layers[0].ShowValues = false
			c.Title = m.name
		}))
	}
	return out
}

// energyFlowFrame is a small three-tier graph with a skip link and a
// storage node that feeds back into the grid's customers.
func energyFlowFrame() data.Frame {
	return data.NewFrame("energy",
		data.StringField("source", []string{
			"Sun", "Wind", "Gas", "Sun", "Wind", "Gas", "Grid", "Grid", "Store", "Gas",
		}),
		data.StringField("target", []string{
			"Grid", "Grid", "Grid", "Store", "Store", "Heat", "Home", "Mill", "Home", "Mill",
		}),
		data.NumberField("value", []float64{40, 55, 30, 15, 10, 25, 70, 55, 20, 12}),
	)
}

// siteFlowFrame is a conserving funnel with leaks: sources into a landing
// page, then browsing, sign-up and the cart, with a link that skips straight
// to an exit.
func siteFlowFrame() data.Frame {
	rows := []struct {
		s, t string
		v    float64
	}{
		{"Search", "Landing", 4200}, {"Social", "Landing", 2600}, {"Email", "Landing", 1500}, {"Direct", "Landing", 1900},
		{"Landing", "Browse", 6000}, {"Landing", "Sign-up", 1700}, {"Landing", "Bounce", 2500},
		{"Browse", "Cart", 2400}, {"Browse", "Sign-up", 800}, {"Browse", "Bounce", 2800},
		{"Sign-up", "Cart", 900}, {"Sign-up", "Bounce", 1600},
		{"Cart", "Purchase", 1800}, {"Cart", "Bounce", 1500},
	}
	var s, t []string
	var v []float64
	for _, r := range rows {
		s, t, v = append(s, r.s), append(t, r.t), append(v, r.v)
	}
	return data.NewFrame("site", data.StringField("source", s), data.StringField("target", t), data.NumberField("value", v))
}

// cycleFlowFrame is a review loop: work returns from review to drafting,
// and review also re-queues itself.
func cycleFlowFrame() data.Frame {
	return data.NewFrame("review",
		data.StringField("source", []string{"Intake", "Intake", "Draft", "Review", "Review", "Review", "Review", "Publish", "Publish"}),
		data.StringField("target", []string{"Draft", "Spam", "Review", "Publish", "Draft", "Review", "Reject", "Archive", "Notify"}),
		data.NumberField("value", []float64{100, 140, 120, 80, 30, 12, 15, 60, 20}),
	)
}

// denseFlowFrame is a deterministic layered graph: six columns of seven
// nodes, each node linked forward to two or three others.
func denseFlowFrame() data.Frame {
	const cols, per = 5, 5
	state := uint32(20260101)
	next := func(n int) int {
		state = state*1664525 + 1013904223
		return int(state>>16) % n
	}
	var s, t []string
	var v []float64
	name := func(c, i int) string { return string(rune('A'+c)) + string(rune('1'+i)) }
	for c := 0; c < cols-1; c++ {
		for i := 0; i < per; i++ {
			for k := 0; k < 2+next(2); k++ {
				hop := 1
				if next(5) == 0 {
					hop = 2
				}
				if c+hop >= cols {
					hop = 1
				}
				s = append(s, name(c, i))
				t = append(t, name(c+hop, next(per)))
				v = append(v, float64(5+next(40)))
			}
		}
	}
	return data.NewFrame("dense", data.StringField("source", s), data.StringField("target", t), data.NumberField("value", v))
}

// alignFlowFrame is a graph whose nodes are reached by paths of different
// lengths, so each alignment puts something somewhere different: a chain
// A to D, a source E that feeds only the end of it, and two short branches.
func alignFlowFrame() data.Frame {
	return data.NewFrame("align",
		data.StringField("source", []string{"A", "B", "C", "E", "A", "B"}),
		data.StringField("target", []string{"B", "C", "D", "D", "F", "G"}),
		data.NumberField("value", []float64{10, 8, 6, 4, 3, 2}),
	)
}

// thousands is fr with its values divided by a thousand.
func thousands(fr data.Frame) data.Frame {
	v, _ := fr.Field("value")
	out := make([]float64, len(v.Nums))
	for i, x := range v.Nums {
		out[i] = x / 1000
	}
	s, _ := fr.Field("source")
	t, _ := fr.Field("target")
	return data.NewFrame(fr.Name, s, t, data.NumberField("value", out))
}
