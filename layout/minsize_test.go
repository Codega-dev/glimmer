package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// minLeaf is a fake leaf that owns an intrinsic minimum, the half of the
// size-hints contract MinSize aggregates.
func minLeaf(id string, minW, minH int) core.Widget {
	w := testutil.NewFakeLeaf(id, minW, minH)
	w.SetMinSize(minW, minH)
	return w
}

func TestVerticalLayout_MinSize(t *testing.T) {
	children := []core.Widget{minLeaf("a", 30, 10), minLeaf("b", 50, 20), minLeaf("c", 40, 30)}
	vl := NewVerticalLayout(8)
	vl.InnerPadding = render.Box{Left: 2, Right: 3, Top: 4, Bottom: 5}

	got := vl.MinSize(children)
	// Main axis: 10+20+30 summed, plus 2 gaps of 8, plus 4+5 padding.
	// Cross axis: the widest child min (50) plus 2+3 padding.
	if want := (render.Size{W: 55, H: 85}); got != want {
		t.Errorf("MinSize = %+v, want %+v", got, want)
	}
	if natural := vl.Measure(children, render.Constraints{}); got.W > natural.W || got.H > natural.H {
		t.Errorf("MinSize %+v exceeds natural Measure %+v — a floor must never exceed the preferred size", got, natural)
	}
}

func TestHorizontalLayout_MinSize(t *testing.T) {
	children := []core.Widget{minLeaf("a", 30, 10), minLeaf("b", 50, 20)}
	hl := NewHorizontalLayout(4)

	got := hl.MinSize(children)
	if want := (render.Size{W: 84, H: 20}); got != want {
		t.Errorf("MinSize = %+v, want %+v (30+4+50 wide, tallest min high)", got, want)
	}
}

// TestLayout_MinSizeIgnoresNaturalSize pins the distinction the bug turned on:
// MinSize aggregates what children DECLARE as their floor, not what they'd like
// to be. A child with a big natural size and no min contributes nothing.
func TestLayout_MinSizeIgnoresNaturalSize(t *testing.T) {
	roomy := testutil.NewFakeLeaf("roomy", 400, 400) // natural only, no min
	floored := minLeaf("floored", 10, 44)

	vl := NewVerticalLayout(0)
	got := vl.MinSize([]core.Widget{roomy, floored})
	if want := (render.Size{W: 10, H: 44}); got != want {
		t.Errorf("MinSize = %+v, want %+v — only declared minimums count", got, want)
	}
}

func TestGridLayout_MinSize(t *testing.T) {
	// 2x2: column mins are max(20,60)=60 and max(30,10)=30; row mins are
	// max(15,25)=25 and max(35,5)=35.
	g := NewGridLayout(2, 6, 9)
	children := []core.Widget{
		minLeaf("a", 20, 15), minLeaf("b", 30, 25),
		minLeaf("c", 60, 35), minLeaf("d", 10, 5),
	}

	got := g.MinSize(children)
	if want := (render.Size{W: 96, H: 69}); got != want {
		t.Errorf("MinSize = %+v, want %+v (60+6+30 wide, 25+9+35 high)", got, want)
	}
}

// TestWrapLayout_MinSize documents the deliberately conservative aggregate: a
// wrap can always reflow to one child per row, so its floor is the largest
// single child, not a sum.
func TestWrapLayout_MinSize(t *testing.T) {
	w := NewWrapLayout(5, 5)
	children := []core.Widget{minLeaf("a", 30, 10), minLeaf("b", 50, 20), minLeaf("c", 40, 15)}

	got := w.MinSize(children)
	if want := (render.Size{W: 50, H: 20}); got != want {
		t.Errorf("MinSize = %+v, want %+v (widest and tallest single child min)", got, want)
	}
}

func TestLayout_MinSizeEmpty(t *testing.T) {
	for name, l := range map[string]core.Layout{
		"vertical":   NewVerticalLayout(8),
		"horizontal": NewHorizontalLayout(8),
		"grid":       NewGridLayout(3, 8, 8),
		"wrap":       NewWrapLayout(8, 8),
	} {
		if got := l.MinSize(nil); got != (render.Size{}) {
			t.Errorf("%s MinSize(nil) = %+v, want zero — no children, no floor", name, got)
		}
	}
}

// TestShrinkRespectsAggregatedMin is the layout-level statement of the bug: a
// column that must shrink stops at each child's declared min and overflows the
// remainder rather than crushing anyone below it.
func TestShrinkRespectsAggregatedMin(t *testing.T) {
	greedy := testutil.NewFakeLeaf("greedy", 100, 2000)
	greedy.SetStretch(1, 1)
	floored := minLeaf("floored", 100, 44)

	vl := NewVerticalLayout(0)
	vl.Arrange([]core.Widget{greedy, floored}, render.Rect{X: 0, Y: 0, W: 200, H: 300})

	if got := floored.Bounds().H; got != 44 {
		t.Errorf("floored child laid out at %d, want its 44px min", got)
	}
}
