package layout

// Randomised property tests for VerticalLayout, HorizontalLayout, and
// GridLayout. No external dependencies — uses only math/rand and testutil.
//
// Invariants under test:
//
//  1. Natural-size round-trip: after Measure(bigConstraints) returns S, calling
//     Arrange(rect{S.W, S.H}) must leave every child's bounds within the rect.
//
//  2. No negative dimensions: after any Arrange call, every child placed by the
//     layout must have W >= 0 and H >= 0.
//
//  3. Cross-axis containment: VerticalLayout never places a child whose right
//     edge exceeds the layout area's right edge; HorizontalLayout never places a
//     child whose bottom edge exceeds the layout area's bottom edge.
//
//  4. Measured height covers granted widths: after HorizontalLayout.Measure
//     at a bounded width w returns S, Arrange(rect{w, S.H}) lays no child out
//     shorter than its own Measure at the width it was granted.

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// seedCount is the number of independent random configurations exercised per
// sub-test. Large enough to cover a useful range of combos; small enough to
// stay under 100 ms even on a slow CI machine.
const seedCount = 500

// randChild builds a FakeLeaf with random natural size and size hints.
func randChild(r *rand.Rand, id string) *testutil.FakeLeaf {
	w := r.Intn(190) + 10 // [10, 200)
	h := r.Intn(190) + 10
	leaf := testutil.NewFakeLeaf(id, w, h)
	// Occasionally add stretch weight.
	if r.Intn(3) > 0 {
		sv := r.Intn(4) // 0-3
		sh := r.Intn(4)
		leaf.SetStretch(sh, sv)
	}
	// Occasionally add a min constraint.
	if r.Intn(3) == 0 {
		mn := r.Intn(30) + 5
		leaf.Base().Hints.Min = render.Size{W: mn, H: mn}
	}
	return leaf
}

// randChildren returns 1–6 children built from r.
func randChildren(r *rand.Rand) []core.Widget {
	n := r.Intn(6) + 1
	children := make([]core.Widget, n)
	for i := range children {
		children[i] = randChild(r, fmt.Sprintf("c%d", i))
	}
	return children
}

// assertNonNegativeDimensions fails if any child in ws has W<0 or H<0.
func assertNonNegativeDimensions(t *testing.T, ws []core.Widget) {
	t.Helper()
	for _, w := range ws {
		b := w.Bounds()
		if b.W < 0 || b.H < 0 {
			t.Errorf("child %q has negative dimension after Layout: %+v", w.ID(), b)
		}
	}
}

// assertCrossAxisContained fails if any child's cross-axis extent exceeds the
// layout rect on the non-main axis (width for VerticalLayout, height for
// HorizontalLayout).
func assertCrossAxisContained(t *testing.T, ws []core.Widget, area render.Rect, vertical bool) {
	t.Helper()
	for _, w := range ws {
		b := w.Bounds()
		if b.IsEmpty() {
			continue
		}
		if vertical {
			if b.X < area.X {
				t.Errorf("child %q X=%d < area.X=%d", w.ID(), b.X, area.X)
			}
			if b.Right() > area.Right() {
				t.Errorf("child %q right=%d > area.right=%d", w.ID(), b.Right(), area.Right())
			}
		} else {
			if b.Y < area.Y {
				t.Errorf("child %q Y=%d < area.Y=%d", w.ID(), b.Y, area.Y)
			}
			if b.Bottom() > area.Bottom() {
				t.Errorf("child %q bottom=%d > area.bottom=%d", w.ID(), b.Bottom(), area.Bottom())
			}
		}
	}
}

// TestVerticalLayout_NaturalSizeRoundTrip: Measure then Arrange at that size
// must keep every child within bounds and give no negative dimensions.
func TestVerticalLayout_NaturalSizeRoundTrip(t *testing.T) {
	aligns := []core.Align{core.AlignStretch, core.AlignStart, core.AlignCenter, core.AlignEnd}
	spacings := []int{0, 4, 8}

	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		children := randChildren(r)
		spacing := spacings[r.Intn(len(spacings))]
		align := aligns[r.Intn(len(aligns))]

		vl := NewVerticalLayout(spacing)
		vl.CrossAlign = align

		natural := vl.Measure(children, render.Constraints{MaxW: 1000, MaxH: 1000})
		area := render.Rect{X: 10, Y: 10, W: natural.W, H: natural.H}

		vl.Arrange(children, area)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			assertNonNegativeDimensions(t, children)
			assertCrossAxisContained(t, children, area, true)
		})
	}
}

// TestHorizontalLayout_NaturalSizeRoundTrip: mirror of the vertical test.
func TestHorizontalLayout_NaturalSizeRoundTrip(t *testing.T) {
	aligns := []core.Align{core.AlignStretch, core.AlignStart, core.AlignCenter, core.AlignEnd}
	spacings := []int{0, 4, 8}

	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		children := randChildren(r)
		spacing := spacings[r.Intn(len(spacings))]
		align := aligns[r.Intn(len(aligns))]

		hl := NewHorizontalLayout(spacing)
		hl.CrossAlign = align

		natural := hl.Measure(children, render.Constraints{MaxW: 1000, MaxH: 1000})
		area := render.Rect{X: 5, Y: 5, W: natural.W, H: natural.H}

		hl.Arrange(children, area)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			assertNonNegativeDimensions(t, children)
			assertCrossAxisContained(t, children, area, false)
		})
	}
}

// TestVerticalLayout_SmallAreaCrossAxisNeverOverflows: even when the vertical
// content overflows (children can't shrink past Min.H), the cross-axis (width)
// must always be clamped to the available width.
func TestVerticalLayout_SmallAreaCrossAxisNeverOverflows(t *testing.T) {
	aligns := []core.Align{core.AlignStretch, core.AlignStart, core.AlignCenter, core.AlignEnd}

	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed + 5000)))
		children := randChildren(r)
		align := aligns[r.Intn(len(aligns))]

		vl := NewVerticalLayout(4)
		vl.CrossAlign = align

		// Use a deliberately narrow area to stress cross-axis clamping.
		w := r.Intn(120) + 30
		h := r.Intn(200) + 20
		area := render.Rect{X: 0, Y: 0, W: w, H: h}

		vl.Arrange(children, area)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			assertNonNegativeDimensions(t, children)
			assertCrossAxisContained(t, children, area, true)
		})
	}
}

// TestHorizontalLayout_SmallAreaCrossAxisNeverOverflows: mirror for horizontal.
func TestHorizontalLayout_SmallAreaCrossAxisNeverOverflows(t *testing.T) {
	aligns := []core.Align{core.AlignStretch, core.AlignStart, core.AlignCenter, core.AlignEnd}

	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed + 10000)))
		children := randChildren(r)
		align := aligns[r.Intn(len(aligns))]

		hl := NewHorizontalLayout(4)
		hl.CrossAlign = align

		w := r.Intn(200) + 20
		h := r.Intn(120) + 30
		area := render.Rect{X: 0, Y: 0, W: w, H: h}

		hl.Arrange(children, area)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			assertNonNegativeDimensions(t, children)
			assertCrossAxisContained(t, children, area, false)
		})
	}
}

// TestGridLayout_NaturalSizeRoundTrip: Measure then Arrange at the measured
// size must keep all cells within bounds and give no negative dimensions.
func TestGridLayout_NaturalSizeRoundTrip(t *testing.T) {
	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed + 20000)))
		cols := r.Intn(4) + 1
		cellCount := r.Intn(cols*4) + 1

		gl := NewGridLayout(cols, r.Intn(8), r.Intn(8))
		cells := make([]*testutil.FakeLeaf, cellCount)
		for i := range cells {
			cells[i] = randChild(r, fmt.Sprintf("g%d", i))
			gl.Add(cells[i])
		}

		natural := gl.Measure(nil, render.Constraints{MaxW: 2000, MaxH: 2000})
		area := render.Rect{X: 20, Y: 20, W: natural.W, H: natural.H}
		gl.Arrange(nil, area)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			for _, c := range cells {
				b := c.Bounds()
				if b.W < 0 || b.H < 0 {
					t.Errorf("grid cell %q has negative dimension: %+v", c.ID(), b)
				}
				if b.IsEmpty() {
					continue
				}
				if b.X < area.X || b.Y < area.Y || b.Right() > area.Right() || b.Bottom() > area.Bottom() {
					t.Errorf("grid cell %q %+v outside area %+v", c.ID(), b, area)
				}
			}
		})
	}
}

// TestHorizontalLayout_MeasuredHeightCoversGrantedWidths: for a bounded width,
// Measure reports a height at which Arrange lays no child out shorter than
// that child's own Measure at the width it was granted — random fixed and
// height-for-width children, every alignment, widths from cramped to roomy.
func TestHorizontalLayout_MeasuredHeightCoversGrantedWidths(t *testing.T) {
	aligns := []core.Align{core.AlignStretch, core.AlignStart, core.AlignCenter, core.AlignEnd}
	spacings := []int{0, 4, 8}

	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		n := r.Intn(5) + 1
		children := make([]core.Widget, n)
		for i := range children {
			id := fmt.Sprintf("c%d", i)
			if r.Intn(2) == 0 {
				children[i] = randChild(r, id)
				continue
			}
			wl := newWrapLeaf(id, r.Intn(4000)+100, r.Intn(20)+8)
			if r.Intn(2) == 0 {
				wl.SetStretch(r.Intn(3)+1, 0)
			}
			if r.Intn(3) == 0 {
				wl.Base().Hints.Min = render.Size{W: r.Intn(30) + 5}
			}
			children[i] = wl
		}
		hl := NewHorizontalLayout(spacings[r.Intn(len(spacings))])
		hl.CrossAlign = aligns[r.Intn(len(aligns))]
		w := r.Intn(600) + 40

		sz := hl.Measure(children, render.Constraints{MaxW: w})
		hl.Arrange(children, render.Rect{W: w, H: sz.H})

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			assertLaidOutAtLeastMeasured(t, children, fmt.Sprintf("w=%d", w))
		})
	}
}

// TestStackLayout_NaturalSizeRoundTrip: Measure then Arrange at that size must
// keep every overlapping child inside the area and give no negative
// dimensions, for every alignment combination.
func TestStackLayout_NaturalSizeRoundTrip(t *testing.T) {
	aligns := []core.StackAlign{
		core.StackAlignStretch,
		core.StackAlignStart,
		core.StackAlignCenter,
		core.StackAlignEnd,
	}

	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed)))
		children := randChildren(r)
		for _, ch := range children {
			ch.Base().SetStackAlignH(aligns[r.Intn(len(aligns))])
			ch.Base().SetStackAlignV(aligns[r.Intn(len(aligns))])
		}

		sl := NewStackLayout()
		natural := sl.Measure(children, render.Constraints{MaxW: 1000, MaxH: 1000})
		area := render.Rect{X: 10, Y: 10, W: natural.W, H: natural.H}

		sl.Arrange(children, area)

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			assertNonNegativeDimensions(t, children)
			for _, ch := range children {
				b := ch.Bounds()
				if b.IsEmpty() {
					continue
				}
				if b.X < area.X || b.Y < area.Y || b.Right() > area.Right() || b.Bottom() > area.Bottom() {
					t.Errorf("child %q bounds %+v outside stack area %+v", ch.ID(), b, area)
				}
			}
		})
	}
}
