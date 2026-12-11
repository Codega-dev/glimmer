package layout_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestGridLayout_RespectsCellMinWidthOnShrink guards the size-hints contract for
// the grid: when the area is too narrow for the columns' natural widths, columns
// shrink toward but never below their cells' Hints.Min.W — overflowing the area
// rather than crushing a labelled cell below where its content clips. This is the
// behaviour the garnish FontCard relied on (a 2-column number-input grid in a
// fixed-width card). Only stretch columns shrink, so the cells stretch.
func TestGridLayout_RespectsCellMinWidthOnShrink(t *testing.T) {
	g := layout.NewGridLayout(2, 0, 0)
	a := testutil.NewFakeLeaf("a", 100, 20)
	a.SetMinSize(80, 0)
	a.SetStretch(1, 0)
	b := testutil.NewFakeLeaf("b", 100, 20)
	b.SetMinSize(90, 0)
	b.SetStretch(1, 0)
	g.Add(a)
	g.Add(b)

	// Natural width is 200, the area only 120. A proportional shrink would crush
	// both columns to ~60; the min-aware shrink must floor them at 80 / 90.
	g.Arrange(nil, render.Rect{X: 0, Y: 0, W: 120, H: 20})

	if got := a.Bounds().W; got < 80 {
		t.Errorf("column A crushed below its cell min: got %d, want >= 80", got)
	}
	if got := b.Bounds().W; got < 90 {
		t.Errorf("column B crushed below its cell min: got %d, want >= 90", got)
	}
}

// TestGridLayout_ShrinksMinlessCellsFreely confirms the change is backward
// compatible: stretch cells that declare no minimum still shrink
// proportionally to fit.
func TestGridLayout_ShrinksMinlessCellsFreely(t *testing.T) {
	g := layout.NewGridLayout(2, 0, 0)
	a := testutil.NewFakeLeaf("a", 100, 20)
	b := testutil.NewFakeLeaf("b", 100, 20)
	a.SetStretch(1, 0)
	b.SetStretch(1, 0)
	g.Add(a)
	g.Add(b)

	g.Arrange(nil, render.Rect{X: 0, Y: 0, W: 120, H: 20})

	if w := a.Bounds().W + b.Bounds().W; w > 120 {
		t.Errorf("min-less stretch columns should shrink to fit 120, got total %d", w)
	}
}

// TestGridLayout_NonStretchCellsKeepNatural pins the hug rule on both grid
// axes: a column or row whose cells do not stretch on that axis keeps its
// natural size when the area is short, and the cells overflow the area for
// the host to clip or scroll, as a VerticalLayout's children do.
func TestGridLayout_NonStretchCellsKeepNatural(t *testing.T) {
	g := layout.NewGridLayout(2, 0, 0)
	a := testutil.NewFakeLeaf("a", 100, 20)
	b := testutil.NewFakeLeaf("b", 100, 20)
	g.Add(a)
	g.Add(b)

	g.Arrange(nil, render.Rect{X: 0, Y: 0, W: 120, H: 20})

	if a.Bounds().W != 100 || b.Bounds().W != 100 {
		t.Errorf("non-stretch columns must keep their natural 100/100, got %d/%d", a.Bounds().W, b.Bounds().W)
	}
	if got := b.Bounds(); got.X != 100 || got.Right() != 200 {
		t.Errorf("column B must sit at x=100..200 (overflowing the 120px area), got x=%d..%d", got.X, got.Right())
	}

	rows := layout.NewGridLayout(1, 0, 0)
	top := testutil.NewFakeLeaf("top", 100, 30)
	bottom := testutil.NewFakeLeaf("bottom", 100, 30)
	rows.Add(top)
	rows.Add(bottom)

	rows.Arrange(nil, render.Rect{X: 0, Y: 0, W: 100, H: 30})

	if top.Bounds().H != 30 || bottom.Bounds().H != 30 {
		t.Errorf("non-stretch rows must keep their natural 30/30, got %d/%d", top.Bounds().H, bottom.Bounds().H)
	}
	if got := bottom.Bounds(); got.Y != 30 || got.Bottom() != 60 {
		t.Errorf("row 2 must sit at y=30..60 (overflowing the 30px area), got y=%d..%d", got.Y, got.Bottom())
	}
}
