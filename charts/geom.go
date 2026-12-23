package charts

import (
	"math"
	"time"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/numfmt"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// geom is the chart's resolved layout: where the plot sits, how data maps onto
// it, and which gradations the axes show. Every coordinate is local to the
// widget (origin 0,0), so the same geometry serves the cached layer and the
// live overlay.
type geom struct {
	plot   render.Rect
	legend render.Rect
	// titleAt and axis title anchors are text baselines.
	titleAt  render.Rect
	xTitleAt render.Rect
	yTitleAt render.Rect

	xs     scale
	ys     scale
	y2     scale
	hasY2  bool
	xUnit  string
	yUnit  string
	y2Unit string

	yFormat  numfmt.Format
	y2Format numfmt.Format

	xTicks  []tick
	yTicks  []tick
	y2Ticks []tick

	// context labels the visible time range as a whole ("Mon 4 Aug 2026"),
	// which lets the per-tick labels stay short.
	context string
}

// yFor returns the value scale for the given axis index.
func (g geom) yFor(axis int) scale {
	if axis == 1 && g.hasY2 {
		return g.y2
	}
	return g.ys
}

// geometry computes (and caches) the chart's layout for the current bounds and
// data. The cache matters because Draw runs every frame while the inputs
// change only on data, resize or zoom.
func (c *Chart) geometry() geom {
	if c.haveGeom {
		return c.lastGeom
	}
	c.lastGeom = c.computeGeometry()
	c.haveGeom = true
	return c.lastGeom
}

func (c *Chart) computeGeometry() geom {
	b := c.Bounds()
	tk := theme.Active().Tokens
	var g geom

	inset := spaceOr(tk, c.PlotInsetMult, 3)
	tickLen := spaceOr(tk, c.TickLenMult, 1)
	tickGap := spaceOr(tk, c.TickGapMult, 1)
	axisGap := spaceOr(tk, c.AxisGapMult, 2)
	legendGap := spaceOr(tk, c.LegendGapMult, 2)
	capH := render.UICapHeightSmall()
	lineH := render.UITextHeightSmall

	top := inset
	if c.Title != "" {
		g.titleAt = render.Rect{X: inset, Y: top + capH}
		top += render.UITextHeight + axisGap
	}

	// The legend claims a band under the title. It is measured before the
	// plot so the plot gets what is left rather than the other way round.
	// The key lists every togglable series, hidden or not: basing it on the
	// visible set would erase the toggles the moment everything is hidden,
	// leaving no way back.
	keyed := c.legendSeries()
	if c.ShowLegend && len(keyed) > 0 && !c.arcOnly() {
		rows := c.legendRows(keyed, b.W-2*inset)
		h := rows*lineH + (rows-1)*legendGap
		g.legend = render.Rect{X: inset, Y: top, W: b.W - 2*inset, H: h}
		top += h + legendGap
	}

	if c.arcOnly() {
		// No axes, grid or legend band: the plot is the whole content box
		// and the arc paint places its own legend.
		g.legend = render.Rect{}
		g.plot = render.Rect{X: inset, Y: top, W: b.W - 2*inset, H: b.H - inset - top}
		if g.plot.W < 1 || g.plot.H < 1 {
			g.plot.W, g.plot.H = 0, 0
		}
		return g
	}

	if c.Horizontal {
		return c.horizontalGeometry(g, top)
	}

	if c.YTitle != "" && c.ShowYAxis {
		g.yTitleAt = render.Rect{X: inset, Y: top + capH}
		top += lineH + tickGap + (capH+1)/2
	}

	visible := c.visibleSeries()
	bottom := b.H - inset
	if c.ShowXAxis {
		bottom -= tickLen + tickGap + lineH
		if c.XTitle != "" || g.context != "" {
			bottom -= lineH
		}
	}

	// Domains first, so tick labels can be generated and measured, and only
	// then is the left gutter known.
	xLo, xHi := c.xDomainFor(visible)
	yLo, yHi := c.yDomainFor(visible, 0)
	y2Lo, y2Hi, hasY2 := c.y2DomainFor(visible)
	g.hasY2 = hasY2
	// The unpadded data minimum, so a log axis can floor at the decade the
	// data actually starts in rather than opening on empty decades.
	yDataLo := c.smallestPositive(visible, 0)
	y2DataLo := c.smallestPositive(visible, 1)
	g.xUnit, g.yUnit, g.y2Unit = c.unitsFor(visible)
	g.yFormat, g.y2Format = c.formatsFor(visible)

	// A provisional plot height is enough to choose tick counts; the label
	// widths that follow only depend on the values, not the pixels.
	provH := bottom - top
	if provH < 1 {
		provH = 1
	}
	g.ys = c.buildValueScale(c.YScale, yLo, yHi, 0, 0, yDataLo)
	g.yTicks = c.valueTicks(g.ys, provH, g.yUnit)
	relabelTicks(g.yTicks, g.yFormat)
	leftGutter := inset
	if c.ShowYAxis {
		leftGutter = inset + maxTickLabelWidth(g.yTicks) + tickGap + tickLen
	}
	rightGutter := inset
	if hasY2 {
		g.y2 = c.buildValueScale(c.Y2Scale, y2Lo, y2Hi, 0, 0, y2DataLo)
		g.y2Ticks = c.valueTicks(g.y2, provH, g.y2Unit)
		relabelTicks(g.y2Ticks, g.y2Format)
		rightGutter = inset + maxTickLabelWidth(g.y2Ticks) + tickGap + tickLen
	}

	g.plot = render.Rect{
		X: leftGutter,
		Y: top,
		W: b.W - leftGutter - rightGutter,
		H: bottom - top,
	}
	if g.plot.W < 1 || g.plot.H < 1 {
		g.plot.W, g.plot.H = 0, 0
		return g
	}

	// Final scales, now that the plot's pixel extent is known. A value axis
	// runs bottom-to-top, which lives in the pixel range rather than in every
	// projection.
	g.xs = c.buildPositionScale(visible, xLo, xHi, float64(g.plot.X), float64(g.plot.X+g.plot.W))
	g.ys = c.buildValueScale(c.YScale, yLo, yHi, float64(g.plot.Y+g.plot.H), float64(g.plot.Y), yDataLo)
	g.yTicks = c.valueTicks(g.ys, g.plot.H, g.yUnit)
	relabelTicks(g.yTicks, g.yFormat)
	if hasY2 {
		g.y2 = c.buildValueScale(c.Y2Scale, y2Lo, y2Hi, float64(g.plot.Y+g.plot.H), float64(g.plot.Y), y2DataLo)
		g.y2Ticks = c.valueTicks(g.y2, g.plot.H, g.y2Unit)
		relabelTicks(g.y2Ticks, g.y2Format)
	}
	g.xTicks = c.positionTicks(g.xs, g.plot.W, g.xUnit)

	if g.xs.kind == ScaleTime {
		g.context = timeContextLabel(
			time.UnixMilli(int64(g.xs.lo)), time.UnixMilli(int64(g.xs.hi)), c.location())
	}
	if c.ShowXAxis {
		g.xTitleAt = render.Rect{X: g.plot.X, Y: b.H - inset}
	}
	return g
}

// location resolves the chart's time zone.
func (c *Chart) location() *time.Location {
	if c.Location != nil {
		return c.Location
	}
	return time.Local
}

// visibleSeries returns the series that will actually paint.
func (c *Chart) visibleSeries() []series {
	out := make([]series, 0, len(c.resolved))
	for _, s := range c.resolved {
		if !s.hidden && (s.len() > 0 || s.layer.Mark == MarkRule) {
			out = append(out, s)
		}
	}
	return out
}

// xDomainFor derives the position domain: the zoom override when set, else the
// data extent padded a little so marks do not sit on the plot edge.
func (c *Chart) xDomainFor(ss []series) (float64, float64) {
	if c.xDomain != nil {
		return c.xDomain[0], c.xDomain[1]
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, s := range ss {
		if s.layer.Mark == MarkRule {
			continue
		}
		a, b := finiteRange(s.xs)
		if math.IsNaN(a) {
			continue
		}
		lo, hi = math.Min(lo, a), math.Max(hi, b)
	}
	if math.IsInf(lo, 1) {
		// Nothing to fit. A time axis falls back to the query's range so an
		// empty result still shows the window that was asked for.
		if !c.Query.Range.Start.IsZero() && c.Query.Range.End.After(c.Query.Range.Start) {
			return float64(c.Query.Range.Start.UnixMilli()), float64(c.Query.Range.End.UnixMilli())
		}
		return 0, 1
	}
	// A position axis gets no padding on a time scale — the range asked for is
	// the range shown — but a numeric scatter reads better with breathing room.
	if c.effectiveXKind(ss) == ScaleTime {
		if hi <= lo {
			hi = lo + 1
		}
		// Bars on a time axis: widen the domain by half the end bars' slots so
		// the first and last bars sit inside the plot instead of being clipped.
		// Padding only ever widens; a chart without bars keeps the data extent.
		hasBar := false
		for _, s := range ss {
			if s.layer.Mark == MarkBar {
				hasBar = true
				break
			}
		}
		if hasBar {
			bLo, bHi := math.Inf(1), math.Inf(-1)
			for _, s := range ss {
				if s.layer.Mark != MarkBar {
					continue
				}
				a, b := finiteRange(s.xs)
				if math.IsNaN(a) {
					continue
				}
				bLo, bHi = math.Min(bLo, a), math.Max(bHi, b)
			}
			if !math.IsNaN(bLo) {
				pl, pr := 0.0, 0.0
				single := false
				for _, s := range ss {
					if s.layer.Mark != MarkBar {
						continue
					}
					fx := make([]float64, 0, len(s.xs))
					for _, x := range s.xs {
						if !math.IsNaN(x) && !math.IsInf(x, 0) {
							fx = append(fx, x)
						}
					}
					if len(fx) >= 2 {
						pl = math.Max(pl, math.Abs(fx[1]-fx[0])/2)
						pr = math.Max(pr, math.Abs(fx[len(fx)-1]-fx[len(fx)-2])/2)
					} else if len(fx) == 1 {
						single = true
					}
				}
				if single {
					slot := c.effectiveBucket()
					slotMs := float64(slot.Milliseconds())
					if slotMs <= 0 {
						slotMs = 86400000
					}
					p := math.Max(slotMs/2, (bHi-bLo)/2)
					pl = math.Max(pl, p)
					pr = math.Max(pr, p)
				}
				lo = math.Min(lo, bLo-pl)
				hi = math.Max(hi, bHi+pr)
			}
		}
		return lo, hi
	}
	return expandDomain(lo, hi, positionPad)
}

// yDomainFor derives a value domain across the series on the given axis,
// including any band bounds — a confidence ribbon that runs off the top of the
// plot is worse than useless.
func (c *Chart) yDomainFor(ss []series, axis int) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, s := range ss {
		if s.yAxis != axis {
			continue
		}
		if s.layer.Mark == MarkRule {
			lo, hi = math.Min(lo, s.layer.Value), math.Max(hi, s.layer.Value)
			continue
		}
		a, b := finiteRange(s.ys)
		if !math.IsNaN(a) {
			lo, hi = math.Min(lo, a), math.Max(hi, b)
		}
		if s.hasBand() {
			if a, _ := finiteRange(s.los); !math.IsNaN(a) {
				lo = math.Min(lo, a)
			}
			if _, b := finiteRange(s.his); !math.IsNaN(b) {
				hi = math.Max(hi, b)
			}
		}
		if s.baseline != nil {
			if a, _ := finiteRange(s.baseline); !math.IsNaN(a) {
				lo = math.Min(lo, a)
			}
		}
		// A bar or area is read against its baseline, so the baseline has to
		// be in frame or the mark's length means nothing.
		if s.layer.Mark == MarkBar || s.layer.Mark == MarkArea {
			lo = math.Min(lo, 0)
			hi = math.Max(hi, 0)
		}
	}
	if math.IsInf(lo, 1) {
		lo, hi = 0, 1
	}
	// Only finite pins take: NaN is the unset sentinel, and an infinite pin
	// would poison the domain (an infinite edge hangs tick generation and
	// inverts every projection), so it falls back to the data domain.
	dataLo, dataHi := lo, hi
	if finitePin(c.YMin) {
		lo = c.YMin
	}
	if finitePin(c.YMax) {
		hi = c.YMax
	}
	if lo > hi {
		// Contradictory pins describe no axis. Drop them rather than
		// projecting every sample to NaN; the host validates entries.
		lo, hi = dataLo, dataHi
	} else if finitePin(c.YMin) && finitePin(c.YMax) {
		return lo, hi
	}
	elo, ehi := expandDomain(lo, hi, valuePad)
	// Padding must not invent negative territory for data that has none. A
	// count axis running to -10 asks the reader to consider minus ten events,
	// which is not a thing; the same goes for a byte count or a duration.
	if lo >= 0 && elo < 0 {
		elo = 0
	}
	return elo, ehi
}

// finitePin reports whether a user-supplied axis pin takes effect: NaN is
// the unset sentinel and infinities would poison the domain.
func finitePin(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// y2DomainFor derives the secondary axis domain, reporting whether any series
// asked for it.
func (c *Chart) y2DomainFor(ss []series) (float64, float64, bool) {
	for _, s := range ss {
		if s.yAxis == 1 {
			lo, hi := c.yDomainFor(ss, 1)
			return lo, hi, true
		}
	}
	return 0, 1, false
}

// formatsFor picks the structured number format for each axis: the format shared
// by every series on it, or Auto (the zero value) when they disagree or there
// are none — a mixed axis has no honest format, and a rule line is ignored so
// a currency chart with a goal line keeps currency ticks.
func (c *Chart) formatsFor(ss []series) (y, y2 numfmt.Format) {
	pick := func(axis int) numfmt.Format {
		var f numfmt.Format
		set := false
		for _, s := range ss {
			if s.yAxis != axis || s.layer.Mark == MarkRule {
				continue
			}
			if !set {
				f, set = s.format, true
				continue
			}
			if f != s.format {
				return numfmt.Format{}
			}
		}
		if !set {
			return numfmt.Format{}
		}
		return f
	}
	return pick(0), pick(1)
}

// unitsFor picks the display unit for each axis: the unit shared by every
// series on it, or none when they disagree — a mixed axis has no honest unit.
func (c *Chart) unitsFor(ss []series) (x, y, y2 string) {
	pick := func(axis int) string {
		u, set := "", false
		for _, s := range ss {
			if s.yAxis != axis || s.layer.Mark == MarkRule {
				continue
			}
			if !set {
				u, set = s.unit, true
				continue
			}
			if u != s.unit {
				return ""
			}
		}
		return u
	}
	for _, s := range ss {
		if s.xUnit != "" {
			x = s.xUnit
			break
		}
	}
	return x, pick(0), pick(1)
}

// effectiveXKind resolves the position scale, falling back from a time scale
// when nothing time-like is bound — a scatter of two numeric columns must not
// try to read its x as milliseconds.
func (c *Chart) effectiveXKind(ss []series) ScaleKind {
	if c.XScale != ScaleTime {
		return c.XScale
	}
	for _, s := range ss {
		if s.cats != nil && (s.layer.Mark == MarkBar || s.layer.Mark == MarkFunnel || s.layer.Mark == MarkSankey) {
			return ScaleBand
		}
		if s.layer.Stat == StatBins {
			return ScaleLinear
		}
		if s.layer.X != "" {
			// An explicitly bound x column is only a time axis when the
			// binding actually produced timestamps; resolve otherwise.
			continue
		}
	}
	return ScaleTime
}

// buildPositionScale constructs the x scale, including the category list for a
// band scale.
func (c *Chart) buildPositionScale(ss []series, lo, hi, px0, px1 float64) scale {
	kind := c.effectiveXKind(ss)
	s := scale{kind: kind, lo: lo, hi: hi, px0: px0, px1: px1, linThresh: c.LinThresh, bandPad: c.BarPad}
	if kind == ScaleBand {
		seen := map[string]bool{}
		for _, sr := range ss {
			for _, cat := range sr.cats {
				if !seen[cat] {
					seen[cat] = true
					s.categories = append(s.categories, cat)
				}
			}
		}
	}
	return s
}

// buildValueScale constructs a y scale, snapping a linear domain to the round
// bounds its ticks will use so the topmost gridline sits on the plot edge
// instead of just below it.
func (c *Chart) buildValueScale(kind ScaleKind, lo, hi, px0, px1, dataLo float64) scale {
	s := scale{kind: kind, lo: lo, hi: hi, px0: px0, px1: px1, linThresh: c.LinThresh}
	switch kind {
	case ScaleLinear:
		if math.IsNaN(c.YMin) && math.IsNaN(c.YMax) {
			nlo, nhi, _ := niceAxis(lo, hi, valueTickTarget)
			s.lo, s.hi = nlo, nhi
		}
	case ScaleLog:
		// A log axis cannot show a non-positive floor. Snapping to the decade
		// at or below the data — rather than to a fixed distance under the
		// maximum — keeps the plot from opening on two empty decades before
		// the first sample.
		if s.lo <= 0 {
			s.lo = logFloorFor(dataLo, hi)
		}
		if s.hi <= s.lo {
			s.hi = s.lo * 10
		}
	}
	return s
}

// logFloorFor is the decade at or below the smallest positive value a log axis
// has to show.
func logFloorFor(dataLo, hi float64) float64 {
	v := dataLo
	if math.IsNaN(v) || v <= 0 {
		v = hi
	}
	if v <= 0 {
		return logFloor
	}
	return math.Max(logFloor, math.Pow(10, math.Floor(math.Log10(v))))
}

// valueTicks generates the gradations for a value axis, targeting a count that
// keeps labels from colliding at the axis' pixel height.
func (c *Chart) valueTicks(s scale, pxH int, unit string) []tick {
	return c.valueTicksAt(s, pxH, minTickSpacingY, unit)
}

// valueTicksAt is valueTicks for an axis px pixels long whose labels need
// spacing pixels each: the value axis of a horizontal chart is read along its
// width, where a label is wider than it is tall.
func (c *Chart) valueTicksAt(s scale, px, spacing int, unit string) []tick {
	target := px / spacing
	if target < 2 {
		target = 2
	}
	if target > maxValueTicks {
		target = maxValueTicks
	}
	switch s.kind {
	case ScaleLog:
		return c.fullNumbers(s, logTicks(s.lo, s.hi, unit))
	case ScaleSymlog:
		return c.fullNumbers(s, symlogTicks(s.lo, s.hi, s.linThresh, unit))
	}
	return c.fullNumbers(s, linearTicks(s.lo, s.hi, target, unit))
}

// fullNumbers writes the labels of numeric ticks in full when FullNumbers is
// set: "11000" where the compact form says "11k". Band and time ticks are
// left as they are.
func (c *Chart) fullNumbers(s scale, ts []tick) []tick {
	if !c.FullNumbers || s.kind == ScaleBand || s.kind == ScaleTime {
		return ts
	}
	for i := range ts {
		ts[i].label = formatLabelValue(ts[i].value)
	}
	return ts
}

// positionTicks generates the gradations for the x axis.
func (c *Chart) positionTicks(s scale, pxW int, unit string) []tick {
	switch s.kind {
	case ScaleBand:
		out := make([]tick, 0, len(s.categories))
		// A crowded categorical axis drops labels rather than overlapping
		// them: every nth category keeps its label.
		step := 1
		if w := s.bandWidth(); w > 0 {
			// A label needs the room its own text takes, up to the standard
			// spacing: short names keep every label where long ones thin out.
			need := float64(min(minTickSpacingX, c.bandLabelRoom(s)))
			if w < need {
				step = int(math.Ceil(need / w))
			}
		}
		for i, cat := range s.categories {
			if i%step != 0 {
				continue
			}
			out = append(out, tick{value: float64(i), label: cat})
		}
		return out
	case ScaleTime:
		target := pxW / minTimeTickSpacing
		if target < 2 {
			target = 2
		}
		return timeTicks(
			time.UnixMilli(int64(s.lo)), time.UnixMilli(int64(s.hi)),
			target, c.location())
	case ScaleLog:
		return logTicks(s.lo, s.hi, unit)
	}
	target := pxW / minTickSpacingX
	if target < 2 {
		target = 2
	}
	return c.fullNumbers(s, linearTicks(s.lo, s.hi, target, unit))
}

// bandLabelRoom is the width a category label of s needs along the axis: the
// widest name and a gap either side.
func (c *Chart) bandLabelRoom(s scale) int {
	w := 0
	for _, cat := range s.categories {
		w = max(w, render.MeasureUITextWidthSmall(cat))
	}
	return w + 2*spaceOr(theme.Active().Tokens, c.TickGapMult, 1)
}

// maxTickLabelWidth measures the widest label, which is what the value gutter
// must accommodate.
func maxTickLabelWidth(ts []tick) int {
	w := 0
	for _, t := range ts {
		if lw := render.MeasureUITextWidthSmall(t.label); lw > w {
			w = lw
		}
	}
	return w
}

// autoBucketFor derives a server-side bucket from the plot's pixel width, so
// zooming refines the aggregation rather than magnifying the same samples.
// This is what makes zoom semantic: the chart asks for the resolution it can
// actually show, and no more.
func (c *Chart) autoBucketFor(r data.Range) time.Duration {
	span := r.End.Sub(r.Start)
	if span <= 0 {
		if c.xDomain == nil {
			return 0
		}
		span = time.Duration(c.xDomain[1]-c.xDomain[0]) * time.Millisecond
	}
	if span <= 0 {
		return 0
	}
	w := c.Bounds().W
	if c.haveGeom && c.lastGeom.plot.W > 0 {
		w = c.lastGeom.plot.W
	}
	if w <= 0 {
		return 0
	}
	target := span / time.Duration(max(1, w/targetPxPerBucket))
	// Snap to the calendar ladder so buckets land on readable boundaries and
	// the tooltip can honestly say "grouped by 1h".
	for _, s := range timeLadder {
		if d := s.approx(); d >= target {
			return d
		}
	}
	return timeLadder[len(timeLadder)-1].approx()
}

const (
	// positionPad and valuePad keep marks off the plot edges.
	positionPad = 0.02
	valuePad    = 0.05
	// valueTickTarget is the nominal gradation count on a value axis.
	valueTickTarget = 5
	maxValueTicks   = 10
	// minTickSpacing* are the pixel gaps below which labels would collide.
	minTickSpacingY    = 32 // conformance:ignore custom-spacing -- pixel-density label-collision threshold, not theme spacing
	minTickSpacingX    = 64 // conformance:ignore custom-spacing -- pixel-density label-collision threshold, not theme spacing
	minTimeTickSpacing = 90 // conformance:ignore custom-spacing -- pixel-density label-collision threshold, not theme spacing
	// targetPxPerBucket is how wide one aggregation bucket should be. Two
	// pixels is finer than the eye resolves but coarse enough that the server
	// is not asked for a point per pixel.
	targetPxPerBucket = 2
	// logFloor is the smallest positive value a log axis falls back to.
	logFloor = 1e-9
)

// smallestPositive is the least positive value plotted on an axis, or NaN when
// there is none. A log scale floors at the decade below it.
func (c *Chart) smallestPositive(ss []series, axis int) float64 {
	best := math.NaN()
	for _, s := range ss {
		if s.yAxis != axis || s.layer.Mark == MarkRule {
			continue
		}
		for _, v := range s.ys {
			if v > 0 && (math.IsNaN(best) || v < best) {
				best = v
			}
		}
		for _, v := range s.los {
			if v > 0 && (math.IsNaN(best) || v < best) {
				best = v
			}
		}
	}
	return best
}
