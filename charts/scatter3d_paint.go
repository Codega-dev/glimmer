package charts

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// scatterKey is what the kept picture of the points depends on. Fields are
// plain and a host writes them directly, so each one the painter reads is
// here; what has no field of its own bumps gen.
type scatterKey struct {
	gen         uint64
	theme       *theme.Theme
	uiScale     float64
	title       string
	fill        theme.ColorValue
	axes        bool
	legend      bool
	legHot      int
	radius      float64
	legendGap   float64
	inset       float64
	shape       render.ShapeRole
	colors      *ColorScale
	colorsKnown int
}

// geom3 is the chart's layout, in its own coordinates.
type geom3 struct {
	titleAt render.Point
	legend  render.Rect
	plot    render.Rect
	view    view
}

// text3 is one text the chart paints: its baseline origin and its box.
type text3 struct {
	s    string
	x, y int
	bold bool
	col  color.RGBA
}

func (t text3) box() render.Rect {
	if t.bold {
		return render.Rect{X: t.x, Y: t.y - render.UITextBaseline, W: render.MeasureUITextWidthBold(t.s), H: render.UITextHeight}
	}
	return render.Rect{X: t.x, Y: t.y - render.UITextBaselineSmall, W: render.MeasureUITextWidthSmall(t.s), H: render.UITextHeightSmall}
}

// geometry lays the chart out: title, legend, plot, top to bottom.
func (s *Scatter3D) geometry() geom3 {
	b := s.Bounds()
	tk := theme.Active().Tokens
	inset := spaceOr(tk, s.PlotInsetMult, 3)
	gap := spaceOr(tk, s.LegendGapMult, 2)
	var g geom3
	y := inset
	if s.Title != "" {
		g.titleAt = render.Point{X: inset, Y: y + render.UITextBaseline}
		y += render.UITextHeight + gap
	}
	if s.ShowLegend && s.hasLegend() {
		g.legend = render.Rect{X: inset, Y: y, W: b.W - 2*inset}
		// The key may take a third of the chart; what does not fit is counted.
		rows := min(s.legendRowsNeeded(g.legend.W), max(1, (b.H/3)/(render.UITextHeightSmall+gap)))
		g.legend.H = rows*(render.UITextHeightSmall+gap) - gap
		y += g.legend.H + gap
	}
	g.plot = render.Rect{X: inset, Y: y, W: b.W - 2*inset, H: b.H - inset - y}
	side := float64(min(g.plot.W, g.plot.H))
	g.view = s.cam.view(
		float64(g.plot.X)+float64(g.plot.W)/2,
		float64(g.plot.Y)+float64(g.plot.H)/2,
		math.Max(side, 1)/2/tanHalfFOV)
	return g
}

// ── Projection ──────────────────────────────────────────────────────────────

// projection3 is every visible point's place in the plot for one view, kept
// for painting and for finding the point under the pointer.
type projection3 struct {
	valid bool
	gen   uint64
	plot  render.Rect
	x, y  []float32
	depth []float32 // NaN for a point that is not visible
	order []int32   // visible rows, farthest first
	count []int32   // the sort's buckets
}

// depthBuckets is the resolution of the depth order. Points within a bucket
// keep their row order; at 4096 steps through the box the difference is
// smaller than a point.
const depthBuckets = 4096

// project brings the projection up to date with the view.
func (s *Scatter3D) project(g geom3) *projection3 {
	pr := &s.proj
	if pr.valid && pr.gen == s.gen && pr.plot == g.plot {
		return pr
	}
	n := len(s.pts.at)
	if cap(pr.x) < n {
		pr.x, pr.y, pr.depth = make([]float32, n), make([]float32, n), make([]float32, n)
		pr.order = make([]int32, n)
	}
	pr.x, pr.y, pr.depth = pr.x[:n], pr.y[:n], pr.depth[:n]
	hiddenGroup := s.hiddenGroups()
	v := g.view
	near := v.near()
	nan := float32(math.NaN())
	lo, hi, seen := math.Inf(1), math.Inf(-1), 0
	// The projection is written out rather than called per point: this loop
	// runs over every point for every frame of a drag.
	r, u, b, t := v.right, v.up, v.back, v.target
	for i, p := range s.pts.at {
		if isNaN32(p[0]) || (hiddenGroup != nil && s.pts.group[i] >= 0 && hiddenGroup[s.pts.group[i]]) {
			pr.depth[i] = nan
			continue
		}
		x, y, z := float64(p[0])-t[0], float64(p[1])-t[1], float64(p[2])-t[2]
		d := v.dist - (x*b[0] + y*b[1] + z*b[2])
		if d < near {
			pr.depth[i] = nan
			continue
		}
		k := v.focal / d
		pr.x[i] = float32(v.cx + (x*r[0]+y*r[1]+z*r[2])*k)
		pr.y[i] = float32(v.cy - (x*u[0]+y*u[1]+z*u[2])*k)
		pr.depth[i] = float32(d)
		lo, hi = math.Min(lo, d), math.Max(hi, d)
		seen++
	}
	pr.sort(lo, hi, seen)
	pr.valid, pr.gen, pr.plot = true, s.gen, g.plot
	return pr
}

// sort fills order with the visible rows, farthest first: one counting pass
// over the depth range, which costs the same however the points lie.
func (pr *projection3) sort(lo, hi float64, seen int) {
	pr.order = pr.order[:seen]
	if seen == 0 {
		return
	}
	if pr.count == nil {
		pr.count = make([]int32, depthBuckets+1)
	}
	clear(pr.count)
	k := 0.0
	if hi > lo {
		k = (depthBuckets - 1) / (hi - lo)
	}
	bucket := func(d float32) int { return int((hi - float64(d)) * k) }
	for _, d := range pr.depth {
		if !isNaN32(d) {
			pr.count[min(max(bucket(d), 0), depthBuckets-1)+1]++
		}
	}
	for i := 1; i <= depthBuckets; i++ {
		pr.count[i] += pr.count[i-1]
	}
	for i, d := range pr.depth {
		if !isNaN32(d) {
			b := min(max(bucket(d), 0), depthBuckets-1)
			pr.order[pr.count[b]] = int32(i)
			pr.count[b]++
		}
	}
}

// hiddenGroups lists which groups the legend hides, nil when none is.
func (s *Scatter3D) hiddenGroups() []bool {
	var out []bool
	for i, g := range s.pts.groups {
		if s.hidden[g.name] {
			if out == nil {
				out = make([]bool, len(s.pts.groups))
			}
			out[i] = true
		}
	}
	return out
}

// ── Draw ────────────────────────────────────────────────────────────────────

// Draw paints the chart: the points, walls and legend through a kept layer,
// the read-out, the hovered point and a dragged box over it.
func (s *Scatter3D) Draw(dst canvas.Surface) {
	b := s.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	s.ensure()
	th := theme.Active()
	g := s.geometry()
	key := scatterKey{
		gen: s.gen, theme: th, uiScale: render.UIScale(), title: s.Title, fill: s.Fill,
		axes: s.ShowAxes, legend: s.ShowLegend, legHot: s.legHot,
		radius: s.PointRadiusMult, legendGap: s.LegendGapMult, inset: s.PlotInsetMult,
		shape: s.Shape(), colors: s.Colors, colorsKnown: s.colorScale().Len(),
	}
	s.cache.Draw(dst, s.ID(), b, key, func(layer canvas.Surface, r render.Rect) {
		clip := layer.SubSurface(image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H))
		s.paintStatic(painter{s: clip, dx: float64(r.X), dy: float64(r.Y)}, g, th.Tokens)
	})
	s.paintOver(painter{s: dst.SubSurface(image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H)), dx: float64(b.X), dy: float64(b.Y)}, g, th.Tokens)
	s.drawDataError(dst)
}

func (s *Scatter3D) ground(tok theme.Tokens) color.RGBA {
	return s.Fill.Or(chartSurfaceFill(tok))
}

// paintStatic paints everything that survives a mouse move.
func (s *Scatter3D) paintStatic(p painter, g geom3, tok theme.Tokens) {
	b := s.Bounds()
	local := render.Rect{W: b.W, H: b.H}
	p.roundedRect(local, theme.ShapeRadius(s.Shape(), local.W, local.H), s.ground(tok))
	if s.waitingData() {
		s.paintDataWaiting(p, g, tok)
		return
	}
	if s.failedData() {
		s.paintDataError(p, g, tok)
		return
	}
	if rectValid(g.plot) && s.pts.drawn > 0 {
		clip := p.clip(g.plot)
		if s.ShowAxes {
			s.boxFrame(g, tok).paint(clip, tok)
		}
		s.paintPoints(clip, g, tok)
		s.paintLegend(p, g, tok)
	}
	for _, t := range s.staticTexts(g, tok) {
		if t.bold {
			p.textBold(t.s, t.x, t.y, t.col)
		} else {
			p.text(t.s, t.x, t.y, t.col)
		}
	}
}

// staticTexts lists every text of the kept layer, so that what is painted and
// what PaintedText reports are one list.
func (s *Scatter3D) staticTexts(g geom3, tok theme.Tokens) []text3 {
	var out []text3
	if s.Title != "" {
		out = append(out, text3{s: s.Title, x: g.titleAt.X, y: g.titleAt.Y, bold: true, col: tok.OnSurface})
	}
	if s.pts.drawn == 0 {
		if msg := s.emptyMessage(); msg != "" {
			b := s.Bounds()
			w := render.MeasureUITextWidthSmall(msg)
			if w <= b.W-2*tok.Space(2) {
				out = append(out, text3{s: msg, x: (b.W - w) / 2, y: b.H / 2, col: tok.OnSurfaceVariant})
			}
		}
		return out
	}
	if !rectValid(g.plot) {
		return out
	}
	out = append(out, s.legendTexts(g, tok)...)
	if s.ShowAxes {
		out = append(out, s.boxFrame(g, tok).texts...)
	}
	return append(out, s.markerTexts(g, tok)...)
}

// emptyMessage says why there is nothing to see, as Chart does.
func (s *Scatter3D) emptyMessage() string {
	switch {
	case s.loading || s.pts.drawn > 0:
		return ""
	case s.source == nil:
		return "Not connected to data"
	}
	return "No data"
}

// ── Points ──────────────────────────────────────────────────────────────────

const (
	// depthFade is how far the farthest point's colour goes toward the
	// ground: enough to see what is behind what, not so far that a group
	// stops matching its legend entry.
	depthFade = 0.5
	// fadeSteps and rampSteps size the colour tables.
	fadeSteps = 16
	rampSteps = 48
	// The perspective on a point's size stays within these, so a point in
	// front of the reader's nose is not a disc over the others.
	minPerspective, maxPerspective = 0.6, 1.8
)

// rampColor is the place t of the way up the one-hue ramp of a numeric
// ColorBy: near the ground when low, the theme's accent when high.
func rampColor(tok theme.Tokens, ground color.RGBA, t float64) color.RGBA {
	return render.LerpColor(render.LerpColor(ground, tok.Primary, 0.3), render.LerpColor(tok.Primary, theme.CategoricalToward(tok), 0.2), t)
}

// colorTable lists each paint colour's fades: rows of fadeSteps, one row per
// group, or per ramp step, or a single one.
func (s *Scatter3D) colorTable(tok theme.Tokens) []color.RGBA {
	ground := s.ground(tok)
	var base []color.RGBA
	switch {
	case s.pts.value != nil:
		for i := 0; i < rampSteps; i++ {
			base = append(base, rampColor(tok, ground, float64(i)/(rampSteps-1)))
		}
	default:
		for _, g := range s.pts.groups {
			base = append(base, s.GroupColor(g.name))
		}
		// The row for a point of no group.
		base = append(base, tok.Primary)
	}
	out := make([]color.RGBA, 0, len(base)*fadeSteps)
	for _, c := range base {
		for f := 0; f < fadeSteps; f++ {
			out = append(out, render.LerpColor(c, ground, depthFade*float64(f)/(fadeSteps-1)))
		}
	}
	return out
}

// colorRow is row i's line in the colour table.
func (s *Scatter3D) colorRow(i int) int {
	if s.pts.value != nil {
		return int(s.pts.value[i] * (rampSteps - 1))
	}
	if g := s.pts.group[i]; g >= 0 {
		return g
	}
	return len(s.pts.groups)
}

// pointRadius is row i's radius in pixels.
func (s *Scatter3D) pointRadius(i int, base float32, v view) float32 {
	r := base * float32(min(max(v.dist/float64(s.proj.depth[i]), minPerspective), maxPerspective))
	if s.pts.size != nil {
		r *= s.pts.size[i]
	}
	return r
}

func (s *Scatter3D) baseRadius(tok theme.Tokens) float32 {
	m := s.PointRadiusMult
	if m <= 0 {
		m = 0.625
	}
	// Fractions of a pixel count at this size, so Space's rounding will not do.
	return float32(m * float64(tok.Space(8)) / 8)
}

// paintPoints draws the markers and the points from back to front, then the
// selected ones over them, each in a ring of the text colour.
func (s *Scatter3D) paintPoints(p painter, g geom3, tok theme.Tokens) {
	pr := s.project(g)
	table := s.colorTable(tok)
	base := s.baseRadius(tok)
	r := s.pts.radius()
	fadeK := (fadeSteps - 1) / (2 * r)
	dotOf := func(i int) canvas.Dot {
		f := min(max(int((float64(pr.depth[i])-g.view.dist+r)*fadeK), 0), fadeSteps-1)
		return canvas.Dot{
			X: pr.x[i] + float32(p.dx), Y: pr.y[i] + float32(p.dy),
			R:     s.pointRadius(i, base, g.view),
			Color: table[s.colorRow(i)*fadeSteps+f],
		}
	}

	spheres := s.placedMarkers(g)
	dots := make([]canvas.Dot, 0, len(pr.order))
	next := 0
	for _, i := range pr.order {
		for next < len(spheres) && spheres[next].depth >= float64(pr.depth[i]) {
			canvas.DrawDots(p.s, dots)
			dots = dots[:0]
			spheres[next].paint(p, tok)
			next++
		}
		dots = append(dots, dotOf(int(i)))
	}
	canvas.DrawDots(p.s, dots)
	for ; next < len(spheres); next++ {
		spheres[next].paint(p, tok)
	}

	dots = dots[:0]
	ring := float32(tok.Space(2)) / 5
	for _, i := range s.selected {
		if isNaN32(pr.depth[i]) {
			continue
		}
		d := dotOf(i)
		d.Color = table[s.colorRow(i)*fadeSteps]
		dots = append(dots, canvas.Dot{X: d.X, Y: d.Y, R: d.R + ring, Color: tok.OnSurface}, canvas.Dot{X: d.X, Y: d.Y, R: d.R, Color: d.Color})
	}
	canvas.DrawDots(p.s, dots)
}

// ── Over the points ─────────────────────────────────────────────────────────

// paintOver draws what follows the pointer.
func (s *Scatter3D) paintOver(p painter, g geom3, tok theme.Tokens) {
	if s.pts.drawn == 0 || !rectValid(g.plot) {
		return
	}
	if s.press.boxing() {
		st := chartPaletteFor(tok)
		r := s.press.box()
		clip := p.clip(g.plot)
		clip.roundedRect(r, 0, st.SelectionFill)
		clip.roundedOutline(r, st.SelectionBorder)
	}
	if !s.pts.has(s.hover) {
		return
	}
	pr := s.project(g)
	if isNaN32(pr.depth[s.hover]) {
		return
	}
	r := float64(s.pointRadius(s.hover, s.baseRadius(tok), g.view)) + float64(tok.Space(2))/4
	p.clip(g.plot).ring(float64(pr.x[s.hover]), float64(pr.y[s.hover]), r, float64(tok.Space(2))/4, tok.OnSurface)
	if s.ShowTooltip {
		s.paintReadout(p, g, tok)
	}
}

// roundedOutline strokes a square hairline frame inside r.
func (p painter) roundedOutline(r render.Rect, c color.RGBA) {
	r = p.offsetRect(r)
	canvas.DrawRoundedFrame(p.s, image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H), 0, 1, c)
}

// readout3 is the card beside the hovered point, laid out.
type readout3 struct {
	card   render.Rect
	swatch render.Point
	texts  []text3
}

const (
	// The card's text is as wide as this many grid units at most, and shows
	// this many lines of the point's detail.
	readoutUnits = 70
	readoutLines = 4
)

// readout lays the card out: the point's name, its group, its coordinates
// where the axes are drawn, and its detail, folded.
func (s *Scatter3D) readout(g geom3, tok theme.Tokens) readout3 {
	i := s.hover
	pad := spaceOr(tok, s.TooltipPadMult, 2)
	gap := tok.Space(0.75)
	lineH := render.UITextHeightSmall + gap
	capH := render.UICapHeightSmall()
	dot := tok.Space(1)
	maxW := min(tok.Space(readoutUnits), s.Bounds().W-2*pad-2*tok.Space(1))
	muted := render.WithAlpha(tok.InverseOnSurface, 0xC0)

	type line struct {
		name, value string
		bold        bool
		col         color.RGBA
	}
	pt, _ := s.Point(i)
	var lines []line
	head := pt.Label
	if head == "" {
		head = pt.Group
	} else if pt.Group != "" {
		lines = append(lines, line{name: pt.Group, col: muted})
	}
	if v, ok := s.pts.valueOf(i); ok {
		lines = append(lines, line{name: s.pts.colorOf.DisplayName(), value: v, col: tok.InverseOnSurface})
	}
	if s.ShowAxes {
		for a, v := range [3]float64{pt.X, pt.Y, pt.Z} {
			lines = append(lines, line{name: s.pts.axis[a].DisplayName(), value: formatAxis3(s.pts.axis[a], v), col: tok.InverseOnSurface})
		}
	}
	if head != "" {
		lines = append([]line{{name: head, bold: true, col: tok.InverseOnSurface}}, lines...)
	}
	if d := s.pts.detailOf(i); d != "" {
		for _, l := range foldText(d, maxW, readoutLines) {
			lines = append(lines, line{name: l, col: muted})
		}
	}
	var out readout3
	if len(lines) == 0 {
		return out
	}

	indent := 0
	if s.pts.group[i] >= 0 || s.pts.value != nil || head != "" {
		indent = 2*dot + tok.Space(1)
	}
	w := 0
	for n := range lines {
		l := &lines[n]
		room := maxW
		if n == 0 {
			room -= indent
		}
		if l.bold {
			l.name = render.FitRichTextWithEllipsis(l.name, room, render.UITextBoldAttr())
			w = max(w, indent+render.MeasureUITextWidthBold(l.name))
			continue
		}
		l.name = fitSmall(l.name, room)
		lw := render.MeasureUITextWidthSmall(l.name)
		if l.value != "" {
			lw += tok.Space(3) + render.MeasureUITextWidthSmall(l.value)
		}
		if n == 0 {
			lw += indent
		}
		w = max(w, lw)
	}
	b := s.Bounds()
	card := render.Rect{W: w + 2*pad, H: 2*pad + len(lines)*lineH - gap}
	at := render.Point{X: int(s.proj.x[i]), Y: int(s.proj.y[i])}
	off := tok.Space(3)
	card.X = at.X + off
	if card.X+card.W > b.W {
		card.X = at.X - off - card.W
	}
	card.X = max(0, min(card.X, b.W-card.W))
	card.Y = max(0, min(at.Y-card.H-tok.Space(1), b.H-card.H))
	if card.Y == 0 && card.X < at.X && card.X+card.W > at.X {
		card.Y = min(at.Y+off, max(0, b.H-card.H))
	}
	out.card = card
	y := card.Y + pad
	for n, l := range lines {
		x := card.X + pad
		if n == 0 {
			out.swatch = render.Point{X: x + dot, Y: y + capH/2 + gap}
			x += indent
		}
		base := y + capH + gap
		out.texts = append(out.texts, text3{s: l.name, x: x, y: base, bold: l.bold, col: l.col})
		if l.value != "" {
			out.texts = append(out.texts, text3{s: l.value, x: card.X + card.W - pad - render.MeasureUITextWidthSmall(l.value), y: base, col: l.col})
		}
		y += lineH
	}
	return out
}

func (s *Scatter3D) paintReadout(p painter, g geom3, tok theme.Tokens) {
	ro := s.readout(g, tok)
	if len(ro.texts) == 0 {
		return
	}
	p.roundedRect(ro.card, theme.ShapeRadius(s.Shape(), ro.card.W, ro.card.H), tok.InverseSurface)
	col := s.colorTable(tok)[s.colorRow(s.hover)*fadeSteps]
	p.circle(float64(ro.swatch.X), float64(ro.swatch.Y), float64(tok.Space(1)), col)
	for _, t := range ro.texts {
		if t.bold {
			p.textBold(t.s, t.x, t.y, t.col)
		} else {
			p.text(t.s, t.x, t.y, t.col)
		}
	}
}

// PaintedText implements core.TextPainter.
func (s *Scatter3D) PaintedText() []core.TextRun {
	b := s.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return nil
	}
	s.ensure()
	tok := theme.Active().Tokens
	g := s.geometry()
	var out []core.TextRun
	add := func(ts []text3, fill color.RGBA) {
		for _, t := range ts {
			box := t.box()
			nw, nh := box.W, box.H
			box.X, box.Y = box.X+b.X, box.Y+b.Y
			out = append(out, core.TextRun{Text: t.s, Box: box.Intersect(b), NaturalW: nw, NaturalH: nh, Color: t.col, Fill: fill})
		}
	}
	add(s.staticTexts(g, tok), s.ground(tok))
	if s.ShowTooltip && s.pts.has(s.hover) && rectValid(g.plot) {
		if pr := s.project(g); !isNaN32(pr.depth[s.hover]) {
			add(s.readout(g, tok).texts, tok.InverseSurface)
		}
	}
	return out
}
