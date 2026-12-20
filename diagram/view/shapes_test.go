package view

import (
	"math"
	"os"
	"regexp"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
)

var _ graphs.Outliner = (*shapeNode)(nil)

func area(p [][2]float64) float64 {
	var a float64
	for i, j := 0, len(p)-1; i < len(p); j, i = i, i+1 {
		a += p[j][0]*p[i][1] - p[i][0]*p[j][1]
	}
	return math.Abs(a) / 2
}

// TestShapes_OutlineClosed: every shape the model names reports a polygon of
// at least three distinct vertices, enclosing real area, inside the box it is
// asked about and expressed in that box's space.
func TestShapes_OutlineClosed(t *testing.T) {
	for _, sh := range knownShapes() {
		t.Run(string(sh), func(t *testing.T) {
			n := laid(sh, "Label", "")
			b := n.Bounds()
			pg := n.Outline(b)
			if len(pg) < 3 {
				t.Fatalf("outline has %d vertices, want at least 3", len(pg))
			}
			if pg[0] == pg[len(pg)-1] {
				t.Errorf("outline repeats its first vertex at the end; closure is implicit")
			}
			if a := area(pg); a < 4 {
				t.Errorf("outline area %.1f, want a real shape", a)
			}
			const eps = 1e-6
			for _, v := range pg {
				if v[0] < float64(b.X)-eps || v[0] > float64(b.X+b.W)+eps ||
					v[1] < float64(b.Y)-eps || v[1] > float64(b.Y+b.H)+eps {
					t.Fatalf("vertex %v outside box %+v", v, b)
				}
			}
			// The same node asked about a box moved by (40, 30) answers the
			// same polygon moved by (40, 30).
			moved := n.Outline(render.Rect{X: b.X + 40, Y: b.Y + 30, W: b.W, H: b.H})
			for i := range pg {
				if math.Abs(moved[i][0]-pg[i][0]-40) > eps || math.Abs(moved[i][1]-pg[i][1]-30) > eps {
					t.Fatalf("outline is not in the box's space at vertex %d", i)
				}
			}
		})
	}
}

// TestShapes_Hit: the middle of every shape is a hit; a shape that does not
// fill its box leaves at least one corner of it empty, and a rectangle leaves
// none; a point beyond the box is a miss for all.
func TestShapes_Hit(t *testing.T) {
	// The asymmetric flag and the fork bar keep every corner: the flag's
	// notch is mid-edge (checked below) and the bar's rounding is under a pixel
	// at this size.
	fills := map[diagram.Shape]bool{
		diagram.ShapeRect: true, diagram.ShapeSubroutine: true,
		diagram.ShapeAsymmetric: true, diagram.ShapeFork: true,
	}
	for _, sh := range knownShapes() {
		t.Run(string(sh), func(t *testing.T) {
			n := laid(sh, "Label", "")
			b := n.Bounds()
			mid := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			if !n.contains(mid) {
				t.Errorf("centre %v misses", mid)
			}
			empty := 0
			for _, c := range []render.Point{
				{X: b.X + 1, Y: b.Y + 1}, {X: b.X + b.W - 2, Y: b.Y + 1},
				{X: b.X + 1, Y: b.Y + b.H - 2}, {X: b.X + b.W - 2, Y: b.Y + b.H - 2},
			} {
				if !n.contains(c) {
					empty++
				}
			}
			if fills[sh] && empty != 0 {
				t.Errorf("%d corners miss, want none", empty)
			}
			if !fills[sh] && empty == 0 {
				t.Errorf("every corner of the box hits; the shape fills its box")
			}
			if n.contains(render.Point{X: b.X - 3, Y: b.Y + b.H/2}) {
				t.Errorf("a point left of the box hits")
			}
			if sh == diagram.ShapeAsymmetric && n.contains(render.Point{X: b.X + 2, Y: b.Y + b.H/2}) {
				t.Errorf("the flag's notch hits")
			}
		})
	}
}

// TestShapes_UnknownFallsBackToRect: a shape name the view cannot draw, and the
// empty shape, are a rectangle of the rectangle's size.
func TestShapes_UnknownFallsBackToRect(t *testing.T) {
	want := laid(diagram.ShapeRect, "Label", "")
	for _, sh := range []diagram.Shape{"wibble", ""} {
		n := laid(sh, "Label", "")
		if n.Bounds() != want.Bounds() {
			t.Errorf("%q bounds %+v, want %+v", sh, n.Bounds(), want.Bounds())
		}
		pg, wp := n.Outline(n.Bounds()), want.Outline(want.Bounds())
		if len(pg) != len(wp) {
			t.Fatalf("%q outline has %d vertices, rect has %d", sh, len(pg), len(wp))
		}
		for i := range pg {
			if pg[i] != wp[i] {
				t.Errorf("%q vertex %d = %v, want %v", sh, i, pg[i], wp[i])
			}
		}
	}
}

// TestShapes_CoverTheModel: every Shape constant the model declares is drawn.
func TestShapes_CoverTheModel(t *testing.T) {
	src, err := os.ReadFile("../model.go")
	if err != nil {
		t.Fatal(err)
	}
	names := regexp.MustCompile(`(?m)^\s+(Shape\w+)\s+Shape = "([^"]+)"`).FindAllStringSubmatch(string(src), -1)
	if len(names) < 20 {
		t.Fatalf("found only %d Shape constants in model.go; the pattern is stale", len(names))
	}
	for _, m := range names {
		if _, ok := shapeDefs[diagram.Shape(m[2])]; !ok {
			t.Errorf("model shape %s (%q) has no drawing", m[1], m[2])
		}
	}
	if len(names) != len(knownShapes()) {
		t.Errorf("model declares %d shapes, knownShapes lists %d", len(names), len(knownShapes()))
	}
}

// TestShapes_PseudoStatesIgnoreLabels: start, end, fork and choice have a fixed
// size and paint no text, whatever the label says.
func TestShapes_PseudoStatesIgnoreLabels(t *testing.T) {
	for _, sh := range []diagram.Shape{diagram.ShapeStateStart, diagram.ShapeStateEnd, diagram.ShapeFork, diagram.ShapeChoice} {
		a, b := laid(sh, "", ""), laid(sh, "a much longer label than fits", "")
		if a.Bounds() != b.Bounds() {
			t.Errorf("%s: size depends on the label: %+v vs %+v", sh, a.Bounds(), b.Bounds())
		}
	}
}

// TestShapes_ForkTurnsUpright: a fork in a left-to-right diagram is a tall bar.
func TestShapes_ForkTurnsUpright(t *testing.T) {
	n := &diagram.Node{ID: "f", Shape: diagram.ShapeFork}
	h := newShapeNode("h", n, n.Style, nil, nodeOpts{})
	v := newShapeNode("v", n, n.Style, nil, nodeOpts{Vertical: true})
	hs, vs := h.Measure(render.Constraints{}), v.Measure(render.Constraints{})
	if hs.W <= hs.H || vs.H <= vs.W || hs.W != vs.H {
		t.Errorf("horizontal %+v vertical %+v", hs, vs)
	}
	v.Layout(render.Rect{W: vs.W, H: vs.H})
	if !v.contains(render.Point{X: vs.W / 2, Y: vs.H / 2}) || v.contains(render.Point{X: vs.W / 2, Y: -2}) {
		t.Errorf("an upright fork's hit area is off")
	}
}
