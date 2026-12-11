package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// L1 — constraint-with-padding propagation (vertical)
// Catches CONDITIONALS_NEGATION at vertical.go:32/35: if the guard is inverted,
// padding is not subtracted from the inner constraint, so a wide child escapes
// the constraint and the measured total exceeds MaxW.
func TestVerticalLayout_MeasureConstraintSubtractsPadding(t *testing.T) {
	child := newFakeLeaf("a", 200, 30) // wider than any clamped constraint
	vl := NewVerticalLayout(0)
	vl.InnerPadding = render.Box{Left: 10, Right: 10}
	sz := vl.Measure([]core.Widget{child}, render.Constraints{MaxW: 100, MaxH: 500})
	// inner MaxW = 100-20 = 80; child clamps to 80; total = 80+20 = 100.
	if sz.W != 100 {
		t.Errorf("expected measured W=100 (80 inner + 20 padding), got %d", sz.W)
	}
}

// L2 — constraint-with-padding propagation (horizontal)
func TestHorizontalLayout_MeasureConstraintSubtractsPadding(t *testing.T) {
	child := newFakeLeaf("a", 200, 30)
	hl := NewHorizontalLayout(0)
	hl.InnerPadding = render.Box{Left: 10, Right: 10}
	sz := hl.Measure([]core.Widget{child}, render.Constraints{MaxW: 100, MaxH: 500})
	if sz.W != 100 {
		t.Errorf("expected measured W=100 (80 inner + 20 padding), got %d", sz.W)
	}
}

// L4 — spacing count (vertical)
// Catches CONDITIONALS_NEGATION at vertical.go:46: inverting the last-child
// guard adds spacing after the final child, producing (n)*spacing instead of
// (n-1)*spacing.
func TestVerticalLayout_MeasureSpacingIsNMinus1(t *testing.T) {
	a := newFakeLeaf("a", 100, 20)
	b := newFakeLeaf("b", 100, 30)
	c := newFakeLeaf("c", 100, 40)
	vl := NewVerticalLayout(8)
	sz := vl.Measure([]core.Widget{a, b, c}, render.Constraints{MaxW: 500, MaxH: 500})
	// 3 children, 2 inter-child gaps: 20+30+40 + 2*8 = 106.
	if sz.H != 106 {
		t.Errorf("expected H=106 (children=90, gaps=16), got %d", sz.H)
	}
}

// L5 — spacing count (horizontal)
func TestHorizontalLayout_MeasureSpacingIsNMinus1(t *testing.T) {
	a := newFakeLeaf("a", 20, 100)
	b := newFakeLeaf("b", 30, 100)
	c := newFakeLeaf("c", 40, 100)
	hl := NewHorizontalLayout(8)
	sz := hl.Measure([]core.Widget{a, b, c}, render.Constraints{MaxW: 500, MaxH: 500})
	// 3 children, 2 gaps: 20+30+40 + 2*8 = 106.
	if sz.W != 106 {
		t.Errorf("expected W=106, got %d", sz.W)
	}
}

// L6 — padding added to measured total (vertical)
// Catches ARITHMETIC_BASE mutations at vertical.go:50: any of the four padding
// terms being zeroed makes the measured size too small.
func TestVerticalLayout_MeasureIncludesPadding(t *testing.T) {
	child := newFakeLeaf("a", 60, 30)
	vl := NewVerticalLayout(0)
	vl.InnerPadding = render.Box{Left: 10, Right: 10, Top: 5, Bottom: 5}
	sz := vl.Measure([]core.Widget{child}, render.Constraints{MaxW: 500, MaxH: 500})
	if sz.W != 80 {
		t.Errorf("expected W=80 (60+10+10), got %d", sz.W)
	}
	if sz.H != 40 {
		t.Errorf("expected H=40 (30+5+5), got %d", sz.H)
	}
}

// L7 — padding added to measured total (horizontal)
func TestHorizontalLayout_MeasureIncludesPadding(t *testing.T) {
	child := newFakeLeaf("a", 60, 30)
	hl := NewHorizontalLayout(0)
	hl.InnerPadding = render.Box{Left: 10, Right: 10, Top: 5, Bottom: 5}
	sz := hl.Measure([]core.Widget{child}, render.Constraints{MaxW: 500, MaxH: 500})
	if sz.W != 80 {
		t.Errorf("expected W=80 (60+10+10), got %d", sz.W)
	}
	if sz.H != 40 {
		t.Errorf("expected H=40 (30+5+5), got %d", sz.H)
	}
}

// L8/L10 — child Y positions include spacing (vertical)
// Catches ARITHMETIC_BASE/INVERT_NEGATIVES at vertical.go:61,73,74,91: wrong
// innerY or spacing accumulation shifts every child's Y coordinate.
func TestVerticalLayout_ArrangeChildYPositionsWithSpacing(t *testing.T) {
	a := newFakeLeaf("a", 100, 20)
	b := newFakeLeaf("b", 100, 30)
	c := newFakeLeaf("c", 100, 40)
	vl := NewVerticalLayout(8)
	vl.Arrange([]core.Widget{a, b, c}, render.Rect{W: 100, H: 200})
	if a.Bounds().Y != 0 {
		t.Errorf("a.Y: expected 0, got %d", a.Bounds().Y)
	}
	if b.Bounds().Y != 28 { // 20 + 8
		t.Errorf("b.Y: expected 28 (20+8), got %d", b.Bounds().Y)
	}
	if c.Bounds().Y != 66 { // 20 + 8 + 30 + 8
		t.Errorf("c.Y: expected 66 (20+8+30+8), got %d", c.Bounds().Y)
	}
}

// L9 — child X positions include spacing (horizontal)
func TestHorizontalLayout_ArrangeChildXPositionsWithSpacing(t *testing.T) {
	a := newFakeLeaf("a", 20, 100)
	b := newFakeLeaf("b", 30, 100)
	c := newFakeLeaf("c", 40, 100)
	hl := NewHorizontalLayout(8)
	hl.Arrange([]core.Widget{a, b, c}, render.Rect{W: 200, H: 100})
	if a.Bounds().X != 0 {
		t.Errorf("a.X: expected 0, got %d", a.Bounds().X)
	}
	if b.Bounds().X != 28 { // 20 + 8
		t.Errorf("b.X: expected 28 (20+8), got %d", b.Bounds().X)
	}
	if c.Bounds().X != 66 { // 20 + 8 + 30 + 8
		t.Errorf("c.X: expected 66 (20+8+30+8), got %d", c.Bounds().X)
	}
}

// L11 — stretch is no-op when children already fill the available height
// Catches CONDITIONALS_BOUNDARY at vertical.go:101: if `leftover <= 0` is
// changed to `leftover < 0`, a zero leftover still calls distributeStretch
// and may distort sizes.
func TestVerticalLayout_StretchNoOpWhenLeftoverIsZero(t *testing.T) {
	a := newFakeLeaf("a", 100, 40)
	b := newFakeLeaf("b", 100, 60)
	a.SetStretch(0, 1)
	b.SetStretch(0, 1)
	vl := NewVerticalLayout(0)
	// natural sum = 100 == area H → leftover = 0 → distributeStretch must not run.
	vl.Arrange([]core.Widget{a, b}, render.Rect{W: 100, H: 100})
	if a.Bounds().H != 40 {
		t.Errorf("a: expected natural height 40, got %d", a.Bounds().H)
	}
	if b.Bounds().H != 60 {
		t.Errorf("b: expected natural height 60, got %d", b.Bounds().H)
	}
}

// L12 — stretch child already at its max (roomLeft == 0) gets nothing
// Catches CONDITIONALS_BOUNDARY at vertical.go:149: changing `roomLeft >= 0`
// to `roomLeft > 0` skips the cap when roomLeft==0, allowing a child to
// exceed its declared max.
func TestVerticalLayout_StretchChildAlreadyAtMaxGetsNothing(t *testing.T) {
	a := newFakeLeaf("a", 100, 30)
	b := newFakeLeaf("b", 100, 10)
	a.SetStretch(0, 1)
	b.SetStretch(0, 1)
	a.SetMaxSize(0, 30) // natural == max, so roomLeft = 0 from the start
	vl := NewVerticalLayout(0)
	// natural sum = 40, area = 100, leftover = 60.
	// a has roomLeft = max-natural = 30-30 = 0 → gets nothing.
	// b absorbs the full 60 → 10+60 = 70.
	vl.Arrange([]core.Widget{a, b}, render.Rect{W: 100, H: 100})
	if a.Bounds().H != 30 {
		t.Errorf("a: must not exceed max=30 (roomLeft=0), got %d", a.Bounds().H)
	}
	if b.Bounds().H != 70 {
		t.Errorf("b: expected 70 (absorbed all leftover), got %d", b.Bounds().H)
	}
}

// L13 — shrink iteration converges even when some children exhaust their room
// Catches CONDITIONALS_NEGATION at vertical.go:223: if `removed==0 → break`
// is inverted, the outer loop breaks on the first *successful* pass instead of
// the first *no-progress* pass, leaving residual overflow unremoved.
func TestVerticalLayout_ShrinkIteratesUntilConverged(t *testing.T) {
	a := newFakeLeaf("a", 100, 80)
	b := newFakeLeaf("b", 100, 10)
	c := newFakeLeaf("c", 100, 10)
	// a is the only stretch child, so it must absorb all 20px of overflow;
	// b and c do not stretch and keep their natural 10.
	a.SetStretch(0, 1)
	b.SetMinSize(0, 10)
	c.SetMinSize(0, 10)
	a.SetMinSize(0, 60)
	vl := NewVerticalLayout(0)
	// natural sum = 100, area = 80, overflow = 20, all of it from a.
	// Final: a=60, b=10, c=10. Sum=80.
	vl.Arrange([]core.Widget{a, b, c}, render.Rect{W: 100, H: 80})
	if a.Bounds().H != 60 {
		t.Errorf("a: expected H=60 (natural 80 shrunk to min), got %d", a.Bounds().H)
	}
	if b.Bounds().H != 10 || c.Bounds().H != 10 {
		t.Errorf("b, c: non-stretch children must keep their natural 10, got %d/%d", b.Bounds().H, c.Bounds().H)
	}
	total := a.Bounds().H + b.Bounds().H + c.Bounds().H
	if total != 80 {
		t.Errorf("total heights must equal area 80, got %d", total)
	}

	// Two stretch children where one floors part-way, so the overflow is
	// only absorbed by a second pass. natural sum = 120, area = 100,
	// overflow = 20, stretch naturals 80 + 20.
	// Pass 1: d loses 20*80/100=16 (→64), e loses 4 but has room 1 (→19,
	// floored). removed=17 < 20.
	// Pass 2: d loses the remaining 3 (→61). Sum = 61+19+10+10 = 100.
	d := newFakeLeaf("d", 100, 80)
	e := newFakeLeaf("e", 100, 20)
	f := newFakeLeaf("f", 100, 10)
	g := newFakeLeaf("g", 100, 10)
	d.SetStretch(0, 1)
	e.SetStretch(0, 1)
	d.SetMinSize(0, 60)
	e.SetMinSize(0, 19)
	vl.Arrange([]core.Widget{d, e, f, g}, render.Rect{W: 100, H: 100})
	if d.Bounds().H != 61 || e.Bounds().H != 19 {
		t.Errorf("d, e: expected 61/19 after two shrink passes, got %d/%d", d.Bounds().H, e.Bounds().H)
	}
	if sum := d.Bounds().H + e.Bounds().H + f.Bounds().H + g.Bounds().H; sum != 100 {
		t.Errorf("total heights must equal area 100, got %d", sum)
	}
}

// L14 — GridLayout inner padding offsets cell origins
// Catches ARITHMETIC_BASE/INVERT_NEGATIVES at grid.go:174–177.
func TestGridLayout_ArrangeRespectsInnerPadding(t *testing.T) {
	root := core.NewBaseWidget("root")
	grid := NewGridLayout(1, 0, 0)
	grid.InnerPadding = render.Box{Left: 10, Top: 8, Right: 10, Bottom: 8}
	root.SetLayout(grid)
	a := newFakeLeaf("a", 30, 20)
	grid.Add(a)
	root.Layout(render.Rect{W: 100, H: 80})
	if a.Bounds().X != 10 {
		t.Errorf("cell X should be left-padding=10, got %d", a.Bounds().X)
	}
	if a.Bounds().Y != 8 {
		t.Errorf("cell Y should be top-padding=8, got %d", a.Bounds().Y)
	}
}

// L15/L16 — GridLayout column X offsets include column widths and spacing
// Catches ARITHMETIC_BASE mutations at grid.go:247–248 that shift colX values.
func TestGridLayout_CellXOffsetsMatchColumnWidths(t *testing.T) {
	root := core.NewBaseWidget("root")
	grid := NewGridLayout(2, 5, 0) // 2 cols, SpacingX=5
	root.SetLayout(grid)
	a := newFakeLeaf("a", 30, 20) // col 0: natural W=30
	b := newFakeLeaf("b", 50, 20) // col 1: natural W=50
	grid.Add(a)
	grid.Add(b)
	root.Layout(render.Rect{W: 200, H: 40})
	// colWidths[0]=30, colWidths[1]=50, SpacingX=5
	// colX[0] = innerX = 0
	// colX[1] = 0 + 30 + 5 = 35
	if a.Bounds().X != 0 {
		t.Errorf("col0 X: expected 0, got %d", a.Bounds().X)
	}
	if b.Bounds().X != 35 {
		t.Errorf("col1 X: expected 35 (30+5), got %d", b.Bounds().X)
	}
}

// TestGridLayout_CellYOffsetsMatchRowHeights verifies the row-Y arithmetic at
// grid.go:258. SpacingY is added between rows (not after the last row).
func TestGridLayout_CellYOffsetsMatchRowHeights(t *testing.T) {
	root := core.NewBaseWidget("root")
	grid := NewGridLayout(1, 0, 4) // 1 col, SpacingY=4
	root.SetLayout(grid)
	a := newFakeLeaf("a", 30, 20) // row 0
	b := newFakeLeaf("b", 30, 30) // row 1
	grid.Add(a)
	grid.Add(b)
	root.Layout(render.Rect{W: 100, H: 100})
	// rowHeights[0]=20, rowHeights[1]=30, SpacingY=4
	// a.Y = innerY = 0
	// b.Y = 0 + 20 + 4 = 24
	if a.Bounds().Y != 0 {
		t.Errorf("row0 Y: expected 0, got %d", a.Bounds().Y)
	}
	if b.Bounds().Y != 24 {
		t.Errorf("row1 Y: expected 24 (20+4), got %d", b.Bounds().Y)
	}
}

// L18 — Responsive breakpoint resolution: exact boundary and sort order
// Catches CONDITIONALS_NEGATION at responsive.go:52 (sort comparator inversion)
// and the exact-boundary behaviour of the >= comparator in resolve().
func TestResponsive_ExactBreakpointBoundaryUsesBreakpointChild(t *testing.T) {
	mobile := makeNamedLeaf("mobile")
	desktop := makeNamedLeaf("desktop")
	r := NewResponsive("nav").
		Below(core.BreakpointSm, mobile).
		Default(desktop)

	// MaxW == BreakpointSm: c.maxWidth >= maxW → true → mobile.
	r.Measure(render.Constraints{MaxW: core.BreakpointSm, MaxH: 400})
	if r.Active() != core.Widget(mobile) {
		t.Fatalf("at exactly BreakpointSm, mobile should be active, got %v", r.Active())
	}

	// MaxW == BreakpointSm+1: no case matches → fallback to desktop.
	r.Measure(render.Constraints{MaxW: core.BreakpointSm + 1, MaxH: 400})
	if r.Active() != core.Widget(desktop) {
		t.Fatalf("one above BreakpointSm, desktop should be active, got %v", r.Active())
	}
}

// TestResponsive_SortOrderCorrectWithTwoTiers catches the sort-comparator
// negation mutation at responsive.go:52. With descending sort the narrower
// breakpoint would not be tried first, so MaxW < BreakpointSm could pick the
// wider tier's child instead.
func TestResponsive_SortOrderCorrectWithTwoTiers(t *testing.T) {
	narrow := makeNamedLeaf("narrow") // matches when MaxW <= BreakpointSm
	wide := makeNamedLeaf("wide")     // matches when MaxW <= BreakpointMd
	full := makeNamedLeaf("full")
	r := NewResponsive("r").
		Below(core.BreakpointSm, narrow).
		Below(core.BreakpointMd, wide).
		Default(full)

	// MaxW = BreakpointSm-1: first matching case (ascending sort) is BreakpointSm.
	// With descending sort the first case checked is BreakpointMd → wrong child.
	r.Measure(render.Constraints{MaxW: core.BreakpointSm - 1, MaxH: 500})
	if r.Active() != core.Widget(narrow) {
		t.Fatalf("below Sm: expected narrow child, got %v", r.Active())
	}
}
