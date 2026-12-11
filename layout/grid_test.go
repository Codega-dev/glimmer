package layout

// Tests for Grid distributing and shrinking through the same slot helpers as
// Vertical and Horizontal (Plan 126), and for the Arrange optimization that
// stops re-measuring a child whose granted size didn't change from its
// natural one.

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestGridLayout_RowStretchClampedByMax mirrors
// TestVerticalLayout_StretchClampedByMax: a row whose cell declares
// Hints.Max.H smaller than its proportional stretch share clamps there, and
// the unclaimed remainder flows to the other stretchy row.
func TestGridLayout_RowStretchClampedByMax(t *testing.T) {
	g := NewGridLayout(1, 0, 0)
	a := newFakeLeaf("a", 100, 20)
	b := newFakeLeaf("b", 100, 20)
	a.SetStretch(0, 1)
	b.SetStretch(0, 1)
	a.SetMaxSize(0, 30) // row0's max H = 30
	g.Add(a)
	g.Add(b)
	// natural = 40, area = 100, leftover = 60. Equal weights: each wants 30
	// extra. Row0 is capped to 30 total, so it only gets 10 of those 30; the
	// remaining 50 flows to row1.
	g.Arrange(nil, render.Rect{W: 100, H: 100})
	if a.Bounds().H != 30 {
		t.Fatalf("row0 should clamp at max=30, got %d", a.Bounds().H)
	}
	if b.Bounds().H != 70 {
		t.Fatalf("row1 should absorb the rest=70, got %d", b.Bounds().H)
	}
}

// TestGridLayout_RowShrinkRespectsMinHeight mirrors
// TestGridLayout_RespectsCellMinWidthOnShrink (grid_min_test.go) on the row
// axis: before this plan, shrinkRowsProportional had no Hints.Min floor at
// all, so a row could be crushed below a cell's declared minimum height.
// Only stretch rows shrink, so the cells stretch vertically.
func TestGridLayout_RowShrinkRespectsMinHeight(t *testing.T) {
	g := NewGridLayout(1, 0, 0)
	a := newFakeLeaf("a", 100, 100)
	b := newFakeLeaf("b", 100, 100)
	a.SetMinSize(0, 80)
	b.SetMinSize(0, 90)
	a.SetStretch(0, 1)
	b.SetStretch(0, 1)
	g.Add(a)
	g.Add(b)
	// Natural height is 200, the area only 120. A proportional shrink would
	// crush both rows to ~60; the min-aware shrink must floor them at 80/90.
	g.Arrange(nil, render.Rect{W: 100, H: 120})
	if got := a.Bounds().H; got < 80 {
		t.Errorf("row0 crushed below its cell min: got %d, want >= 80", got)
	}
	if got := b.Bounds().H; got < 90 {
		t.Errorf("row1 crushed below its cell min: got %d, want >= 90", got)
	}
}

// buildMatchedPair returns two FakeLeaf widgets (for independent layouts, so
// each can be Arranged without the other's Layout call overwriting its
// bounds) that carry identical natural size and size hints, built from r.
func buildMatchedPair(r *rand.Rand, id string) (*testutil.FakeLeaf, *testutil.FakeLeaf) {
	w := r.Intn(190) + 10
	h := r.Intn(190) + 10
	stretch := 0
	if r.Intn(3) > 0 {
		stretch = r.Intn(4)
	}
	var minH int
	if r.Intn(3) == 0 {
		minH = r.Intn(30) + 5
	}
	var maxH int
	if r.Intn(4) == 0 {
		maxH = h + r.Intn(60)
	}
	build := func(suffix string) *testutil.FakeLeaf {
		leaf := testutil.NewFakeLeaf(id+suffix, w, h)
		leaf.SetStretch(0, stretch)
		if minH > 0 {
			leaf.Base().Hints.Min.H = minH
		}
		if maxH > 0 {
			leaf.SetMaxSize(0, maxH)
		}
		return leaf
	}
	return build("v"), build("g")
}

// TestGridLayout_SingleColumnMatchesVerticalLayout asserts Grid rows and a
// Vertical layout of the same children (same natural size, same hints)
// produce the same heights — the point of lifting both onto the shared slot
// helpers in layout/slots.go. A single-column grid's "row" aggregation
// degenerates to exactly one cell, so this directly checks the two layouts
// compute identical results rather than merely similar ones.
func TestGridLayout_SingleColumnMatchesVerticalLayout(t *testing.T) {
	for seed := 0; seed < seedCount; seed++ {
		r := rand.New(rand.NewSource(int64(seed + 40000)))
		n := r.Intn(6) + 1
		vChildren := make([]core.Widget, n)
		gLeaves := make([]*testutil.FakeLeaf, n)
		for i := 0; i < n; i++ {
			vLeaf, gLeaf := buildMatchedPair(r, fmt.Sprintf("c%d", i))
			vChildren[i] = vLeaf
			gLeaves[i] = gLeaf
		}

		areaH := r.Intn(400) + 10

		vl := NewVerticalLayout(0)
		vl.Arrange(vChildren, render.Rect{W: 200, H: areaH})

		gl := NewGridLayout(1, 0, 0)
		for _, leaf := range gLeaves {
			gl.Add(leaf)
		}
		gl.Arrange(nil, render.Rect{W: 200, H: areaH})

		t.Run(fmt.Sprintf("seed%d", seed), func(t *testing.T) {
			for i := 0; i < n; i++ {
				vh := vChildren[i].Bounds().H
				gh := gLeaves[i].Bounds().H
				if vh != gh {
					t.Errorf("child %d: vertical height %d != grid height %d", i, vh, gh)
				}
			}
		})
	}
}

// countingLeaf is a FakeLeaf that counts its own Measure calls, used to
// verify Arrange's redundant-remeasure fix: a child whose granted main-axis
// size doesn't change from its natural one should be measured only once
// within a single Arrange call, not twice.
type countingLeaf struct {
	*core.BaseWidget
	natural render.Size
	calls   int
}

func newCountingLeaf(id string, w, h int) *countingLeaf {
	return &countingLeaf{BaseWidget: core.NewBaseWidget(id), natural: render.Size{W: w, H: h}}
}

func (c *countingLeaf) Measure(cst render.Constraints) render.Size {
	c.calls++
	return c.ClampToHints(c.natural, cst)
}

func (c *countingLeaf) Layout(r render.Rect) { c.BaseWidget.SetBounds(r) }

// TestArrange_MeasuresUnchangedChildAtMostOnce guards the fix for the
// redundant third Measure call: Vertical/Horizontal Arrange measures a
// plain child (one whose granted size equals its natural size — no
// stretch, no shrink) exactly once per Arrange call; a child that gets
// stretched or shrunk needs one more Measure at the size it was actually
// granted, for at most two Measure calls within one Arrange call. Grid's
// placement loop never re-measures at all (cells don't realign on a cross
// axis), so a grid cell is measured exactly once per Arrange regardless.
func TestArrange_MeasuresUnchangedChildAtMostOnce(t *testing.T) {
	t.Run("vertical unchanged", func(t *testing.T) {
		a := newCountingLeaf("a", 100, 30)
		vl := NewVerticalLayout(0)
		vl.Arrange([]core.Widget{a}, render.Rect{W: 100, H: 30}) // exact fit: no stretch/shrink
		if a.calls != 1 {
			t.Errorf("Measure called %d times for an unchanged child, want exactly 1", a.calls)
		}
	})
	t.Run("vertical stretched", func(t *testing.T) {
		a := newCountingLeaf("a", 100, 30)
		a.SetStretch(0, 1)
		vl := NewVerticalLayout(0)
		vl.Arrange([]core.Widget{a}, render.Rect{W: 100, H: 80}) // leftover=50, a grows
		if a.calls != 2 {
			t.Errorf("Measure called %d times for a stretched child, want exactly 2", a.calls)
		}
	})
	t.Run("horizontal unchanged", func(t *testing.T) {
		a := newCountingLeaf("a", 30, 50)
		hl := NewHorizontalLayout(0)
		hl.Arrange([]core.Widget{a}, render.Rect{W: 30, H: 50})
		if a.calls != 1 {
			t.Errorf("Measure called %d times for an unchanged child, want exactly 1", a.calls)
		}
	})
	t.Run("horizontal shrunk", func(t *testing.T) {
		a := newCountingLeaf("a", 100, 50)
		b := newCountingLeaf("b", 100, 50)
		// Only stretch children shrink, so both stretch to be shrunk.
		a.SetStretch(1, 0)
		b.SetStretch(1, 0)
		hl := NewHorizontalLayout(0)
		hl.Arrange([]core.Widget{a, b}, render.Rect{W: 100, H: 50}) // overflow=100, both shrink
		if a.calls != 2 {
			t.Errorf("a: Measure called %d times for a shrunk child, want exactly 2", a.calls)
		}
	})
	t.Run("grid cell measured once regardless", func(t *testing.T) {
		g := NewGridLayout(1, 0, 0)
		a := newCountingLeaf("a", 100, 30)
		a.SetStretch(0, 1)
		g.Add(a)
		g.Arrange(nil, render.Rect{W: 100, H: 80}) // row stretches, but Grid never re-measures in placement
		if a.calls != 1 {
			t.Errorf("grid cell: Measure called %d times, want exactly 1 (Grid places cells without a cross-axis re-measure)", a.calls)
		}
	})
}
