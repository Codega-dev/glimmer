package view

import (
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/render"
)

// labelRoomFor is the room a label takes beside the boxes, in world units: its
// size at zoom 1 or at the least zoom, whichever is larger, so that a diagram
// scaled to fit a narrow page stays as clean as it is at full size. Both are even.
func labelRoomFor(label string, lineH int) (w, h int) {
	least := func(v int) int { return int(math.Ceil(float64(v) / leastZoom)) }
	lines := strings.Split(label, "\n")
	for _, ln := range lines {
		w = max(w, render.MeasureUITextWidth(ln), least(render.MeasureUITextZoomed(ln, leastText)))
	}
	h = len(lines) * max(lineH, least(int(math.Round(float64(lineH)*leastText))))
	return w + w%2, h + h%2
}

// extent is the stretch r takes on an axis: 0 for x, 1 for y.
func extent(r render.Rect, axis int) routeSpan {
	if axis == 0 {
		return routeSpan{r.X, r.Right()}
	}
	return routeSpan{r.Y, r.Bottom()}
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
func without(spans []routeSpan, lo, hi int) []routeSpan {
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
			out = append(out, routeSpan{s.lo, lo})
		}
		if s.hi >= hi {
			out = append(out, routeSpan{hi, s.hi})
		}
	}
	return out
}

// routeFacing is a pair of boxes that stand side by side or one above the other.
type routeFacing struct {
	axis  int          // the axis a line between them runs along
	a, b  *routeBox    // the lesser first
	spans []routeSpan  // where a line between them may run, on the other axis
	gap   routeSpan    // the room between them on axis
	share int          // how far their sides overlap
	sides [2]routeSide // of a and b
}

// facing finds how a and b face each other. ok is false when they do not, when
// one holds the other, or when no line between them would be clear of the other
// boxes, headings and borders.
func (r *router) facing(a, b *routeBox) (f routeFacing, ok bool) {
	if a.within(b) || b.within(a) {
		return f, false
	}
	found := false
	for axis := range 2 {
		ea, eb := extent(a.rect, axis), extent(b.rect, axis)
		f = routeFacing{axis: axis, a: a, b: b}
		if eb.hi <= ea.lo {
			f.a, f.b, ea, eb = b, a, eb, ea
		}
		if ea.hi >= eb.lo {
			continue
		}
		f.gap = routeSpan{ea.hi, eb.lo}
		sa, sb := extent(f.a.rect, 1-axis), extent(f.b.rect, 1-axis)
		if f.share = min(sa.hi, sb.hi) - max(sa.lo, sb.lo); f.share <= 0 {
			continue
		}
		f.sides = [2]routeSide{sideRight, sideLeft}
		if axis == 1 {
			f.sides = [2]routeSide{sideBottom, sideTop}
		}
		for _, p := range f.a.spans[f.sides[0]] {
			for _, q := range f.b.spans[f.sides[1]] {
				if lo, hi := max(sa.lo+p.lo, sb.lo+q.lo), min(sa.lo+p.hi, sb.lo+q.hi); lo <= hi {
					f.spans = append(f.spans, routeSpan{lo, hi})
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

// facingOf is facing for the boxes of l, held to the places l may meet them.
func (r *router) facingOf(l *routeLine) (f routeFacing, ok bool) {
	if f, ok = r.facing(l.from, l.to); !ok {
		return f, false
	}
	for end, it := range [2]*routeBox{l.from, l.to} {
		side := f.sides[0]
		if it == f.b {
			side = f.sides[1]
		}
		if l.beside[end] != nil {
			f.spans = common(f.spans, l.besideSpans(end, side))
		}
	}
	return f, len(f.spans) > 0
}

// besideSpans is where on side l may meet the group at one of its ends, when it
// has to meet it beside a box.
func (l *routeLine) besideSpans(end int, side routeSide) (out []routeSpan) {
	b := l.beside[end]
	start := extent(b.rect, 1-int(side)/2).lo
	for _, sp := range b.spans[side] {
		out = append(out, routeSpan{start + sp.lo, start + sp.hi})
	}
	return out
}

// besideAt reports whether l may meet side of its box at coordinate v.
func (l *routeLine) besideAt(end int, side routeSide, v int) bool {
	if l.beside[end] == nil {
		return true
	}
	for _, sp := range l.besideSpans(end, side) {
		if v >= sp.lo && v <= sp.hi {
			return true
		}
	}
	return false
}

// common is what two lists of stretches share.
func common(a, b []routeSpan) (out []routeSpan) {
	for _, x := range a {
		for _, y := range b {
			if lo, hi := max(x.lo, y.lo), min(x.hi, y.hi); lo <= hi {
				out = append(out, routeSpan{lo, hi})
			}
		}
	}
	return out
}

// facingBorder is how a group faces a box inside it, from each side it can: a
// line then runs from the box to the border inside the group. The lower
// border comes first, for a label takes the least room there.
func (r *router) facingBorder(a, b *routeBox) (out []routeFacing) {
	if a.within(b) {
		a, b = b, a
	}
	if a == b || !b.within(a) || r.fixed {
		return nil
	}
	for _, side := range [3]routeSide{sideBottom, sideRight, sideLeft} {
		f := routeFacing{axis: 1, a: b, b: a, sides: [2]routeSide{side, side}}
		if side != sideBottom {
			f.axis = 0
		}
		f.gap = routeSpan{extent(b.rect, f.axis).hi, extent(a.rect, f.axis).hi}
		if side == sideLeft {
			f.a, f.b, f.gap = a, b, routeSpan{a.rect.X, b.rect.X}
		}
		start := extent(b.rect, 1-f.axis).lo
		for _, sp := range b.spans[side] {
			f.spans = append(f.spans, routeSpan{start + sp.lo, start + sp.hi})
		}
		if r.clearGap(&f); len(f.spans) > 0 {
			out = append(out, f)
		}
	}
	return out
}

// clearGap takes out of f.spans the places where a line across the gap would
// meet a box or a heading, or run along a border.
func (r *router) clearGap(f *routeFacing) {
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
			between(it.rect, r.sep.box)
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

// minShare is how far two sides must overlap for the boxes to count as facing
// each other, in routing steps.
const minShare = 2

// faceToFace joins the boxes that face each other by straight lines, all the
// lines of a pair side by side and far enough apart for their labels. A
// line there is no room for is left to the grid.
func (r *router) faceToFace() {
	done := map[*routeLine]bool{}
	lines := r.lines
	if len(r.first) > 0 {
		lines = append([]*routeLine(nil), lines...)
		sort.SliceStable(lines, func(i, j int) bool { return r.first[lines[i].n] && !r.first[lines[j].n] })
	}
	for i, l := range lines {
		if done[l] || l.from == l.to {
			continue
		}
		var all []*routeLine
		for _, o := range lines[i:] {
			if (o.from == l.from && o.to == l.to && o.beside == l.beside) || (o.from == l.to && o.to == l.from && o.beside == [2]*routeBox{l.beside[1], l.beside[0]}) {
				all, done[o] = append(all, o), true
			}
		}
		f, ok := r.facingOf(l)
		if ok {
			all = joining(all, &f)
			r.clearLines(&f)
			// One line is straight even when its label has no room on it.
			for n := len(all); n > 0 && !r.abreast(f, all[:n], n > 1); n-- {
			}
			continue
		}
		for _, f := range r.facingBorder(l.from, l.to) {
			if l.beside != [2]*routeBox{} {
				break // it is met beside one box in particular, which the grid finds
			}
			if r.clearLines(&f); len(joining(all, &f)) == len(all) && r.abreast(f, all, true) {
				break
			}
		}
	}
}

// joins reports whether l may run straight across f: both its ends may use the
// sides that face each other.
func (l *routeLine) joins(f *routeFacing) bool {
	a, b := f.sides[0], f.sides[1]
	if l.from == f.b {
		a, b = b, a
	}
	return l.leave[0].has(a) && l.leave[1].has(b)
}

// joining is the lines that may run straight across f.
func joining(lines []*routeLine, f *routeFacing) (out []*routeLine) {
	for _, l := range lines {
		if l.joins(f) {
			out = append(out, l)
		}
	}
	return out
}

// clearLines takes out of f.spans what is too near the lines already drawn across
// the gap and their labels.
func (r *router) clearLines(f *routeFacing) {
	for _, o := range r.lines {
		for k := 0; k+1 < len(o.pts); k++ {
			if e := extent(legRect(o.pts[k], o.pts[k+1]), f.axis); o.leg(k) == f.axis && e.lo < f.gap.hi+r.sep.step && e.hi > f.gap.lo-r.sep.step {
				c := coord(o.pts[k], 1-f.axis)
				if r.page.order != nil && (e.hi <= f.gap.lo || e.lo >= f.gap.hi) && (o.from == f.a || o.from == f.b || o.to == f.a || o.to == f.b) {
					// It ends on the other side of a bar: a line may go straight on from it.
					f.spans = without(without(f.spans, c-r.sep.step, c), c, c+r.sep.step)
					continue
				}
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
func (r *router) abreast(f routeFacing, lines []*routeLine, strict bool) bool {
	n, s := len(lines), r.sep
	breadth := func(l *routeLine) int {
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
func (r *router) seat(f routeFacing, width int, snapped bool) (int, bool) {
	origin := r.grid.x0
	if f.axis == 0 {
		origin = r.grid.y0
	}
	if r.page.order != nil && width == 0 && !f.a.group && !f.b.group {
		// Boxes in line are joined through their middles when nothing is in the way.
		at := extent(f.a.rect, 1-f.axis).lo + f.a.mid[1-f.axis]
		for _, sp := range f.spans {
			if sp.lo <= at && at <= sp.hi && at == extent(f.b.rect, 1-f.axis).lo+f.b.mid[1-f.axis] {
				return at, true
			}
		}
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
func (r *router) labelRoom(l *routeLine, seg int) (out []routeSpan) {
	axis, s := l.leg(seg), r.sep
	a, b := coord(l.pts[seg], axis), coord(l.pts[seg+1], axis)
	ma, mb := s.endBend, s.endBend
	if seg == 0 {
		ma = l.endRoom(0, axis, s)
	}
	if seg == len(l.pts)-2 {
		mb = l.endRoom(1, axis, s)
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
	room := []routeSpan{{a + ma + half, b - mb - half}}
	at := coord(l.pts[seg], 1-axis)
	defer func() {
		if r.page.order != nil && axis == 1 {
			out = r.offHeadings(l, at, half, out)
		}
	}()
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
			avoidBox(it.rect, s.labelBox)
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
func nearest(spans []routeSpan, v int) (at int, ok bool) {
	for _, s := range spans {
		if c := min(max(v, s.lo), s.hi); !ok || abs(c-v) < abs(at-v) {
			at, ok = c, true
		}
	}
	return at, ok
}

// setLabelNear puts l's label on its only leg as near v as there is room.
func (r *router) setLabelNear(l *routeLine, v int) {
	if l.w == 0 {
		return
	}
	if at, ok := nearest(r.labelRoom(l, 0), v); ok {
		l.seg, l.label = 0, withCoord(l.pts[0], l.leg(0), at)
	}
}

// setLabel puts l's label on one of its legs: near the middle of the line and of
// the leg, on a level leg rather than a plumb one, which the label would push the
// boxes beside it apart for.
func (r *router) setLabel(l *routeLine) {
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
func (r *router) middleLabel(l *routeLine) {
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
func (r *router) centreLabel(l *routeLine) {
	if l.seg < 0 {
		return
	}
	axis := l.leg(l.seg)
	mid := (coord(l.pts[l.seg], axis) + coord(l.pts[l.seg+1], axis)) / 2
	if at, ok := nearest(r.labelRoom(l, l.seg), mid); ok {
		l.label = withCoord(l.label, axis, at)
	}
}

// loop draws a line of a box to itself: out of a side and back into it round
// the label, or round a corner when the side is too short.
func (r *router) loop(l *routeLine) {
	low := true
	for side := sideLeft; side <= sideRight; side++ {
		for _, sp := range l.from.spans[side] {
			low = low && sp.hi-sp.lo < r.loopTall(l)
		}
	}
	for _, crossing := range [2]bool{false, true} {
		if r.loopRound(l, crossing); l.pts != nil {
			return
		}
		if low || crossing {
			if r.loopOver(l, crossing); l.pts != nil {
				return
			}
		}
	}
	// A crowded box: from any side to the next, however the grid can.
	on := func(end int, side routeSide) (out []routePort) {
		for _, p := range r.portsFor(l, end) {
			if p.side == side {
				out = append(out, p)
			}
		}
		return out
	}
	window := grown(l.to.rect, l.w+8*r.sep.box)
	// A line from a side back to it ends as far from its start as the label asks.
	apart := func(ports []routePort) (from, to []routePort) {
		axis := 1 - int(ports[0].side)/2
		tall := r.loopTall(l)
		if axis == 0 {
			tall = max(l.w+2*r.sep.endBend, 2*r.sep.step)
		}
		for _, q := range ports {
			if d := coord(q.at, axis) - coord(ports[0].at, axis); d >= tall {
				to = append(to, q)
			}
		}
		for _, p := range ports {
			if len(to) > 0 && coord(to[0].at, axis)-coord(p.at, axis) >= tall {
				from = append(from, p)
			}
		}
		return from, to
	}
	for _, onTop := range [2]bool{false, true} {
		best, found := 0, routeLine{}
		for _, sides := range l.loopSides() {
			a, b := on(0, sides[0]), on(1, sides[1])
			if sides[0] == sides[1] && len(a) > 0 && len(b) > 0 {
				a, b = apart(a)
			}
			if len(a) == 0 || len(b) == 0 {
				continue
			}
			l.pts, l.seg, l.onTop = nil, -1, onTop
			pts, cost := r.grid.route(a, b, l.to.rect, window, onTop)
			if pts == nil {
				continue
			}
			l.pts = pts
			if r.setLabel(l); l.w > 0 && l.seg < 0 {
				if r.layForLabel(l, a, b); l.seg < 0 {
					cost += prices().label
				}
			}
			if l.onTop {
				cost += prices().shared
			}
			if found.pts == nil || cost < best {
				found, best = *l, cost
			}
		}
		if *l = found.or(*l); found.pts != nil {
			return
		}
	}
}

// loopTall is how far apart the ends of a loop on one side of a box are.
func (r *router) loopTall(l *routeLine) int { return max(l.h+2*r.sep.endBend, r.sep.step) }

// or is l, or o without a route when l has none.
func (l routeLine) or(o routeLine) routeLine {
	if l.pts != nil {
		return l
	}
	o.pts, o.seg, o.onTop = nil, -1, false
	return o
}

// loopOver draws a loop out of the top or the foot of a box and back into it, the
// label on the level stretch between: a box that is low and wide has room for
// several there and none at its sides.
func (r *router) loopOver(l *routeLine, crossing bool) {
	b, s := l.from.rect, r.sep
	wide := max(l.w+2*s.endBend, 2*s.step)
	for lane := range 8 {
		out := max(s.box, l.h/2+s.labelBox) + lane*s.step
		for _, side := range [2]routeSide{sideTop, sideBottom} {
			if !l.leave[0].has(side) || !l.leave[1].has(side) {
				continue
			}
			y, far := b.Y, b.Y-out
			if side == sideBottom {
				y, far = b.Bottom(), b.Bottom()+out
			}
			for _, sp := range l.from.spans[side] {
				for x := b.Right() - b.W + sp.hi; x-wide >= b.X+sp.lo; x -= s.step / 4 {
					pts := []render.Point{{X: x, Y: y}, {X: x, Y: far}, {X: x - wide, Y: far}, {X: x - wide, Y: y}}
					if !r.clearRoute(l, pts, crossing) {
						continue
					}
					l.pts = pts
					if r.setLabel(l); l.seg == 1 || l.w == 0 {
						return
					}
					l.pts, l.seg = nil, -1
				}
			}
		}
	}
}

// loopSides are the pairs of sides a crowded loop is tried on: from the top or the
// foot to a side of the box, then all the way round it, unless it may only use
// others.
func (l *routeLine) loopSides() [][2]routeSide {
	flat, upright := [2]routeSide{sideTop, sideBottom}, [2]routeSide{sideRight, sideLeft}
	var out [][2]routeSide
	if l.leave != [2]routeSides{} {
		for a := sideLeft; a <= sideBottom; a++ {
			for b := sideLeft; b <= sideBottom; b++ {
				out = append(out, [2]routeSide{a, b})
			}
		}
		return out
	}
	for _, a := range flat {
		for _, b := range upright {
			out = append(out, [2]routeSide{a, b})
		}
	}
	return append(out, [2]routeSide{sideTop, sideBottom}, [2]routeSide{sideLeft, sideRight})
}

// legRect is the rectangle of no breadth that the leg from a to b is.
func legRect(a, b render.Point) render.Rect {
	return render.Rect{X: min(a.X, b.X), Y: min(a.Y, b.Y), W: abs(b.X - a.X), H: abs(b.Y - a.Y)}
}

// clearRoute reports whether pts, a route of l, keeps its distance from every box,
// heading, border, label and other line, and, unless crossing, crosses none.
func (r *router) clearRoute(l *routeLine, pts []render.Point, crossing bool) bool {
	for i := 0; i+1 < len(pts); i++ {
		var from, to *routeBox
		if i == 0 {
			from = l.from
		}
		if i == len(pts)-2 {
			to = l.to
		}
		if !r.clearLeg(l, pts[i], pts[i+1], from, to, crossing) {
			return false
		}
	}
	return true
}

// clearLeg is clearRoute for one leg of l, from a to b, which ends at the boxes
// from and to when they are not nil.
func (r *router) clearLeg(l *routeLine, a, b render.Point, from, to *routeBox, crossing bool) bool {
	if !r.open(a, b, from, to) {
		return false
	}
	line := legRect(a, b)
	for _, o := range r.lines {
		if o == l {
			continue
		}
		if o.seg >= 0 && meets(line, grown(o.box(), r.sep.labelLine)) {
			return false
		}
		for k := 0; k+1 < len(o.pts); k++ {
			if o.leg(k) == 0 == (line.H == 0) && meets(line, grown(legRect(o.pts[k], o.pts[k+1]), r.sep.step)) ||
				!crossing && legsCross(a, b, o.pts[k], o.pts[k+1]) {
				return false
			}
		}
	}
	return true
}

// loopRound is loop with or without leave to cross other lines.
func (r *router) loopRound(l *routeLine, crossing bool) {
	b, s := l.from.rect, r.sep
	clear := func(pts []render.Point) bool { return r.clearRoute(l, pts, crossing) }
	out := max(s.box, l.w/2+s.labelBox)
	tall := r.loopTall(l)
	for _, side := range [2]routeSide{sideRight, sideLeft} {
		if !l.leave[0].has(side) || !l.leave[1].has(side) {
			continue
		}
		x, reach := b.Right(), b.Right()+out
		if side == sideLeft {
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
	for at := range 8 * 4 {
		lane, in := at%8, at/8*s.step // in: how far along both sides from the corner
		for _, down := range [2]bool{false, true} {
			for _, side := range [2]routeSide{sideRight, sideLeft} {
				x, reach := b.Right(), b.Right()+out+lane*s.step
				if side == sideLeft {
					x, reach = b.X, b.X-out-lane*s.step
				}
				y, far, flat := b.Y, b.Y-s.box-lane*s.step, sideTop
				if down {
					y, far, flat = b.Bottom(), b.Bottom()+s.box+lane*s.step, sideBottom
				}
				back := false // the loop runs the other way round
				if !l.leave[0].has(flat) || !l.leave[1].has(side) {
					if back = true; !l.leave[0].has(side) || !l.leave[1].has(flat) {
						continue
					}
				}
				for _, p := range l.from.spans[flat] {
					for _, q := range l.from.spans[side] {
						px, qy := b.X+p.hi-in, b.Y+q.lo+min(in, q.hi-q.lo)
						if side == sideLeft {
							px = b.X + p.lo + in
						}
						if down {
							qy = b.Y + q.hi - min(in, q.hi-q.lo)
						}
						if in > p.hi-p.lo {
							continue
						}
						pts := []render.Point{{X: px, Y: y}, {X: px, Y: far}, {X: reach, Y: far}, {X: reach, Y: qy}, {X: x, Y: qy}}
						if back {
							slices.Reverse(pts)
						}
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

// shortcut gives l a route with fewer bends than it has, if there is one: one
// with a single bend, or with two round a level or plumb stretch anywhere between
// its boxes or beside them. The tracks of the grid are a step apart, so a port or
// a gap narrower than that can lie between them and only be seen here.
func (r *router) shortcut(l *routeLine) bool {
	has := len(l.pts) - 2
	if l.from == l.to || has < 2 || l.from.within(l.to) || l.to.within(l.from) {
		return false
	}
	old := *l
	was, crossed := legsLong(l.pts), r.crossed(l)
	// good reports whether pts, whose first and last leg are clear, does, and
	// leaves it in l.
	good := func(pts []render.Point) bool {
		if legsLong(pts) > was*3/2 {
			return false
		}
		l.pts, l.seg, l.onTop = pts, -1, false
		if r.crossed(l) > crossed {
			return false
		}
		r.setLabel(l)
		return l.w == 0 || l.seg >= 0
	}
	from, to := r.exits(l, 0), r.exits(l, 1)
	for _, a := range from {
		for _, b := range to {
			if a.axis != b.axis && a.reaches(coord(b.at, a.axis)) && b.reaches(coord(a.at, b.axis)) &&
				good([]render.Point{a.at, withCoord(a.at, a.axis, coord(b.at, a.axis)), b.at}) {
				return true
			}
		}
	}
	for _, a := range from {
		for _, b := range to {
			if has < 3 || a.axis != b.axis || coord(a.at, 1-a.axis) == coord(b.at, 1-a.axis) {
				continue
			}
			u, v := withOrder(coord(a.at, a.axis), coord(b.at, a.axis))
			var ms []int
			for m := u - 4*r.sep.step; m <= v+4*r.sep.step; m += r.sep.step / 2 {
				ms = append(ms, m)
			}
			if r.page.order != nil {
				// A closed up gap may be open only where a leg of the line already is.
				for k := 1; k+2 < len(old.pts); k++ {
					if old.leg(k) != a.axis {
						ms = append(ms, coord(old.pts[k], a.axis))
					}
				}
			}
			for _, m := range ms {
				if !a.reaches(m) || !b.reaches(m) {
					continue
				}
				p, q := withCoord(a.at, a.axis, m), withCoord(b.at, a.axis, m)
				if r.clearLeg(l, p, q, nil, nil, true) && good([]render.Point{a.at, p, q, b.at}) {
					return true
				}
			}
		}
	}
	*l = old
	return false
}

// routeExit is a place where a line can leave a box and how far it can go
// straight on from there.
type routeExit struct {
	at          render.Point
	axis        int // of the line leaving it
	way         int // 1 or -1, the way it goes
	least, most int // how far it has to go, and can
}

// reaches reports whether the line can go straight on to coordinate v.
func (e routeExit) reaches(v int) bool {
	d := (v - coord(e.at, e.axis)) * e.way
	return d >= e.least && d <= e.most
}

// exits are the places, half a track apart, where l can leave the box at one of
// its ends.
func (r *router) exits(l *routeLine, end int) (out []routeExit) {
	it := [2]*routeBox{l.from, l.to}[end]
	for side := sideLeft; side <= sideBottom; side++ {
		if !l.leave[end].has(side) {
			continue
		}
		axis, way := int(side)/2, 2*(int(side)%2)-1
		e, start := extent(it.rect, axis), extent(it.rect, 1-axis).lo
		edge := e.lo
		if way > 0 {
			edge = e.hi
		}
		for _, sp := range it.spans[side] {
			for at := sp.lo; at <= sp.hi; at += r.sep.step / 2 {
				if !l.besideAt(end, side, start+at) {
					continue
				}
				x := routeExit{axis: axis, way: way, least: r.sep.box, most: math.MaxInt,
					at: withCoord(withCoord(render.Point{}, axis, edge), 1-axis, start+at)}
				if r.hinder(l, &x, it); x.most >= x.least {
					out = append(out, x)
				}
			}
		}
	}
	return out
}

// hinder lowers x.most to where a line of l from box it would come too near
// something: the distances clearLeg holds a leg to, crossing others allowed.
func (r *router) hinder(l *routeLine, x *routeExit, it *routeBox) {
	across, from := coord(x.at, 1-x.axis), coord(x.at, x.axis)
	stop := func(b render.Rect, d int) {
		if s := extent(b, 1-x.axis); across <= s.lo-d || across >= s.hi+d {
			return
		}
		e := extent(b, x.axis)
		near, far := (e.lo-d-from)*x.way, (e.hi+d-from)*x.way
		if near, far = withOrder(near, far); far > 0 {
			x.most = min(x.most, max(near, 0))
		}
	}
	for _, o := range r.items {
		switch {
		case o == it || (it.group && o.within(it)):
		case !o.group:
			stop(o.rect, r.sep.box)
		default:
			stop(o.title, r.sep.title)
			for i, s := range borders(o.rect) {
				if i/2 == 1-x.axis {
					stop(legRect(s[0], s[1]), r.sep.border)
				}
			}
		}
	}
	for _, o := range r.lines {
		if o == l {
			continue
		}
		if o.seg >= 0 {
			stop(o.box(), r.sep.labelLine)
		}
		for k := 0; k+1 < len(o.pts); k++ {
			if o.leg(k) == x.axis {
				stop(legRect(o.pts[k], o.pts[k+1]), r.sep.step)
			}
		}
	}
}

// legsLong is the length of a line.
func legsLong(pts []render.Point) (n int) {
	for i := 0; i+1 < len(pts); i++ {
		n += abs(pts[i+1].X-pts[i].X) + abs(pts[i+1].Y-pts[i].Y)
	}
	return n
}

// crossed counts the legs of other lines that l crosses.
func (r *router) crossed(l *routeLine) (n int) {
	for _, o := range r.lines {
		for m := 0; o.n != l.n && m+1 < len(o.pts); m++ {
			for k := 0; k+1 < len(l.pts); k++ {
				if legsCross(l.pts[k], l.pts[k+1], o.pts[m], o.pts[m+1]) {
					n++
				}
			}
		}
	}
	return n
}
