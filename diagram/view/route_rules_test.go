package view

import (
	"fmt"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ruleFaults is what a finished figure breaks of the rules its routes follow,
// counted from the boxes, routes and label places the graph holds and not from
// anything the router remembers.
type ruleFaults struct {
	// unrouted is relations the router gave no route.
	unrouted int
	// crooked is pairs of boxes that face each other, with nothing between them,
	// and have no straight line.
	crooked int
	// close is pairs of legs, of two relations or of one, that run alongside each
	// other nearer than an arrowhead is wide, shared boxes or not.
	close int
	// labels is labels with no place, off their line, without line to see on
	// both sides, or over a box, a heading, a border, a line, an arrowhead or
	// another label.
	labels int
	// through is lines that run through a card or a heading, or along a border.
	through int
	// bent is relations that another route joins with fewer bends, no more
	// crossings and room for the label.
	bent int
	// sides is ends that are not on the side of their box the edge names, or, for an
	// end at a group in place of a node, not beside that node.
	sides int
}

func (c ruleFaults) String() string {
	return fmt.Sprintf("unrouted %d crooked %d close %d labels %d through %d bent %d sides %d", c.unrouted, c.crooked, c.close, c.labels, c.through, c.bent, c.sides)
}

func (c *ruleFaults) add(o ruleFaults) {
	c.unrouted += o.unrouted
	c.crooked += o.crooked
	c.close += o.close
	c.labels += o.labels
	c.through += o.through
	c.bent += o.bent
	c.sides += o.sides
}

// ruleScene is a finished figure as the rules see it.
type ruleScene struct {
	cards, titles []render.Rect
	borders       [][2]render.Point
	box           map[string]render.Rect // a card, or a boundary's border
	inside        map[string]string      // parent by id
	members       map[string]bool        // boundaries with members
	ports         map[string][4][]routeSpan
	edges         []*graphs.GraphEdge
	// bars lets a line go straight on from where another ends on the far side of a box
	// thinner than an arrowhead is wide: the two are in line, not side by side.
	bars bool
}

// onThrough reports whether legs a-b and c-d, of the edges e and o, are in line and end on
// the two sides of one box.
func (s *ruleScene) onThrough(e, o *graphs.GraphEdge, a, b, c, d render.Point) bool {
	if !s.bars || (a.X == b.X && a.X != c.X) || (a.Y == b.Y && a.Y != c.Y) {
		return false
	}
	for _, id := range [2]string{e.FromID, e.ToID} {
		if id != o.FromID && id != o.ToID {
			continue
		}
		axis := 0
		if a.X == b.X {
			axis = 1
		}
		box, x, y := extent(s.box[id], axis), extent(spanRect(a, b), axis), extent(spanRect(c, d), axis)
		if (x.hi == box.lo && y.lo == box.hi) || (y.hi == box.lo && x.lo == box.hi) {
			return true
		}
	}
	return false
}

// ruleSceneOf reads a finished graph: the boxes it draws, and the distances sep
// its ports follow.
func ruleSceneOf(g *graphs.Graph, sep routeSep) *ruleScene {
	s := &ruleScene{box: map[string]render.Rect{}, inside: map[string]string{}, members: map[string]bool{}, ports: map[string][4][]routeSpan{}, edges: g.Edges()}
	for _, n := range g.Nodes() {
		s.inside[n.NodeID] = n.ParentID
		if n.ParentID != "" {
			s.members[n.ParentID] = true
		}
	}
	for _, n := range g.Nodes() {
		sz := render.Size{W: n.W, H: n.H}
		if sz.W == 0 {
			sz = n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
		}
		r := render.Rect{X: n.X, Y: n.Y, W: sz.W, H: sz.H}
		if s.members[n.NodeID] {
			s.titles = append(s.titles, r)
			r = render.Rect{X: r.X - sep.pad - n.HeaderX, Y: r.Y - sep.pad, W: n.ChromeW, H: n.ChromeH}
			b := borders(r)
			s.borders = append(s.borders, b[:]...)
			s.box[n.NodeID] = r
			it := &routeBox{rect: r}
			it.setBorderPorts(sep)
			s.ports[n.NodeID] = it.spans
			continue
		}
		s.cards = append(s.cards, r)
		s.box[n.NodeID] = r
		s.ports[n.NodeID] = portsOfWidget(n.Widget, sep)(r.W, r.H)
	}
	return s
}

// besideOf is the node beside which an end of e has to meet its group, "" for an
// end that may meet its box anywhere.
func besideOf(e *graphs.GraphEdge, end int) string {
	if m, ok := e.UserData.(*diagram.Edge); ok {
		if id := [2]string{m.From, m.To}[end]; id != [2]string{e.FromID, e.ToID}[end] {
			return id
		}
	}
	return ""
}

// endPorts is where the line of e may meet the box at one of its ends: on the side
// the edge names, if it does, and beside its node when the box is its group.
func (s *ruleScene) endPorts(e *graphs.GraphEdge, end int) (out [4][]routeSpan) {
	id := [2]string{e.FromID, e.ToID}[end]
	out = s.ports[id]
	if n := besideOf(e, end); n != "" {
		for side, spans := range s.ports[n] {
			d := extent(s.box[n], 1-side/2).lo - extent(s.box[id], 1-side/2).lo
			out[side] = nil
			for _, sp := range spans {
				out[side] = append(out[side], routeSpan{sp.lo + d, sp.hi + d})
			}
		}
	}
	for side := range out {
		if !graphSides([2]graphs.EdgeSide{e.FromSide, e.ToSide}[end]).has(routeSide(side)) {
			out[side] = nil
		}
	}
	return out
}

// onItsSide reports whether an end of e is where endPorts has it.
func (s *ruleScene) onItsSide(e *graphs.GraphEdge, end int) bool {
	n := len(e.Route) - 1
	p, q := e.Route[end*n], e.Route[end*(n-2)+1]
	b := s.box[[2]string{e.FromID, e.ToID}[end]]
	level := p.Y == q.Y
	for side, spans := range s.endPorts(e, end) {
		axis := side / 2
		edge := extent(b, axis).lo
		if side%2 == 1 {
			edge = extent(b, axis).hi
		}
		if level != (axis == 0) || coord(p, axis) != edge || (coord(q, axis)-edge)*(2*(side%2)-1) < 0 && len(e.Route) > 2 {
			continue
		}
		for _, sp := range spans {
			if at := coord(p, 1-axis) - extent(b, 1-axis).lo; at >= sp.lo && at <= sp.hi {
				return true
			}
		}
	}
	return false
}

func (s *ruleScene) holds(outer, inner string) bool {
	for p := inner; p != ""; p = s.inside[p] {
		if p == outer {
			return true
		}
	}
	return false
}

// touches reports whether the segment a-b enters the rectangle r grown by d.
func touches(a, b render.Point, r render.Rect, d int) bool {
	x0, x1 := withOrder(a.X, b.X)
	y0, y1 := withOrder(a.Y, b.Y)
	return x0 < r.Right()+d && x1 > r.X-d && y0 < r.Bottom()+d && y1 > r.Y-d
}

func spanRect(a, b render.Point) render.Rect {
	x0, x1 := withOrder(a.X, b.X)
	y0, y1 := withOrder(a.Y, b.Y)
	return render.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// gapClear reports whether a line from a to b, two facing sides, is clear of
// every box, heading and border that is not of an end.
func (s *ruleScene) gapClear(a, b render.Point, from, to string) bool {
	for id, r := range s.box {
		if id == from || id == to || s.holds(from, id) || s.holds(to, id) {
			continue
		}
		if !s.members[id] {
			if touches(a, b, r, 24) {
				return false
			}
			continue
		}
		for _, e := range borders(r) {
			if (e[0].X == e[1].X) == (a.X == b.X) && touches(a, b, spanRect(e[0], e[1]), 12) {
				return false
			}
		}
	}
	for _, t := range s.titles {
		if touches(a, b, t, 8) && !(s.box[from].X < t.X && touches(a, b, t, 0) && s.members[from] && within(t, s.box[from])) {
			return false
		}
	}
	return true
}

func within(in, out render.Rect) bool {
	return in.X >= out.X && in.Y >= out.Y && in.Right() <= out.Right() && in.Bottom() <= out.Bottom()
}

// straightWay finds a straight line for e between two boxes that face each other with
// at least two routing steps of overlap.
func (s *ruleScene) straightWay(e *graphs.GraphEdge) bool {
	from, to := e.FromID, e.ToID
	if from == to || s.holds(from, to) || s.holds(to, from) {
		return false
	}
	a, b := s.box[from], s.box[to]
	ports := map[string][4][]routeSpan{from: s.endPorts(e, 0), to: s.endPorts(e, 1)}
	for axis := range 2 {
		lo, hi, sides := a, b, [2]routeSide{sideRight, sideLeft}
		first, second := from, to
		if axis == 1 {
			sides = [2]routeSide{sideBottom, sideTop}
		}
		if extent(b, axis).hi <= extent(a, axis).lo {
			lo, hi, first, second = b, a, to, from
		}
		el, eh := extent(lo, axis), extent(hi, axis)
		if el.hi >= eh.lo {
			continue
		}
		sl, sh := extent(lo, 1-axis), extent(hi, 1-axis)
		if min(sl.hi, sh.hi)-max(sl.lo, sh.lo) < 2*16 {
			continue
		}
		for c := max(sl.lo, sh.lo); c <= min(sl.hi, sh.hi); c++ {
			on := func(spans []routeSpan, start int) bool {
				for _, p := range spans {
					if c >= start+p.lo && c <= start+p.hi {
						return true
					}
				}
				return false
			}
			if !on(ports[first][sides[0]], sl.lo) || !on(ports[second][sides[1]], sh.lo) {
				continue
			}
			p := withCoord(withCoord(render.Point{}, axis, el.hi), 1-axis, c)
			if s.gapClear(p, withCoord(p, axis, eh.lo), first, second) {
				return true
			}
		}
	}
	return false
}

// headReach is how far the markers at the two ends of e reach from their tips along the
// line, 0 for none, and headHalf how far to each side of it, as graphs draws them.
func headReach(e *graphs.GraphEdge) (reach, half [2]int) {
	for i, m := range [2]graphs.EdgeMarker{e.SourceMarker, e.TargetMarker} {
		r, h := graphs.MarkerExtent(m, e.Width)
		reach[i], half[i] = int(math.Ceil(r)), int(math.Ceil(h))
	}
	return reach, half
}

// headsOf are the boxes of e's markers.
func headsOf(e *graphs.GraphEdge) (out []render.Rect) {
	n := len(e.Route)
	reach, half := headReach(e)
	for i, end := range [2][2]render.Point{{e.Route[0], e.Route[1]}, {e.Route[n-1], e.Route[n-2]}} {
		r, h := reach[i], half[i]
		if r == 0 {
			continue
		}
		p, b := end[0], end[1]
		switch {
		case b.X > p.X:
			out = append(out, render.Rect{X: p.X, Y: p.Y - h, W: r, H: 2 * h})
		case b.X < p.X:
			out = append(out, render.Rect{X: p.X - r, Y: p.Y - h, W: r, H: 2 * h})
		case b.Y > p.Y:
			out = append(out, render.Rect{X: p.X - h, Y: p.Y, W: 2 * h, H: r})
		default:
			out = append(out, render.Rect{X: p.X - h, Y: p.Y - r, W: 2 * h, H: r})
		}
	}
	return out
}

// labelBox is the box e's label takes at zoom 1.
func labelBox(e *graphs.GraphEdge, at render.Point) render.Rect {
	lh, _ := theme.UITextMetrics(theme.UITextStyleBody)
	w, lines := 0, strings.Split(e.Label, "\n")
	for _, ln := range lines {
		w = max(w, render.MeasureUITextWidth(ln))
	}
	return render.Rect{X: at.X - w/2, Y: at.Y - lh*len(lines)/2, W: w, H: lh * len(lines)}
}

// labelClear reports whether box, the label of e on the line pts, is clear of
// everything in the scene but the leg it is on.
func (s *ruleScene) labelClear(e *graphs.GraphEdge, pts []render.Point, seg int, box render.Rect) bool {
	meets := func(r render.Rect, d int) bool {
		return touches(render.Point{X: box.X, Y: box.Y}, render.Point{X: box.Right(), Y: box.Bottom()}, r, d)
	}
	for _, r := range s.cards {
		if meets(r, 2) {
			return false
		}
	}
	for _, r := range s.titles {
		if meets(r, 2) {
			return false
		}
	}
	for _, b := range s.borders {
		if meets(spanRect(b[0], b[1]), 2) {
			return false
		}
	}
	for _, o := range s.edges {
		route := o.Route
		if o == e {
			route = pts
		} else if len(route) >= 2 {
			for _, h := range headsOf(o) {
				if meets(h, 1) {
					return false
				}
			}
			if o.LabelAt != nil && meets(labelBox(o, *o.LabelAt), 3) {
				return false
			}
		}
		for i := 0; i+1 < len(route); i++ {
			if (o != e || i != seg) && meets(spanRect(route[i], route[i+1]), 2) {
				return false
			}
		}
	}
	return true
}

// lineShows reports whether the leg a-b shows at least 6 units of line on both
// sides of box, past the marker that reaches so far from each end.
func lineShows(a, b render.Point, box render.Rect, heads [2]int) bool {
	axis := 0
	if a.X == b.X {
		axis = 1
	}
	u, v := coord(a, axis), coord(b, axis)
	if u > v {
		u, v, heads[0], heads[1] = v, u, heads[1], heads[0]
	}
	e := extent(box, axis)
	return e.lo-u-heads[0] >= 6 && v-heads[1]-e.hi >= 6
}

// headsOn is how far the markers of e reach into leg i of a route of n points.
func headsOn(e *graphs.GraphEdge, i, n int) (on [2]int) {
	reach, _ := headReach(e)
	if i == 0 {
		on[0] = reach[0]
	}
	if i == n-2 {
		on[1] = reach[1]
	}
	return on
}

// crossings counts the legs of other relations that pts crosses.
func (s *ruleScene) crossings(e *graphs.GraphEdge, pts []render.Point) int {
	n := 0
	for _, o := range s.edges {
		for i := 0; o != e && i+1 < len(o.Route); i++ {
			for k := 0; k+1 < len(pts); k++ {
				if legsCross(pts[k], pts[k+1], o.Route[i], o.Route[i+1]) {
					n++
				}
			}
		}
	}
	return n
}

// free reports whether pts, a candidate route of e, keeps the distances every
// route keeps from everything but e's own route.
func (s *ruleScene) free(e *graphs.GraphEdge, pts []render.Point) bool {
	for i := 0; i+1 < len(pts); i++ {
		a, b := pts[i], pts[i+1]
		for id, r := range s.box {
			if s.members[id] {
				for _, q := range borders(r) {
					if (q[0].X == q[1].X) == (a.X == b.X) && touches(a, b, spanRect(q[0], q[1]), 12) {
						return false
					}
				}
				continue
			}
			d := 24
			if (i == 0 && id == e.FromID) || (i == len(pts)-2 && id == e.ToID) {
				d = 0
			}
			if touches(a, b, r, d) {
				return false
			}
		}
		for _, t := range s.titles {
			if touches(a, b, t, 8) {
				return false
			}
		}
		for _, o := range s.edges {
			if o == e || len(o.Route) < 2 {
				continue
			}
			if o.LabelAt != nil && touches(a, b, labelBox(o, *o.LabelAt), 10) {
				return false
			}
			for k := 0; k+1 < len(o.Route); k++ {
				if (o.Route[k].X == o.Route[k+1].X) == (a.X == b.X) && touches(a, b, spanRect(o.Route[k], o.Route[k+1]), 16) {
					return false
				}
			}
		}
	}
	return true
}

// fewerBends looks for a route of e with fewer bends than it has (one or two,
// the straight ones being crooked's), no more crossings, no longer by half, and
// a leg its label fits on. It returns nil when there is none.
func (s *ruleScene) fewerBends(e *graphs.GraphEdge) []render.Point {
	if e.FromID == e.ToID || s.members[e.FromID] || s.members[e.ToID] {
		return nil
	}
	has := len(e.Route) - 2
	if has < 2 {
		return nil
	}
	long := func(pts []render.Point) (n int) {
		for i := 0; i+1 < len(pts); i++ {
			n += abs(pts[i+1].X-pts[i].X) + abs(pts[i+1].Y-pts[i].Y)
		}
		return n
	}
	limit, cross := long(e.Route)*3/2, s.crossings(e, e.Route)
	good := func(pts []render.Point) bool {
		if long(pts) > limit || !s.free(e, pts) || s.crossings(e, pts) > cross {
			return false
		}
		if e.Label == "" {
			return true
		}
		for i := 0; i+1 < len(pts); i++ {
			mid := render.Point{X: (pts[i].X + pts[i+1].X) / 2, Y: (pts[i].Y + pts[i+1].Y) / 2}
			b := labelBox(e, mid)
			w, _ := labelRoomFor(e.Label, 16)
			b = render.Rect{X: mid.X - w/2 - 4, Y: b.Y - 6, W: w + 8, H: b.H + 12}
			if s.labelClear(e, pts, i, b) && lineShows(pts[i], pts[i+1], b, headsOn(e, i, len(pts))) {
				return true
			}
		}
		return false
	}
	type port struct {
		p     render.Point
		level bool
		out   int
	}
	ports := func(end int) (out []port) {
		r := s.box[[2]string{e.FromID, e.ToID}[end]]
		for side, spans := range s.endPorts(e, end) {
			for _, sp := range spans {
				for t := sp.lo; t <= sp.hi; t += 8 {
					switch routeSide(side) {
					case sideLeft:
						out = append(out, port{render.Point{X: r.X, Y: r.Y + t}, true, -1})
					case sideRight:
						out = append(out, port{render.Point{X: r.Right(), Y: r.Y + t}, true, 1})
					case sideTop:
						out = append(out, port{render.Point{X: r.X + t, Y: r.Y}, false, -1})
					default:
						out = append(out, port{render.Point{X: r.X + t, Y: r.Bottom()}, false, 1})
					}
				}
			}
		}
		return out
	}
	sign := func(v int) int { return min(max(v, -1), 1) }
	for _, a := range ports(0) {
		for _, b := range ports(1) {
			if a.level != b.level {
				c := render.Point{X: b.p.X, Y: a.p.Y}
				outA, outB := sign(c.X-a.p.X), sign(c.Y-b.p.Y)
				if !a.level {
					c = render.Point{X: a.p.X, Y: b.p.Y}
					outA, outB = sign(c.Y-a.p.Y), sign(c.X-b.p.X)
				}
				if pts := []render.Point{a.p, c, b.p}; outA == a.out && outB == b.out && good(pts) {
					return pts
				}
				continue
			}
			if has < 3 {
				continue
			}
			axis := 1
			if a.level {
				axis = 0
			}
			u, v := coord(a.p, axis), coord(b.p, axis)
			for m := min(u, v) - 64; m <= max(u, v)+64; m += 8 {
				if sign(m-u) != a.out || sign(m-v) != b.out {
					continue
				}
				if pts := []render.Point{a.p, withCoord(a.p, axis, m), withCoord(b.p, axis, m), b.p}; good(pts) {
					return pts
				}
			}
		}
	}
	return nil
}

// faults checks every rule.
func (s *ruleScene) faults(t *testing.T, name string) ruleFaults {
	var f ruleFaults
	note := func(format string, a ...any) {
		if os.Getenv("ROUTE_MEASURE") != "" {
			t.Logf(name+": "+format, a...)
		}
	}
	straight := map[[2]string]bool{}
	for _, e := range s.edges {
		if len(e.Route) == 2 {
			straight[[2]string{e.FromID, e.ToID}], straight[[2]string{e.ToID, e.FromID}] = true, true
		}
	}
	for i, e := range s.edges {
		if len(e.Route) < 2 {
			f.unrouted++
			note("%s->%s has no route", e.FromID, e.ToID)
			continue
		}
		pair := [2]string{e.FromID, e.ToID}
		if !s.onItsSide(e, 0) || !s.onItsSide(e, 1) {
			f.sides++
			note("%s->%s is not on the sides it names: %v", e.FromID, e.ToID, e.Route)
		}
		if !straight[pair] && s.straightWay(e) {
			f.crooked++
			note("%s->%s is not straight: %v", e.FromID, e.ToID, e.Route)
		}
		for k := 0; k+1 < len(e.Route); k++ {
			a, b := e.Route[k], e.Route[k+1]
			bad := a.X != b.X && a.Y != b.Y
			for id, r := range s.box {
				if !s.members[id] && touches(a, b, r, 0) {
					bad = true
				}
			}
			for _, r := range s.titles {
				bad = bad || touches(a, b, r, 2)
			}
			for _, q := range s.borders {
				bad = bad || ((q[0].X == q[1].X) == (a.X == b.X) && touches(a, b, spanRect(q[0], q[1]), 6))
			}
			if bad {
				f.through++
				note("%s->%s runs through something at %v-%v", e.FromID, e.ToID, a, b)
			}
			for j := i; j < len(s.edges); j++ {
				o := s.edges[j]
				for m := 0; m+1 < len(o.Route); m++ {
					if j == i && m <= k {
						continue
					}
					c, d := o.Route[m], o.Route[m+1]
					if (a.X == b.X) == (c.X == d.X) && touches(a, b, spanRect(c, d), 11) && !s.onThrough(e, o, a, b, c, d) {
						f.close++
						note("%s->%s and %s->%s run together at %v-%v, %v-%v", e.FromID, e.ToID, o.FromID, o.ToID, a, b, c, d)
					}
				}
			}
		}
		if e.Label != "" {
			ok := false
			for k := 0; e.LabelAt != nil && k+1 < len(e.Route); k++ {
				a, b := e.Route[k], e.Route[k+1]
				if !touches(a, b, spanRect(*e.LabelAt, *e.LabelAt), 1) {
					continue
				}
				box := labelBox(e, *e.LabelAt)
				ok = ok || (s.labelClear(e, e.Route, k, box) && lineShows(a, b, box, headsOn(e, k, len(e.Route))))
			}
			if !ok {
				f.labels++
				note("%s->%s: the label is not clear, at %v of %v", e.FromID, e.ToID, e.LabelAt, e.Route)
			}
		}
		if pts := s.fewerBends(e); pts != nil {
			f.bent++
			note("%s->%s has a bend it does not need: %v, not %v", e.FromID, e.ToID, e.Route, pts)
		}
	}
	return f
}
