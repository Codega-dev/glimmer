package view

import (
	"math"

	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerBuilder(diagram.KindPie, buildPie) }

// pieNaturalWidth is the width a pie chart takes when it is offered more. Mermaid
// draws a pie 450 high with a 370 ring and its legend at the right, about 640
// wide with short names; the figure takes that width and the height its ring and
// legend need (charts.Chart.HeightForWidth), which is 340 for a ring beside its
// legend and more when the legend goes below.
const pieNaturalWidth = 640

// pieMinShare is the share under which Mermaid draws no slice: its legend keeps
// the name, and its slices share the turn between the ones drawn.
const pieMinShare = 0.01

// buildPie turns a pie chart into a charts.Chart of its Pie variant.
//
// The slices are in the text's order, clockwise from the top; each slice's
// percent is written on it, rounded as Mermaid rounds it (each on its own, the
// way JavaScript's toFixed does) and a slice under one percent is not drawn,
// though its legend row stays. The legend lists every slice in text order, with
// the value beside the name when `showData` is set. A slice takes the colour of
// its place in the text, from the categorical palette. The settings the text
// carries (textPosition, donutHole, legendPosition, highlightSlice) are honoured;
// a value out of range is replaced by Mermaid's default, as Mermaid does.
//
// **Requires:** d.Kind is KindPie; d.Pie may be nil (an empty ring).
// **Ensures:** the figure measures to at most the width offered, draws on the
// CPU surface, and is rebuilt when the theme changes. Raw statements are not
// drawn. Names too long for the room are cut with an ellipsis; labels of
// slices too small to carry them are left out, the smallest first.
func buildPie(d *diagram.Doc, host Host) core.Widget {
	pie := d.Pie
	if pie == nil {
		pie = &diagram.Pie{}
	}
	mk := func(w int) *charts.Chart { return pieChart(pie, w) }
	return newChartFigure("diagram.pie", pieNaturalWidth, mk, func(c *charts.Chart, w int) int { return c.HeightForWidth(w) }, Summary(d))
}

// pieChart builds the chart for a pie at width w under the theme in force.
func pieChart(pie *diagram.Pie, w int) *charts.Chart {
	labels := make([]string, len(pie.Slices))
	values := make([]float64, len(pie.Slices))
	for i, s := range pie.Slices {
		labels[i], values[i] = s.Label, s.Value
	}
	c := charts.NewChart("diagram.pie.chart")
	charts.ApplyChartVariant(c, "Pie")
	c.ShowLegend, c.ShowTooltip = true, false
	c.SetFrames(data.NewFrame("pie", data.StringField("label", labels), data.NumberField("value", values)))
	set := pie.Settings
	l := &c.Layers[0]
	l.X, l.Y = "label", "value"
	l.InnerRadius = 0
	if h := derefOr(set.DonutHole, 0); h > 0 && h <= 0.9 {
		l.InnerRadius = h
	}
	l.Arc = charts.ArcOptions{
		SectorLabels: true,
		LabelAt:      pieLabelAt(set.TextPosition),
		MinShare:     pieMinShare,
		RoundEach:    true,
		Legend:       charts.ArcLegendNames,
		Side:         pieLegendSide(set.LegendPosition, w),
		KeepParts:    true,
		Outline:      true,
		HideTotal:    true,
		NameRepeats:  true,
	}
	if pie.ShowData {
		l.Arc.Legend = charts.ArcLegendValue
	}
	if set.HighlightSlice != "" && set.HighlightSlice != "hover" {
		l.Arc.Highlight = set.HighlightSlice
	}
	// SetFrames resolved the layers before the options were set; resolve again.
	c.SetLayers(c.Layers)
	return c
}

// pieLabelAt is the fraction of the radius at which slice labels sit: the
// setting, 0.75 when it is unset, and never exactly 0 (which the chart reads as
// unset) or beyond the rim.
func pieLabelAt(p *float64) float64 {
	v := derefOr(p, 0.75)
	if math.IsNaN(v) || v < 0 {
		return 0.75
	}
	return math.Min(math.Max(v, 0.001), 1)
}

// pieNarrow is the width under which a legend at the side goes below the ring:
// beside it the ring would shrink to a coin.
const pieNarrow = 420

// pieLegendSide maps Mermaid's legendPosition to the chart's, for a figure w
// wide; a legend at the side of a ring too narrow to share the room goes below.
func pieLegendSide(p string, w int) charts.LegendSide {
	switch p {
	case "left":
		if w < pieNarrow {
			return charts.LegendBottom
		}
		return charts.LegendLeft
	case "top":
		return charts.LegendTop
	case "bottom":
		return charts.LegendBottom
	case "center":
		return charts.LegendCenter
	}
	if w < pieNarrow {
		return charts.LegendBottom
	}
	return charts.LegendRight
}

func derefOr(p *float64, def float64) float64 {
	if p == nil {
		return def
	}
	return *p
}
