package charts

import (
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Horizontal charts and value labels.
//
// A horizontal chart keeps the scales it has: xs still maps a position and ys a
// value. Only the pixel ranges change, xs running down the plot and ys across
// it, and the mark painters are handed a swapped painter (see painter.swap)
// that puts each (position, value) pair where it belongs. Everything that is
// text or chrome is drawn here, in plain screen coordinates.

// horizontalGeometry is computeGeometry for a horizontal chart. top is the
// first free pixel row under the title and legend.
//
// **Ensures:** g.xs maps a position to a pixel row (the first category at the
// top) and g.ys a value to a pixel column; g.xTicks are the position ticks, the
// category names of a band axis, and g.yTicks the value ticks.
func (c *Chart) horizontalGeometry(g geom, top int) geom {
	b := c.Bounds()
	tk := theme.Active().Tokens
	inset := spaceOr(tk, c.PlotInsetMult, 3)
	tickLen := spaceOr(tk, c.TickLenMult, 1)
	tickGap := spaceOr(tk, c.TickGapMult, 1)
	lineH := render.UITextHeightSmall

	// The position axis' title sits above the axis, the value axis' under it.
	if c.XTitle != "" && c.ShowXAxis {
		g.xTitleAt = render.Rect{X: inset, Y: top + render.UICapHeightSmall()}
		top += lineH + tickGap
	}
	bottom := b.H - inset
	if c.ShowYAxis {
		bottom -= tickLen + tickGap + lineH
		if c.YTitle != "" {
			bottom -= lineH
		}
	}

	visible := c.visibleSeries()
	xLo, xHi := c.xDomainFor(visible)
	yLo, yHi := c.yDomainFor(visible, 0)
	yDataLo := c.smallestPositive(visible, 0)
	g.xUnit, g.yUnit, _ = c.unitsFor(visible)

	provH := max(bottom-top, 1)
	left := inset
	if c.ShowXAxis {
		provXs := c.buildPositionScale(visible, xLo, xHi, float64(top), float64(top+provH))
		g.xTicks = c.positionTicksH(provXs, provH, g.xUnit)
		left = inset + maxTickLabelWidth(g.xTicks) + tickGap + tickLen
	}
	g.plot = render.Rect{X: left, Y: top, W: b.W - left - inset, H: bottom - top}
	if g.plot.W < 1 || g.plot.H < 1 {
		g.plot.W, g.plot.H = 0, 0
		return g
	}
	g.xs = c.buildPositionScale(visible, xLo, xHi, float64(g.plot.Y), float64(g.plot.Y+g.plot.H))
	g.ys = c.buildValueScale(c.YScale, yLo, yHi, float64(g.plot.X), float64(g.plot.X+g.plot.W), yDataLo)
	g.yTicks = c.valueTicksAt(g.ys, g.plot.W, minTickSpacingX, g.yUnit)
	g.xTicks = c.positionTicksH(g.xs, g.plot.H, g.xUnit)
	if c.YTitle != "" && c.ShowYAxis {
		g.yTitleAt = render.Rect{X: g.plot.X, Y: b.H - inset}
	}
	return g
}

// positionTicksH is positionTicks for a position axis that runs down the plot,
// where labels are a line tall: a band axis drops labels only when its slots
// are shorter than a line.
func (c *Chart) positionTicksH(s scale, px int, unit string) []tick {
	switch s.kind {
	case ScaleBand:
		step := 1
		if w := s.bandWidth(); w > 0 {
			if need := float64(render.UITextHeightSmall + spaceOr(theme.Active().Tokens, c.TickGapMult, 1)); w < need {
				step = int(math.Ceil(need / w))
			}
		}
		out := make([]tick, 0, len(s.categories))
		for i, cat := range s.categories {
			if i%step == 0 {
				out = append(out, tick{value: float64(i), label: cat})
			}
		}
		return out
	case ScaleLog:
		return logTicks(s.lo, s.hi, unit)
	case ScaleTime:
		return c.positionTicks(s, px*minTimeTickSpacing/minTickSpacingY, unit)
	}
	return c.fullNumbers(s, linearTicks(s.lo, s.hi, max(px/minTickSpacingY, 2), unit))
}

// paintGridH is paintGrid for a horizontal chart: a vertical line at each value
// tick and a horizontal one at each position tick.
func (c *Chart) paintGridH(p painter, g geom, st chartPalette, tok theme.Tokens) {
	col := st.GridLine
	if col.A == 0 {
		col = render.WithAlpha(tok.OutlineVariant, 0x30)
	}
	plot := g.plot
	for _, t := range g.yTicks {
		x := g.ys.project(t.value)
		if math.IsNaN(x) {
			continue
		}
		p.line(x, float64(plot.Y), x, float64(plot.Y+plot.H), 1, col)
	}
	for _, t := range g.xTicks {
		y := c.tickX(g, t)
		if math.IsNaN(y) {
			continue
		}
		p.line(float64(plot.X), y, float64(plot.X+plot.W), y, 1, col)
	}
}

// paintAxesH is paintAxes for a horizontal chart: the position axis down the
// left edge with its labels to the left of it, the value axis along the bottom
// with its labels under it, and the two titles.
func (c *Chart) paintAxesH(p painter, g geom, st chartPalette, tok theme.Tokens) {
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
	tickLen := spaceOr(tok, c.TickLenMult, 1)
	tickGap := spaceOr(tok, c.TickGapMult, 1)
	capH := render.UICapHeightSmall()
	plot := g.plot

	if c.ShowXAxis {
		p.line(float64(plot.X), float64(plot.Y), float64(plot.X), float64(plot.Y+plot.H), 1, axisCol)
		for _, t := range g.xTicks {
			y := c.tickX(g, t)
			if math.IsNaN(y) || y < float64(plot.Y)-1 || y > float64(plot.Y+plot.H)+1 {
				continue
			}
			p.line(float64(plot.X-tickLen), y, float64(plot.X), y, 1, axisCol)
			lw := render.MeasureUITextWidthSmall(t.label)
			p.text(t.label, plot.X-tickLen-tickGap-lw, int(y)+capH/2, labelCol)
		}
		if c.XTitle != "" {
			p.text(c.XTitle, g.xTitleAt.X, g.xTitleAt.Y, titleCol)
		}
	}
	if !c.ShowYAxis {
		return
	}
	baseY := plot.Y + plot.H
	p.line(float64(plot.X), float64(baseY), float64(plot.X+plot.W), float64(baseY), 1, axisCol)
	labelY := baseY + tickLen + tickGap + capH
	for _, t := range g.yTicks {
		x := g.ys.project(t.value)
		if math.IsNaN(x) || x < float64(plot.X)-1 || x > float64(plot.X+plot.W)+1 {
			continue
		}
		p.line(x, float64(baseY), x, float64(baseY+tickLen), 1, axisCol)
		lw := render.MeasureUITextWidthSmall(t.label)
		lx := min(max(int(x)-lw/2, plot.X), plot.X+plot.W-lw)
		p.text(t.label, lx, labelY, labelCol)
	}
	if c.YTitle != "" {
		sw := render.MeasureUITextWidthSmall(c.YTitle)
		p.text(c.YTitle, plot.X+(plot.W-sw)/2, labelY+render.UITextHeightSmall, titleCol)
	}
}

// ── Value labels ────────────────────────────────────────────────────────────

// hasValueLabels reports whether any layer writes values or label text on its
// marks.
func (c *Chart) hasValueLabels() bool {
	for _, l := range c.Layers {
		if l.Values != ValuesNone || l.LabelBy != "" {
			return true
		}
	}
	return false
}

// formatLabelValue writes a value as a label does: the digits it has, without
// a trailing run of zeros, and no unit or abbreviation.
func formatLabelValue(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return ""
	}
	s := strconv.FormatFloat(v, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

// paintValueLabels writes the values and label texts of the layers that ask
// for them, on screen coordinates (p is not swapped). A bar's value goes inside
// the bar's end when it fits there and just beyond it otherwise; a point's goes
// above it, or beside it on a horizontal chart.
//
// **Ensures:** a label never sits outside the plot's rectangle: an outside bar
// label that would is written inside its bar, a point label that would goes to
// the other side of its point, and one that fits on neither is left out.
func (c *Chart) paintValueLabels(p painter, g geom, tok theme.Tokens) {
	barGroups, barIndex := c.barGrouping()
	capH := render.UICapHeightSmall()
	lineH := render.UITextHeightSmall
	gap := spaceOr(tok, c.TickGapMult, 1)
	dotR := spaceOr(tok, c.PointRadiusMult, 0.5)
	st := chartPaletteFor(tok)
	ground := c.Fill.Or(chartSurfaceFill(tok))
	for i := range c.resolved {
		s := c.resolved[i]
		l := s.layer
		if s.hidden || s.len() == 0 || (l.Values == ValuesNone && s.labels == nil) {
			continue
		}
		ys := g.yFor(s.yAxis)
		col := c.seriesColor(s, st, tok)
		text := func(k int) string {
			if s.labels != nil && len(s.labels) == s.len() {
				return s.labels[k]
			}
			if l.Values != ValuesNone {
				return formatLabelValue(s.ys[k])
			}
			return ""
		}
		if l.Mark == MarkBar && l.Stack == StackNone {
			rects, idx := barRectsIdx(s, g.xs, ys, barIndex[s.srcKey], barGroups, c.BarPad)
			for n, r := range rects {
				t := text(idx[n])
				if t == "" {
					continue
				}
				if c.Horizontal {
					r = render.Rect{X: r.Y, Y: r.X, W: r.H, H: r.W}
				}
				tw := render.MeasureUITextWidthSmall(t)
				inside := l.Values != ValuesOutside
				grows := s.ys[idx[n]] >= 0 // away from the baseline, up or right
				var x, y int
				place := func(inside bool) {
					if c.Horizontal {
						y = r.Y + (r.H+capH)/2
						switch {
						case inside && grows:
							x = r.X + r.W - gap - tw
						case inside:
							x = r.X + gap
						case grows:
							x = r.X + r.W + gap
						default:
							x = r.X - gap - tw
						}
						return
					}
					x = r.X + (r.W-tw)/2
					switch {
					case inside && grows:
						y = r.Y + gap + capH
					case inside:
						y = r.Y + r.H - gap
					case grows:
						y = r.Y - gap
					default:
						y = r.Y + r.H + gap + capH
					}
				}
				fitsIn := (c.Horizontal && r.W >= tw+2*gap && r.H >= lineH) || (!c.Horizontal && r.W >= tw && r.H >= lineH+gap)
				if inside && !fitsIn {
					inside = false
				}
				place(inside)
				if !inside && !c.within(g, x, y, tw, capH) {
					place(true)
					inside = true
				}
				ink := tok.OnSurface
				if inside {
					ink = render.BestInk(col, tok.Surface, tok.OnSurface)
				}
				p.text(t, x, y, ink)
			}
			continue
		}
		for k := 0; k < s.len(); k++ {
			t := text(k)
			if t == "" {
				continue
			}
			pos := math.NaN()
			if s.cats != nil && g.xs.kind == ScaleBand {
				if ci := g.xs.categoryIndex(s.cats[k]); ci >= 0 {
					pos = g.xs.bandCenter(ci)
				}
			} else {
				pos = g.xs.project(s.xs[k])
			}
			val := ys.project(s.ys[k])
			if math.IsNaN(pos) || math.IsNaN(val) {
				continue
			}
			tw := render.MeasureUITextWidthSmall(t)
			var x, y int
			pl := g.plot
			if c.Horizontal {
				x, y = int(val)+dotR+gap+gap, int(pos)+capH/2
				if x+tw > pl.X+pl.W { // no room beyond the point: put it on the other side
					x = int(val) - dotR - gap - gap - tw
				}
				y = min(max(y, pl.Y+capH), pl.Y+pl.H)
			} else {
				x, y = int(pos)-tw/2, int(val)-dotR-gap-gap
				if y-capH < pl.Y { // no room above: below
					y = int(val) + dotR + gap + gap + capH
				}
				x = min(max(x, pl.X), pl.X+pl.W-tw)
			}
			if !c.within(g, x, y, tw, capH) {
				continue
			}
			ink := tok.OnSurface
			if s.labels != nil {
				ink = col
			}
			p.halo(t, x, y, haloFaceSmall, ground)
			p.text(t, x, y, ink)
		}
	}
}

// within reports whether a label with baseline y and left edge x, tw wide and
// capH tall, lies inside the chart's plot.
func (c *Chart) within(g geom, x, y, tw, capH int) bool {
	pl := g.plot
	return x >= pl.X && x+tw <= pl.X+pl.W && y-capH >= pl.Y && y <= pl.Y+pl.H
}
