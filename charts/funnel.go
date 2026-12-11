package charts

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Funnel geometry: one centred trapezoid per sample in frame order. Each
// row's top width is the previous sample's share, its bottom the sample's
// own, so attrition reads as narrowing. Widths are relative to the
// largest sample — the axis is hidden because absolute position carries
// no meaning, and counts ride as labels instead.

// funnelMinHalfWidth floors trapezoid half-widths so a zero stage reads
// as a hairline rather than nothing.
const funnelMinHalfWidth = 2.0

// funnelRow is one rendered funnel stage: its quad in pixels plus the
// labels that name it.
type funnelRow struct {
	quad  [4][2]float64 // TL, TR, BR, BL
	midY  float64
	stage string
	count float64
	dwell float64 // seconds; NaN when the stage went unmeasured
}

// funnelRows resolves a funnel series into row geometry against the plot
// rect. Rows tile the plot height in frame order; each trapezoid is
// centred horizontally with widths proportional to its bounding counts.
func funnelRows(s series, plot render.Rect) []funnelRow {
	n := s.len()
	if n == 0 {
		return nil
	}
	maxV := 0.0
	for _, v := range s.ys {
		if !math.IsNaN(v) && v > maxV {
			maxV = v
		}
	}
	if maxV <= 0 {
		maxV = 1
	}
	cx := float64(plot.X) + float64(plot.W)/2
	rowH := float64(plot.H) / float64(n)
	half := func(v float64) float64 {
		if math.IsNaN(v) || v < 0 {
			v = 0
		}
		if w := v / maxV * float64(plot.W) / 2; w > funnelMinHalfWidth {
			return w
		}
		return funnelMinHalfWidth
	}
	out := make([]funnelRow, 0, n)
	for i := 0; i < n; i++ {
		top := half(s.ys[i])
		if i > 0 {
			top = half(s.ys[i-1])
		}
		bot := half(s.ys[i])
		y0 := float64(plot.Y) + float64(i)*rowH
		y1 := y0 + rowH
		stage := ""
		if i < len(s.cats) {
			stage = s.cats[i]
		}
		var dwell float64 = math.NaN()
		if i < len(s.dwell) {
			dwell = s.dwell[i]
		}
		out = append(out, funnelRow{
			quad: [4][2]float64{
				{cx - top, y0},
				{cx + top, y0},
				{cx + bot, y1},
				{cx - bot, y1},
			},
			midY:  (y0 + y1) / 2,
			stage: stage,
			count: s.ys[i],
			dwell: dwell,
		})
	}
	return out
}

// funnelCountText renders a stage's value label: the count, plus mean
// dwell when one was measured.
func funnelCountText(count, dwellSecs float64) string {
	s := formatFunnelCount(count)
	if d := formatDwell(dwellSecs); d != "" {
		s += " · " + d
	}
	return s
}

// formatFunnelCount renders a stage count without decimal dust — counts
// are integral, and "227.00" would read as false precision. Thousands
// group ("48,200"), so a five-figure stage reads at a glance.
func formatFunnelCount(v float64) string {
	if math.IsNaN(v) {
		return "—"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	s := strconv.FormatFloat(math.Round(v), 'f', 0, 64)
	n := len(s)
	if n > 3 {
		var b strings.Builder
		for i, r := range s {
			if i > 0 && (n-i)%3 == 0 {
				b.WriteByte(',')
			}
			b.WriteRune(r)
		}
		s = b.String()
	}
	if neg {
		s = "-" + s
	}
	return s
}

// formatDwell renders seconds as a compact two-part duration ("4h 10m",
// "2d 6h", "1m 12s"), or "" when unmeasured (NaN). A missing dwell is a
// gap in the trail, never zero. Zero parts are dropped ("2d", not
// "2d 0h"), so the caption stays short at every magnitude.
func formatDwell(secs float64) string {
	if math.IsNaN(secs) || secs < 0 {
		return ""
	}
	s := int64(math.Round(secs))
	if s < 60 {
		return strconv.FormatInt(s, 10) + "s"
	}
	m := s / 60
	if m < 60 {
		if s%60 == 0 {
			return strconv.FormatInt(m, 10) + "m"
		}
		return strconv.FormatInt(m, 10) + "m " + strconv.FormatInt(s%60, 10) + "s"
	}
	h := m / 60
	if h < 24 {
		if m%60 == 0 {
			return strconv.FormatInt(h, 10) + "h"
		}
		return strconv.FormatInt(h, 10) + "h " + strconv.FormatInt(m%60, 10) + "m"
	}
	d := h / 24
	if h%24 == 0 {
		return strconv.FormatInt(d, 10) + "d"
	}
	return strconv.FormatInt(d, 10) + "d " + strconv.FormatInt(h%24, 10) + "h"
}

// paintFunnel draws the funnel presentation: one horizontal bar per
// stage in frame order (share of entry, one linear scale) plus the lost
// wedge between steps. The bar is what advanced, the wedge everything
// that left. Percentages read of the previous stage; dwell bars read
// median time in stage on one scale. A baseline series draws the compare
// overlay: a 2px caret at the compared value with the gap filled in
// Success (gained) or Error (given back) — one bar per stage, never two.
func (c *Chart) paintFunnel(p painter, g geom, s series, col color.RGBA) {
	_ = col
	tk := theme.Active().Tokens
	ground := c.Fill.Or(chartSurfaceFill(tk))
	n := s.len()
	if n == 0 {
		return
	}
	entry := s.ys[0]
	if math.IsNaN(entry) || entry <= 0 {
		entry = 1
	}
	base := c.baselineFor(s)
	gap := tk.Space(1)
	capH := render.UICapHeightSmall()
	lineH := render.UITextHeightSmall
	leftW := g.plot.W / 4
	if leftW < 120 {
		leftW = 120
	}
	if leftW > g.plot.W/3 {
		leftW = g.plot.W / 3
	}
	rightW := 0
	if g.plot.W >= 400 {
		rightW = 110
	}
	barX := g.plot.X + leftW + gap
	barFull := g.plot.W - leftW - rightW - 3*gap
	if barFull < 40 {
		barFull = g.plot.W - leftW - 2*gap
		rightW = 0
	}
	rowGap := tk.Space(4)
	plotH := g.plot.H
	if plotH >= 260 {
		plotH -= lineH + 2*gap
	}
	slotH := (plotH - (n-1)*rowGap) / n
	if slotH < 2*lineH+8 {
		slotH = 2*lineH + 8
	}
	// A short plot cannot fit every slot: first shrink the gutters (never
	// below one grid unit), then clip everything below to the plot, so no
	// stage ever paints past the plot bottom.
	if n > 1 {
		if total := n*slotH + (n-1)*rowGap; total > plotH {
			rowGap = (plotH - n*slotH) / (n - 1)
			if minGap := tk.Space(1); rowGap < minGap {
				rowGap = minGap
			}
		}
	}
	// Bars ride centred in tall slots; the wedge fills the rest between
	// one bar's bottom and the next bar's top, so the lost label fits
	// inside it instead of colliding with the stage captions.
	barH := slotH * 2 / 5
	if barH < lineH+8 {
		barH = lineH + 8
	}
	if barH > 64 {
		barH = 64
	}
	if barH > slotH-2*lineH-4 {
		barH = slotH - 2*lineH - 4
	}
	if barH < 10 {
		barH = 10
	}
	widthOf := func(v float64) int {
		if math.IsNaN(v) || v <= 0 {
			return 2
		}
		w := int(v / entry * float64(barFull))
		if w < 2 {
			return 2
		}
		// A re-entered stage can dwarf the entry stage; the bar fills
		// the track and stops there, while the count and share keep the
		// true number.
		if w > barFull {
			return barFull
		}
		return w
	}
	maxDwell := 0.0
	for _, d := range s.dwell {
		if !math.IsNaN(d) && d > maxDwell {
			maxDwell = d
		}
	}
	// Stages paint through a painter clipped to the plot, so a funnel
	// with more stages than fit never draws past the plot bottom.
	p = p.clip(g.plot)
	for i := 0; i < n; i++ {
		slotY := g.plot.Y + i*(slotH+rowGap)
		barY := slotY + (slotH-barH)/2
		w := widthOf(s.ys[i])
		stage := ""
		if i < len(s.cats) {
			stage = s.cats[i]
		}
		fill := sankeyPillarColor(tk, i, n)
		p.roundedRect(render.Rect{X: barX, Y: barY, W: w, H: barH}, 3, fill)
		// Track behind the bar: the full entry width, so short bars
		// read as short against something.
		if w < barFull {
			p.roundedRect(render.Rect{X: barX + w, Y: barY, W: barFull - w, H: barH}, 3, tk.SurfaceVariant)
		}
		// Left: stage name, share of entry, median — top-aligned to the
		// slot so the step conversion below belongs to the wedge.
		share := s.ys[i] / entry * 100
		p.textBold(truncateSmall(stage, leftW), g.plot.X, slotY+capH, tk.OnSurface)
		left2 := strconv.FormatFloat(share, 'f', 1, 64) + "% of entry"
		p.text(truncateSmall(left2, leftW), g.plot.X, slotY+lineH+capH, tk.OnSurfaceVariant)
		dwell := math.NaN()
		if i < len(s.dwell) {
			dwell = s.dwell[i]
		}
		if !math.IsNaN(dwell) {
			dt := "median " + formatDwell(dwell)
			if s.layer.DwellStat == DwellMedianP90 && i < len(s.dwellP90) && !math.IsNaN(s.dwellP90[i]) {
				dt += " · p90 " + formatDwell(s.dwellP90[i])
			}
			p.text(truncateSmall(dt, leftW), g.plot.X, slotY+2*lineH+capH, tk.OnSurfaceVariant)
		} else if i == n-1 {
			p.text("terminal stage", g.plot.X, slotY+2*lineH+capH, tk.OnSurfaceVariant)
		}
		// Compare overlay first, so counts paint over it: a 2px caret
		// at the baseline share plus the filled gap in Success
		// (gained) or Error (given back).
		if base != nil && i < len(base.ys) {
			bw := widthOf(base.ys[i])
			cx := barX + bw
			p.line(float64(cx), float64(barY), float64(cx), float64(barY+barH), 2, tk.OnSurface)
			if bw != w {
				lo, hi := bw, w
				gc := tk.Success
				if bw > w {
					lo, hi = w, bw
					gc = tk.Error
				}
				if hi > lo {
					p.roundedRect(render.Rect{X: barX + lo, Y: barY, W: hi - lo, H: barH}, 3, render.WithOpacity(gc, 0.55))
				}
			}
		}
		// Count inside the bar when it fits, else just right of it.
		count := formatFunnelCount(s.ys[i])
		cw := render.MeasureUITextWidthSmall(count)
		if cw+2*gap <= w {
			p.text(count, barX+gap, barY+barH/2+capH/2, tk.OnPrimary)
		} else {
			// The count sits right of the bar, over the track or the
			// compare overlay: the panel-colour halo cuts it out.
			p.halo(count, barX+w+gap/2, barY+barH/2+capH/2, haloFaceSmall, ground)
			p.text(count, barX+w+gap/2, barY+barH/2+capH/2, tk.OnSurface)
		}
		// Lost wedge to the next stage, on the same scale: it spans the
		// fall from this bar's bottom to the next bar's top, and carries
		// the step conversion on the left with the lost label inside.
		if i+1 < n {
			wn := widthOf(s.ys[i+1])
			lost := s.ys[i] - s.ys[i+1]
			nextBarY := slotY + slotH + rowGap + (slotH-barH)/2
			y0 := float64(barY + barH)
			y1 := float64(nextBarY)
			if y1 > y0 && lost > 0 {
				p.fillPolygon([][2]float64{
					{float64(barX + wn), y0},
					{float64(barX + w), y0},
					{float64(barX + wn), y1},
					{float64(barX + wn), y1},
				}, render.WithOpacity(tk.Error, 0.55))
				mid := int((y0 + y1) / 2)
				if step := s.ys[i+1] / s.ys[i] * 100; !math.IsNaN(step) && !math.IsInf(step, 0) {
					st := "↓ " + strconv.FormatFloat(step, 'f', 1, 64) + "% advanced"
					p.text(truncateSmall(st, leftW), g.plot.X, mid+capH/2, tk.OnSurfaceVariant)
				}
				lpct := lost / s.ys[i] * 100
				lt := "↓ " + formatFunnelCount(lost) + " lost · " + strconv.FormatFloat(lpct, 'f', 1, 64) + "%"
				lw := render.MeasureUITextWidthSmall(lt)
				lx := barX + wn + gap
				if lx+lw < barX+barFull && int(y1-y0) >= lineH {
					// The lost label sits on the wedge: the
					// panel-colour halo cuts it out.
					p.halo(lt, lx, mid+capH/2, haloFaceSmall, ground)
					p.text(lt, lx, mid+capH/2, tk.OnSurfaceVariant)
				}
			}
		}
		// Right: median-time mini bar, aligned with the bar.
		if rightW > 0 {
			rx := g.plot.X + g.plot.W - rightW
			if !math.IsNaN(dwell) && maxDwell > 0 {
				p.text(formatDwell(dwell), rx, barY+capH, tk.OnSurface)
				bg := render.Rect{X: rx, Y: barY + lineH, W: rightW, H: gap}
				p.roundedRect(bg, gap/2, tk.SurfaceVariant)
				fw := int(float64(rightW) * dwell / maxDwell)
				if fw > 0 {
					p.roundedRect(render.Rect{X: rx, Y: barY + lineH, W: fw, H: gap}, gap/2, fill)
				}
			} else if i == n-1 {
				p.text("—", rx, barY+capH, tk.OnSurface)
				p.text("terminal stage", rx, barY+lineH+capH/2, tk.OnSurfaceVariant)
			}
		}
	}
	// Footer legend when there is room: the bar is what advanced, the
	// wedge everything that left — and every percentage reads of the
	// previous stage. In compare mode the gap keys join it.
	if g.plot.H >= 260 {
		ly := g.plot.Y + g.plot.H - render.UITextHeightSmall
		lx := g.plot.X
		legs := []struct {
			name string
			cl   color.RGBA
		}{
			{"Advanced", tk.Primary},
			{"Lost", render.WithOpacity(tk.Error, 0.55)},
		}
		if base != nil {
			legs = append(legs,
				struct {
					name string
					cl   color.RGBA
				}{"gained since", render.WithOpacity(tk.Success, 0.55)},
				struct {
					name string
					cl   color.RGBA
				}{"given back", render.WithOpacity(tk.Error, 0.55)},
			)
		}
		for _, leg := range legs {
			sw := render.Rect{X: lx, Y: ly - gap, W: gap * 2, H: gap}
			p.roundedRect(sw, 1, leg.cl)
			lx += gap*2 + gap/2
			p.text(leg.name, lx, ly, tk.OnSurface)
			lx += render.MeasureUITextWidthSmall(leg.name) + gap*2
		}
		note := "Percentages read of the previous stage"
		p.text(truncateSmall(note, g.plot.X+g.plot.W-lx), lx, ly, tk.OnSurfaceVariant)
	}
}
