package charts

import (
	"fmt"
	"image/color"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/numfmt"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// arcSector is one drawn sector of an arc chart.
//
// **invariant:** the chart's sector list holds one entry per DRAWN sector, in
// frame order (or series order), every value > 0 and finite; start/sweep run
// clockwise from 12 o'clock and the sweeps sum to a full turn; the shown
// percents sum to 100.
type arcSector struct {
	label        string
	value        float64
	pct          int
	start, sweep float64 // radians, screen space (0 = +x, clockwise)
}

// arcMinRingMult is the Space multiple under which the legend moves below
// the ring instead of beside it; arcLegendGapMult is the Space multiple between
// the ring and its legend. Both are Space multiples resolved through
// tk.Space(...) at layout time, never raw pixels.
const (
	arcMinRingMult   = 20
	arcLegendGapMult = 8
	arcStartAngle    = -math.Pi / 2
)

// arcOnly reports whether every layer is MarkArc: such a chart draws no axes,
// grid, crosshair or zoom whatever the Show* fields say.
func (c *Chart) arcOnly() bool {
	if len(c.Layers) == 0 {
		return false
	}
	for _, l := range c.Layers {
		if l.Mark != MarkArc {
			return false
		}
	}
	return true
}

// bindArcX binds an arc layer with no X to the first string column of the
// frames, so a frame of labels and numbers resolves categorically instead of
// reading its number column as the position.
func bindArcX(frames []data.Frame, layers []Layer) []Layer {
	out := layers
	for i, l := range layers {
		if l.Mark != MarkArc || l.X != "" {
			continue
		}
		for _, fr := range frames {
			if f, ok := fr.FirstOfKind(data.KindString); ok {
				if &out[0] == &layers[0] {
					out = append([]Layer(nil), layers...)
				}
				out[i].X = f.Name
				break
			}
		}
	}
	return out
}

// arcCaption is the donut's caption and the summary's subject: the layer's
// Label, else the Y column's name.
func (c *Chart) arcCaption() string {
	for _, s := range c.resolved {
		if s.layer.Mark != MarkArc {
			continue
		}
		if s.layer.Label != "" {
			return s.layer.Label
		}
		if s.layer.Y != "" {
			return s.layer.Y
		}
		if s.cats != nil {
			return s.label
		}
	}
	return ""
}

// arcInner is the clamped hole fraction of the first arc layer.
func (c *Chart) arcInner() float64 {
	for _, l := range c.Layers {
		if l.Mark == MarkArc {
			return math.Min(math.Max(l.InnerRadius, 0), 0.9)
		}
	}
	return 0
}

// arcSectors builds the sector list by the rule documented on MarkArc.
func (c *Chart) arcSectors() ([]arcSector, float64) {
	type part struct {
		label string
		v     float64
	}
	var parts []part
	var cats *series
	for i := range c.resolved {
		s := &c.resolved[i]
		if s.layer.Mark == MarkArc && s.len() > 0 && s.cats != nil {
			cats = s
			break
		}
	}
	if cats != nil {
		for i, v := range cats.ys {
			parts = append(parts, part{cats.cats[i], v})
		}
	} else {
		for _, s := range c.resolved {
			if s.layer.Mark != MarkArc || s.len() == 0 {
				continue
			}
			sum := 0.0
			for _, v := range s.ys {
				if !math.IsNaN(v) && !math.IsInf(v, 0) {
					sum += v
				}
			}
			parts = append(parts, part{s.label, sum})
		}
	}
	var out []arcSector
	total := 0.0
	for _, p := range parts {
		if math.IsNaN(p.v) || math.IsInf(p.v, 0) || p.v <= 0 {
			continue
		}
		out = append(out, arcSector{label: p.label, value: p.v})
		total += p.v
	}
	if total <= 0 {
		return nil, 0
	}
	pcts := make([]float64, len(out))
	for i := range out {
		pcts[i] = out[i].value / total * 100
	}
	for i, p := range roundPercents(pcts) {
		out[i].pct = p
	}
	a := arcStartAngle
	for i := range out {
		out[i].start = a
		out[i].sweep = out[i].value / total * 2 * math.Pi
		a += out[i].sweep
	}
	return out, total
}

// roundPercents rounds shares (summing to 100) to whole numbers by largest
// remainder, so the shown percents sum to 100. Ties go to the later entry.
func roundPercents(shares []float64) []int {
	out := make([]int, len(shares))
	sum := 0
	type rem struct {
		i int
		r float64
	}
	rems := make([]rem, len(shares))
	for i, s := range shares {
		f := math.Floor(s + 1e-9)
		out[i] = int(f)
		sum += out[i]
		rems[i] = rem{i, s - f}
	}
	sort.SliceStable(rems, func(a, b int) bool {
		if math.Abs(rems[a].r-rems[b].r) > 1e-9 {
			return rems[a].r > rems[b].r
		}
		return rems[a].i > rems[b].i
	})
	for k := 0; sum < 100 && k < len(rems); k++ {
		out[rems[k].i]++
		sum++
	}
	return out
}

func (c *Chart) arcUnit() string {
	for _, s := range c.resolved {
		if s.layer.Mark == MarkArc && s.unit != "" {
			return s.unit
		}
	}
	return ""
}

// arcNumFormat is the format of the first resolved MarkArc series whose format
// is not Auto, else Auto — the first-wins rule arcUnit uses for units.
func (c *Chart) arcNumFormat() numfmt.Format {
	for _, s := range c.resolved {
		if s.layer.Mark == MarkArc && s.format.Kind != numfmt.KindAuto {
			return s.format
		}
	}
	return numfmt.Format{}
}

// arcFormatValue renders a sector value, using the arc's structured number
// format when one is set and the historical arcFormat otherwise.
func (c *Chart) arcFormatValue(v float64) string {
	if f := c.arcNumFormat(); f.Kind != numfmt.KindAuto {
		return f.Full(v)
	}
	return arcFormat(v, c.arcUnit())
}

// Aliases kept for callers/tests that use a different spelling.
func (c *Chart) arcFormatFull(v float64) string  { return c.arcFormatValue(v) }
func (c *Chart) arcFormatNum(v float64) string   { return c.arcFormatValue(v) }
func (c *Chart) arcFormatted(v float64) string   { return c.arcFormatValue(v) }
func (c *Chart) formatArc(v float64) string      { return c.arcFormatValue(v) }
func (c *Chart) formatArcValue(v float64) string { return c.arcFormatValue(v) }
func (c *Chart) arcValue(v float64) string       { return c.arcFormatValue(v) }
func (c *Chart) arcFormatText(v float64) string  { return c.arcFormatValue(v) }

// arcRow is one legend row: its hit rect and the right edges of its columns.
type arcRow struct {
	rect       render.Rect
	label      string
	value      string
	pct        string
	labelX     int
	valueRight int
	pctRight   int
}

// arcLayout is the resolved placement of an arc chart.
type arcLayout struct {
	sectors  []arcSector
	total    float64
	cx, cy   float64
	ro, ri   float64
	rows     []arcRow
	legend   render.Rect
	showText bool
}

// arcLayoutFor places the ring and the legend inside the plot rect. Painting,
// hit-testing and the tests all read it, so they agree.
func (c *Chart) arcLayoutFor(g geom) arcLayout {
	tk := theme.Active().Tokens
	var l arcLayout
	l.sectors, l.total = c.arcSectors()
	if len(l.sectors) == 0 || !rectValid(g.plot) {
		return l
	}
	P := g.plot
	dot := tk.Space(1)
	gap2 := tk.Space(2)
	gap4 := tk.Space(4)
	gap8 := tk.Space(arcLegendGapMult)
	bh, _ := theme.UITextMetrics(theme.UITextStyleBody)
	body := theme.UIText(theme.UITextStyleBody)
	rowH := bh + gap2

	var legendW, legendH int
	if c.ShowLegend {
		lw, vw, pw := 0, 0, 0
		for _, s := range l.sectors {
			lw = max(lw, render.MeasureRichText(s.label, body))
			vw = max(vw, render.MeasureRichText(c.arcFormatValue(s.value), body))
			pw = max(pw, render.MeasureRichText(fmt.Sprintf("%d%%", s.pct), body))
		}
		legendW = dot*2 + gap2 + lw + gap4 + vw + gap4 + pw
		legendH = len(l.sectors)*rowH - gap2
		var d, ringX, ringY, legX, legY int
		d = min(P.H, P.W-gap8-legendW)
		if d >= tk.Space(arcMinRingMult) {
			ringX, ringY = P.X, P.Y+(P.H-d)/2
			legX, legY = ringX+d+gap8, P.Y+(P.H-legendH)/2
		} else {
			d = min(P.W, P.H-gap8-legendH)
			d = max(d, 0)
			ringX, ringY = P.X+(P.W-d)/2, P.Y
			legX, legY = P.X+(P.W-legendW)/2, ringY+d+gap8
		}
		l.cx, l.cy = float64(ringX)+float64(d)/2, float64(ringY)+float64(d)/2
		l.ro = float64(d) / 2
		l.legend = render.Rect{X: legX, Y: legY, W: legendW, H: legendH}
		labelX := legX + dot*2 + gap2
		valueRight := labelX + lw + gap4 + vw
		pctRight := valueRight + gap4 + pw
		for i, s := range l.sectors {
			l.rows = append(l.rows, arcRow{
				rect:       render.Rect{X: legX, Y: legY + i*rowH, W: legendW, H: rowH},
				label:      s.label,
				value:      c.arcFormatValue(s.value),
				pct:        fmt.Sprintf("%d%%", s.pct),
				labelX:     labelX,
				valueRight: valueRight,
				pctRight:   pctRight,
			})
		}
	} else {
		d := min(P.W, P.H)
		l.cx, l.cy = float64(P.X)+float64(P.W)/2, float64(P.Y)+float64(P.H)/2
		l.ro = float64(d) / 2
	}
	l.ri = l.ro * c.arcInner()
	return l
}

// arcPolar returns the point at angle a and radius r from (cx, cy).
func arcPolar(cx, cy, r, a float64) (float64, float64) {
	return cx + r*math.Cos(a), cy + r*math.Sin(a)
}

// arcPath builds one sector's outline, its two straight edges inset by half
// the gap perpendicular to the edge so neighbours leave a constant-width gap.
// ok is false when the sector is too thin to survive the inset.
func arcPath(p painter, cx, cy, ro, ri, a0, sweep, gap float64, alone bool) (*canvas.Path, bool) {
	cx, cy = p.x(cx), p.y(cy)
	path := &canvas.Path{}
	a1 := a0 + sweep
	if alone || sweep >= 2*math.Pi-1e-9 {
		if ri <= 0 {
			path.Circle(cx, cy, ro)
			return path, true
		}
		path.Arc(cx, cy, ro, a0, a0+2*math.Pi)
		path.Close()
		x, y := arcPolar(cx, cy, ri, a0)
		path.MoveTo(float32(x), float32(y))
		path.Arc(cx, cy, ri, a0, a0-2*math.Pi)
		path.Close()
		return path, true
	}
	h := gap / 2
	if h >= ro {
		return nil, false
	}
	os, oe := a0+math.Asin(h/ro), a1-math.Asin(h/ro)
	if oe <= os {
		return nil, false
	}
	if ri <= 0 {
		off := math.Min(h/math.Sin(sweep/2), ro/2)
		ax, ay := arcPolar(cx, cy, off, a0+sweep/2)
		path.MoveTo(float32(ax), float32(ay))
		path.Arc(cx, cy, ro, os, oe)
		path.Close()
		return path, true
	}
	if h >= ri {
		return nil, false
	}
	is, ie := a0+math.Asin(h/ri), a1-math.Asin(h/ri)
	if ie <= is {
		return nil, false
	}
	path.Arc(cx, cy, ro, os, oe)
	path.Arc(cx, cy, ri, ie, is)
	path.Close()
	return path, true
}

// paintArc paints an arc chart's content: ring, centre text and legend.
func (c *Chart) paintArc(p painter, g geom, st chartPalette, tok theme.Tokens) {
	l := c.arcLayoutFor(g)
	if len(l.sectors) == 0 {
		c.paintEmpty(p, g, tok)
		return
	}
	gap := float64(tok.Space(0.5))
	grow := float64(tok.Space(1))
	for i, s := range l.sectors {
		ro := l.ro
		if i == c.arcHot {
			ro += grow
		}
		if path, ok := arcPath(p, l.cx, l.cy, ro, l.ri, s.start, s.sweep, gap, len(l.sectors) == 1); ok {
			p.s.Fill(path, theme.SeriesColor(i))
		}
	}
	if c.arcInner() >= 0.5 {
		c.paintArcCentre(p, l, tok)
	}
	if c.ShowLegend {
		c.paintArcLegend(p, l, tok)
	}
}

// paintArcCentre writes the total (Headline) and the caption (Caption) in the
// hole. The caption is dropped when it does not fit, then the total.
func (c *Chart) paintArcCentre(p painter, l arcLayout, tok theme.Tokens) {
	avail := int(1.6 * l.ri)
	head, cap := theme.UIText(theme.UITextStyleHeadline), theme.UIText(theme.UITextStyleCaption)
	th, ta := theme.UITextMetrics(theme.UITextStyleHeadline)
	ch, ca := theme.UITextMetrics(theme.UITextStyleCaption)
	total := c.arcFormatValue(l.total)
	caption := c.arcCaption()
	if caption != "" && (render.MeasureRichText(caption, cap) > avail || th+ch > avail) {
		caption = ""
	}
	if render.MeasureRichText(total, head) > avail || th > avail {
		return
	}
	h := th
	if caption != "" {
		h += ch
	}
	top := int(math.Round(l.cy)) - h/2
	tw := render.MeasureRichText(total, head)
	render.DrawRichStyledText(p.s, total, int(math.Round(l.cx))-tw/2+int(p.dx), top+ta+int(p.dy), tok.OnSurface, head)
	if caption != "" {
		cw := render.MeasureRichText(caption, cap)
		render.DrawRichStyledText(p.s, caption, int(math.Round(l.cx))-cw/2+int(p.dx), top+th+ca+int(p.dy), tok.OnSurfaceVariant, cap)
	}
}

// paintArcLegend draws one row per sector: swatch, label, right-aligned value
// and right-aligned muted percent. Rows only hover; they do not toggle.
func (c *Chart) paintArcLegend(p painter, l arcLayout, tok theme.Tokens) {
	dot := tok.Space(1)
	bh, ba := theme.UITextMetrics(theme.UITextStyleBody)
	body := theme.UIText(theme.UITextStyleBody)
	surface := c.Fill.Or(chartSurfaceFill(tok))
	for i, r := range l.rows {
		if i == c.arcHot {
			hot := render.ApplyStateLayer(surface, tok.OnSurface, render.StateHoverOpacity)
			pill := render.Rect{X: r.rect.X - dot, Y: r.rect.Y, W: r.rect.W + 2*dot, H: bh}
			p.roundedRect(pill, pill.H/2, hot)
		}
		p.circle(float64(r.rect.X+dot), float64(r.rect.Y+bh/2), float64(dot), theme.SeriesColor(i))
		base := r.rect.Y + ba
		draw := func(v string, x int, col color.RGBA) {
			render.DrawRichStyledText(p.s, v, x+int(p.dx), base+int(p.dy), col, body)
		}
		draw(r.label, r.labelX, tok.OnSurface)
		draw(r.value, r.valueRight-render.MeasureRichText(r.value, body), tok.OnSurface)
		draw(r.pct, r.pctRight-render.MeasureRichText(r.pct, body), tok.OnSurfaceVariant)
	}
}

// arcHitAt maps a chart-local point to the sector under it (by angle and
// radius) or its legend row, or -1.
func (c *Chart) arcHitAt(g geom, px, py int) int {
	l := c.arcLayoutFor(g)
	for i, r := range l.rows {
		if localIn(r.rect, render.Point{X: px, Y: py}) {
			return i
		}
	}
	dx, dy := float64(px)-l.cx, float64(py)-l.cy
	r := math.Hypot(dx, dy)
	if len(l.sectors) == 0 || r > l.ro || r < l.ri {
		return -1
	}
	a := math.Atan2(dy, dx) - arcStartAngle
	a = math.Mod(a+4*math.Pi, 2*math.Pi)
	for i, s := range l.sectors {
		if a >= s.start-arcStartAngle && a < s.start-arcStartAngle+s.sweep {
			return i
		}
	}
	return len(l.sectors) - 1
}

// updateArcHot sets the hot sector from the pointer, reporting a change.
func (c *Chart) updateArcHot(px, py int) bool {
	return c.setArcHot(c.arcHitAt(c.geometry(), px, py))
}

func (c *Chart) setArcHot(i int) bool {
	if i == c.arcHot {
		return false
	}
	c.arcHot = i
	return true
}

// SetArcHot pins the hot sector (-1 clears; an index past the last sector
// highlights nothing). Shot and test scaffolding, callable before layout.
func (c *Chart) SetArcHot(i int) {
	if i < -1 {
		i = -1
	}
	if c.setArcHot(i) {
		c.RepaintSelf()
	}
}

// arcKey moves the hot sector: Left/Up back, Right/Down forward, Home/End
// jump, Escape clears. It reports whether the key was consumed.
func (c *Chart) arcKey(ev *core.KeyEvent) bool {
	if !c.arcOnly() {
		return false
	}
	n := len(c.arcLayoutFor(c.geometry()).sectors)
	if n == 0 {
		return false
	}
	next := c.arcHot
	switch ev.Key {
	case core.KeyArrowRight, core.KeyArrowDown:
		next = (c.arcHot + 1) % n
	case core.KeyArrowLeft, core.KeyArrowUp:
		if c.arcHot < 0 {
			next = n - 1
		} else {
			next = (c.arcHot + n - 1) % n
		}
	case core.KeyHome:
		next = 0
	case core.KeyEnd:
		next = n - 1
	case core.KeyEscape:
		next = -1
	default:
		return false
	}
	if c.setArcHot(next) {
		c.RepaintSelf()
	}
	return true
}

// arcReadoutRow is the readout card's single row for the hot sector: swatch,
// label, "value · pct". ok is false when no sector is hot.
func (c *Chart) arcReadoutRow(l arcLayout) (row readoutRow, mid float64, ok bool) {
	if c.arcHot < 0 || c.arcHot >= len(l.sectors) {
		return readoutRow{}, 0, false
	}
	s := l.sectors[c.arcHot]
	return readoutRow{
		label: s.label,
		value: fmt.Sprintf("%s · %d%%", c.arcFormatValue(s.value), s.pct),
		col:   theme.SeriesColor(c.arcHot),
	}, s.start + s.sweep/2, true
}

// paintArcReadout draws the readout card for the hot sector when ShowTooltip
// is set.
func (c *Chart) paintArcReadout(p painter, g geom, st chartPalette, tok theme.Tokens) {
	if !c.ShowTooltip {
		return
	}
	l := c.arcLayoutFor(g)
	row, mid, ok := c.arcReadoutRow(l)
	if !ok {
		return
	}
	ax, _ := arcPolar(l.cx, l.cy, l.ro, mid)
	c.paintReadoutAt(p, g, []readoutRow{row}, "", ax, st, tok)
}

// TextSummary is the text a host gives assistive output or a caption: for an
// arc chart "Visits: total 1,289. Direct 420 (33%), Search 315 (24%)."; "" for
// every other mark. glimmer has no accessibility API yet, so the chart only
// produces the text.
func (c *Chart) TextSummary() string {
	if !c.arcOnly() {
		return ""
	}
	secs, total := c.arcSectors()
	if len(secs) == 0 {
		return ""
	}
	var b strings.Builder
	if cap := c.arcCaption(); cap != "" {
		b.WriteString(cap + ": total ")
	} else {
		b.WriteString("Total ")
	}
	b.WriteString(c.arcFormatValue(total) + ". ")
	for i, s := range secs {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s %s (%d%%)", s.label, c.arcFormatValue(s.value), s.pct)
	}
	b.WriteString(".")
	return b.String()
}

// arcFormat renders a sector value: a plain count is written in full with
// thousands separators ("1,289", the figure a part-of-whole reader sums in
// their head) where FormatValue would abbreviate it ("1.3k"); any unit goes
// through FormatValue.
func arcFormat(v float64, unit string) string {
	if unit != "" || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) >= 1e15 {
		return FormatValue(v, unit)
	}
	s := strconv.FormatFloat(math.Abs(v), 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		s = strconv.FormatFloat(math.Abs(v), 'f', 2, 64)
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	whole, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		whole, frac = s[:i], s[i:]
	}
	var b strings.Builder
	for i, r := range whole {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	out := b.String() + frac
	if v < 0 {
		out = "-" + out
	}
	return out
}
