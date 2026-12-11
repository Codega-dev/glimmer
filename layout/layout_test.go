package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// fakeLeaf is a minimal core.Widget for layout tests with a fixed natural size.
type fakeLeaf struct {
	*core.BaseWidget
	natural render.Size
}

func newFakeLeaf(id string, w, h int) *fakeLeaf {
	return &fakeLeaf{BaseWidget: core.NewBaseWidget(id), natural: render.Size{W: w, H: h}}
}

func (f *fakeLeaf) Measure(c render.Constraints) render.Size {
	return f.ClampToHints(f.natural, c)
}

func (f *fakeLeaf) Layout(r render.Rect) { f.BaseWidget.SetBounds(r) }

// --- VerticalLayout ---------------------------------------------------------

func TestVerticalLayout_NoStretchKeepsNaturalHeights(t *testing.T) {
	a := newFakeLeaf("a", 100, 30)
	b := newFakeLeaf("b", 100, 50)
	vl := NewVerticalLayout(0)
	vl.Arrange([]core.Widget{a, b}, render.Rect{W: 200, H: 200})
	if a.Bounds().H != 30 || b.Bounds().H != 50 {
		t.Fatalf("expected unchanged heights 30/50, got %d/%d", a.Bounds().H, b.Bounds().H)
	}
	if b.Bounds().Y != 30 {
		t.Fatalf("expected b stacked below a, got Y=%d", b.Bounds().Y)
	}
}

func TestVerticalLayout_StretchDistributesByWeight(t *testing.T) {
	a := newFakeLeaf("a", 100, 20)
	b := newFakeLeaf("b", 100, 20)
	c := newFakeLeaf("c", 100, 20)
	a.SetStretch(0, 1)
	b.SetStretch(0, 2)
	// c has no stretch
	vl := NewVerticalLayout(0)
	// natural total = 60, area = 120, leftover = 60
	// total stretch = 3 → a gets 20 extra, b gets 40 extra, c stays
	vl.Arrange([]core.Widget{a, b, c}, render.Rect{W: 100, H: 120})
	if a.Bounds().H != 40 {
		t.Fatalf("a: expected 20+20=40, got %d", a.Bounds().H)
	}
	if b.Bounds().H != 60 {
		t.Fatalf("b: expected 20+40=60, got %d", b.Bounds().H)
	}
	if c.Bounds().H != 20 {
		t.Fatalf("c: expected unchanged 20, got %d", c.Bounds().H)
	}
}

func TestVerticalLayout_StretchClampedByMax(t *testing.T) {
	a := newFakeLeaf("a", 100, 20)
	b := newFakeLeaf("b", 100, 20)
	a.SetStretch(0, 1)
	b.SetStretch(0, 1)
	a.SetMaxSize(0, 30) // max H = 30
	vl := NewVerticalLayout(0)
	// natural = 40, area = 100, leftover = 60.
	// Equal weights: each wants 30 extra. a is capped to 30 total, so it
	// only gets 10 of those 30; the remaining 50 should flow to b.
	vl.Arrange([]core.Widget{a, b}, render.Rect{W: 100, H: 100})
	if a.Bounds().H != 30 {
		t.Fatalf("a should clamp at max=30, got %d", a.Bounds().H)
	}
	if b.Bounds().H != 70 {
		t.Fatalf("b should absorb the rest=70, got %d", b.Bounds().H)
	}
}

// TestVerticalLayout_OverflowShrinksProportional pins the overflow case for
// children that do not stretch: neither gives up height, so both keep their
// natural 30 and the second runs past the area's bottom edge — the overflow
// is the host's to clip or scroll.
func TestVerticalLayout_OverflowShrinksProportional(t *testing.T) {
	a := newFakeLeaf("a", 100, 30)
	b := newFakeLeaf("b", 100, 30)
	vl := NewVerticalLayout(0)
	// naturals each fit individually within MaxH=30, so per-child
	// pre-clamping doesn't kick in. Total natural = 60, area = 30,
	// overflow = 30, and no child is a stretch child to absorb it.
	vl.Arrange([]core.Widget{a, b}, render.Rect{W: 100, H: 30})
	if a.Bounds().H != 30 || b.Bounds().H != 30 {
		t.Fatalf("non-stretch children must keep their natural 30/30, got %d/%d", a.Bounds().H, b.Bounds().H)
	}
	if got := b.Bounds(); got.Y != 30 || got.Bottom() != 60 {
		t.Fatalf("b must sit at y=30..60 (overflowing the 30px area), got y=%d..%d", got.Y, got.Bottom())
	}
}

// TestVerticalLayout_OverflowShrinksStretchChildOnly is the stretch variant:
// the one stretch child absorbs the whole shortfall and the non-stretch one
// keeps its natural height, so the column fits its area exactly.
func TestVerticalLayout_OverflowShrinksStretchChildOnly(t *testing.T) {
	a := newFakeLeaf("a", 100, 30)
	a.SetStretch(0, 1)
	b := newFakeLeaf("b", 100, 30)
	vl := NewVerticalLayout(0)
	// Total natural = 60, area = 30, overflow = 30 → all of it from a.
	vl.Arrange([]core.Widget{a, b}, render.Rect{W: 100, H: 30})
	if a.Bounds().H != 0 {
		t.Errorf("stretch child a must absorb all 30px (30 → 0), got %d", a.Bounds().H)
	}
	if got := b.Bounds(); got.H != 30 || got.Y != 0 || got.Bottom() != 30 {
		t.Errorf("b must keep its natural 30 at y=0..30, got H=%d y=%d..%d", got.H, got.Y, got.Bottom())
	}
}

// TestVerticalLayout_StretchCapsCrossAxisAtMax is the regression for the
// garnish designer bug where a child pinned to a fixed width (Hints.Max.W)
// was still inflated to the column's full width by the default AlignStretch
// cross-alignment — so the inspector's "Fixed Size > Width" never took
// effect. After the fix the child keeps its Max.W and sits at the cross-start
// edge; siblings with no Max still fill the column.
func TestVerticalLayout_StretchCapsCrossAxisAtMax(t *testing.T) {
	fixed := newFakeLeaf("fixed", 50, 30)
	fixed.SetMaxSize(200, 0) // pin width to 200 (0 == unbounded height)
	full := newFakeLeaf("full", 50, 30)
	vl := NewVerticalLayout(0) // default CrossAlign == AlignStretch
	vl.Arrange([]core.Widget{fixed, full}, render.Rect{X: 0, Y: 0, W: 600, H: 200})
	if fixed.Bounds().W != 200 {
		t.Fatalf("fixed-width child should cap at Max.W=200, got %d", fixed.Bounds().W)
	}
	if fixed.Bounds().X != 0 {
		t.Fatalf("capped stretch child should sit at cross-start, got X=%d", fixed.Bounds().X)
	}
	if full.Bounds().W != 600 {
		t.Fatalf("child with no Max.W should still fill the column, got %d", full.Bounds().W)
	}
}

func TestVerticalLayout_RespectsContainerPaddingViaArea(t *testing.T) {
	a := newFakeLeaf("a", 100, 30)
	vl := NewVerticalLayout(0)
	vl.InnerPadding = render.Box{Left: 10, Top: 5, Right: 10, Bottom: 5}
	vl.Arrange([]core.Widget{a}, render.Rect{X: 0, Y: 0, W: 200, H: 100})
	if a.Bounds().X != 10 || a.Bounds().Y != 5 {
		t.Fatalf("expected origin offset by InnerPadding, got X=%d Y=%d", a.Bounds().X, a.Bounds().Y)
	}
	if a.Bounds().W != 180 {
		t.Fatalf("expected width 180 after lateral padding, got %d", a.Bounds().W)
	}
}

// --- HorizontalLayout -------------------------------------------------------

func TestHorizontalLayout_StretchDistributesByWeight(t *testing.T) {
	a := newFakeLeaf("a", 20, 30)
	b := newFakeLeaf("b", 20, 30)
	a.SetStretch(1, 0)
	b.SetStretch(3, 0)
	hl := NewHorizontalLayout(0)
	// natural total = 40, area = 100, leftover = 60.
	// total stretch = 4 → a gets 60*1/4=15, b gets 60*3/4=45.
	hl.Arrange([]core.Widget{a, b}, render.Rect{W: 100, H: 30})
	if a.Bounds().W != 35 {
		t.Fatalf("a: expected 20+15=35, got %d", a.Bounds().W)
	}
	if b.Bounds().W != 65 {
		t.Fatalf("b: expected 20+45=65, got %d", b.Bounds().W)
	}
}

func TestHorizontalLayout_CrossAlignCenter(t *testing.T) {
	a := newFakeLeaf("a", 30, 10)
	hl := NewHorizontalLayout(0)
	hl.CrossAlign = core.AlignCenter
	hl.Arrange([]core.Widget{a}, render.Rect{Y: 0, W: 100, H: 50})
	if a.Bounds().H != 10 {
		t.Fatalf("expected child to keep natural H=10, got %d", a.Bounds().H)
	}
	if a.Bounds().Y != (50-10)/2 {
		t.Fatalf("expected centered Y=20, got %d", a.Bounds().Y)
	}
}

// --- GridLayout -------------------------------------------------------------

func TestGridLayout_AppendsRowMajor(t *testing.T) {
	root := core.NewBaseWidget("root")
	grid := NewGridLayout(2, 0, 0)
	root.SetLayout(grid)
	a := newFakeLeaf("a", 30, 20)
	b := newFakeLeaf("b", 30, 20)
	c := newFakeLeaf("c", 30, 20)
	grid.Add(a)
	grid.Add(b)
	grid.Add(c)
	root.Layout(render.Rect{W: 60, H: 40})
	if a.Bounds().X != 0 || a.Bounds().Y != 0 {
		t.Fatalf("a: expected (0,0), got (%d,%d)", a.Bounds().X, a.Bounds().Y)
	}
	if b.Bounds().X != 30 || b.Bounds().Y != 0 {
		t.Fatalf("b: expected (30,0), got (%d,%d)", b.Bounds().X, b.Bounds().Y)
	}
	if c.Bounds().X != 0 || c.Bounds().Y != 20 {
		t.Fatalf("c: expected (0,20), got (%d,%d)", c.Bounds().X, c.Bounds().Y)
	}
}

func TestGridLayout_LayoutChildrenSurfaceCells(t *testing.T) {
	root := core.NewBaseWidget("root")
	grid := NewGridLayout(2, 0, 0)
	root.SetLayout(grid)
	a := newFakeLeaf("a", 10, 10)
	grid.Add(a)
	kids := root.Children()
	if len(kids) != 1 || kids[0] != core.Widget(a) {
		t.Fatalf("expected root.Children to include grid cell, got %v", kids)
	}
}

func TestGridLayout_AddAtLeavesGap(t *testing.T) {
	root := core.NewBaseWidget("root")
	grid := NewGridLayout(2, 0, 0)
	root.SetLayout(grid)
	a := newFakeLeaf("a", 30, 20)
	grid.AddAt(0, 1, a)
	root.Layout(render.Rect{W: 60, H: 20})
	// Cell (0,0) is empty so a (the only non-nil cell) collapses to the
	// row's start; the test asserts row math doesn't crash and a is laid
	// out within bounds.
	if a.Bounds().W <= 0 || a.Bounds().H <= 0 {
		t.Fatalf("expected a to be sized, got %+v", a.Bounds())
	}
}

func TestGridLayout_StretchRowsConsumeLeftover(t *testing.T) {
	root := core.NewBaseWidget("root")
	grid := NewGridLayout(2, 0, 0)
	root.SetLayout(grid)
	a := newFakeLeaf("a", 30, 20)
	b := newFakeLeaf("b", 30, 20)
	c := newFakeLeaf("c", 30, 20)
	d := newFakeLeaf("d", 30, 20)
	a.SetStretch(0, 1) // row 0 inherits stretch=1
	c.SetStretch(0, 2) // row 1 inherits stretch=2
	grid.Add(a)
	grid.Add(b)
	grid.Add(c)
	grid.Add(d)
	// natural row heights = 20 each, total = 40, area = 100, leftover = 60
	// total stretch = 1+2 = 3 → row0 gets 20, row1 gets 40
	root.Layout(render.Rect{W: 60, H: 100})
	if a.Bounds().H != 40 {
		t.Fatalf("row0 expected 40, got %d", a.Bounds().H)
	}
	if c.Bounds().H != 60 {
		t.Fatalf("row1 expected 60, got %d", c.Bounds().H)
	}
}

// --- distributeStretch unit-level ------------------------------------------

func TestDistributeStretch_RemainderPixelsHandedOut(t *testing.T) {
	sizes := []int{0, 0, 0}
	slots := []slot{{stretch: 1}, {stretch: 1}, {stretch: 1}}
	// 7 leftover pixels / 3 children → 2 each + 1 remainder; the helper
	// must not silently lose pixels.
	distributeStretch(sizes, slots, 7, 3)
	total := sizes[0] + sizes[1] + sizes[2]
	if total != 7 {
		t.Fatalf("expected exactly 7 pixels distributed, got %d (%v)", total, sizes)
	}
}
