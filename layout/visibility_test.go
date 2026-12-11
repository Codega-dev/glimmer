package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// TestHiddenChildCollapses guards the framework contract that SetVisible(false)
// collapses a child out of layout entirely: it contributes no size to the
// container's Measure, receives a zero-size slot in Arrange (so stale bounds
// can't linger or be hit-tested), and the remaining visible children pack as
// if it weren't there. The garnish inspector relies on this to hide the
// Columns field when the layout kind isn't Grid.
func TestHiddenChildCollapses(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 100, 20)
	b := testutil.NewFakeLeaf("b", 100, 30)
	c := testutil.NewFakeLeaf("c", 100, 40)

	host := core.NewBaseWidget("host")
	host.SetLayout(NewVerticalLayout(0))
	host.SetChildren([]core.Widget{a, b, c})

	// All visible: height is the sum (20+30+40 = 90).
	if got := host.Measure(render.Constraints{}).H; got != 90 {
		t.Fatalf("all-visible height = %d, want 90", got)
	}

	// Hide the middle child: it should contribute nothing to Measure.
	b.SetVisible(false)
	if got := host.Measure(render.Constraints{}).H; got != 60 {
		t.Fatalf("with middle hidden, height = %d, want 60 (20+40)", got)
	}

	host.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 60})

	// Visible children pack contiguously as if b weren't present.
	if ab := a.Bounds(); ab.Y != 0 || ab.H != 20 {
		t.Errorf("a bounds = %+v, want Y=0 H=20", ab)
	}
	if cb := c.Bounds(); cb.Y != 20 || cb.H != 40 {
		t.Errorf("c bounds = %+v, want Y=20 H=40 (packed where b would have been)", cb)
	}
	// The hidden child is collapsed to a zero-size rect.
	if bb := b.Bounds(); bb.W != 0 || bb.H != 0 {
		t.Errorf("hidden child bounds = %+v, want zero size", bb)
	}
}
