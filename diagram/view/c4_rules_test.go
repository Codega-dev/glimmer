package view

import (
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// c4Faults is what a finished C4 figure breaks of the rules its routes follow,
// counted from the boxes, routes and label places the graph holds and not from
// anything the router remembers.
type c4Faults struct {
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
}

func (c c4Faults) String() string {
	return fmt.Sprintf("unrouted %d crooked %d close %d labels %d through %d bent %d", c.unrouted, c.crooked, c.close, c.labels, c.through, c.bent)
}

func (c *c4Faults) add(o c4Faults) {
	c.unrouted += o.unrouted
	c.crooked += o.crooked
	c.close += o.close
	c.labels += o.labels
	c.through += o.through
	c.bent += o.bent
}

// c4Scene is a finished figure as the rules see it.
type c4Scene struct {
	cards, titles []render.Rect
	borders       [][2]render.Point
	box           map[string]render.Rect // a card, or a boundary's border
	inside        map[string]string      // parent by id
	members       map[string]bool        // boundaries with members
	ports         map[string][4][]c4Span
	edges         []*graphs.GraphEdge
}

func c4SceneOf(d *diagram.Doc, g *graphs.Graph) *c4Scene {
	s := &c4Scene{box: map[string]render.Rect{}, inside: map[string]string{}, members: map[string]bool{}, ports: map[string][4][]c4Span{}, edges: g.Edges()}
	for _, n := range g.Nodes() {
		s.inside[n.NodeID] = n.ParentID
		if n.ParentID != "" {
			s.members[n.ParentID] = true
		}
	}
	sep := c4Seps()
	for _, n := range g.Nodes() {
		sz := n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
		r := render.Rect{X: n.X, Y: n.Y, W: sz.W, H: sz.H}
		if s.members[n.NodeID] {
			s.titles = append(s.titles, r)
			r = render.Rect{X: r.X - sep.pad, Y: r.Y - sep.pad, W: n.ChromeW, H: n.ChromeH}
			b := borders(r)
			s.borders = append(s.borders, b[:]...)
			s.box[n.NodeID] = r
			it := &c4Item{rect: r}
			it.setBorderPorts(sep)
			s.ports[n.NodeID] = it.spans
			continue
		}
		s.cards = append(s.cards, r)
		s.box[n.NodeID] = r
		var poly [][2]float64
		if o, ok := n.Widget.(graphs.Outliner); ok {
			poly = o.Outline(render.Rect{W: r.W, H: r.H})
		}
		s.ports[n.NodeID] = c4Ports(poly, r.W, r.H, sep)
	}
	return s
}

func (s *c4Scene) holds(outer, inner string) bool {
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
func (s *c4Scene) gapClear(a, b render.Point, from, to string) bool {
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

// straightWay finds a straight line between two boxes that face each other with
// at least two routing steps of overlap.
func (s *c4Scene) straightWay(from, to string) bool {
	if from == to || s.holds(from, to) || s.holds(to, from) {
		return false
	}
	a, b := s.box[from], s.box[to]
	for axis := range 2 {
		lo, hi, sides := a, b, [2]c4Side{c4Right, c4Left}
		first, second := from, to
		if axis == 1 {
			sides = [2]c4Side{c4Bottom, c4Top}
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
			on := func(spans []c4Span, start int) bool {
				for _, p := range spans {
					if c >= start+p.lo && c <= start+p.hi {
						return true
					}
				}
				return false
			}
			if !on(s.ports[first][sides[0]], sl.lo) || !on(s.ports[second][sides[1]], sh.lo) {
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

// headsOf are the boxes of e's arrowheads: 11 units back from each tip and 5 to
// each side, as graphs draws the arrow of a hairline.
func headsOf(e *graphs.GraphEdge) (out []render.Rect) {
	n := len(e.Route)
	for _, end := range [2]struct {
		m    graphs.EdgeMarker
		a, b render.Point
	}{{e.SourceMarker, e.Route[0], e.Route[1]}, {e.TargetMarker, e.Route[n-1], e.Route[n-2]}} {
		if end.m == graphs.MarkerNone {
			continue
		}
		p := end.a
		switch {
		case end.b.X > p.X:
			out = append(out, render.Rect{X: p.X, Y: p.Y - 5, W: 11, H: 10})
		case end.b.X < p.X:
			out = append(out, render.Rect{X: p.X - 11, Y: p.Y - 5, W: 11, H: 10})
		case end.b.Y > p.Y:
			out = append(out, render.Rect{X: p.X - 5, Y: p.Y, W: 10, H: 11})
		default:
			out = append(out, render.Rect{X: p.X - 5, Y: p.Y - 11, W: 10, H: 11})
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
func (s *c4Scene) labelClear(e *graphs.GraphEdge, pts []render.Point, seg int, box render.Rect) bool {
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
// sides of box, past an arrowhead at an end that has one.
func lineShows(a, b render.Point, box render.Rect, heads [2]bool) bool {
	axis := 0
	if a.X == b.X {
		axis = 1
	}
	u, v := coord(a, axis), coord(b, axis)
	if u > v {
		u, v, heads[0], heads[1] = v, u, heads[1], heads[0]
	}
	if heads[0] {
		u += 11
	}
	if heads[1] {
		v -= 11
	}
	e := extent(box, axis)
	return e.lo-u >= 6 && v-e.hi >= 6
}

// crossings counts the legs of other relations that pts crosses.
func (s *c4Scene) crossings(e *graphs.GraphEdge, pts []render.Point) int {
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
func (s *c4Scene) free(e *graphs.GraphEdge, pts []render.Point) bool {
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
func (s *c4Scene) fewerBends(e *graphs.GraphEdge) []render.Point {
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
			w, _ := c4LabelRoom(e.Label, 16)
			b = render.Rect{X: mid.X - w/2 - 4, Y: b.Y - 6, W: w + 8, H: b.H + 12}
			if s.labelClear(e, pts, i, b) && lineShows(pts[i], pts[i+1], b, [2]bool{i == 0 && e.SourceMarker != graphs.MarkerNone, i == len(pts)-2 && e.TargetMarker != graphs.MarkerNone}) {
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
	ports := func(id string) (out []port) {
		r := s.box[id]
		for side, spans := range s.ports[id] {
			for _, sp := range spans {
				for t := sp.lo; t <= sp.hi; t += 8 {
					switch c4Side(side) {
					case c4Left:
						out = append(out, port{render.Point{X: r.X, Y: r.Y + t}, true, -1})
					case c4Right:
						out = append(out, port{render.Point{X: r.Right(), Y: r.Y + t}, true, 1})
					case c4Top:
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
	for _, a := range ports(e.FromID) {
		for _, b := range ports(e.ToID) {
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
func (s *c4Scene) faults(t *testing.T, name string) c4Faults {
	var f c4Faults
	note := func(format string, a ...any) {
		if os.Getenv("C4_MEASURE") != "" {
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
		if !straight[pair] && s.straightWay(e.FromID, e.ToID) {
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
					if (a.X == b.X) == (c.X == d.X) && touches(a, b, spanRect(c, d), 11) {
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
				heads := [2]bool{k == 0 && e.SourceMarker != graphs.MarkerNone, k == len(e.Route)-2 && e.TargetMarker != graphs.MarkerNone}
				ok = ok || (s.labelClear(e, e.Route, k, box) && lineShows(a, b, box, heads))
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

// c4Random writes a C4 diagram with nested boundaries, rows of any length and
// relations between any two boxes, boundaries and a box and itself included.
func c4Random(rng *rand.Rand, cards, relations int) string {
	var b strings.Builder
	b.WriteString("C4Context\n")
	fmt.Fprintf(&b, "UpdateLayoutConfig($c4ShapeInRow=\"%d\", $c4BoundaryInRow=\"%d\")\n", 1+rng.Intn(5), 1+rng.Intn(3))
	kinds := []string{"Person", "System", "SystemDb", "SystemQueue", "System_Ext", "Container"}
	words := []string{"Uses", "Reads and writes", "Sends mail", "Asks for the current price list", "Calls", "Feeds", "x"}
	var ids, groups []string
	open := 0
	for i := range cards {
		switch r := rng.Intn(6); {
		case r == 0 && open < 3:
			id := fmt.Sprintf("g%d", len(groups))
			fmt.Fprintf(&b, "Boundary(%s, \"Group %s\", \"area\") {\n", id, strings.Repeat("of things ", rng.Intn(3)))
			groups = append(groups, id)
			open++
		case r == 1 && open > 0:
			b.WriteString("}\n")
			open--
		}
		id := fmt.Sprintf("n%d", i)
		descr := ""
		if rng.Intn(2) == 0 {
			descr = strings.TrimSpace(strings.Repeat("Does some work ", 1+rng.Intn(4)))
		}
		fmt.Fprintf(&b, "%s(%s, \"Box %d\", \"%s\")\n", kinds[rng.Intn(len(kinds))], id, i, descr)
		ids = append(ids, id)
	}
	b.WriteString(strings.Repeat("}\n", open))
	pick := func() string {
		if len(groups) > 0 && rng.Intn(12) == 0 {
			return groups[rng.Intn(len(groups))]
		}
		return ids[rng.Intn(len(ids))]
	}
	for range relations {
		rel := "Rel"
		if rng.Intn(5) == 0 {
			rel = "BiRel"
		}
		tech := ""
		if rng.Intn(3) == 0 {
			tech = ", \"JSON/HTTPS\""
		}
		fmt.Fprintf(&b, "%s(%s, %s, \"%s\"%s)\n", rel, pick(), pick(), words[rng.Intn(len(words))], tech)
	}
	return b.String()
}

// TestC4View_RulesOnTheCorpus: in every C4 diagram of both corpora boxes that
// face each other are joined straight, no two lines run together, every label
// is clear on its own line and no line runs through a box or a heading or bends
// more than it needs.
func TestC4View_RulesOnTheCorpus(t *testing.T) {
	corpus := c4Corpus(t)
	var names []string
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	var total c4Faults
	for _, n := range names {
		d := mermaid.Parse(corpus[n])
		if d.Graph == nil {
			continue
		}
		f := c4SceneOf(d, c4Graph(d, nil)).faults(t, n)
		total.add(f)
		if f != (c4Faults{}) {
			t.Errorf("%s: %v", n, f)
		}
	}
	t.Logf("%d diagrams: %v", len(names), total)
}

// c4Spare is how many relations of the random placements may have a bend too many
// or miss the straight line their boxes allow: lines and labels already in the
// way can leave a route that a better order would have found. The other rules
// have no exception.
const c4Spare = 3

// TestC4View_RulesOnRandomRows runs the same rules over random placements.
func TestC4View_RulesOnRandomRows(t *testing.T) {
	var total c4Faults
	relations, bad := 0, 0
	start := time.Now()
	for seed := range int64(200) {
		rng := rand.New(rand.NewSource(seed))
		src := c4Random(rng, 3+rng.Intn(12), 2+rng.Intn(14))
		d := mermaid.Parse(src)
		f := c4SceneOf(d, c4Graph(d, nil)).faults(t, fmt.Sprintf("seed %d", seed))
		relations += len(d.Graph.Edges)
		if f != (c4Faults{}) {
			bad++
		}
		total.add(f)
		if f.unrouted+f.close+f.labels+f.through > 0 {
			t.Errorf("seed %d: %v", seed, f)
		}
	}
	if n := total.crooked + total.bent; n > c4Spare {
		t.Errorf("%d relations crooked or bent, allowed %d", n, c4Spare)
	}
	t.Logf("%d relations, %d diagrams with a fault: %v (%v)", relations, bad, total, time.Since(start))
}

// c4Large writes a C4 diagram of cards in Mermaid's default rows, ten to a
// boundary, with relations that join cards at most reach apart in the order of
// the document, one in five any two cards.
func c4Large(rng *rand.Rand, cards, relations, reach int) string {
	var b strings.Builder
	b.WriteString("C4Container\n")
	for i := range cards {
		if i%10 == 0 {
			if i > 0 {
				b.WriteString("}\n")
			}
			fmt.Fprintf(&b, "Boundary(g%d, \"Area %d\", \"system\") {\n", i/10, i/10)
		}
		fmt.Fprintf(&b, "Container(n%d, \"Service %d\", \"Go\", \"Does its share of the work\")\n", i, i)
	}
	b.WriteString("}\n")
	for range relations {
		x := rng.Intn(cards)
		y := min(max(x+rng.Intn(2*reach+1)-reach, 0), cards-1)
		if x == y || rng.Intn(5) == 0 {
			y = (x + 1 + rng.Intn(cards-1)) % cards
		}
		fmt.Fprintf(&b, "Rel(n%d, n%d, \"Calls\", \"HTTPS\")\n", x, y)
	}
	return b.String()
}

// BenchmarkC4View_Place times the placement and the routes of a diagram of the
// usual size, and of one with 200 relations, between neighbours for the most part
// and between any two cards.
func BenchmarkC4View_Place(b *testing.B) {
	for _, c := range []struct {
		name                    string
		cards, relations, reach int
	}{{"10relations", 8, 10, 4}, {"30relations", 20, 30, 5}, {"200relations", 80, 200, 6}, {"200anywhere", 80, 200, 80}} {
		d := mermaid.Parse(c4Large(rand.New(rand.NewSource(1)), c.cards, c.relations, c.reach))
		b.Run(c.name, func(b *testing.B) {
			for b.Loop() {
				c4Graph(d, nil)
			}
		})
	}
}
