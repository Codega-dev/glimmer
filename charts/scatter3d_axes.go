package charts

import (
	"image/color"
	"math"
	"slices"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ── The box ─────────────────────────────────────────────────────────────────

// line3 is a projected line of the box.
type line3 struct {
	x0, y0, x1, y1 float64
	edge           bool
}

// boxFrame is the ruled back of the box: the walls behind the points, never
// the ones in front of them, and the texts along the box's outline.
type boxFrame struct {
	lines []line3
	texts []text3
}

// axisTicks3 is how many gradations an axis aims for.
const axisTicks3 = 5

// axisTicks lists axis a's gradations inside the box.
func (p *points3) axisTicks(a int) []tick {
	f := p.axis[a]
	if f.Kind == data.KindTime {
		return timeTicks(time.UnixMilli(int64(p.lo[a])), time.UnixMilli(int64(p.hi[a])), axisTicks3, time.Local)
	}
	ts := linearTicks(p.lo[a], p.hi[a], axisTicks3, f.Unit)
	relabelTicks(ts, f.Format)
	return ts
}

// formatAxis3 is a coordinate as the read-out shows it.
func formatAxis3(f data.Field, v float64) string {
	if f.Kind == data.KindTime {
		return time.UnixMilli(int64(v)).Format("2 Jan 2006 15:04")
	}
	return formatFull(f.Format, v, f.Unit)
}

// backWalls returns, for each axis, which side of the box is behind the
// points as the camera stands: -1 or 1.
func (s *Scatter3D) backWalls() [3]float64 {
	eye := s.cam.eye()
	var w [3]float64
	for a := range w {
		w[a] = 1
		if eye[a] > 0 {
			w[a] = -1
		}
	}
	return w
}

// boxFrame projects the walls and lays their texts out.
func (s *Scatter3D) boxFrame(g geom3, tok theme.Tokens) boxFrame {
	var out boxFrame
	wall := s.backWalls()
	half := s.pts.half
	var ticks [3][]tick
	var at [3][]float64 // the ticks in scene units
	for a := range ticks {
		ticks[a] = s.pts.axisTicks(a)
		for _, t := range ticks[a] {
			at[a] = append(at[a], (t.value-(s.pts.lo[a]+s.pts.hi[a])/2)*s.pts.scale[a])
		}
	}
	add := func(p, q [3]float64, edge bool) {
		if l, ok := g.view.segment(p, q); ok {
			l.edge = edge
			out.lines = append(out.lines, l)
		}
	}
	for a := range wall {
		b, c := (a+1)%3, (a+2)%3
		var p, q [3]float64
		p[a], q[a] = wall[a]*half[a], wall[a]*half[a]
		for _, pair := range [2][2]int{{b, c}, {c, b}} {
			along, across := pair[0], pair[1]
			p[across], q[across] = -half[across], half[across]
			for _, v := range at[along] {
				p[along], q[along] = v, v
				add(p, q, false)
			}
			for _, side := range [2]float64{-1, 1} {
				p[along], q[along] = side*half[along], side*half[along]
				add(p, q, true)
			}
		}
	}
	for a := range ticks {
		out.texts = append(out.texts, s.axisTexts(a, wall, ticks[a], at[a], g, tok)...)
	}
	return out
}

// axisTexts sets axis a's tick labels and name along the edge of the box that
// lies on its outline: the floor's front edge for a horizontal axis, the
// leftmost upright one for the vertical. Labels that would run into one
// another, or out of the plot, are left out.
func (s *Scatter3D) axisTexts(a int, wall [3]float64, ticks []tick, at []float64, g geom3, tok theme.Tokens) []text3 {
	half := s.pts.half
	end := func(corner [3]float64, v float64) (x, y float64, ok bool) {
		corner[a] = v
		x, y, depth := g.view.project(corner)
		return x, y, depth > g.view.near()
	}
	var corner [3]float64
	if a == 2 {
		// The two outline edges, of which the one further left is labelled.
		corner = [3]float64{wall[0] * half[0], -wall[1] * half[1], 0}
		other := [3]float64{-wall[0] * half[0], wall[1] * half[1], 0}
		x1, _, _ := end(corner, 0)
		if x2, _, _ := end(other, 0); x2 < x1 {
			corner = other
		}
	} else {
		b := 1 - a
		corner[b] = -wall[b] * half[b]
		corner[2] = wall[2] * half[2]
	}
	x0, y0, ok0 := end(corner, -half[a])
	x1, y1, ok1 := end(corner, half[a])
	length := math.Hypot(x1-x0, y1-y0)
	if !ok0 || !ok1 || length < float64(tok.Space(10)) {
		return nil
	}
	// The way out of the box, square to the edge.
	nx, ny := (y1-y0)/length, -(x1-x0)/length
	cx, cy, _ := g.view.project([3]float64{})
	if nx*((x0+x1)/2-cx)+ny*((y0+y1)/2-cy) < 0 {
		nx, ny = -nx, -ny
	}
	st := chartPaletteFor(tok)
	h := float64(render.UICapHeightSmall())
	// place centres a text far enough out that its box clears the edge, and
	// returns how far out the text then reaches.
	place := func(v string, x, y, gap float64) (text3, float64) {
		w := float64(render.MeasureUITextWidthSmall(v))
		out := math.Abs(nx)*w/2 + math.Abs(ny)*h/2
		tx, ty := x+nx*(gap+out), y+ny*(gap+out)
		return text3{s: v, x: int(math.Round(tx - w/2)), y: int(math.Round(ty + h/2)), col: st.TickLabel}, gap + 2*out
	}
	inside := func(t text3) bool { return g.plot.ContainsRect(t.box()) }

	var out []text3
	gap := float64(tok.Space(1.5))
	deepest := gap
	var kept []render.Rect
	for i, tk := range ticks {
		x, y, ok := end(corner, at[i])
		if !ok {
			continue
		}
		t, reach := place(tk.label, x, y, gap)
		box := t.box()
		room := render.Rect{X: box.X - tok.Space(1), Y: box.Y, W: box.W + 2*tok.Space(1), H: box.H}
		if !inside(t) || slices.ContainsFunc(kept, room.Overlaps) {
			continue
		}
		kept = append(kept, box)
		out = append(out, t)
		deepest = math.Max(deepest, reach)
	}
	label := fitSmall(s.pts.axis[a].DisplayName(), int(math.Max(length, float64(tok.Space(30)))))
	name, _ := place(label, (x0+x1)/2, (y0+y1)/2, deepest+gap/2)
	name.col = st.AxisTitle
	if name.s != "" && inside(name) {
		out = append(out, name)
	}
	return out
}

// segment projects a line, cut where it passes the camera.
func (v view) segment(p, q [3]float64) (line3, bool) {
	depth := func(p [3]float64) float64 {
		for a := range p {
			p[a] -= v.target[a]
		}
		return v.dist - dot3(p, v.back)
	}
	near := v.near() * 1.01
	dp, dq := depth(p), depth(q)
	if dp < near && dq < near {
		return line3{}, false
	}
	cut := func(from, to [3]float64, df, dt float64) [3]float64 {
		t := (near - df) / (dt - df)
		for a := range from {
			from[a] += (to[a] - from[a]) * t
		}
		return from
	}
	if dp < near {
		p = cut(p, q, dp, dq)
	} else if dq < near {
		q = cut(q, p, dq, dp)
	}
	var l line3
	l.x0, l.y0, _ = v.project(p)
	l.x1, l.y1, _ = v.project(q)
	return l, true
}

func (f boxFrame) paint(p painter, tok theme.Tokens) {
	st := chartPaletteFor(tok)
	w := math.Max(1, float64(tok.Space(2))/8)
	for _, l := range f.lines {
		// Walls in perspective need a little more than a flat plot's grid to
		// read as planes.
		c := atOpacity(st.GridLine, 0x60)
		if l.edge {
			c = tok.OutlineVariant
		}
		p.line(l.x0, l.y0, l.x1, l.y1, w, c)
	}
}

// ── Markers ─────────────────────────────────────────────────────────────────

// placed3 is a marker in the plot: the outline of its ellipsoid, an ellipse
// of half-axes a and b turned by angle.
type placed3 struct {
	depth  float64
	x, y   float64
	a, b   float64
	angle  float64
	marker SphereMarker
}

// placedMarkers projects the markers, farthest first.
func (s *Scatter3D) placedMarkers(g geom3) []placed3 {
	var out []placed3
	v := g.view
	for _, m := range s.markers {
		at := s.pts.toScene(m.X, m.Y, m.Z)
		x, y, depth := v.project(at)
		if !(depth > v.near()) || !(m.Radius >= 0) {
			continue
		}
		// The outline of an ellipsoid with half-axes r along the scene's
		// axes, seen square on, is the ellipse of the matrix sum r² s sᵀ,
		// with s where each axis points on screen.
		var xx, xy, yy float64
		for a := range at {
			r := m.Radius * s.pts.scale[a] * v.focal / depth
			sx, sy := v.right[a]*r, -v.up[a]*r
			xx, xy, yy = xx+sx*sx, xy+sx*sy, yy+sy*sy
		}
		mid, dev := (xx+yy)/2, math.Hypot((xx-yy)/2, xy)
		out = append(out, placed3{
			depth: depth, x: x, y: y, marker: m,
			a: math.Sqrt(mid + dev), b: math.Sqrt(math.Max(mid-dev, 0)),
			angle: math.Atan2(2*xy, xx-yy) / 2,
		})
	}
	slices.SortStableFunc(out, func(p, q placed3) int {
		switch {
		case p.depth > q.depth:
			return -1
		case p.depth < q.depth:
			return 1
		}
		return 0
	})
	return out
}

const (
	// A marker is seen through: its fill leaves the points inside readable.
	markerFillAlpha = 0x28
	markerRimAlpha  = 0xB0
)

func (m placed3) color(tok theme.Tokens) color.RGBA { return m.marker.Color.Or(tok.OnSurface) }

// paint fills the marker's outline and draws its rim and its middle.
func (m placed3) paint(p painter, tok theme.Tokens) {
	c := m.color(tok)
	w := float64(tok.Space(2)) / 5
	p.circle(m.x, m.y, w*1.5, render.WithAlpha(c, markerRimAlpha))
	if m.a < 1 {
		return
	}
	path := ellipsePath(p.x(m.x), p.y(m.y), m.a, m.b, m.angle)
	p.s.Fill(path, render.WithAlpha(c, markerFillAlpha))
	p.s.Stroke(path, w, render.WithAlpha(c, markerRimAlpha))
}

// ellipsePath is a turned ellipse in sides short enough to look round.
func ellipsePath(cx, cy, a, b, angle float64) *canvas.Path {
	sin, cos := math.Sincos(angle)
	n := min(max(int(4*math.Sqrt(a)), 24), 240)
	var path canvas.Path
	for i := 0; i < n; i++ {
		v, u := math.Sincos(2 * math.Pi * float64(i) / float64(n))
		x, y := float32(cx+u*a*cos-v*b*sin), float32(cy+u*a*sin+v*b*cos)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return &path
}

// markerTexts names the markers over their outlines.
func (s *Scatter3D) markerTexts(g geom3, tok theme.Tokens) []text3 {
	var out []text3
	for _, m := range s.placedMarkers(g) {
		if m.marker.Label == "" {
			continue
		}
		label := fitSmall(m.marker.Label, g.plot.W/2)
		sin, cos := math.Sincos(m.angle)
		top := math.Hypot(m.a*sin, m.b*cos)
		t := text3{s: label, x: int(m.x) - render.MeasureUITextWidthSmall(label)/2, y: int(m.y-top) - tok.Space(1.5), col: tok.OnSurface}
		if g.plot.ContainsRect(t.box()) {
			out = append(out, t)
		}
	}
	return out
}

// ── Legend ──────────────────────────────────────────────────────────────────

// legend3 is one laid-out key entry; the last may stand for the ones that do
// not fit, with group -1.
type legend3 struct {
	group int
	label string
	rect  render.Rect
}

// hasLegend reports whether the points' colours need a key.
func (s *Scatter3D) hasLegend() bool { return len(s.pts.groups) > 1 || s.rampShown() }

// rampShown reports whether colour stands for a number with a range to show.
func (s *Scatter3D) rampShown() bool { return s.pts.value != nil && s.pts.vLo <= s.pts.vHi }

func (s *Scatter3D) legendMetrics() (dot, gap, lineH int) {
	tk := theme.Active().Tokens
	return tk.Space(1), spaceOr(tk, s.LegendGapMult, 2), render.UITextHeightSmall
}

// legendItems lays the groups out from (0, 0) in rows of the given width.
func (s *Scatter3D) legendItems(width int) []legend3 {
	if len(s.pts.groups) < 2 {
		return nil
	}
	dot, gap, lineH := s.legendMetrics()
	var out []legend3
	x, y := 0, 0
	for i, gr := range s.pts.groups {
		label := fitSmall(gr.name, width-2*dot-gap/2)
		w := 2*dot + gap/2 + render.MeasureUITextWidthSmall(label) + gap
		if x > 0 && x+w-gap > width {
			x, y = 0, y+lineH+gap
		}
		out = append(out, legend3{group: i, label: label, rect: render.Rect{X: x, Y: y, W: w, H: lineH}})
		x += w
	}
	return out
}

func (s *Scatter3D) legendRowsNeeded(width int) int {
	items := s.legendItems(width)
	if len(items) == 0 {
		return 1
	}
	_, gap, lineH := s.legendMetrics()
	return items[len(items)-1].rect.Y/(lineH+gap) + 1
}

// legendEntries places the key in its rect. Painting, hit-testing and
// PaintedText all read it.
func (s *Scatter3D) legendEntries(g geom3) []legend3 {
	if g.legend.H <= 0 {
		return nil
	}
	items := s.legendItems(g.legend.W)
	fit := len(items)
	for fit > 0 && items[fit-1].rect.Bottom() > g.legend.H {
		fit--
	}
	if fit < len(items) && fit > 1 {
		// The last entry that fits makes room for the count of the others.
		fit--
		it := items[fit]
		it.group = -1
		it.label = "+" + FormatValue(float64(len(items)-fit), "") + " more"
		it.rect.W = render.MeasureUITextWidthSmall(it.label)
		items = append(items[:fit:fit], it)
	} else {
		items = items[:fit]
	}
	for i := range items {
		items[i].rect.X += g.legend.X
		items[i].rect.Y += g.legend.Y
	}
	return items
}

// legendHit maps a local point to the group whose key entry it is on, or -1.
func (s *Scatter3D) legendHit(g geom3, p render.Point) int {
	for _, e := range s.legendEntries(g) {
		if localIn(e.rect, p) {
			return e.group
		}
	}
	return -1
}

func (s *Scatter3D) legendTexts(g geom3, tok theme.Tokens) []text3 {
	if g.legend.H <= 0 {
		return nil
	}
	st := chartPaletteFor(tok)
	dot, gap, _ := s.legendMetrics()
	capH := render.UICapHeightSmall()
	var out []text3
	for _, e := range s.legendEntries(g) {
		t := text3{s: e.label, x: e.rect.X, y: e.rect.Y + capH, col: st.LegendText}
		if e.group < 0 {
			t.col = tok.OnSurfaceVariant
		} else {
			t.x += 2*dot + gap/2
			if s.hidden[s.pts.groups[e.group].name] {
				t.col = render.WithAlpha(t.col, 0x70)
			}
		}
		out = append(out, t)
	}
	if s.rampShown() {
		name, lo, hi, _ := s.rampLayout(g, tok)
		out = append(out, name, lo, hi)
	}
	return out
}

// rampLayout sets the colour ramp's key in one line: the column's name, its
// lowest value, the ramp, its highest.
func (s *Scatter3D) rampLayout(g geom3, tok theme.Tokens) (name, lo, hi text3, bar render.Rect) {
	_, gap, _ := s.legendMetrics()
	st := chartPaletteFor(tok)
	capH := render.UICapHeightSmall()
	y := g.legend.Y + capH
	name = text3{s: fitSmall(s.pts.colorOf.DisplayName(), g.legend.W/3), x: g.legend.X, y: y, col: st.LegendText}
	lo = text3{s: formatAxis3(s.pts.colorOf, s.pts.vLo), x: name.x + name.box().W + 2*gap, y: y, col: st.TickLabel}
	bar = render.Rect{X: lo.x + lo.box().W + gap, Y: g.legend.Y, H: capH}
	hi = text3{s: formatAxis3(s.pts.colorOf, s.pts.vHi), y: y, col: st.TickLabel}
	bar.W = max(0, min(tok.Space(30), g.legend.X+g.legend.W-hi.box().W-gap-bar.X))
	hi.x = bar.X + bar.W + gap
	return name, lo, hi, bar
}

func (s *Scatter3D) paintLegend(p painter, g geom3, tok theme.Tokens) {
	if g.legend.H <= 0 {
		return
	}
	dot, gap, _ := s.legendMetrics()
	capH := render.UICapHeightSmall()
	for _, e := range s.legendEntries(g) {
		if e.group < 0 {
			continue
		}
		r := e.rect
		if e.group == s.legHot {
			hot := render.ApplyStateLayer(s.ground(tok), tok.OnSurface, render.StateHoverOpacity)
			p.roundedRect(render.Rect{X: r.X - gap/4, Y: r.Y, W: r.W - gap/2, H: r.H}, r.H/2, hot)
		}
		name := s.pts.groups[e.group].name
		col := s.GroupColor(name)
		if s.hidden[name] {
			col = render.WithAlpha(col, 0x50)
		}
		p.circle(float64(r.X+dot), float64(r.Y+capH/2), float64(dot), col)
	}
	if s.rampShown() {
		_, _, _, bar := s.rampLayout(g, tok)
		ground := s.ground(tok)
		for i := 0; i < rampSteps; i++ {
			from, to := bar.X+bar.W*i/rampSteps, bar.X+bar.W*(i+1)/rampSteps
			if to > from {
				p.rects([]render.Rect{{X: from, Y: bar.Y, W: to - from, H: bar.H}}, rampColor(tok, ground, float64(i)/(rampSteps-1)))
			}
		}
	}
}

// ── Text ────────────────────────────────────────────────────────────────────

// fitSmall cuts v to maxW in the small face.
func fitSmall(v string, maxW int) string {
	return render.FitRichTextWithEllipsis(v, maxW, render.UITextSmallAttr())
}

// foldText folds v into at most lines lines of the small face, the last one
// cut when more follows. Line breaks count as spaces: a read-out shows the
// beginning of a text, not its layout.
func foldText(v string, maxW, lines int) []string {
	const most = 600 // runes: more than any card shows
	runes := make([]rune, 0, most)
	space := true
	cut := false
	for _, r := range v {
		if r == '\n' || r == '\r' || r == '\t' {
			r = ' '
		}
		if r == ' ' && space {
			continue
		}
		space = r == ' '
		if len(runes) == most {
			cut = true
			break
		}
		runes = append(runes, r)
	}
	offsets := render.RichTextPrefixOffsets(string(runes), render.UITextSmallAttr())
	widths := make([]int, len(runes))
	for i := range widths {
		if i+1 < len(offsets) {
			widths[i] = offsets[i+1] - offsets[i]
		}
	}
	wrapped := render.WrapTextWidths(runes, widths, maxW)
	var out []string
	for i, l := range wrapped {
		if i == lines-1 && (len(wrapped) > lines || cut) {
			rest := string(runes[l.RuneStart:min(l.RuneEnd+8, len(runes))])
			out = append(out, fitSmall(rest+"…", maxW))
			break
		}
		if t := string(runes[l.RuneStart:l.RuneEnd]); t != "" {
			out = append(out, t)
		}
	}
	return out
}
