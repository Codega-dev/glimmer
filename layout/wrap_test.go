package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestWrapLayout_FlowsAndWraps verifies the core flex-wrap behaviour: children
// pack left-to-right and wrap to the next row once the next child would exceed
// the available width. Five 160-wide children in a 500-wide area fit three per
// row (160*3 + 8*2 = 496 ≤ 500), so the fourth wraps.
func TestWrapLayout_FlowsAndWraps(t *testing.T) {
	w := NewWrapLayout(8, 8)
	kids := []core.Widget{
		testutil.NewFakeLeaf("c0", 160, 40),
		testutil.NewFakeLeaf("c1", 160, 40),
		testutil.NewFakeLeaf("c2", 160, 40),
		testutil.NewFakeLeaf("c3", 160, 40),
		testutil.NewFakeLeaf("c4", 160, 40),
	}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 500, H: 200})

	// Row 1: c0,c1,c2 at x = 0, 168, 336; y = 0.
	for i, wantX := range []int{0, 168, 336} {
		if b := kids[i].Bounds(); b.X != wantX || b.Y != 0 {
			t.Errorf("c%d: got (%d,%d), want (%d,0)", i, b.X, b.Y, wantX)
		}
	}
	// Row 2: c3,c4 wrapped to y = 48 (row1 height 40 + spacingY 8), x = 0, 168.
	for i, wantX := range []int{0, 168} {
		if b := kids[3+i].Bounds(); b.X != wantX || b.Y != 48 {
			t.Errorf("c%d: got (%d,%d), want (%d,48)", 3+i, b.X, b.Y, wantX)
		}
	}
}

// TestWrapLayout_DoesNotStretchToFill documents that a wrap row leaves trailing
// space: children keep their measured width, so when a row's content is narrower
// than the area there is no justify/stretch — the gap on the right is expected.
func TestWrapLayout_DoesNotStretchToFill(t *testing.T) {
	w := NewWrapLayout(8, 8)
	kids := []core.Widget{
		testutil.NewFakeLeaf("a", 160, 40),
		testutil.NewFakeLeaf("b", 160, 40),
	}
	w.Arrange(kids, render.Rect{X: 0, Y: 0, W: 900, H: 100})

	last := kids[1].Bounds()
	if last.W != 160 {
		t.Errorf("child kept measured width 160, got %d (wrap must not stretch)", last.W)
	}
	if right := last.Right(); right >= 900 {
		t.Errorf("row should leave trailing space in a 900-wide area, content ends at %d", right)
	}
}
