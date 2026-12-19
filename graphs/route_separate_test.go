package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// Two lanes one pixel apart become two lanes, and the legs beside the moved
// lane follow it.
func TestSeparatePair_MovesMergedLane(t *testing.T) {
	a := []pointF{{X: 0, Y: 10}, {X: 100, Y: 10}, {X: 100, Y: 200}, {X: 300, Y: 200}}
	b := []pointF{{X: 0, Y: 30}, {X: 101, Y: 30}, {X: 101, Y: 180}, {X: 300, Y: 180}}
	if !routesShareSegment(a, b) {
		t.Fatal("setup: lanes one pixel apart should count as shared")
	}
	if !separatePair(a, b, laneBoxes{all: [][]pointF{a, b}}) {
		t.Fatal("separatePair moved nothing")
	}
	if routesShareSegment(a, b) {
		t.Errorf("still shared: %v and %v", a, b)
	}
	if d := b[1].X - a[1].X; d < routeLaneMerge {
		t.Errorf("lanes are %v apart, want at least %v", d, routeLaneMerge)
	}
	// Orthogonal still, and the legs kept their direction.
	for _, r := range [][]pointF{a, b} {
		for i := 0; i+1 < len(r); i++ {
			if r[i].X != r[i+1].X && r[i].Y != r[i+1].Y {
				t.Errorf("route %v has a diagonal at %d", r, i)
			}
		}
	}
	if b[0].X != 0 || b[len(b)-1].X != 300 || b[0].Y != 30 || b[len(b)-1].Y != 180 {
		t.Errorf("ports moved: %v", b)
	}
}

// A lane is never moved onto a node.
func TestSeparatePair_StaysOffNodes(t *testing.T) {
	a := []pointF{{X: 0, Y: 10}, {X: 100, Y: 10}, {X: 100, Y: 200}, {X: 300, Y: 200}}
	b := []pointF{{X: 0, Y: 30}, {X: 101, Y: 30}, {X: 101, Y: 180}, {X: 300, Y: 180}}
	// Boxes on both sides of the lanes, leaving no room for a move.
	boxes := []render.Rect{{X: 104, Y: 60, W: 40, H: 80}, {X: 60, Y: 60, W: 38, H: 80}}
	before := append([]pointF(nil), b...)
	separatePair(a, b, laneBoxes{all: [][]pointF{a, b}, rects: boxes})
	if rectHits(b, boxes) > rectHits(before, boxes) {
		t.Errorf("lane moved onto a node: %v", b)
	}
}

// A port stub on a plain node slides along the node's side to separate; the
// port of a shaped node does not move.
func TestSeparatePair_StubSlidesPortOnPlainNodeOnly(t *testing.T) {
	node := render.Rect{X: 100, Y: 0, W: 60, H: 100}
	mk := func() ([]pointF, []pointF) {
		a := []pointF{{X: 160, Y: 40}, {X: 300, Y: 40}, {X: 300, Y: 300}}
		b := []pointF{{X: 160, Y: 41}, {X: 250, Y: 41}, {X: 250, Y: 200}}
		return a, b
	}
	a, b := mk()
	if !separatePair(a, b, laneBoxes{all: [][]pointF{a, b}, sides: []render.Rect{node}, shaped: []bool{false}}) {
		t.Fatal("plain node: nothing moved")
	}
	if routesShareSegment(a, b) {
		t.Errorf("plain node: still shared: %v %v", a, b)
	}
	for _, r := range [][]pointF{a, b} {
		if r[0].X != 160 || r[0].Y < 4 || r[0].Y > 96 {
			t.Errorf("port %v left the node's side", r[0])
		}
	}
	a, b = mk()
	if separatePair(a, b, laneBoxes{all: [][]pointF{a, b}, sides: []render.Rect{node}, shaped: []bool{true}}) {
		t.Errorf("shaped node: a port slid off the outline: %v %v", a, b)
	}
}

// A ray along a box edge that passes a diamond's tip within half a stroke
// lands on the tip, instead of leaving the line floating at the box's corner.
func TestSnapToOutline_GrazingTip(t *testing.T) {
	diamond := [][2]float64{{46.5, 5.5}, {89.5, 29.5}, {46.5, 53.5}, {3.5, 29.5}}
	got := snapToOutline(diamond, pointF{X: 90, Y: 5}, pointF{X: -1, Y: 0})
	if got.X != 46.5 || got.Y != 5 {
		t.Errorf("snap to the top tip = %v, want x 46.5 on the same row", got)
	}
	// Further than half a stroke away it is a miss, and the point stays.
	if got := snapToOutline(diamond, pointF{X: 90, Y: 1}, pointF{X: -1, Y: 0}); got != (pointF{X: 90, Y: 1}) {
		t.Errorf("a ray 4.5 px off the tip moved to %v", got)
	}
}
