package view

import (
	"fmt"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// routeTokens are the light theme's tokens, built once: the route cases take
// their separations from them without reading or setting the active theme, so a
// test that only builds and routes a case can run in parallel.
var (
	routeTokenBuilds int // how many times routeTokens was built; TestRouteTokensAreBuiltOnce pins it at one
	routeTokens      = sync.OnceValue(func() theme.Tokens {
		routeTokenBuilds++
		return lightTheme().Tokens
	})
)

// TestRouteTokensAreBuiltOnce: the tokens the parallel route tests share are
// built once however many times they are asked for.
func TestRouteTokensAreBuiltOnce(t *testing.T) {
	a, b := routeTokens(), routeTokens()
	if routeTokenBuilds != 1 {
		t.Fatalf("routeTokens was built %d times, want once", routeTokenBuilds)
	}
	if a != b {
		t.Fatal("the two answers differ")
	}
}

// routeCase is a picture for the router with no diagram behind it: boxes at the
// cells of a grid, a group round some of them, and lines with sides of their own.
type routeCase struct {
	in  routeInput
	box map[string]*routeBox
}

// newRouteCase is boxes a to i, 80 x 40, on a page of three columns and rows,
// each in the middle of its cell. The middle one is a group g that holds e and f
// side by side.
func newRouteCase() *routeCase {
	sep := routeSeps(routeTokens())
	sep.pad, sep.head, sep.gx, sep.gy = 12, 8, 32, 32
	c := &routeCase{in: routeInput{sep: sep, page: &routeBox{}}, box: map[string]*routeBox{}}
	add := func(to *routeBox, row, col int, id string) *routeBox {
		b := &routeBox{id: id, parent: to, w: 80, h: 40}
		b.ports = func(w, h int) [4][]routeSpan { return outlinePorts(nil, w, h, sep) }
		to.grid.cells = append(to.grid.cells, routeCell{row: row, col: col, span: 1, box: b, own: [2]int{80, 40}})
		c.box[id] = b
		return b
	}
	c.in.page.grid = newRouteGrid(3, 3, sep, false)
	for i, id := range []string{"a", "b", "c", "d", "", "h", "i", "j", "k"} {
		if id != "" {
			add(c.in.page, i/3, i%3, id)
		}
	}
	g := &routeBox{id: "g", parent: c.in.page, group: true, w: 60, h: 16, grid: newRouteGrid(2, 1, sep, true)}
	c.in.page.grid.cells = append(c.in.page.grid.cells, routeCell{row: 1, col: 1, span: 1, box: g})
	c.box["g"] = g
	add(g, 0, 0, "e")
	add(g, 0, 1, "f")
	return c
}

func (c *routeCase) line(from string, out routeSides, to string, in routeSides, w int) *routeLine {
	l := &routeLine{from: c.box[from], to: c.box[to], leave: [2]routeSides{out, in}, head: [2]bool{false, true}}
	if w > 0 {
		l.w, l.h = w, 20
	}
	c.in.lines = append(c.in.lines, l)
	return l
}

// onSide is the side of b that the end p of a line lies on, the line going on to q.
func onSide(b *routeBox, p, q render.Point) (routeSide, bool) {
	level := p.Y == q.Y
	switch r := b.rect; {
	case level && p.X == r.X && p.Y > r.Y && p.Y < r.Bottom():
		return sideLeft, true
	case level && p.X == r.Right() && p.Y > r.Y && p.Y < r.Bottom():
		return sideRight, true
	case !level && p.Y == r.Y && p.X > r.X && p.X < r.Right():
		return sideTop, true
	case !level && p.Y == r.Bottom() && p.X > r.X && p.X < r.Right():
		return sideBottom, true
	}
	return 0, false
}

// check holds every line of c to its sides, to a way round every box and heading,
// to its distance from the others and to a place for its label.
func (c *routeCase) check(t *testing.T, name string) {
	t.Helper()
	for i, l := range c.in.lines {
		at := fmt.Sprintf("%s: line %d, %s to %s, %v", name, i, l.from.id, l.to.id, l.pts)
		if len(l.pts) < 2 || l.onTop {
			t.Errorf("%s: no way of its own", at)
			continue
		}
		n := len(l.pts) - 1
		for end, b := range [2]*routeBox{l.from, l.to} {
			p, q := l.pts[end*n], l.pts[end*(n-2)+1]
			if side, ok := onSide(b, p, q); !ok || !l.leave[end].has(side) {
				t.Errorf("%s: end %d is on side %v of %v (on it: %v)", at, end, side, b.rect, ok)
			}
		}
		if l.w > 0 && l.seg < 0 {
			t.Errorf("%s: its label has no place", at)
		}
		for k := 0; k < n; k++ {
			a, b := l.pts[k], l.pts[k+1]
			for id, o := range c.box {
				if r := o.rect; !o.group && touches(a, b, r, 0) {
					t.Errorf("%s: runs through %s", at, id)
				}
				if o.group && touches(a, b, o.title, 0) {
					t.Errorf("%s: runs through the heading of %s", at, id)
				}
			}
			for _, o := range c.in.lines[:i] {
				for m := 0; m+1 < len(o.pts); m++ {
					if (a.X == b.X) == (o.pts[m].X == o.pts[m+1].X) && touches(a, b, legRect(o.pts[m], o.pts[m+1]), 11) {
						t.Errorf("%s: runs together with %s to %s", at, o.from.id, o.to.id)
					}
				}
			}
		}
	}
}

// TestRoute_EveryPairOfSides: a line between two boxes leaves and arrives on the
// sides it names, whichever two those are and wherever the boxes stand, with a
// label and without.
func TestRoute_EveryPairOfSides(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	for _, pair := range [][2]string{{"a", "b"}, {"b", "a"}, {"a", "c"}, {"a", "d"}, {"a", "k"}, {"e", "f"}, {"d", "f"}, {"b", "g"}, {"g", "j"}, {"g", "h"}, {"a", "a"}, {"e", "e"}, {"g", "e"}, {"f", "g"}, {"g", "g"}} {
		for out := sideLeft; out <= sideBottom; out++ {
			for in := sideLeft; in <= sideBottom; in++ {
				for _, w := range []int{0, 60} {
					if pair[0] == pair[1] && out == in && w > 0 && pair[0] != "g" {
						continue // a box this small has no room for a label between two ends on one side
					}
					c := newRouteCase()
					c.line(pair[0], sidesOf(out), pair[1], sidesOf(in), w)
					routeDiagram(c.in)
					c.check(t, fmt.Sprintf("%v %v-%v label %d", pair, out, in, w))
				}
			}
		}
	}
}

// TestRoute_FacingSidesAreStraight: the sides that face each other make one
// straight line, and any other choice does not.
func TestRoute_FacingSidesAreStraight(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	for _, k := range []struct {
		from     string
		out      routeSides
		to       string
		in       routeSides
		straight bool
	}{
		{"a", sidesOf(sideRight), "b", sidesOf(sideLeft), true},
		{"b", sidesOf(sideLeft), "a", sidesOf(sideRight), true},
		{"a", sidesOf(sideBottom), "d", sidesOf(sideTop), true},
		{"b", sidesOf(sideBottom), "g", sidesOf(sideTop), true},
		{"g", sidesOf(sideRight), "h", sidesOf(sideLeft), true},
		{"g", sidesOf(sideLeft, sideRight), "h", 0, true},
		{"a", 0, "b", 0, true},
		{"a", sidesOf(sideBottom), "b", sidesOf(sideLeft), false},
		{"g", sidesOf(sideTop), "h", sidesOf(sideLeft), false},
	} {
		c := newRouteCase()
		l := c.line(k.from, k.out, k.to, k.in, 40)
		routeDiagram(c.in)
		c.check(t, fmt.Sprint(k))
		if (len(l.pts) == 2) != k.straight {
			t.Errorf("%v: %v", k, l.pts)
		}
	}
}

// TestRoute_SidesSideBySide: several lines from one side of a box and of a group
// keep their distance, and the grid its promises.
func TestRoute_SidesSideBySide(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	c := newRouteCase()
	c.line("a", sidesOf(sideRight), "b", sidesOf(sideLeft), 50)
	c.line("a", sidesOf(sideBottom), "g", sidesOf(sideLeft), 50)
	c.line("a", sidesOf(sideBottom), "i", sidesOf(sideTop), 0)
	c.line("g", sidesOf(sideRight), "c", sidesOf(sideBottom), 50)
	c.line("g", sidesOf(sideRight), "h", sidesOf(sideLeft), 0)
	c.line("g", sidesOf(sideBottom), "k", sidesOf(sideTop), 50)
	c.line("f", sidesOf(sideBottom), "j", sidesOf(sideRight), 0)
	c.line("e", sidesOf(sideRight), "f", sidesOf(sideLeft), 50)
	routeDiagram(c.in)
	c.check(t, "side by side")
	mid := func(id string, axis int) int { e := extent(c.box[id].rect, axis); return (e.lo + e.hi) / 2 }
	for _, col := range [][3]string{{"a", "d", "i"}, {"b", "g", "j"}, {"c", "h", "k"}} {
		if x, y, z := mid(col[0], 0), mid(col[1], 0), mid(col[2], 0); abs(x-y) > 1 || abs(y-z) > 1 {
			t.Errorf("column %v has middles %d %d %d", col, x, y, z)
		}
	}
	for _, b := range c.box {
		if !b.group && (b.rect.W != 80 || b.rect.H != 40) {
			t.Errorf("%s is %v", b.id, b.rect)
		}
	}
}

// newLatticeCase is the boxes of newRouteCase on a lattice: a, b, c in the first row, d,
// e and f in the second, h past them, i, j and k in the third, and the group g round e
// and f. p is a box no larger than the pitch of two lines, in the fourth row under j,
// and q one like it in g, under f.
func newLatticeCase() *routeCase {
	sep := routeSeps(routeTokens())
	sep.pad, sep.head, sep.gx, sep.gy = 16, 8, 40, 40
	c := &routeCase{in: routeInput{sep: sep, page: &routeBox{lattice: &routeLattice{}}}, box: map[string]*routeBox{}}
	for axis, n := range [2]int{4, 5} {
		for range n {
			c.in.page.lattice.least[axis] = append(c.in.page.lattice.least[axis], 48)
		}
	}
	g := &routeBox{id: "g", parent: c.in.page, group: true, w: 60, h: 16}
	c.box["g"] = g
	c.in.page.kids = append(c.in.page.kids, g)
	for _, b := range []struct {
		id       string
		col, row int
		size     int
		in       *routeBox
	}{{"a", 0, 0, 80, c.in.page}, {"b", 1, 0, 80, c.in.page}, {"c", 2, 0, 80, c.in.page}, {"d", 0, 1, 80, c.in.page}, {"e", 1, 1, 80, g}, {"f", 2, 1, 80, g}, {"q", 2, 2, 16, g},
		{"h", 3, 1, 80, c.in.page}, {"i", 0, 3, 80, c.in.page}, {"j", 1, 3, 80, c.in.page}, {"k", 2, 3, 80, c.in.page}, {"p", 1, 4, 16, c.in.page}} {
		box := &routeBox{id: b.id, parent: b.in, w: b.size, h: min(b.size, 48), on: [2]int{b.col, b.row}}
		box.mid = [2]int{box.w / 2, box.h / 2}
		if box.spans = outlinePorts(nil, box.w, box.h, sep); b.size == 16 {
			for side := range box.spans {
				box.spans[side] = []routeSpan{{8, 8}}
			}
		}
		b.in.kids = append(b.in.kids, box)
		c.box[b.id] = box
	}
	return c
}

// TestRoute_OnALattice: every pair of sides holds for boxes on shared columns and
// rows too, between two boxes, a box and a group, a group and a box in it, and the
// smallest of boxes; the lines of the lattice stay straight and in their order, and
// the group holds its members and no other.
func TestRoute_OnALattice(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	for _, pair := range [][2]string{{"a", "b"}, {"b", "a"}, {"a", "k"}, {"d", "f"}, {"b", "g"}, {"g", "j"}, {"g", "h"}, {"a", "a"}, {"g", "e"}, {"f", "g"}, {"p", "j"}, {"q", "g"}, {"h", "q"}} {
		for out := sideLeft; out <= sideBottom; out++ {
			for in := sideLeft; in <= sideBottom; in++ {
				for _, w := range []int{0, 60} {
					if pair[0] == pair[1] && out == in && w > 0 {
						continue // no room for a label between two ends on one side
					}
					c := newLatticeCase()
					c.line(pair[0], sidesOf(out), pair[1], sidesOf(in), w)
					routeDiagram(c.in)
					name := fmt.Sprintf("%v %v-%v label %d", pair, out, in, w)
					c.check(t, name)
					c.checkLattice(t, name)
				}
			}
		}
	}
}

// checkLattice holds the boxes of c to their lines and the group to its members.
func (c *routeCase) checkLattice(t *testing.T, name string) {
	t.Helper()
	at := [2]map[int]int{{}, {}}
	g := c.box["g"]
	for id, b := range c.box {
		if b == g {
			continue
		}
		if in := b.parent == g; in != within(b.rect, g.rect) || !in && b.rect.Overlaps(g.rect) {
			t.Errorf("%s: %s %v and the group %v", name, id, b.rect, g.rect)
		}
		for axis := range 2 {
			v := extent(b.rect, axis).lo + b.mid[axis]
			if was, ok := at[axis][b.on[axis]]; ok && was != v {
				t.Errorf("%s: %s is at %d on line %d of axis %d, another at %d", name, id, v, b.on[axis], axis, was)
			}
			at[axis][b.on[axis]] = v
		}
	}
	for axis := range at {
		for j := 1; j < len(at[axis]); j++ {
			if at[axis][j]-at[axis][j-1] < 48 {
				t.Errorf("%s: lines %d and %d of axis %d are at %d and %d", name, j-1, j, axis, at[axis][j-1], at[axis][j])
			}
		}
	}
}

// TestRoute_BesideABox: an end at a group that names a box in it meets the border
// beside that box, whichever side it is on, also when the box has one place for a
// line and the other end lies in the group; two lines to two boxes stand apart.
func TestRoute_BesideABox(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	for side := sideLeft; side <= sideBottom; side++ {
		for _, k := range [][2]string{{"d", "e"}, {"c", "f"}, {"h", "q"}, {"k", "q"}, {"e", "q"}} {
			c := newLatticeCase()
			l := c.line(k[0], 0, "g", sidesOf(side), 0)
			l.beside[1] = c.box[k[1]]
			routeDiagram(c.in)
			name := fmt.Sprintf("%v side %v", k, side)
			c.check(t, name)
			b, end := c.box[k[1]].rect, l.pts[len(l.pts)-1]
			if v, e := coord(end, 1-int(side)/2), extent(b, 1-int(side)/2); v < e.lo || v > e.hi {
				t.Errorf("%s: ends at %v, the box is %v", name, end, b)
			}
		}
	}
	c := newLatticeCase()
	for i, id := range []string{"f", "q"} {
		c.line("h", 0, "g", sidesOf(sideRight), 0).beside[1] = c.box[id]
		c.in.lines[i].head = [2]bool{}
	}
	routeDiagram(c.in)
	c.check(t, "two lines")
}

// TestRoute_ThroughASmallBox: a line that ends at a box no larger than the pitch
// leaves the box's other sides free, whether it is straight or not.
func TestRoute_ThroughASmallBox(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	c := newLatticeCase()
	c.line("j", sidesOf(sideBottom), "p", sidesOf(sideTop), 0)
	c.line("p", sidesOf(sideBottom), "i", sidesOf(sideBottom), 40)
	c.line("p", sidesOf(sideLeft), "a", sidesOf(sideLeft), 0)
	c.line("p", sidesOf(sideRight), "h", sidesOf(sideBottom), 0)
	routeDiagram(c.in)
	c.check(t, "four lines at a point")
}

// TestRoute_AHeadingMakesWay: a heading that covers the box a line comes down to
// moves past the line, which is then straight, and one that is not in the way stays;
// either way it lies in its group, clear of every line.
func TestRoute_AHeadingMakesWay(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	for _, k := range []struct {
		wide  int // the heading
		aside bool
	}{{100, true}, {20, false}} {
		c := newLatticeCase()
		g := c.box["g"]
		g.w, g.past, g.pastBy = k.wide, c.box["e"], 8
		l := c.line("b", sidesOf(sideBottom), "e", sidesOf(sideTop), 0)
		routeDiagram(c.in)
		name := fmt.Sprintf("a heading of %d", k.wide)
		c.check(t, name)
		c.checkLattice(t, name)
		if g.aside != k.aside || len(l.pts) != 2 {
			t.Errorf("%s: aside %v, %v", name, g.aside, l.pts)
		}
		if !within(g.title, g.rect) || g.aside && g.title.X < c.box["e"].rect.X+c.box["e"].mid[0]+8 {
			t.Errorf("%s: the heading is at %v in %v", name, g.title, g.rect)
		}
	}
}

// TestRoute_ThroughTheMiddleOfABox: a straight line between two boxes in line runs
// through the point each has on the line, though a box beside it leaves more room
// on one side, and two of them stand about it.
func TestRoute_ThroughTheMiddleOfABox(t *testing.T) {
	t.Parallel() // routes boxes of its own: no widget, theme or clock
	c := newLatticeCase()
	one := c.line("b", sidesOf(sideBottom), "j", sidesOf(sideTop), 0)
	c.box["g"].kids = c.box["g"].kids[1:] // e makes room
	delete(c.box, "e")
	two := []*routeLine{c.line("i", sidesOf(sideRight), "j", sidesOf(sideLeft), 0), c.line("i", sidesOf(sideRight), "j", sidesOf(sideLeft), 0)}
	routeDiagram(c.in)
	c.check(t, "middle")
	if x := c.box["b"].rect.X + c.box["b"].mid[0]; len(one.pts) != 2 || one.pts[0].X != x {
		t.Errorf("%v, the box is at %d", one.pts, x)
	}
	y := c.box["i"].rect.Y + c.box["i"].mid[1]
	if a, b := two[0].pts[0].Y, two[1].pts[0].Y; abs(a-b) < 16 || abs(a+b-2*y) > 16 {
		t.Errorf("two lines at %d and %d, the box at %d", a, b, y)
	}
}
