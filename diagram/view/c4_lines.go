package view

import (
	"math"
	"strings"

	"github.com/ricochet2200/glimmer/render"
)

// c4LabelRoom is the room a label takes beside the boxes, in world units: its
// size at zoom 1 or at the least zoom, whichever is larger, so that a diagram
// scaled to fit a narrow page stays as clean as it is at full size. Both are even.
func c4LabelRoom(label string, lineH int) (w, h int) {
	least := func(v int) int { return int(math.Ceil(float64(v) / c4LeastZoom)) }
	lines := strings.Split(label, "\n")
	for _, ln := range lines {
		w = max(w, render.MeasureUITextWidth(ln), least(render.MeasureUITextZoomed(ln, c4LeastText)))
	}
	h = len(lines) * max(lineH, least(int(math.Round(float64(lineH)*c4LeastText))))
	return w + w%2, h + h%2
}

// extent is the stretch r takes on an axis: 0 for x, 1 for y.
func extent(r render.Rect, axis int) c4Span {
	if axis == 0 {
		return c4Span{r.X, r.Right()}
	}
	return c4Span{r.Y, r.Bottom()}
}

func coord(p render.Point, axis int) int {
	if axis == 0 {
		return p.X
	}
	return p.Y
}

func withCoord(p render.Point, axis, v int) render.Point {
	if axis == 0 {
		p.X = v
	} else {
		p.Y = v
	}
	return p
}

// without is the parts of spans that lie outside the open stretch lo..hi.
func without(spans []c4Span, lo, hi int) []c4Span {
	if hi <= lo {
		return spans
	}
	out := spans[:0:0]
	for _, s := range spans {
		if s.hi <= lo || s.lo >= hi {
			out = append(out, s)
			continue
		}
		if s.lo <= lo {
			out = append(out, c4Span{s.lo, lo})
		}
		if s.hi >= hi {
			out = append(out, c4Span{hi, s.hi})
		}
	}
	return out
}

// c4Facing is a pair of boxes that stand side by side or one above the other.
type c4Facing struct {
	axis  int       // the axis a line between them runs along
	a, b  *c4Item   // the lesser first
	spans []c4Span  // where a line between them may run, on the other axis
	gap   c4Span    // the room between them on axis
	share int       // how far their sides overlap
	sides [2]c4Side // of a and b
}

// facing finds how a and b face each other. ok is false when they do not, when
// one holds the other, or when no line between them would be clear of the other
// boxes, headings and borders.
func (r *c4Router) facing(a, b *c4Item) (f c4Facing, ok bool) {
	if a.within(b) || b.within(a) {
		return f, false
	}
	found := false
	for axis := range 2 {
		ea, eb := extent(a.rect, axis), extent(b.rect, axis)
		f = c4Facing{axis: axis, a: a, b: b}
		if eb.hi <= ea.lo {
			f.a, f.b, ea, eb = b, a, eb, ea
		}
		if ea.hi >= eb.lo {
			continue
		}
		f.gap = c4Span{ea.hi, eb.lo}
		sa, sb := extent(f.a.rect, 1-axis), extent(f.b.rect, 1-axis)
		if f.share = min(sa.hi, sb.hi) - max(sa.lo, sb.lo); f.share <= 0 {
			continue
		}
		f.sides = [2]c4Side{c4Right, c4Left}
		if axis == 1 {
			f.sides = [2]c4Side{c4Bottom, c4Top}
		}
		for _, p := range f.a.spans[f.sides[0]] {
			for _, q := range f.b.spans[f.sides[1]] {
				if lo, hi := max(sa.lo+p.lo, sb.lo+q.lo), min(sa.lo+p.hi, sb.lo+q.hi); lo <= hi {
					f.spans = append(f.spans, c4Span{lo, hi})
				}
			}
		}
		found = true
		break
	}
	if !found {
		return f, false
	}
	r.clearGap(&f)
	return f, len(f.spans) > 0
}

// facingBorder is how a boundary faces a box inside it, from each side it can: a
// line then runs from the box to the border inside the boundary. The lower
// border comes first, for a label takes the least room there.
func (r *c4Router) facingBorder(a, b *c4Item) (out []c4Facing) {
	if a.within(b) {
		a, b = b, a
	}
	if a == b || !b.within(a) || r.fixed {
		return nil
	}
	for _, side := range [3]c4Side{c4Bottom, c4Right, c4Left} {
		f := c4Facing{axis: 1, a: b, b: a}
		if side != c4Bottom {
			f.axis = 0
		}
		f.gap = c4Span{extent(b.rect, f.axis).hi, extent(a.rect, f.axis).hi}
		if side == c4Left {
			f.a, f.b, f.gap = a, b, c4Span{a.rect.X, b.rect.X}
		}
		start := extent(b.rect, 1-f.axis).lo
		for _, sp := range b.spans[side] {
			f.spans = append(f.spans, c4Span{start + sp.lo, start + sp.hi})
		}
		if r.clearGap(&f); len(f.spans) > 0 {
			out = append(out, f)
		}
	}
	return out
}

// clearGap takes out of f.spans the places where a line across the gap would
// meet a box or a heading, or run along a border.
func (r *c4Router) clearGap(f *c4Facing) {
	between := func(box render.Rect, d int) {
		if e := extent(box, f.axis); e.lo < f.gap.hi && e.hi > f.gap.lo {
			x := extent(box, 1-f.axis)
			f.spans = without(f.spans, x.lo-d, x.hi+d)
		}
	}
	for _, it := range r.items {
		switch {
		case it == f.a || it == f.b:
		case !it.group:
			between(it.rect, r.sep.card)
		default:
			between(it.title, r.sep.title)
			for i, s := range borders(it.rect) {
				if i/2 == 1-f.axis {
					between(render.Rect{X: s[0].X, Y: s[0].Y, W: s[1].X - s[0].X, H: s[1].Y - s[0].Y}, r.sep.border)
				}
			}
		}
	}
}

// c4MinShare is how far two sides must overlap for the boxes to count as facing
// each other, in routing steps.
const c4MinShare = 2

// faceToFace joins the boxes that face each other by straight lines, all the
// relations of a pair side by side and far enough apart for their labels. A
// relation there is no room for is left to the grid.
func (r *c4Router) faceToFace() {
	done := map[*c4Line]bool{}
	for i, l := range r.lines {
		if done[l] || l.from == l.to {
			continue
		}
		var all []*c4Line
		for _, o := range r.lines[i:] {
			if (o.from == l.from && o.to == l.to) || (o.from == l.to && o.to == l.from) {
				all, done[o] = append(all, o), true
			}
		}
		f, ok := r.facing(l.from, l.to)
		if ok {
			r.clearLines(&f)
			// One line is straight even when its label has no room on it.
			for n := len(all); n > 0 && !r.abreast(f, all[:n], n > 1); n-- {
			}
			continue
		}
		for _, f := range r.facingBorder(l.from, l.to) {
			if r.clearLines(&f); r.abreast(f, all, true) {
				break
			}
		}
	}
}

// clearLines takes out of f.spans what is too near the lines already drawn across
// the gap and their labels.
func (r *c4Router) clearLines(f *c4Facing) {
	for _, o := range r.lines {
		for k := 0; k+1 < len(o.pts); k++ {
			if e := extent(legRect(o.pts[k], o.pts[k+1]), f.axis); o.leg(k) == f.axis && e.lo < f.gap.hi+r.sep.step && e.hi > f.gap.lo-r.sep.step {
				c := coord(o.pts[k], 1-f.axis)
				f.spans = without(f.spans, c-r.sep.step, c+r.sep.step)
			}
		}
		if o.seg < 0 {
			continue
		}
		if e := extent(o.box(), f.axis); e.lo < f.gap.hi && e.hi > f.gap.lo {
			x := extent(o.box(), 1-f.axis)
			f.spans = without(f.spans, x.lo-r.sep.labelLine, x.hi+r.sep.labelLine)
		}
	}
}

// abreast draws the lines of one facing pair beside each other, if they fit
// with their labels. The labels stand in one rank when the lines have room to
// be a label's breadth apart, else in as few ranks along the lines as it takes
// for each to clear the neighbouring lines. With strict, lines without room for
// every label are not drawn.
func (r *c4Router) abreast(f c4Facing, lines []*c4Line, strict bool) bool {
	n, s := len(lines), r.sep
	breadth := func(l *c4Line) int {
		if f.axis == 0 {
			return l.h
		}
		return l.w
	}
	for ranks := 1; ranks <= n; ranks++ {
		at := make([]int, n)
		for _, snapped := range []bool{true, false} {
			for i := range lines {
				at[i] = 0
				for j := range i {
					need := s.step
					if bi, bj := breadth(lines[i]), breadth(lines[j]); i%ranks == j%ranks && bi > 0 && bj > 0 {
						need = max(need, (bi+bj)/2+s.labelLabel)
					} else if m := max(bi, bj); m > 0 {
						need = max(need, m/2+s.labelLine)
					}
					if snapped {
						need = (need + s.step - 1) / s.step * s.step
					}
					at[i] = max(at[i], at[j]+need)
				}
			}
			start, ok := r.seat(f, at[n-1], snapped)
			if !ok {
				continue
			}
			for i, l := range lines {
				p := withCoord(withCoord(render.Point{}, f.axis, f.gap.lo), 1-f.axis, start+at[i])
				q := withCoord(p, f.axis, f.gap.hi)
				if l.from == f.b {
					p, q = q, p
				}
				l.pts, l.straight = []render.Point{p, q}, true
			}
			fit := true
			for i, l := range lines {
				size := f.gap.hi - f.gap.lo
				r.setLabelNear(l, f.gap.lo+size*(2*(i%ranks)+1)/(2*ranks))
				fit = fit && (l.seg >= 0 || l.w == 0)
			}
			if !fit && strict {
				for _, l := range lines {
					l.pts, l.seg, l.straight = nil, -1, false
				}
				continue
			}
			for _, l := range lines {
				r.commit(l)
			}
			return true
		}
	}
	return false
}

// seat picks where the first of some lines width apart in all runs: as near the
// middle of the widest span as it can, on a grid track when snapped.
func (r *c4Router) seat(f c4Facing, width int, snapped bool) (int, bool) {
	origin := r.grid.x0
	if f.axis == 0 {
		origin = r.grid.y0
	}
	best, size := 0, -1
	for _, sp := range f.spans {
		if sp.hi-sp.lo < width || sp.hi-sp.lo <= size {
			continue
		}
		at := (sp.lo + sp.hi - width) / 2
		if snapped {
			step := r.sep.step
			t := floorTo(at-origin+step/2, step) + origin
			if t < sp.lo {
				t += step
			}
			if t+width > sp.hi {
				t -= step
			}
			if t < sp.lo || t+width > sp.hi {
				continue
			}
			at = t
		}
		best, size = at, sp.hi-sp.lo
	}
	return best, size >= 0
}

// labelRoom is where the middle of l's label may be on leg seg, along it: with
// line to be seen on both sides and clear of every box, heading, border, other
// line and other label.
func (r *c4Router) labelRoom(l *c4Line, seg int) []c4Span {
	axis, s := l.leg(seg), r.sep
	a, b := coord(l.pts[seg], axis), coord(l.pts[seg+1], axis)
	ma, mb := s.endBend, s.endBend
	end := func(head bool) int {
		if head {
			return s.endHead
		}
		return s.endPlain
	}
	if seg == 0 {
		ma = end(l.head[0])
	}
	if seg == len(l.pts)-2 {
		mb = end(l.head[1])
	}
	if a > b {
		a, b, ma, mb = b, a, mb, ma
	}
	half, side := l.w/2, l.h/2
	if axis == 1 {
		half, side = side, half
	}
	if b-mb-half < a+ma+half {
		return nil
	}
	room := []c4Span{{a + ma + half, b - mb - half}}
	at := coord(l.pts[seg], 1-axis)
	avoid := func(x, y render.Point, d int) {
		p, q := withOrder(coord(x, 1-axis), coord(y, 1-axis))
		if p-d < at+side && q+d > at-side {
			u, v := withOrder(coord(x, axis), coord(y, axis))
			room = without(room, u-d-half, v+d+half)
		}
	}
	avoidBox := func(b render.Rect, d int) {
		avoid(render.Point{X: b.X, Y: b.Y}, render.Point{X: b.Right(), Y: b.Bottom()}, d)
	}
	for _, it := range r.items {
		if !it.group {
			avoidBox(it.rect, s.labelCard)
			continue
		}
		avoidBox(it.title, s.labelTitle)
		for _, b := range borders(it.rect) {
			avoid(b[0], b[1], s.labelBorder)
		}
	}
	for _, o := range r.lines {
		for i := 0; i+1 < len(o.pts); i++ {
			if o != l || i != seg {
				avoid(o.pts[i], o.pts[i+1], s.labelLine)
			}
		}
		if o != l && o.seg >= 0 {
			avoidBox(o.box(), s.labelLabel)
		}
	}
	return room
}

func withOrder(a, b int) (int, int) { return min(a, b), max(a, b) }

// nearest is the point of spans closest to v.
func nearest(spans []c4Span, v int) (at int, ok bool) {
	for _, s := range spans {
		if c := min(max(v, s.lo), s.hi); !ok || abs(c-v) < abs(at-v) {
			at, ok = c, true
		}
	}
	return at, ok
}

// setLabelNear puts l's label on its only leg as near v as there is room.
func (r *c4Router) setLabelNear(l *c4Line, v int) {
	if l.w == 0 {
		return
	}
	if at, ok := nearest(r.labelRoom(l, 0), v); ok {
		l.seg, l.label = 0, withCoord(l.pts[0], l.leg(0), at)
	}
}

// setLabel puts l's label on one of its legs: near the middle of the line and of
// the leg, on a level leg rather than a plumb one, which the label would push the
// cards beside it apart for.
func (r *c4Router) setLabel(l *c4Line) {
	l.seg = -1
	if l.w == 0 || len(l.pts) < 2 {
		return
	}
	total := 0
	for i := 0; i+1 < len(l.pts); i++ {
		total += abs(l.pts[i+1].X-l.pts[i].X) + abs(l.pts[i+1].Y-l.pts[i].Y)
	}
	best, before := 0, 0
	for i := 0; i+1 < len(l.pts); i++ {
		axis := l.leg(i)
		a, b := coord(l.pts[i], axis), coord(l.pts[i+1], axis)
		at, ok := nearest(r.labelRoom(l, i), (a+b)/2)
		if ok {
			c := abs(before+abs(at-a)-total/2) + abs(at-(a+b)/2)
			if axis == 1 {
				c += l.w / 2
			} else {
				c += l.h / 2
			}
			if l.seg < 0 || c < best {
				l.seg, l.label, best = i, withCoord(l.pts[i], axis, at), c
			}
		}
		before += abs(b - a)
	}
}

// middleLabel moves a leg of l that does not end at a box a few steps aside when
// that gives its label a place there and the label has none, or one out of the
// middle half of the line.
func (r *c4Router) middleLabel(l *c4Line) {
	off := func() int {
		total, at := 0, 0
		for i := 0; i+1 < len(l.pts); i++ {
			if i == l.seg {
				at = total + abs(l.label.X-l.pts[i].X) + abs(l.label.Y-l.pts[i].Y)
			}
			total += abs(l.pts[i+1].X-l.pts[i].X) + abs(l.pts[i+1].Y-l.pts[i].Y)
		}
		return max(abs(at-total/2)-total/4, 0)
	}
	if l.w == 0 || len(l.pts) < 4 || (l.seg >= 0 && off() == 0) {
		return
	}
	kept := *l
	for d := 1; d <= 4; d++ {
		for k := 1; k < len(kept.pts)-2; k++ {
			for _, by := range [2]int{d * r.sep.step, -d * r.sep.step} {
				axis := 1 - kept.leg(k)
				pts := append([]render.Point(nil), kept.pts...)
				pts[k] = withCoord(pts[k], axis, coord(pts[k], axis)+by)
				pts[k+1] = withCoord(pts[k+1], axis, coord(pts[k+1], axis)+by)
				if !sameWay(kept.pts, pts) || !r.clearRoute(l, pts, true) {
					continue
				}
				l.pts = pts
				if r.setLabel(l); l.seg == k && off() == 0 {
					return
				}
			}
		}
	}
	*l = kept
}

// sameWay reports whether every leg of b runs the way that leg of a does.
func sameWay(a, b []render.Point) bool {
	for i := 0; i+1 < len(a); i++ {
		if (a[i].X < a[i+1].X) != (b[i].X < b[i+1].X) || (a[i].X > a[i+1].X) != (b[i].X > b[i+1].X) ||
			(a[i].Y < a[i+1].Y) != (b[i].Y < b[i+1].Y) || (a[i].Y > a[i+1].Y) != (b[i].Y > b[i+1].Y) {
			return false
		}
	}
	return true
}

// centreLabel moves l's label to the middle of its leg, or as near it as the
// finished picture has room.
func (r *c4Router) centreLabel(l *c4Line) {
	if l.seg < 0 {
		return
	}
	axis := l.leg(l.seg)
	mid := (coord(l.pts[l.seg], axis) + coord(l.pts[l.seg+1], axis)) / 2
	if at, ok := nearest(r.labelRoom(l, l.seg), mid); ok {
		l.label = withCoord(l.label, axis, at)
	}
}

// loop draws a relation of a box to itself: out of a side and back into it round
// the label, or round a corner when the side is too short.
func (r *c4Router) loop(l *c4Line) {
	for _, crossing := range [2]bool{false, true} {
		if r.loopRound(l, crossing); l.pts != nil {
			return
		}
	}
	// A crowded box: from any side to the next, however the grid can.
	on := func(side c4Side) (out []c4Port) {
		for _, p := range r.ports[l.from] {
			if p.side == side {
				out = append(out, p)
			}
		}
		return out
	}
	for _, onTop := range [2]bool{false, true} {
		best := 0
		for _, a := range [2]c4Side{c4Top, c4Bottom} {
			for _, b := range [2]c4Side{c4Right, c4Left} {
				if pts, cost := r.grid.route(on(a), on(b), l.to.rect, grown(l.to.rect, l.w+8*r.sep.card), onTop); pts != nil && (l.pts == nil || cost < best) {
					l.pts, l.onTop, best = pts, onTop, cost
				}
			}
		}
		if l.pts != nil {
			r.setLabel(l)
			return
		}
	}
}

// legRect is the rectangle of no breadth that the leg from a to b is.
func legRect(a, b render.Point) render.Rect {
	return render.Rect{X: min(a.X, b.X), Y: min(a.Y, b.Y), W: abs(b.X - a.X), H: abs(b.Y - a.Y)}
}

// clearRoute reports whether pts, a route of l, keeps its distance from every box,
// heading, border, label and other line, and, unless crossing, crosses none.
func (r *c4Router) clearRoute(l *c4Line, pts []render.Point, crossing bool) bool {
	for i := 0; i+1 < len(pts); i++ {
		var from, to *c4Item
		if i == 0 {
			from = l.from
		}
		if i == len(pts)-2 {
			to = l.to
		}
		if !r.open(pts[i], pts[i+1], from, to) {
			return false
		}
		line := legRect(pts[i], pts[i+1])
		for _, o := range r.lines {
			if o == l {
				continue
			}
			if o.seg >= 0 && meets(line, grown(o.box(), r.sep.labelLine)) {
				return false
			}
			for k := 0; k+1 < len(o.pts); k++ {
				if o.leg(k) == 0 == (line.H == 0) && meets(line, grown(legRect(o.pts[k], o.pts[k+1]), r.sep.step)) ||
					!crossing && legsCross(pts[i], pts[i+1], o.pts[k], o.pts[k+1]) {
					return false
				}
			}
		}
	}
	return true
}

// loopRound is loop with or without leave to cross other lines.
func (r *c4Router) loopRound(l *c4Line, crossing bool) {
	b, s := l.from.rect, r.sep
	clear := func(pts []render.Point) bool { return r.clearRoute(l, pts, crossing) }
	out := max(s.card, l.w/2+s.labelCard)
	tall := max(l.h+2*s.endBend, s.step)
	for _, side := range [2]c4Side{c4Right, c4Left} {
		x, reach := b.Right(), b.Right()+out
		if side == c4Left {
			x, reach = b.X, b.X-out
		}
		for _, sp := range l.from.spans[side] {
			for y := b.Y + sp.lo; y+tall <= b.Y+sp.hi; y += s.step / 4 {
				y1 := y + tall
				pts := []render.Point{{X: x, Y: y}, {X: reach, Y: y}, {X: reach, Y: y1}, {X: x, Y: y1}}
				if clear(pts) {
					l.pts = pts
					if r.setLabel(l); l.seg == 1 || l.w == 0 {
						return
					}
					l.pts, l.seg = nil, -1
				}
			}
		}
	}
	// Round a corner: up from the top (or down from the foot) and into a side.
	for lane := range 8 {
		for _, down := range [2]bool{false, true} {
			for _, side := range [2]c4Side{c4Right, c4Left} {
				x, reach := b.Right(), b.Right()+out+lane*s.step
				if side == c4Left {
					x, reach = b.X, b.X-out-lane*s.step
				}
				y, far, flat := b.Y, b.Y-s.card-lane*s.step, c4Top
				if down {
					y, far, flat = b.Bottom(), b.Bottom()+s.card+lane*s.step, c4Bottom
				}
				for _, p := range l.from.spans[flat] {
					for _, q := range l.from.spans[side] {
						px, qy := b.X+p.hi, b.Y+q.lo
						if side == c4Left {
							px = b.X + p.lo
						}
						if down {
							qy = b.Y + q.hi
						}
						pts := []render.Point{{X: px, Y: y}, {X: px, Y: far}, {X: reach, Y: far}, {X: reach, Y: qy}, {X: x, Y: qy}}
						if clear(pts) {
							l.pts = pts
							if r.setLabel(l); l.seg >= 0 || l.w == 0 {
								return
							}
							l.pts, l.seg = nil, -1
						}
					}
				}
			}
		}
	}
}
