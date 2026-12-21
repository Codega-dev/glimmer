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
	// slot is the palette slot the sector paints in: its position among the
	// drawn sectors, or among all the parts under ArcOptions.KeepParts.
	slot int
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

// arcOpts is the ArcOptions of the first arc layer.
func (c *Chart) arcOpts() ArcOptions {
	for _, l := range c.Layers {
		if l.Mark == MarkArc {
			return l.Arc
		}
	}
	return ArcOptions{}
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

// arcPart is one value of an arc chart before any is left out.
type arcPart struct {
	label string
	v     float64
}

// arcParts lists the parts in the order they were given: one per row of the
// layer's category column, else one per series.
func (c *Chart) arcParts() []arcPart {
	var parts []arcPart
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
			parts = append(parts, arcPart{cats.cats[i], v})
		}
		return parts
	}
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
		parts = append(parts, arcPart{s.label, sum})
	}
	return parts
}

// arcItem is one entry of an arc chart's legend: a part, drawn as a sector or
// not.
type arcItem struct {
	label  string
	value  float64
	pct    int
	slot   int
	sector int // index into the sectors, or -1 when the part draws none
}

// arcModel is what an arc chart shows: the sectors drawn, the legend's items
// and the total of the parts that count.
type arcModel struct {
	sectors []arcSector
	items   []arcItem
	total   float64
}

// arcBuild builds the model by the rule documented on MarkArc and ArcOptions.
//
// **Ensures:** every sector's value is positive and finite, sectors run
// clockwise from 12 o'clock and their sweeps sum to a full turn; the percents
// are shares of the whole total. Without KeepParts the items are the sectors.
func (c *Chart) arcBuild() arcModel {
	opt := c.arcOpts()
	parts := c.arcParts()
	var m arcModel
	valid := func(p arcPart) bool { return !math.IsNaN(p.v) && !math.IsInf(p.v, 0) && p.v > 0 }
	for _, p := range parts {
		if valid(p) {
			m.total += p.v
		}
	}
	if m.total <= 0 {
		if opt.KeepParts {
			for i, p := range parts {
				m.items = append(m.items, arcItem{label: p.label, value: finiteOrZero(p.v), slot: i, sector: -1})
			}
		}
		return m
	}
	// Percents are shares of the whole, rounded over the parts that count.
	var counted []int
	var shares []float64
	for i, p := range parts {
		if valid(p) {
			counted = append(counted, i)
			shares = append(shares, p.v/m.total*100)
		}
	}
	pcts := make([]int, len(shares))
	if opt.RoundEach {
		for i, sh := range shares {
			pcts[i] = int(math.Round(sh))
		}
	} else {
		pcts = roundPercents(shares)
	}
	pctOf := map[int]int{}
	for k, i := range counted {
		pctOf[i] = pcts[k]
	}
	drawn := 0.0
	for i, p := range parts {
		sec := -1
		if valid(p) && !(opt.MinShare > 0 && p.v/m.total*100 < opt.MinShare*100) {
			slot := len(m.sectors)
			if opt.KeepParts {
				slot = i
			}
			sec = len(m.sectors)
			m.sectors = append(m.sectors, arcSector{label: p.label, value: p.v, pct: pctOf[i], slot: slot})
			drawn += p.v
		}
		if opt.KeepParts {
			slot := i
			m.items = append(m.items, arcItem{label: p.label, value: finiteOrZero(p.v), pct: pctOf[i], slot: slot, sector: sec})
		}
	}
	a := arcStartAngle
	for i := range m.sectors {
		m.sectors[i].start = a
		m.sectors[i].sweep = m.sectors[i].value / drawn * 2 * math.Pi
		a += m.sectors[i].sweep
	}
	if !opt.KeepParts {
		for i, s := range m.sectors {
			m.items = append(m.items, arcItem{label: s.label, value: s.value, pct: s.pct, slot: s.slot, sector: i})
		}
	}
	return m
}

func finiteOrZero(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

// arcSectors builds the sector list by the rule documented on MarkArc.
func (c *Chart) arcSectors() ([]arcSector, float64) {
	m := c.arcBuild()
	return m.sectors, m.total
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

// arcCols is the text and widths of an arc legend's columns.
type arcCols struct {
	showVal, showPct bool
	vals, pcts       []string
	lw, vw, pw       int
}

// arcLegendCols formats the value and percent columns of a legend and measures
// the three columns in the body face.
func (c *Chart) arcLegendCols(items []arcItem) arcCols {
	opt := c.arcOpts()
	body := theme.UIText(theme.UITextStyleBody)
	cols := arcCols{
		showVal: opt.Legend != ArcLegendNames,
		showPct: opt.Legend == ArcLegendValuePercent,
		vals:    make([]string, len(items)),
		pcts:    make([]string, len(items)),
	}
	for i, it := range items {
		cols.lw = max(cols.lw, render.MeasureRichText(it.label, body))
		if cols.showVal {
			cols.vals[i] = c.arcFormatValue(it.value)
			cols.vw = max(cols.vw, render.MeasureRichText(cols.vals[i], body))
		}
		if cols.showPct {
			cols.pcts[i] = fmt.Sprintf("%d%%", it.pct)
			cols.pw = max(cols.pw, render.MeasureRichText(cols.pcts[i], body))
		}
	}
	return cols
}

// arcRingMult is the Space multiple of the natural diameter of an arc chart's
// ring when HeightForWidth is asked for the height that shows it whole.
const arcRingMult = 80

// HeightForWidth is the height at which the chart shows everything it has at
// width w.
//
// For an arc chart that is the height of a whole ring at its natural diameter
// (or the width, when that is less) and, when the legend cannot sit beside the
// ring at w or is placed above or below it, the legend's rows as well. Any
// other chart reports its preferred height.
func (c *Chart) HeightForWidth(w int) int {
	tk := theme.Active().Tokens
	if !c.arcOnly() {
		if h := c.Hints.Preferred.H; h > 0 {
			return h
		}
		return chartNaturalHeight
	}
	inset := spaceOr(tk, c.PlotInsetMult, 3)
	top := inset
	if c.Title != "" {
		top += render.UITextHeight + spaceOr(tk, c.AxisGapMult, 2)
	}
	ring := min(w-2*inset, tk.Space(arcRingMult))
	h := top + ring + inset
	m := c.arcBuild()
	if !c.ShowLegend || len(m.items) == 0 {
		return h
	}
	opt := c.arcOpts()
	dot, gap2, gap4, gap8 := tk.Space(1), tk.Space(2), tk.Space(4), tk.Space(arcLegendGapMult)
	bh, _ := theme.UITextMetrics(theme.UITextStyleBody)
	legendH := len(m.items)*(bh+gap2) - gap2
	cols := c.arcLegendCols(m.items)
	legendW := dot*2 + gap2 + cols.lw
	if cols.showVal {
		legendW += gap4 + cols.vw
	}
	if cols.showPct {
		legendW += gap4 + cols.pw
	}
	switch opt.Side {
	case LegendCenter:
		return max(h, top+legendH+2*gap2+inset)
	case LegendTop, LegendBottom:
		return h + gap8 + legendH
	}
	if min(ring, w-2*inset-gap8-legendW) >= tk.Space(arcMinRingMult) {
		return max(h, top+legendH+inset)
	}
	return h + gap8 + legendH
}

// arcRow is one legend row: its hit rect and the right edges of its columns.
type arcRow struct {
	rect  render.Rect
	label string
	// value and pct are "" for a column the legend does not show.
	value      string
	pct        string
	labelX     int
	valueRight int
	pctRight   int
	// slot is the row's palette slot and sector the sector it stands for, -1
	// when its part draws none.
	slot, sector int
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
	// panel says the legend sits over the ring and wants a ground of its own.
	panel bool
	// parts is true when the chart has parts to show even with no sector.
	parts bool
}

// arcLayoutFor places the ring and the legend inside the plot rect. Painting,
// hit-testing and the tests all read it, so they agree.
func (c *Chart) arcLayoutFor(g geom) arcLayout {
	tk := theme.Active().Tokens
	var l arcLayout
	m := c.arcBuild()
	l.sectors, l.total = m.sectors, m.total
	l.parts = len(m.items) > 0
	opt := c.arcOpts()
	if (len(l.sectors) == 0 && !l.parts && !opt.Outline) || !rectValid(g.plot) {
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

	if c.ShowLegend && len(m.items) > 0 {
		cols := c.arcLegendCols(m.items)
		showVal, showPct := cols.showVal, cols.showPct
		labels := make([]string, len(m.items))
		for i, it := range m.items {
			labels[i] = it.label
		}
		vals, pcts := cols.vals, cols.pcts
		lw, vw, pw := cols.lw, cols.vw, cols.pw
		// measure is the legend's width for a label column of width lw.
		measure := func(lw int) int {
			w := dot*2 + gap2 + lw
			if showVal {
				w += gap4 + vw
			}
			if showPct {
				w += gap4 + pw
			}
			return w
		}
		legendW := measure(lw)
		legendH := len(m.items)*rowH - gap2
		var d, ringX, ringY, legX, legY int
		side := opt.Side
		stacked := func(legendFirst bool) {
			// A legend wider than the room is cut to fit, so no row runs past
			// the chart's edge.
			if legendW > P.W {
				lw = max(lw-(legendW-P.W), render.MeasureRichText("…", body))
				for i := range labels {
					labels[i] = render.FitRichTextWithEllipsis(m.items[i].label, lw, body)
				}
				legendW = measure(lw)
			}
			d = max(min(P.W, P.H-gap8-legendH), 0)
			ringX = P.X + (P.W-d)/2
			legX = P.X + (P.W-legendW)/2
			if legendFirst {
				legY = P.Y
				ringY = legY + legendH + gap8
			} else {
				ringY = P.Y
				legY = ringY + d + gap8
			}
		}
		switch side {
		case LegendCenter:
			d = min(P.W, P.H)
			ringX, ringY = P.X+(P.W-d)/2, P.Y+(P.H-d)/2
			if legendW > d {
				lw = max(lw-(legendW-d), render.MeasureRichText("…", body))
				for i := range labels {
					labels[i] = render.FitRichTextWithEllipsis(m.items[i].label, lw, body)
				}
				legendW = measure(lw)
			}
			legX, legY = ringX+(d-legendW)/2, ringY+(d-legendH)/2
			l.panel = true
		case LegendTop:
			stacked(true)
		case LegendBottom:
			stacked(false)
		default:
			// The legend may take no more than the room that leaves the ring half
			// the width (or its whole height), cutting long names to fit; a
			// legend that would still leave less than a ring goes below.
			if room := P.W - gap8 - min(P.H, P.W/2); legendW > room {
				if cut := lw - (legendW - room); cut >= render.MeasureRichText("…", body)*3 {
					lw = cut
					for i := range labels {
						labels[i] = render.FitRichTextWithEllipsis(m.items[i].label, lw, body)
					}
					legendW = measure(lw)
				}
			}
			d = min(P.H, P.W-gap8-legendW)
			if d >= tk.Space(arcMinRingMult) {
				ringY = P.Y + (P.H-d)/2
				if side == LegendLeft {
					legX = P.X
					ringX = legX + legendW + gap8
				} else {
					ringX = P.X
					legX = ringX + d + gap8
				}
				legY = P.Y + (P.H-legendH)/2
			} else {
				stacked(false)
			}
		}
		l.cx, l.cy = float64(ringX)+float64(d)/2, float64(ringY)+float64(d)/2
		l.ro = float64(d) / 2
		l.legend = render.Rect{X: legX, Y: legY, W: legendW, H: legendH}
		labelX := legX + dot*2 + gap2
		valueRight := labelX + lw
		if showVal {
			valueRight += gap4 + vw
		}
		pctRight := valueRight
		if showPct {
			pctRight += gap4 + pw
		}
		for i, it := range m.items {
			row := arcRow{
				rect:       render.Rect{X: legX, Y: legY + i*rowH, W: legendW, H: rowH},
				label:      labels[i],
				value:      vals[i],
				pct:        pcts[i],
				labelX:     labelX,
				valueRight: valueRight,
				pctRight:   pctRight,
				slot:       it.slot,
				sector:     it.sector,
			}
			l.rows = append(l.rows, row)
		}
	} else {
		d := min(P.W, P.H)
		l.cx, l.cy = float64(P.X)+float64(P.W)/2, float64(P.Y)+float64(P.H)/2
		l.ro = float64(d) / 2
	}
	l.ri = l.ro * c.arcInner()
	return l
}

// arcFill is the colour of palette slot slot: the Strong tone for the first
// cycle of the palette and a deeper shade of it (arcDeep) for the second, so
// that the eleventh part is not the first again. A third cycle repeats the
// first; a chart with that many parts asks for ArcOptions.NameRepeats.
func arcFill(slot int) color.RGBA {
	tone := theme.Active().CategoricalTone(slot)
	if slot >= theme.CategoricalCount && slot < 2*theme.CategoricalCount {
		return arcDeep(tone.Strong, theme.Active().Tokens.Surface)
	}
	return tone.Strong
}

// arcDeepShade is how far the second cycle's tones lie toward black.
const arcDeepShade = 0.35

// arcDeep is the second cycle's shade of a Strong tone: the same hue taken
// toward black, less far on a dark page, where the shade must still hold a
// mark's contrast. The palette's Soft tones are fills for text, too close to the
// page and to one another to tell ten sectors or legend dots apart.
//
// **Ensures:** the shade holds render.MarkContrastMin against page whenever
// strong does.
func arcDeep(strong, page color.RGBA) color.RGBA {
	for t := arcDeepShade; t > 0; t -= 0.01 {
		if c := render.Darken(strong, t); render.ContrastRatio(c, page) >= render.MarkContrastMin {
			return c
		}
	}
	return strong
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

// paintArc paints an arc chart's content: ring, sector labels, centre text and
// legend.
func (c *Chart) paintArc(p painter, g geom, st chartPalette, tok theme.Tokens) {
	l := c.arcLayoutFor(g)
	opt := c.arcOpts()
	if len(l.sectors) == 0 && !l.parts && !opt.Outline {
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
		if opt.Highlight != "" && s.label == opt.Highlight {
			// A highlighted sector stands out by a twentieth of the radius, which
			// reads at any size where a fixed step vanishes on a large ring.
			ro += math.Max(grow, l.ro*0.05)
		}
		if path, ok := arcPath(p, l.cx, l.cy, ro, l.ri, s.start, s.sweep, gap, len(l.sectors) == 1); ok {
			p.s.Fill(path, arcFill(s.slot))
		}
	}
	if opt.Outline && l.ro > 0 {
		p.ring(l.cx, l.cy, l.ro+gap/2, gap, tok.Outline)
	}
	if opt.SectorLabels {
		c.paintArcLabels(p, l, tok)
	}
	if c.arcInner() >= 0.5 && len(l.sectors) > 0 && !opt.HideTotal {
		c.paintArcCentre(p, l, tok)
	}
	if c.ShowLegend {
		c.paintArcLegend(p, l, tok)
	}
}

// arcLabel is one sector's share written on it.
type arcLabel struct {
	text   string
	rect   render.Rect
	sector int
}

// arcLabelsFor places each sector's percent at LabelAt of the outer radius
// along the sector's middle, and drops any label whose box would meet a
// label already placed. Sectors are tried widest first, so the one that
// loses its label is the one least able to carry it.
//
// **Ensures:** no two returned rects intersect; the result is in sector order.
func (c *Chart) arcLabelsFor(l arcLayout, tk theme.Tokens) []arcLabel {
	at := c.arcOpts().LabelAt
	if at <= 0 {
		at = 0.75
	}
	body := theme.UIText(theme.UITextStyleBody)
	bh, _ := theme.UITextMetrics(theme.UITextStyleBody)
	pad := tk.Space(0.5)
	order := make([]int, len(l.sectors))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return l.sectors[order[a]].sweep > l.sectors[order[b]].sweep })
	placed := make([]*arcLabel, len(l.sectors))
	var kept []render.Rect
	for _, i := range order {
		s := l.sectors[i]
		text := fmt.Sprintf("%d%%", s.pct)
		tw := render.MeasureRichText(text, body)
		fits := func(w int) bool { return s.sweep >= math.Pi || 2*l.ro*at*math.Sin(s.sweep/2) >= float64(w) }
		// A part whose colour repeats an earlier one is told apart by its name, when
		// the name fits the sector.
		if c.arcOpts().NameRepeats && s.slot >= 2*theme.CategoricalCount {
			if named := s.label + " " + text; fits(render.MeasureRichText(named, body)) {
				text, tw = named, render.MeasureRichText(named, body)
			}
		}
		// A sector too narrow at the label's radius for its text carries none.
		if !fits(tw) {
			continue
		}
		x, y := arcPolar(l.cx, l.cy, l.ro*at, s.start+s.sweep/2)
		r := render.Rect{X: int(math.Round(x)) - tw/2, Y: int(math.Round(y)) - bh/2, W: tw, H: bh}
		grown := render.Rect{X: r.X - pad, Y: r.Y - pad, W: r.W + 2*pad, H: r.H + 2*pad}
		clash := false
		for _, k := range kept {
			if grown.Overlaps(k) {
				clash = true
				break
			}
		}
		if clash {
			continue
		}
		kept = append(kept, r)
		placed[i] = &arcLabel{text: text, rect: r, sector: i}
	}
	var out []arcLabel
	for _, pl := range placed {
		if pl != nil {
			out = append(out, *pl)
		}
	}
	return out
}

// paintArcLabels writes the percents on the sectors, in the ink that reads on
// each sector's colour.
func (c *Chart) paintArcLabels(p painter, l arcLayout, tok theme.Tokens) {
	body := theme.UIText(theme.UITextStyleBody)
	_, ba := theme.UITextMetrics(theme.UITextStyleBody)
	for _, lb := range c.arcLabelsFor(l, tok) {
		fill := arcFill(l.sectors[lb.sector].slot)
		ink := render.BestInk(fill, tok.Surface, tok.OnSurface)
		render.DrawRichStyledText(p.s, lb.text, lb.rect.X+int(p.dx), lb.rect.Y+ba+int(p.dy), ink, body)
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

// paintArcLegend draws one row per item: swatch, label, and the right-aligned
// value and muted percent the legend shows.
func (c *Chart) paintArcLegend(p painter, l arcLayout, tok theme.Tokens) {
	dot := tok.Space(1)
	bh, ba := theme.UITextMetrics(theme.UITextStyleBody)
	body := theme.UIText(theme.UITextStyleBody)
	surface := c.Fill.Or(chartSurfaceFill(tok))
	if l.panel && len(l.rows) > 0 {
		pad := tok.Space(2)
		r := render.Rect{X: l.legend.X - pad, Y: l.legend.Y - pad, W: l.legend.W + 2*pad, H: l.legend.H + 2*pad}
		p.roundedRect(r, tok.Space(1), render.WithAlpha(surface, 0xe0))
	}
	for _, r := range l.rows {
		if r.sector >= 0 && r.sector == c.arcHot {
			hot := render.ApplyStateLayer(surface, tok.OnSurface, render.StateHoverOpacity)
			pill := render.Rect{X: r.rect.X - dot, Y: r.rect.Y, W: r.rect.W + 2*dot, H: bh}
			p.roundedRect(pill, pill.H/2, hot)
		}
		p.circle(float64(r.rect.X+dot), float64(r.rect.Y+bh/2), float64(dot), arcFill(r.slot))
		base := r.rect.Y + ba
		draw := func(v string, x int, col color.RGBA) {
			render.DrawRichStyledText(p.s, v, x+int(p.dx), base+int(p.dy), col, body)
		}
		draw(r.label, r.labelX, tok.OnSurface)
		if r.value != "" {
			draw(r.value, r.valueRight-render.MeasureRichText(r.value, body), tok.OnSurface)
		}
		if r.pct != "" {
			draw(r.pct, r.pctRight-render.MeasureRichText(r.pct, body), tok.OnSurfaceVariant)
		}
	}
}

// arcHitAt maps a chart-local point to the sector under it (by angle and
// radius) or its legend row, or -1.
func (c *Chart) arcHitAt(g geom, px, py int) int {
	l := c.arcLayoutFor(g)
	for _, r := range l.rows {
		if localIn(r.rect, render.Point{X: px, Y: py}) {
			return r.sector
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
		col:   arcFill(s.slot),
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

// TextSummary is the text a host gives assistive output or a caption: for a
// general flow every node and every link by full name (see generalFlowSummary);
// for an arc chart "Visits: total 1,289. Direct 420 (33%), Search 315 (24%)."; "" for
// every other mark. glimmer has no accessibility API yet, so the chart only
// produces the text.
func (c *Chart) TextSummary() string {
	if !c.arcOnly() {
		return c.generalFlowSummary()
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
