package view

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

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
	sep := routeSeps(theme.Active().Tokens)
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
	useTheme(t, lightTheme())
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
	useTheme(t, lightTheme())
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
	useTheme(t, lightTheme())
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
