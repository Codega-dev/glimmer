package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// TestContainer_HiddenChildCollapses mirrors layout.TestHiddenChildCollapses but
// through a real Container, which overrides Measure/Layout and so must apply the
// same SetVisible(false) collapse contract itself. Regression for a hidden child
// (e.g. a FilterBar over a table with filtering off) leaving a blank gap and its
// inter-child spacing behind instead of collapsing out of the stack.
func TestContainer_HiddenChildCollapses(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 100, 20)
	b := testutil.NewFakeLeaf("b", 100, 30)
	c := testutil.NewFakeLeaf("c", 100, 40)

	host := NewContainer("host")
	host.variant = theme.ContainerPlain // chrome-free: no padding to offset the collapse math
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(a)
	host.AddChild(b)
	host.AddChild(c)

	// All visible: height is the sum (20+30+40 = 90).
	if got := host.Measure(render.Constraints{}).H; got != 90 {
		t.Fatalf("all-visible height = %d, want 90", got)
	}

	// Hide the middle child: it contributes nothing to Measure.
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

// TestContainer_HiddenChildCollapsesWithSpacing guards the specific symptom the
// user saw: with positive inter-child Spacing, a hidden child must not leave its
// spacing gap behind either.
func TestContainer_HiddenChildCollapsesWithSpacing(t *testing.T) {
	a := testutil.NewFakeLeaf("a", 100, 20)
	b := testutil.NewFakeLeaf("b", 100, 30) // will be hidden
	c := testutil.NewFakeLeaf("c", 100, 40)

	host := NewContainer("host")
	host.variant = theme.ContainerPlain // chrome-free: no padding to offset the collapse math
	host.SetLayout(layout.NewVerticalLayout(8))
	host.AddChild(a)
	host.AddChild(b)
	host.AddChild(c)

	b.SetVisible(false)
	// Two visible children with one 8px gap: 20 + 8 + 40 = 68 (no gap or height
	// reserved for the hidden child).
	if got := host.Measure(render.Constraints{}).H; got != 68 {
		t.Fatalf("hidden-with-spacing height = %d, want 68 (20+8+40)", got)
	}

	host.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 68})
	if cb := c.Bounds(); cb.Y != 28 {
		t.Errorf("c.Y = %d, want 28 (20 + 8 spacing, no hidden-child gap)", cb.Y)
	}
}
