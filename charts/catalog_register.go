package charts

import (
	"math"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/theme"
)

// Chart registers as ONE widget family. Its chart types are variants, exactly
// as Tree's TreeGrid / TreeTable / TreeList are: a variant carries structural
// configuration, not merely style, so "Scatter with a regression line" is a
// pre-populated layer recipe rather than a separate widget.
func init() {
	catalog.Register(catalog.Widget{
		Name:        "Chart",
		Summary:     "Plot with statistics — time series, scatter with regression, error bands, histograms. One family; chart types are variants.",
		Category:    "charts",
		Constructor: "NewChart",
		Qualifier:   "charts",
		DataShape:   catalog.DataShapeSeries,
		Fields:      append(chartDataFields(), flowValueTextFields()...),
		Features:    append(chartFeatureFields(), flowAlignField()),
		Style:       append(chartStyleFields(), flowLinkStyleFields()...),
		Signals: []catalog.SignalEntry{
			{
				Name:      "RangeSelected",
				ParamType: "data.Range",
			},
			{
				Name:      "PointClicked",
				ParamType: "PointEvent",
			},
			{
				Name:      "ZoomChanged",
				ParamType: "data.Range",
			},
			{
				Name:      "FlowSelected",
				ParamType: "FlowSelected",
			},
			{
				Name:      "StageSelected",
				ParamType: "StageSelected",
			},
			{
				Name: "EmptyAction",
			},
		},
		Methods: []catalog.MethodEntry{
			{
				Name: "Refresh",
				Doc:  "Re-run the chart's query against its bound source.",
				File: "chart.go",
			},
			{
				Name:       "SetRange",
				ParamTypes: []string{"data.Range"},
				Doc:        "Narrow the chart to a time window — what a range picker or another chart's brush drives.",
				File:       "interact.go",
			},
			{
				Name: "ResetZoom",
				Doc:  "Restore the chart's full range after a zoom.",
				File: "interact.go",
			},
			{
				Name: "ShowAllSeries",
				Doc:  "Clear every legend toggle so all series paint again.",
				File: "interact.go",
			},
		},
		New: func(id string) core.Widget { return NewChart(id) },
		Example: func(w core.Widget) {
			if c, ok := w.(*Chart); ok {
				c.Preview()
			}
		},
	})

	registerVariants()
}

// chartDataFields declares the data surface: the headings a binding or an
// author feeds per chart.
func chartDataFields() []catalog.FieldSpec {
	ch := func(w core.Widget) *Chart {
		c, _ := w.(*Chart)
		return c
	}
	return []catalog.FieldSpec{
		{
			Name: "Title", Label: "Title", Type: catalog.FieldString, Default: "",
			Doc: "Heading drawn above the plot.",
			Get: func(w core.Widget) any { return ch(w).Title },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.Title, _ = v.(string)
					c.haveGeom = false
				}
			},
		},
		{
			Name: "XTitle", Label: "X axis title", Type: catalog.FieldString, Default: "",
			Get: func(w core.Widget) any { return ch(w).XTitle },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.XTitle, _ = v.(string)
					c.haveGeom = false
				}
			},
		},
		{
			Name: "YTitle", Label: "Y axis title", Type: catalog.FieldString, Default: "",
			Get: func(w core.Widget) any { return ch(w).YTitle },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.YTitle, _ = v.(string)
					c.haveGeom = false
				}
			},
		},
		{
			Name: "EmptyIcon", Label: "Empty icon",
			Type: catalog.FieldIcon, Default: material.Inbox,
			Doc: "Icon of the empty state shown in place of an empty plot (empty hides the icon).",
			Get: func(w core.Widget) any { return ch(w).EmptyIcon },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.EmptyIcon, _ = v.(string)
					c.Repaint()
				}
			},
		},
		{
			Name: "EmptyTitle", Label: "Empty title",
			Type: catalog.FieldString, Default: "",
			Doc: "Title of the empty state. Set, it fills the chart while the chart is bound to a source, loading has finished and the plot holds no data; empty keeps \"No data\".",
			Get: func(w core.Widget) any { return ch(w).EmptyTitle },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.EmptyTitle, _ = v.(string)
					c.Repaint()
				}
			},
		},
		{
			Name: "EmptyHint", Label: "Empty hint",
			Type: catalog.FieldString, Default: "",
			Doc: "Muted sentence under the empty state's title (empty hides it).",
			Get: func(w core.Widget) any { return ch(w).EmptyHint },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.EmptyHint, _ = v.(string)
					c.Repaint()
				}
			},
		},
		{
			Name: "EmptyAction", Label: "Empty action",
			Type: catalog.FieldString, Default: "",
			Doc: "Label of the empty state's Filled action button, with an add icon (empty hides it). A click publishes the EmptyAction signal.",
			Get: func(w core.Widget) any { return ch(w).EmptyAction },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.EmptyAction, _ = v.(string)
					c.Repaint()
				}
			},
		},
	}
}

// chartFeatureFields declares the behavioral surface: interaction toggles
// and fetch budgets. Perf budgets (PointsPerPixel, MaxDots) are behavior,
// not look — they change rendering cost, not look intent.
func chartFeatureFields() []catalog.FieldSpec {
	ch := func(w core.Widget) *Chart {
		c, _ := w.(*Chart)
		return c
	}
	return []catalog.FieldSpec{
		variantField(),
		boolField("ZoomX", "Drag to zoom", func(c *Chart) any { return c.ZoomX },
			func(c *Chart, v any) { c.ZoomX, _ = v.(bool) }, true,
			"Drag across the plot to narrow the range; double-click to reset."),
		boolField("AutoBucket", "Auto bucket", func(c *Chart) any { return c.AutoBucket },
			func(c *Chart, v any) { c.AutoBucket, _ = v.(bool) }, true,
			"Derive the server-side aggregation interval from the plot width, so zooming asks for finer data instead of magnifying the same points."),
		{
			Name: "PointsPerPixel", Label: "Points per pixel", Type: catalog.FieldFloat,
			Default: 4.0,
			Doc:     "Sample budget before decimation. Decimation keeps each bucket's extremes, so spikes survive.",
			Get:     func(w core.Widget) any { return ch(w).PointsPerPixel },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.PointsPerPixel = asFloat(v, 4)
				}
			},
		},
		{
			Name: "MaxDots", Label: "Max dot markers", Type: catalog.FieldInt,
			Default: 400,
			Doc:     "Sample count above which per-point markers are dropped and the line carries the series alone (0 = never draw markers). Markers are dropped for a second reason too: samples sitting closer than three marker diameters (six times the Point radius) merge into a band, so that series draws its line alone as well.",
			Get:     func(w core.Widget) any { return ch(w).MaxDots },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.MaxDots = asInt(v, 400)
				}
			},
		},
		{
			Name: "Branches", Label: "Branches", Type: catalog.FieldEnum,
			Default: BranchAll,
			Doc:     "Which exits a flow draws: All (where they went), Main path (the funnel — how many survive), Top 3 + Other.",
			Options: []catalog.FieldOption{
				{Value: BranchAll, Label: "All"},
				{Value: BranchMain, Label: "Main path"},
				{Value: BranchTop3Other, Label: "Top 3 + Other"},
			},
			Get: func(w core.Widget) any { return flowLayerOf(w).Branches },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						l.Branches, _ = v.(FlowBranches)
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		{
			Name: "Shape", Label: "Shape", Type: catalog.FieldEnum,
			Default: ShapeFlow,
			Doc:     "Flow draws pillars-and-bands; Funnel the bar-and-wedge. A funnel is the flow with Branches set to Main path.",
			Options: []catalog.FieldOption{
				{Value: ShapeFlow, Label: "Flow"},
				{Value: ShapeFunnel, Label: "Funnel"},
			},
			Get: func(w core.Widget) any { return flowLayerOf(w).Shape },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						l.Shape, _ = v.(FlowShape)
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		boolField("ShowDwell", "Show dwell", func(c *Chart) any {
			if l := c.flowLayer(); l != nil {
				return l.ShowDwell
			}
			return true
		},
			func(c *Chart, v any) {
				if l := c.flowLayer(); l != nil {
					l.ShowDwell, _ = v.(bool)
					c.rebuild()
					c.Repaint()
				}
			}, true, "Median time in stage, one scale across stages so the bottleneck shows without reading a number."),
		{
			Name: "DwellStat", Label: "Dwell statistic", Type: catalog.FieldEnum,
			Default: DwellMedianP90,
			Doc:     "Median, or median plus p90. The mean is never offered: dwell is long-tailed.",
			Options: []catalog.FieldOption{
				{Value: DwellMedian, Label: "Median"},
				{Value: DwellMedianP90, Label: "Median · p90"},
			},
			Get: func(w core.Widget) any { return flowLayerOf(w).DwellStat },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						l.DwellStat, _ = v.(DwellStat)
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		enumField("Y2Scale", "Second value scale", func(c *Chart) any { return c.Y2Scale },
			func(c *Chart, v any) { c.Y2Scale, _ = v.(ScaleKind); c.haveGeom = false },
			ScaleLinear,
			opt(ScaleLinear, "Linear"), opt(ScaleLog, "Log"), opt(ScaleSymlog, "Symlog"),
			"Scale of the second value axis, read by layers that bind to it."),
		{
			Name: "LinThresh", Label: "Linear threshold", Type: catalog.FieldFloat,
			Default: 1.0, Doc: "Half-width of a symlog axis' linear region, in data units.",
			Get: func(w core.Widget) any { return ch(w).LinThresh },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.LinThresh = asFloat(v, 1)
					c.haveGeom = false
				}
			},
		},
		{
			Name: "YMin", Label: "Value axis minimum", Type: catalog.FieldFloat,
			Default: math.NaN(), Doc: "Pins the bottom of the value axis; NaN fits the data.",
			Get: func(w core.Widget) any { return ch(w).YMin },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.YMin, _ = v.(float64)
					c.haveGeom = false
				}
			},
		},
		{
			Name: "YMax", Label: "Value axis maximum", Type: catalog.FieldFloat,
			Default: math.NaN(), Doc: "Pins the top of the value axis; NaN fits the data.",
			Get: func(w core.Widget) any { return ch(w).YMax },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.YMax, _ = v.(float64)
					c.haveGeom = false
				}
			},
		},
		spacingField("AxisGapMult", "Axis gap", func(c *Chart) any { return c.AxisGapMult },
			func(c *Chart, v any) { c.AxisGapMult = asFloat(v, 2); c.haveGeom = false }, 2),
	}
}

// flowLayerOf returns the first flow layer's config for catalog reads,
// or a zero Layer when the chart has no flow layer.
func flowLayerOf(w core.Widget) Layer {
	if c, ok := w.(*Chart); ok && c != nil {
		if l := c.flowLayer(); l != nil {
			return *l
		}
	}
	return Layer{}
}

// chartStyleFields declares the presentation surface: the panel fill, the
// scales, the visibility-only chrome toggles, and the spacing multiples.
func chartStyleFields() []catalog.FieldSpec {
	ch := func(w core.Widget) *Chart {
		c, _ := w.(*Chart)
		return c
	}
	return []catalog.FieldSpec{
		{
			Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
			Doc: "Panel the plot sits on. Unset follows the theme.",
			Get: func(w core.Widget) any { return ch(w).effFill() },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.Fill = v.(theme.ColorValue)
				}
			},
		},
		enumField("YScale", "Value scale", func(c *Chart) any { return c.YScale },
			func(c *Chart, v any) { c.YScale, _ = v.(ScaleKind); c.haveGeom = false },
			ScaleLinear,
			opt(ScaleLinear, "Linear"), opt(ScaleLog, "Log"), opt(ScaleSymlog, "Symlog"),
			"Symlog is logarithmic away from zero but linear near it, so a series that touches or crosses zero still reads across orders of magnitude."),
		enumField("XScale", "Position scale", func(c *Chart) any { return c.XScale },
			func(c *Chart, v any) { c.XScale, _ = v.(ScaleKind); c.haveGeom = false },
			ScaleTime,
			opt(ScaleTime, "Time"), opt(ScaleLinear, "Linear"), opt(ScaleBand, "Category"), opt(ScaleLog, "Log"),
			"Time is inferred from the bound column when left at Time."),
		boolField("ShowLegend", "Legend", func(c *Chart) any { return c.ShowLegend },
			func(c *Chart, v any) { c.ShowLegend, _ = v.(bool); c.haveGeom = false }, true, ""),
		boolField("ShowGrid", "Grid", func(c *Chart) any { return c.ShowGrid },
			func(c *Chart, v any) { c.ShowGrid, _ = v.(bool) }, true, ""),
		boolField("ShowCrosshair", "Crosshair", func(c *Chart) any { return c.ShowCrosshair },
			func(c *Chart, v any) { c.ShowCrosshair, _ = v.(bool) }, true,
			"Track the cursor with a rule and read every series at that position."),
		boolField("ShowTooltip", "Readout card", func(c *Chart) any { return c.ShowTooltip },
			func(c *Chart, v any) { c.ShowTooltip, _ = v.(bool) }, true, ""),
		boolField("ShowXAxis", "X axis", func(c *Chart) any { return c.ShowXAxis },
			func(c *Chart, v any) { c.ShowXAxis, _ = v.(bool); c.haveGeom = false }, true, ""),
		boolField("ShowYAxis", "Y axis", func(c *Chart) any { return c.ShowYAxis },
			func(c *Chart, v any) { c.ShowYAxis, _ = v.(bool); c.haveGeom = false }, true, ""),

		// Spacing multiples: geometry resolves through the theme's grid unit,
		// so a global retune moves every chart and a per-instance override is
		// still legible as "two grid units", not "eight pixels".
		spacingField("LineWidthMult", "Line width", func(c *Chart) any { return c.LineWidthMult },
			func(c *Chart, v any) { c.LineWidthMult = asFloat(v, 0.5) }, 0.5),
		spacingField("PointRadiusMult", "Point radius", func(c *Chart) any { return c.PointRadiusMult },
			func(c *Chart, v any) { c.PointRadiusMult = asFloat(v, 0.5) }, 0.5),
		spacingField("PlotInsetMult", "Plot inset", func(c *Chart) any { return c.PlotInsetMult },
			func(c *Chart, v any) { c.PlotInsetMult = asFloat(v, 3); c.haveGeom = false }, 3),
		spacingField("TickLenMult", "Tick length", func(c *Chart) any { return c.TickLenMult },
			func(c *Chart, v any) { c.TickLenMult = asFloat(v, 1); c.haveGeom = false }, 1),
		spacingField("TickGapMult", "Tick gap", func(c *Chart) any { return c.TickGapMult },
			func(c *Chart, v any) { c.TickGapMult = asFloat(v, 1); c.haveGeom = false }, 1),
		spacingField("LegendGapMult", "Legend gap", func(c *Chart) any { return c.LegendGapMult },
			func(c *Chart, v any) { c.LegendGapMult = asFloat(v, 2); c.haveGeom = false }, 2),
		spacingField("TooltipPadMult", "Readout padding", func(c *Chart) any { return c.TooltipPadMult },
			func(c *Chart, v any) { c.TooltipPadMult = asFloat(v, 2) }, 2),
		{
			Name: "BarPad", Label: "Bar gutter", Type: catalog.FieldFloat,
			Default: 0.2, Doc: "Fraction of a bar's slot left as gap.",
			Get: func(w core.Widget) any { return ch(w).BarPad },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					c.BarPad = asFloat(v, 0.2)
				}
			},
		},
		{
			Name: "NodeWidthMult", Label: "Pillar width", Type: catalog.FieldFloat,
			Default: 3.5, Doc: "Pillar width as a multiple of the spacing base (3.5 = 14px at base 4, a slim capsule).",
			Get: func(w core.Widget) any { return flowLayerOf(w).NodeWidthMult },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						l.NodeWidthMult = asFloat(v, 3.5)
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		{
			Name: "NodeGapMult", Label: "Pillar gap", Type: catalog.FieldFloat,
			Default: 6.0, Doc: "Gutter between stacked pillars in one column, as a spacing multiple.",
			Get: func(w core.Widget) any { return flowLayerOf(w).NodeGapMult },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						l.NodeGapMult = asFloat(v, 6)
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		{
			Name: "BandMinMult", Label: "Trace floor", Type: catalog.FieldFloat,
			Default: 0.5, Doc: "One move still leaves a trace: the band floor as a spacing multiple.",
			Get: func(w core.Widget) any { return flowLayerOf(w).BandMinMult },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						l.BandMinMult = asFloat(v, 0.5)
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		{
			Name: "InsideLabelOver", Label: "Inside label over", Type: catalog.FieldFloat,
			Default: 40.0, Doc: "Band thickness in pixels above which the percentage and count sit inside the band.",
			Get: func(w core.Widget) any { return flowLayerOf(w).InsideLabelOver },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						l.InsideLabelOver = asFloat(v, 40)
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		{
			Name: "NodeWidthFrac", Label: "Pillar fraction", Type: catalog.FieldFloat,
			Default: 0.0, Doc: "Pillar width as a fraction of the column (0.3 = chunky pillars). Zero keeps the spacing multiple.",
			Get: func(w core.Widget) any { return flowLayerOf(w).NodeWidthFrac },
			Set: func(w core.Widget, v any) {
				if c := ch(w); c != nil {
					if l := c.flowLayer(); l != nil {
						switch t := v.(type) {
						case float64:
							if t >= 0 {
								l.NodeWidthFrac = t
							}
						case float32:
							if t >= 0 {
								l.NodeWidthFrac = float64(t)
							}
						case int:
							if t >= 0 {
								l.NodeWidthFrac = float64(t)
							}
						}
						c.rebuild()
						c.Repaint()
					}
				}
			},
		},
		boolField("SquareNodes", "Square pillars", func(c *Chart) any {
			if l := c.flowLayer(); l != nil {
				return l.SquareNodes
			}
			return false
		},
			func(c *Chart, v any) {
				if l := c.flowLayer(); l != nil {
					l.SquareNodes, _ = v.(bool)
					c.rebuild()
					c.Repaint()
				}
			}, false, "Sharp-cornered pillars instead of capsules."),
		boolField("ShowColumnLines", "Column guides", func(c *Chart) any {
			if l := c.flowLayer(); l != nil {
				return l.ShowColumnLines
			}
			return false
		},
			func(c *Chart, v any) {
				if l := c.flowLayer(); l != nil {
					l.ShowColumnLines, _ = v.(bool)
					c.Repaint()
				}
			}, false, "Dashed guides at the column boundaries, behind everything."),
	}
}

// enumField builds a FieldEnum spec over a Chart accessor pair.
func enumField(name, label string, get func(*Chart) any, set func(*Chart, any), def any, opts ...any) catalog.FieldSpec {
	var options []catalog.FieldOption
	doc := ""
	for _, o := range opts {
		switch t := o.(type) {
		case catalog.FieldOption:
			options = append(options, t)
		case string:
			doc = t
		}
	}
	return catalog.FieldSpec{
		Name: name, Label: label, Type: catalog.FieldEnum,
		Options: options, Default: def, Doc: doc,
		Get: func(w core.Widget) any {
			if c, ok := w.(*Chart); ok {
				return get(c)
			}
			return def
		},
		Set: func(w core.Widget, v any) {
			if c, ok := w.(*Chart); ok {
				set(c, v)
			}
		},
	}
}

func opt(v any, label string) catalog.FieldOption {
	return catalog.FieldOption{Value: v, Label: label}
}

// boolField builds a FieldBool spec over a Chart accessor pair. Callers
// place visibility-only chrome toggles (legend, grid, axes) in the Style
// list and interaction/fetch toggles (ZoomX, AutoBucket) in Features —
// see docs/kb/variants-and-styles.md.
func boolField(name, label string, get func(*Chart) any, set func(*Chart, any), def bool, doc string) catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: name, Label: label, Type: catalog.FieldBool,
		Default: def, Doc: doc,
		Get: func(w core.Widget) any {
			if c, ok := w.(*Chart); ok {
				return get(c)
			}
			return def
		},
		Set: func(w core.Widget, v any) {
			if c, ok := w.(*Chart); ok {
				set(c, v)
			}
		},
	}
}

// spacingField builds a spacing-multiple spec — a grid multiple, not a pixel
// count, so the value stays meaningful when the theme's base unit changes.
func spacingField(name, label string, get func(*Chart) any, set func(*Chart, any), def float64) catalog.FieldSpec {
	return catalog.FieldSpec{
		Name: name, Label: label, Type: catalog.FieldFloat,
		Default: def,
		Doc:     "Multiple of the theme's spacing base unit.",
		Get: func(w core.Widget) any {
			if c, ok := w.(*Chart); ok {
				return get(c)
			}
			return def
		},
		Set: func(w core.Widget, v any) {
			if c, ok := w.(*Chart); ok {
				set(c, v)
			}
		},
	}
}

// asInt coerces a host-supplied value, which may arrive as a float from a
// numeric editor, to an int count.
func asInt(v any, def int) int {
	switch t := v.(type) {
	case int:
		if t >= 0 {
			return t
		}
	case float64:
		if t >= 0 {
			return int(t)
		}
	case float32:
		if t >= 0 {
			return int(t)
		}
	}
	return def
}

// asFloat coerces a host-supplied value, which may arrive as an int from a
// numeric editor, to a float multiple.
func asFloat(v any, def float64) float64 {
	switch t := v.(type) {
	case float64:
		if t > 0 {
			return t
		}
	case float32:
		if t > 0 {
			return float64(t)
		}
	case int:
		if t > 0 {
			return float64(t)
		}
	}
	return def
}
