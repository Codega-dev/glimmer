package view

import (
	"fmt"
	"math"
	"strconv"

	"github.com/ricochet2200/glimmer/charts"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/diagram"
)

func init() { registerBuilder(diagram.KindXYChart, buildXYChart) }

// XY charts are drawn at Mermaid's default size, 700 by 500 (aspect 7:5), at
// most: narrower rooms take their width and the height that keeps the aspect,
// but never under xyMinHeight, below which the axis labels and the legend leave
// no plot, and never over xyMaxHeight.
const (
	xyNaturalWidth = 700
	xyMinHeight    = 260
	xyMaxHeight    = 500
	// xyBarHeight is the room one bar of a horizontal chart needs, and xyRowGap the
	// room between two categories: a category takes a bar for each bar series, at
	// least a line of text, so a long list of categories or of series grows the
	// chart instead of squeezing its bars.
	xyBarHeight = 16
	xyRowGap    = 10
)

// buildXYChart turns an XY chart into a charts.Chart.
//
// The chart follows Mermaid's drawing where Mermaid is plain and a glimmer
// chart's where it is not, and never hides its own data. As Mermaid: a line has
// point labels where its text gave them; a series shorter than the categories
// stops, a longer one is cut to them; `horizontal` turns the plot so the
// categories run down it; bars among themselves, and lines among themselves, are
// painted in the order of their statements. Differently: several bar series stand
// side by side in their category (12.4.1 draws them one over another, hiding the
// earlier), thinned to a least width and then spread over the slot, overlapping
// only inside their own category; lines are drawn over every bar, with a thin ring of
// the panel colour round them where bars are, so a line is seen across a bar. The
// axes, the grid and the legend are the chart's, the series take the categorical
// palette in order, and a range the text did not write is fitted by the chart
// (round bounds, bars from zero) where Mermaid takes the data's extremes; a range
// the text wrote is used exactly.
//
// **Requires:** d.Kind is KindXYChart; d.XY may be nil (an empty plot).
// **Ensures:** the figure measures to at most the width offered, draws on the
// CPU surface, and is rebuilt when the theme changes. Raw statements are not
// drawn. A chart with no series draws empty axes.
func buildXYChart(d *diagram.Doc, host Host) core.Widget {
	x := d.XY
	if x == nil {
		x = &diagram.XYChart{}
	}
	res := x.Resolve()
	mk := func(int) *charts.Chart { return xyChart(x, res) }
	height := func(c *charts.Chart, w int) int {
		h := aspectHeight(w, 5, 7, xyMinHeight, xyMaxHeight)
		if x.Horizontal() && res.X.Band {
			bars := 0
			for _, p := range res.Plots {
				if p.Kind == diagram.XYBar && len(p.Data) > 0 {
					bars++
				}
			}
			h = max(h, 60+len(res.X.Categories)*(max(bars, 1)*xyBarHeight+xyRowGap))
		}
		return h
	}
	return newChartFigure("diagram.xychart", xyNaturalWidth, mk, height, Summary(d))
}

// xyChart builds the chart for a resolved XY chart under the theme in force.
func xyChart(x *diagram.XYChart, res diagram.XYResolved) *charts.Chart {
	c := charts.NewChart("diagram.xychart.chart")
	c.KeepEmptyPlot = true
	c.Horizontal = x.Horizontal()
	c.LinesOnTop, c.LineCasing, c.FullNumbers = true, true, true
	c.ShowCrosshair, c.ShowTooltip, c.ZoomX = false, false, false
	c.ShowLegend = x.Settings.ShowLegend == nil || *x.Settings.ShowLegend
	c.BarPad = 0.25
	c.XTitle, c.YTitle = res.X.Title, res.Y.Title
	if !res.Y.Derived {
		c.YMin, c.YMax = res.Y.Min, res.Y.Max
	}
	showValues := x.Settings.ShowDataLabel != nil && *x.Settings.ShowDataLabel
	outside := x.Settings.ShowDataLabelOutsideBar != nil && *x.Settings.ShowDataLabelOutsideBar

	// A range on the x axis is a linear scale, unless a bar needs slots to
	// stand in: then the axis is bands named for the values.
	hasBar := false
	for _, p := range res.Plots {
		hasBar = hasBar || p.Kind == diagram.XYBar
	}
	band := res.X.Band || hasBar
	switch {
	case band:
		c.XScale = charts.ScaleBand
	default:
		c.XScale = charts.ScaleLinear
	}

	var layers []charts.Layer
	var frames []data.Frame
	for i, p := range res.Plots {
		if len(p.Data) == 0 {
			continue
		}
		xn, yn, ln := fmt.Sprintf("x%d", i), fmt.Sprintf("y%d", i), fmt.Sprintf("l%d", i)
		ys := make([]float64, len(p.Data))
		for k, d := range p.Data {
			ys[k] = math.NaN()
			if d.Has {
				ys[k] = d.Value
			}
		}
		fields := []data.Field{}
		if band {
			cats := make([]string, len(p.Data))
			for k, d := range p.Data {
				cats[k] = d.X
			}
			fields = append(fields, data.StringField(xn, cats))
		} else {
			xs := make([]float64, len(p.Data))
			for k, d := range p.Data {
				xs[k], _ = strconv.ParseFloat(d.X, 64)
			}
			fields = append(fields, data.NumberField(xn, xs))
		}
		fields = append(fields, data.NumberField(yn, ys))
		l := charts.Layer{Mark: charts.MarkBar, X: xn, Y: yn, Label: p.Name, NoLegend: p.Name == ""}
		if p.Kind == diagram.XYLine {
			l.Mark = charts.MarkLine
			if p.PointLabels != nil {
				labels := make([]string, len(p.Data))
				copy(labels, p.PointLabels)
				fields = append(fields, data.StringField(ln, labels))
				l.LabelBy = ln
			}
		} else if showValues {
			l.Values = charts.ValuesInside
			if outside {
				l.Values = charts.ValuesOutside
			}
		}
		layers = append(layers, l)
		frames = append(frames, data.NewFrame(fmt.Sprintf("s%d", i), fields...))
	}
	c.Layers = layers
	c.SetFrames(frames...)
	return c
}
