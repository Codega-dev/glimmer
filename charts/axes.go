package charts

import (
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// paintGrid draws the in-plot reference lines. The grid sits behind the data
// and must lose to it: a gridline the eye stops on competes with the series it
// exists to help read.
func (c *Chart) paintGrid(p painter, g geom, st chartPalette, tok theme.Tokens) {
	if c.Horizontal {
		c.paintGridH(p, g, st, tok)
		return
	}
	col := st.GridLine
	if col.A == 0 {
		col = render.WithAlpha(tok.OutlineVariant, 0x30)
	}
	plot := g.plot
	for _, t := range g.yTicks {
		y := g.ys.project(t.value)
		if math.IsNaN(y) {
			continue
		}
		p.line(float64(plot.X), y, float64(plot.X+plot.W), y, 1, col)
	}
	// Vertical gridlines are drawn only where a tick carries a label, so a
	// dense time axis does not turn the plot into hatching.
	for _, t := range g.xTicks {
		x := c.tickX(g, t)
		if math.IsNaN(x) {
			continue
		}
		p.line(x, float64(plot.Y), x, float64(plot.Y+plot.H), 1, col)
	}
}

// tickX resolves a position tick to its pixel, handling the band scale's
// index-valued ticks.
func (c *Chart) tickX(g geom, t tick) float64 {
	if g.xs.kind == ScaleBand {
		return g.xs.bandCenter(int(t.value))
	}
	return g.xs.project(t.value)
}

// paintAxes draws the axis rules, their tick marks and labels, and the axis
// titles.
func (c *Chart) paintAxes(p painter, g geom, st chartPalette, tok theme.Tokens) {
	if c.Horizontal {
		c.paintAxesH(p, g, st, tok)
		return
	}
	axisCol := st.AxisLine
	if axisCol.A == 0 {
		axisCol = tok.Outline
	}
	labelCol := st.TickLabel
	if labelCol.A == 0 {
		labelCol = tok.OnSurfaceVariant
	}
	titleCol := st.AxisTitle
	if titleCol.A == 0 {
		titleCol = tok.OnSurfaceVariant
	}

	tk := tok
	tickLen := spaceOr(tk, c.TickLenMult, 1)
	tickGap := spaceOr(tk, c.TickGapMult, 1)
	capH := render.UICapHeightSmall()
	plot := g.plot

	if c.ShowYAxis {
		p.line(float64(plot.X), float64(plot.Y), float64(plot.X), float64(plot.Y+plot.H), 1, axisCol)
		for _, t := range g.yTicks {
			y := g.ys.project(t.value)
			if math.IsNaN(y) || y < float64(plot.Y)-1 || y > float64(plot.Y+plot.H)+1 {
				continue
			}
			p.line(float64(plot.X-tickLen), y, float64(plot.X), y, 1, axisCol)
			lw := render.MeasureUITextWidthSmall(t.label)
			p.text(t.label, plot.X-tickLen-tickGap-lw, int(y)+capH/2, labelCol)
		}
		if c.YTitle != "" {
			p.text(c.YTitle, g.yTitleAt.X, g.yTitleAt.Y, titleCol)
		}
	}

	if g.hasY2 {
		rx := plot.X + plot.W
		p.line(float64(rx), float64(plot.Y), float64(rx), float64(plot.Y+plot.H), 1, axisCol)
		for _, t := range g.y2Ticks {
			y := g.y2.project(t.value)
			if math.IsNaN(y) || y < float64(plot.Y)-1 || y > float64(plot.Y+plot.H)+1 {
				continue
			}
			p.line(float64(rx), y, float64(rx+tickLen), y, 1, axisCol)
			p.text(t.label, rx+tickLen+tickGap, int(y)+capH/2, labelCol)
		}
	}

	if !c.ShowXAxis {
		return
	}
	baseY := plot.Y + plot.H
	p.line(float64(plot.X), float64(baseY), float64(plot.X+plot.W), float64(baseY), 1, axisCol)
	labelY := baseY + tickLen + tickGap + capH
	for _, t := range g.xTicks {
		x := c.tickX(g, t)
		if math.IsNaN(x) {
			continue
		}
		p.line(x, float64(baseY), x, float64(baseY+tickLen), 1, axisCol)
		lw := render.MeasureUITextWidthSmall(t.label)
		lx := int(x) - lw/2
		// Keep the end labels from spilling past the plot edges, where they
		// would collide with the value gutter.
		if lx < plot.X {
			lx = plot.X
		}
		if lx+lw > plot.X+plot.W {
			lx = plot.X + plot.W - lw
		}
		p.text(t.label, lx, labelY, labelCol)
	}

	// The context line names the range as a whole — the date a clock-time
	// axis is showing — so the per-tick labels can stay short.
	sub := c.XTitle
	if sub == "" {
		sub = g.context
	} else if g.context != "" {
		sub = c.XTitle + " · " + g.context
	}
	if sub != "" {
		sw := render.MeasureUITextWidthSmall(sub)
		p.text(sub, plot.X+(plot.W-sw)/2, labelY+render.UITextHeightSmall, titleCol)
	}
}

// legendRows computes how many rows the legend needs at the given width.
func (c *Chart) legendRows(ss []series, width int) int {
	if width <= 0 {
		return 1
	}
	tk := theme.Active().Tokens
	gap := spaceOr(tk, c.LegendGapMult, 2)
	dot := tk.Space(1)
	rows, x := 1, 0
	for _, s := range ss {
		w := c.legendSwatchW(tk, s, dot) + gap/2 + render.MeasureUITextWidthSmall(c.legendLabel(s)) + gap
		if x > 0 && x+w > width {
			rows++
			x = 0
		}
		x += w
	}
	return rows
}

// legendSeries are the key's entries: every legendable series, hidden or
// not. See legendable for why hidden series stay listed.
func (c *Chart) legendSeries() []series {
	var out []series
	for _, s := range c.resolved {
		if legendable(s) {
			out = append(out, s)
		}
	}
	return out
}

// legendLabel is the series name, with r² appended for a regression — the one
// number that says whether a fitted line is worth believing, and the reason it
// belongs in the legend rather than buried in a tooltip.
func (c *Chart) legendLabel(s series) string {
	if s.fit != nil && !math.IsNaN(s.fit.R2) {
		return s.label + "  r²=" + trimFloat(s.fit.R2, 3)
	}
	return s.label
}

// legendEntry is one laid-out key: which series it stands for, and the
// rectangle it occupies in the chart's own coordinates.
type legendEntry struct {
	idx  int
	rect render.Rect
}

// legendable reports whether a series takes a key entry: anything with
// samples — hidden or not, so the way back stays listed — plus rules, which
// are labelled chrome.
func legendable(s series) bool {
	if s.layer.NoLegend {
		return false
	}
	return s.len() > 0 || s.layer.Mark == MarkRule
}

// legendEntries lays the key out. Painting and hit-testing both read it, so a
// click always lands on the entry the reader sees — computing the flow twice
// is how a legend ends up one wrapped row out of step with its own hit box.
func (c *Chart) legendEntries(g geom) []legendEntry {
	if g.legend.W <= 0 || len(c.resolved) == 0 {
		return nil
	}
	tk := theme.Active().Tokens
	gap := spaceOr(tk, c.LegendGapMult, 2)
	dot := tk.Space(1)
	lineH := render.UITextHeightSmall

	var out []legendEntry
	x, y := g.legend.X, g.legend.Y
	for i := range c.resolved {
		s := c.resolved[i]
		if !legendable(s) {
			continue
		}
		w := c.legendSwatchW(tk, s, dot) + gap/2 + render.MeasureUITextWidthSmall(c.legendLabel(s)) + gap
		if x > g.legend.X && x+w > g.legend.X+g.legend.W {
			x = g.legend.X
			y += lineH + gap
		}
		out = append(out, legendEntry{idx: i, rect: render.Rect{X: x, Y: y, W: w, H: lineH}})
		x += w
	}
	return out
}

// lineSwatch reports whether a series' key is a line sample: its layer strokes
// a line (see Layer.Stroke) in a non-solid style.
func lineSwatch(s series) bool {
	if s.layer.Stroke == StrokeSolid {
		return false
	}
	switch s.layer.Mark {
	case MarkLine, MarkArea, MarkBand:
		return true
	}
	return false
}

// legendSwatchW is the width of a series' key mark: the dot's diameter, or a
// Space(4) line sample for a dashed or dotted series.
func (c *Chart) legendSwatchW(tk theme.Tokens, s series, dot int) int {
	if lineSwatch(s) {
		return max(tk.Space(4), dot*2)
	}
	return dot * 2
}

// paintLegend draws the series key. A hidden series stays listed, dimmed, so
// its toggle remains reachable — hiding the control that would bring it back
// is the classic dead-control mistake.
//
// The entry under the cursor takes a hover state layer. A legend that toggles
// its series is only a control if it looks like one; without the cue the
// behaviour is there but undiscoverable, which is the same as absent.
func (c *Chart) paintLegend(p painter, g geom, st chartPalette, tok theme.Tokens) {
	entries := c.legendEntries(g)
	if len(entries) == 0 {
		return
	}
	tk := tok
	gap := spaceOr(tk, c.LegendGapMult, 2)
	dot := tk.Space(1)
	lineW := float64(spaceOr(tk, c.LineWidthMult, 0.5))
	capH := render.UICapHeightSmall()

	textCol := st.LegendText
	if textCol.A == 0 {
		textCol = tok.OnSurface
	}
	surface := c.Fill.Or(chartSurfaceFill(tok))

	for _, e := range entries {
		s := c.resolved[e.idx]
		r := e.rect
		if e.idx == c.legendHot {
			hot := render.ApplyStateLayer(surface, tok.OnSurface, render.StateHoverOpacity)
			pill := render.Rect{X: r.X - gap/4, Y: r.Y, W: r.W - gap/2, H: r.H}
			p.roundedRect(pill, pill.H/2, hot)
		}
		col := c.seriesColor(s, st, tok)
		lc := textCol
		if s.hidden {
			// A dimmed entry reads as "off" without disappearing.
			col = render.WithAlpha(col, 0x50)
			lc = render.WithAlpha(textCol, 0x70)
		}
		swatchW := c.legendSwatchW(tk, s, dot)
		if pat := strokePattern(tk, s.layer.Stroke, lineW); pat != nil && lineSwatch(s) {
			cy := float64(r.Y + capH/2)
			canvas.DrawAADashedPolyline(p.s,
				[][2]float64{{p.x(float64(r.X) + lineW/2), p.y(cy)}, {p.x(float64(r.X+swatchW) - lineW/2), p.y(cy)}},
				lineW, pat, col)
		} else {
			p.circle(float64(r.X+dot), float64(r.Y+capH/2), float64(dot), col)
		}
		p.text(c.legendLabel(s), r.X+swatchW+gap/2, r.Y+capH, lc)
	}
}

// legendHitAt maps a chart-local point to the series its legend entry belongs
// to, or -1.
func (c *Chart) legendHitAt(g geom, px, py int) int {
	for _, e := range c.legendEntries(g) {
		if localIn(e.rect, render.Point{X: px, Y: py}) {
			return e.idx
		}
	}
	return -1
}

// Valid reports whether a rect has drawable area.
func rectValid(r render.Rect) bool { return r.W > 0 && r.H > 0 }
