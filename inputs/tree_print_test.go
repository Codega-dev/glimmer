package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestTreePrintExpander_MeasuresFullContent: a fixed-height scrolling Tree
// reports its viewport on screen and its whole row extent expanded, with
// the scroll position reset and then restored.
func TestTreePrintExpander_MeasuresFullContent(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	tt.SetFixedSize(400, 200)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if got := tt.Measure(render.Constraints{MaxW: 400}).H; got > 200 {
		t.Fatalf("screen Measure.H = %d, want <= 200 (viewport absorbed)", got)
	}

	// Scroll to the bottom so restore has a non-zero offset to reinstate.
	for i := 0; i < 200; i++ {
		tt.OnWheel(&core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: -3})
	}
	if tt.ScrollY <= 0 {
		t.Fatal("premise: wheel did not advance ScrollY past 0")
	}
	scrolled := tt.ScrollY

	restore := tt.ExpandForPrint()
	if _, y := tt.ScrollOffset(); y != 0 {
		t.Errorf("expanded scroll offset y = %d, want 0", y)
	}
	if tt.ScrollY != 0 {
		t.Errorf("expanded ScrollY = %d, want 0", tt.ScrollY)
	}
	full := tt.Measure(render.Constraints{MaxW: 400}).H
	if full < tt.TotalRowsHeight() {
		t.Errorf("expanded Measure.H = %d, want >= TotalRowsHeight %d", full, tt.TotalRowsHeight())
	}
	if full <= 200 {
		t.Errorf("expanded Measure.H = %d, want > 200 (viewport)", full)
	}

	restore()
	if got := tt.Measure(render.Constraints{MaxW: 400}).H; got > 200 {
		t.Errorf("restored Measure.H = %d, want <= 200", got)
	}
	if tt.ScrollY != scrolled {
		t.Errorf("restored ScrollY = %d, want %d", tt.ScrollY, scrolled)
	}
	if tt.OverflowY != OverflowAuto {
		t.Errorf("restored OverflowY = %v, want Auto", tt.OverflowY)
	}
}

// TestTreePrintExpander_LayoutsEveryRow: after expansion a full-height
// layout positions the last row, so pagination sees every row.
func TestTreePrintExpander_LayoutsEveryRow(t *testing.T) {
	tt := bigTree(50)
	tt.OverflowY = OverflowAuto
	tt.SetFixedSize(400, 200)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	restore := tt.ExpandForPrint()
	defer restore()
	full := tt.Measure(render.Constraints{MaxW: 400})
	tt.Layout(render.Rect{X: 0, Y: 0, W: full.W, H: full.H})

	// The laid-out body must swallow the whole row extent — every row is
	// positioned inside the layout the paginator measured, so pagination
	// sees all of them.
	if vp, total := tt.bodyViewport().H, tt.TotalRowsHeight(); total > vp {
		t.Errorf("body viewport H = %d < TotalRowsHeight %d after expanded layout", vp, total)
	}
}
