package charts

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// painter draws local-plot geometry onto a surface through a translation.
//
// The chart's static content is rasterised once into a cached layer whose
// origin is (0,0), while the cursor-tracking overlay is drawn straight onto
// the parent surface at the widget's own origin. Both use the same geometry,
// so rather than computing two sets of coordinates — and getting one of them
// wrong — the offset lives here and every draw goes through it.
//
// A swapped painter draws marks of a horizontal chart: every geometry call
// passes its coordinates as (position, value) and the painter puts the
// position on the vertical axis and the value on the horizontal one, so the
// scales and the mark painters are written once for both orientations. Text and
// the chrome around the plot are never drawn through a swapped painter.
type painter struct {
	s      canvas.Surface
	dx, dy float64
	swap   bool
}

func (p painter) x(v float64) float64 { return v + p.dx }
func (p painter) y(v float64) float64 { return v + p.dy }

// pt maps a mark coordinate pair to the surface: swapped when the painter
// draws a horizontal chart, then offset.
func (p painter) pt(x, y float64) (float64, float64) {
	if p.swap {
		x, y = y, x
	}
	return x + p.dx, y + p.dy
}

// markRect maps a mark rectangle to the surface the way pt maps a point.
func (p painter) markRect(r render.Rect) render.Rect {
	if p.swap {
		r = render.Rect{X: r.Y, Y: r.X, W: r.H, H: r.W}
	}
	return p.offsetRect(r)
}

func (p painter) line(x0, y0, x1, y1, w float64, c color.RGBA) {
	ax, ay := p.pt(x0, y0)
	bx, by := p.pt(x1, y1)
	render.DrawAALine(p.s, ax, ay, bx, by, w, c)
}

// dashedLine strokes an annotation-weight line: thresholds and fitted trends
// use it so they never read as measured data.
func (p painter) dashedLine(x0, y0, x1, y1, w, dash, gap float64, c color.RGBA) {
	ax, ay := p.pt(x0, y0)
	bx, by := p.pt(x1, y1)
	render.DrawDashedLine(p.s, ax, ay, bx, by, w, dash, gap, c)
}

func (p painter) polyline(pts [][2]float64, w float64, c color.RGBA) {
	if len(pts) < 2 {
		if len(pts) == 1 {
			x, y := p.pt(pts[0][0], pts[0][1])
			render.DrawFilledCircle(p.s, x, y, w/2, c)
		}
		return
	}
	moved := make([][2]float64, len(pts))
	for i, q := range pts {
		x, y := p.pt(q[0], q[1])
		moved[i] = [2]float64{x, y}
	}
	render.DrawAAPolyline(p.s, moved, w, c)
}

func (p painter) circle(cx, cy, r float64, c color.RGBA) {
	x, y := p.pt(cx, cy)
	render.DrawFilledCircle(p.s, x, y, r, c)
}

func (p painter) ring(cx, cy, r, w float64, c color.RGBA) {
	x, y := p.pt(cx, cy)
	render.DrawCircleOutline(p.s, x, y, r, w, c)
}

func (p painter) roundedRect(r render.Rect, radius int, c color.RGBA) {
	render.DrawRoundedFilled(p.s, p.offsetRect(r), radius, c)
}

func (p painter) rects(rs []render.Rect, c color.RGBA) {
	out := make([]render.Rect, len(rs))
	for i, r := range rs {
		out[i] = p.markRect(r)
	}
	render.DrawFilledRects(p.s, out, c)
}

func (p painter) offsetRect(r render.Rect) render.Rect {
	return render.Rect{X: r.X + int(p.dx), Y: r.Y + int(p.dy), W: r.W, H: r.H}
}

func (p painter) text(v string, x, y int, c color.RGBA) {
	render.DrawUITextSmall(p.s, v, x+int(p.dx), y+int(p.dy), c)
}

func (p painter) textBold(v string, x, y int, c color.RGBA) {
	render.DrawUITextBold(p.s, v, x+int(p.dx), y+int(p.dy), c)
}

// flowCountRole is the face of the flow header numerals: the stage count
// reads as a big dashboard number above its context line, the way the
// design sets "1,000" over "entered the window". It is the Display Small
// text role, so the numerals track the theme's type scale.
const flowCountRole = theme.UITextStyleDisplaySmall

func (p painter) textCount(v string, x, y int, c color.RGBA) {
	render.DrawRichStyledText(p.s, v, x+int(p.dx), y+int(p.dy), c, theme.UIText(flowCountRole))
}

// flowCountWidth measures a header numeral in the face it paints in, and
// flowCountHeight the line it occupies, so centering and culling agree.
func flowCountWidth(v string) int {
	return render.MeasureRichText(v, theme.UIText(flowCountRole))
}

func flowCountHeight() int {
	h, _ := theme.UITextMetrics(flowCountRole)
	return h
}

func flowCountBaseline() int {
	_, ascent := theme.UITextMetrics(flowCountRole)
	return ascent
}

// haloFace is the face a halo sits behind: the three faces chart text on
// marks paints in — the small (Label-role) UI face, the bold UI face, and
// the Display-role headline numeral.
type haloFace int

const (
	haloFaceSmall haloFace = iota
	haloFaceBold
	haloFaceCount
)

func (f haloFace) attr() render.TextAttr {
	switch f {
	case haloFaceBold:
		return render.UITextBoldAttr()
	case haloFaceCount:
		return theme.UIText(flowCountRole)
	default:
		return render.UITextSmallAttr()
	}
}

// halo strokes v's glyph outlines before the matching text paints: text that
// sits on marks is cut out of them by a halo in the panel colour. The stroke
// is Space(1.5) wide — at base spacing 3px clear of the glyph edge on every
// side — and ground is the panel fill the chart paints, so the halo vanishes
// on the ground and follows a Fill override. Callers draw every halo of a
// group before the group's texts, so one caption's halo never cuts a
// neighbour's ink.
func (p painter) halo(v string, x, y int, face haloFace, ground color.RGBA) {
	render.DrawTextHalo(p.s, v, x+int(p.dx), y+int(p.dy), face.attr(), theme.Active().Tokens.Space(1.5), ground)
}

// fillPolygon fills a closed polygon of local points. Bands and areas are the
// callers; both need a real filled path rather than a stack of quads, because
// a quad strip leaves hairline seams between its segments on a sloped edge.
func (p painter) fillPolygon(pts [][2]float64, c color.RGBA) {
	if len(pts) < 3 {
		return
	}
	var path canvas.Path
	x0, y0 := p.pt(pts[0][0], pts[0][1])
	path.MoveTo(float32(x0), float32(y0))
	for _, q := range pts[1:] {
		x, y := p.pt(q[0], q[1])
		path.LineTo(float32(x), float32(y))
	}
	path.Close()
	p.s.Fill(&path, c)
}

// clip returns a painter restricted to r (in local coordinates). The plot area
// clips its marks so a zoomed-in series cannot paint over the axis gutters.
func (p painter) clip(r render.Rect) painter {
	abs := p.offsetRect(r)
	return painter{
		s:  p.s.SubSurface(image.Rect(abs.X, abs.Y, abs.X+abs.W, abs.Y+abs.H)),
		dx: p.dx, dy: p.dy, swap: p.swap,
	}
}

// ── Mark painting ───────────────────────────────────────────────────────────

// projected is a series' samples in pixel space, already stepped and split at
// gaps. Each run is a contiguous stretch the painter can draw in one call.
type projected struct {
	runs [][][2]float64
	// bandRuns pairs a high edge with its low edge for the same run indices.
	bandHi, bandLo [][][2]float64
	// bars carries one rect per sample for a bar mark.
	bars []render.Rect
	// dots carries the raw sample positions, unstepped, for markers.
	dots [][2]float64
	// baseRuns mirrors runs with the stack baseline's y, so a stacked area can
	// close against the series beneath it. Projected here rather than looked up
	// at fill time because a run's points include interpolated step corners
	// that correspond to no sample of their own.
	baseRuns [][][2]float64
}

// projectSeries maps a resolved series into pixel space under the given
// scales, applying the layer's step interpolation and splitting at gaps.
func projectSeries(s series, xs, ys scale) projected {
	var out projected
	n := s.len()
	if n == 0 {
		return out
	}

	px := make([]float64, n)
	py := make([]float64, n)
	for i := 0; i < n; i++ {
		if s.cats != nil && xs.kind == ScaleBand {
			px[i] = xs.bandCenter(xs.categoryIndex(s.cats[i]))
		} else {
			px[i] = xs.project(s.xs[i])
		}
		py[i] = ys.project(s.ys[i])
	}

	// The baseline is projected in the same pass so it stays point-for-point
	// aligned with the top edge, step corners included.
	var pb []float64
	if s.baseline != nil && len(s.baseline) == n {
		pb = make([]float64, n)
		for i := range pb {
			pb[i] = ys.project(s.baseline[i])
		}
	}

	// A run breaks wherever either coordinate has no position — a gap in the
	// data, or a value the scale cannot represent (a zero on a log axis).
	// The baseline counts too: a stacked series whose lower edge sits at
	// zero has no base point on a log axis, and closing the fill against a
	// NaN baseline would hand the rasterizer a non-finite coordinate.
	var cur, curBase [][2]float64
	flush := func() {
		if len(cur) > 0 {
			out.runs = append(out.runs, cur)
			if pb != nil {
				out.baseRuns = append(out.baseRuns, curBase)
			}
			cur, curBase = nil, nil
		}
	}
	for i := 0; i < n; i++ {
		if math.IsNaN(px[i]) || math.IsNaN(py[i]) || (pb != nil && math.IsNaN(pb[i])) {
			flush()
			continue
		}
		if len(cur) > 0 {
			cur = appendStep(cur, px[i], py[i], s.layer.Step)
			if pb != nil {
				curBase = appendStep(curBase, px[i], pb[i], s.layer.Step)
			}
		}
		cur = append(cur, [2]float64{px[i], py[i]})
		if pb != nil {
			curBase = append(curBase, [2]float64{px[i], pb[i]})
		}
		out.dots = append(out.dots, [2]float64{px[i], py[i]})
	}
	flush()

	if s.hasBand() {
		out.bandHi, out.bandLo = projectBand(s, xs, ys, px)
	}
	return out
}

// appendStep inserts the corner point a step interpolation needs before
// arriving at (x,y).
func appendStep(cur [][2]float64, x, y float64, mode StepMode) [][2]float64 {
	if mode == StepNone || len(cur) == 0 {
		return cur
	}
	prev := cur[len(cur)-1]
	switch mode {
	case StepBefore:
		return append(cur, [2]float64{prev[0], y})
	case StepAfter:
		return append(cur, [2]float64{x, prev[1]})
	case StepMiddle:
		mid := (prev[0] + x) / 2
		return append(cur, [2]float64{mid, prev[1]}, [2]float64{mid, y})
	}
	return cur
}

// projectBand splits the band edges into runs aligned with the series' gaps,
// so a band never bridges a hole its line respects.
func projectBand(s series, xs, ys scale, px []float64) (his, los [][][2]float64) {
	var curHi, curLo [][2]float64
	flush := func() {
		if len(curHi) > 1 {
			his = append(his, curHi)
			los = append(los, curLo)
		}
		curHi, curLo = nil, nil
	}
	for i := range s.xs {
		lo := ys.project(s.los[i])
		hi := ys.project(s.his[i])
		if math.IsNaN(px[i]) || math.IsNaN(lo) || math.IsNaN(hi) {
			flush()
			continue
		}
		curHi = append(curHi, [2]float64{px[i], hi})
		curLo = append(curLo, [2]float64{px[i], lo})
	}
	flush()
	return his, los
}

// paintBand fills the uncertainty ribbon beneath a series. It is drawn first
// so the line it belongs to reads on top of it.
func (p painter) paintBand(pr projected, col color.RGBA, alpha uint8) {
	fill := render.WithAlpha(col, alpha)
	for i := range pr.bandHi {
		hi, lo := pr.bandHi[i], pr.bandLo[i]
		poly := make([][2]float64, 0, len(hi)+len(lo))
		poly = append(poly, hi...)
		for j := len(lo) - 1; j >= 0; j-- {
			poly = append(poly, lo[j])
		}
		p.fillPolygon(poly, fill)
	}
}

// paintArea fills between a series and its baseline.
func (p painter) paintArea(pr projected, s series, ys scale, col color.RGBA, alpha uint8) {
	fill := render.WithAlpha(col, alpha)
	baseY := ys.project(baselineValue(ys))
	for ri, run := range pr.runs {
		poly := make([][2]float64, 0, len(run)*2)
		poly = append(poly, run...)
		if ri < len(pr.baseRuns) {
			// A stacked area closes against the series below it, not the
			// axis, so the bands read as a partition of the total.
			base := pr.baseRuns[ri]
			for j := len(base) - 1; j >= 0; j-- {
				poly = append(poly, base[j])
			}
		} else {
			poly = append(poly,
				[2]float64{run[len(run)-1][0], baseY},
				[2]float64{run[0][0], baseY},
			)
		}
		p.fillPolygon(poly, fill)
	}
}

// strokePattern is the one place dash patterns live: centre-line lengths in
// px for a style at line width lineW (the round caps add lineW to every dash).
// Solid is nil.
func strokePattern(tk theme.Tokens, s StrokeStyle, lineW float64) []float64 {
	switch s {
	case StrokeDashed:
		return []float64{float64(tk.Space(1.5)), float64(tk.Space(1)) + lineW}
	case StrokeDotted:
		return []float64{0, float64(tk.Space(1)) + lineW}
	}
	return nil
}

// paintLine strokes each contiguous run in the given style; a dashed pattern
// restarts at the start of every run.
func (p painter) paintLine(pr projected, width float64, style StrokeStyle, col color.RGBA) {
	pat := strokePattern(theme.Active().Tokens, style, width)
	for _, run := range pr.runs {
		if pat == nil || len(run) < 2 {
			p.polyline(run, width, col)
			continue
		}
		moved := make([][2]float64, len(run))
		for i, q := range run {
			x, y := p.pt(q[0], q[1])
			moved[i] = [2]float64{x, y}
		}
		canvas.DrawAADashedPolyline(p.s, moved, width, pat, col)
	}
}

// markersFit reports whether a series may draw its per-sample markers at all.
// Markers read as separate dots only while the samples are far enough apart:
// two neighbours closer than three marker diameters (six times the radius)
// merge into a band of ink, and a count above maxDots costs more than it shows.
// Either case drops the markers and lets the line carry the series alone.
func markersFit(dots [][2]float64, radius float64, maxDots int) bool {
	if len(dots) > maxDots {
		return false
	}
	// Three diameters apart is the smallest gap at which two neighbouring
	// circles still read as two circles rather than one smear.
	gap := 6 * radius
	for i := 1; i < len(dots); i++ {
		dx := dots[i][0] - dots[i-1][0]
		dy := dots[i][1] - dots[i-1][1]
		if math.Hypot(dx, dy) < gap {
			return false
		}
	}
	return true
}

// paintDots places a marker per sample. Markers are dropped — the line carries
// the series alone — when the samples are bunched or too many of them, since
// there they merge into a smear and cost more than they show.
func (p painter) paintDots(pr projected, radius float64, col color.RGBA, maxDots int) {
	if !markersFit(pr.dots, radius, maxDots) {
		return
	}
	for _, d := range pr.dots {
		p.circle(d[0], d[1], radius, col)
	}
}

// paintBars fills one rect per sample, batched into a single call — the GPU
// fast path, and the reason a histogram of thousands of bins stays cheap.
func (p painter) paintBars(rects []render.Rect, col color.RGBA) {
	p.rects(rects, col)
}

// barRects computes the rectangles for a bar series under the given scales.
// A stacked bar always spans its whole slot: it shares nothing with grouped
// singles, so it takes no group sub-slot whatever the caller passes.
func barRects(s series, xs, ys scale, groupIdx, groupCount int, pad float64) []render.Rect {
	rects, _ := barRectsIdx(s, xs, ys, groupIdx, groupCount, pad)
	return rects
}

// barRectsIdx is barRects with, for each rectangle, the index of the sample it
// stands for: a sample with no position or no value has none, so the two lists
// are not index for index.
func barRectsIdx(s series, xs, ys scale, groupIdx, groupCount int, pad float64) ([]render.Rect, []int) {
	var idx []int
	if s.layer.Stack != StackNone {
		groupIdx, groupCount = 0, 1
	} else if groupCount < 1 {
		groupCount = 1
	}
	baseY := ys.project(baselineValue(ys))
	out := make([]render.Rect, 0, s.len())
	for i := 0; i < s.len(); i++ {
		var lo, hi float64
		if s.cats != nil && xs.kind == ScaleBand {
			ci := xs.categoryIndex(s.cats[i])
			if ci < 0 {
				continue
			}
			lo, hi = xs.bandExtent(ci)
		} else {
			// A numeric or time x has no intrinsic slot width, so bars take
			// the spacing between neighbours — which is what makes a
			// histogram's bars meet edge to edge.
			w := neighbourWidth(s.xs, i, xs)
			c := xs.project(s.xs[i])
			if math.IsNaN(c) {
				continue
			}
			lo, hi = c-w/2, c+w/2
			gut := (hi - lo) * pad
			lo, hi = lo+gut/2, hi-gut/2
		}
		if hi <= lo {
			continue
		}
		// Grouped bars split the slot between the series sharing it.
		if groupCount > 1 {
			slot := (hi - lo) / float64(groupCount)
			if minW := float64(theme.Active().Tokens.Space(0.75)); slot >= minW {
				lo = lo + slot*float64(groupIdx)
				hi = lo + slot
			} else {
				// Too many series for the slot: each bar keeps the least width and
				// the bars are spread over the slot, overlapping one another inside
				// their own category and nothing outside it.
				w := math.Min(minW, hi-lo)
				step := (hi - lo - w) / float64(groupCount-1)
				lo = lo + step*float64(groupIdx)
				hi = lo + w
			}
		}
		top := ys.project(s.ys[i])
		if math.IsNaN(top) {
			continue
		}
		base := baseY
		if s.baseline != nil && i < len(s.baseline) {
			base = ys.project(s.baseline[i])
		}
		y0, y1 := math.Min(top, base), math.Max(top, base)
		r := render.Rect{
			X: int(math.Round(lo)),
			Y: int(math.Round(y0)),
			W: int(math.Round(hi - lo)),
			H: int(math.Round(y1 - y0)),
		}
		if r.W < 1 {
			r.W = 1
		}
		if r.H < 1 {
			r.H = 1
		}
		out = append(out, r)
		idx = append(idx, i)
	}
	return out, idx
}

// neighbourWidth estimates a bar's slot from the gap to its neighbours.
func neighbourWidth(xs []float64, i int, sc scale) float64 {
	if len(xs) < 2 {
		return sc.span() / 2
	}
	var d float64
	switch {
	case i == 0:
		d = math.Abs(xs[1] - xs[0])
	case i == len(xs)-1:
		d = math.Abs(xs[i] - xs[i-1])
	default:
		d = math.Min(math.Abs(xs[i]-xs[i-1]), math.Abs(xs[i+1]-xs[i]))
	}
	a := sc.project(xs[i])
	b := sc.project(xs[i] + d)
	if math.IsNaN(a) || math.IsNaN(b) {
		return sc.span() / float64(len(xs)+1)
	}
	return math.Abs(b - a)
}

// baselineValue is the value a bar or area closes against: zero when the axis
// includes it, the axis floor otherwise — a bar chart of values between 900
// and 1000 should not be nine-tenths empty space.
func baselineValue(ys scale) float64 {
	if ys.lo <= 0 && ys.hi >= 0 {
		return 0
	}
	if ys.lo > 0 {
		return ys.lo
	}
	return ys.hi
}
