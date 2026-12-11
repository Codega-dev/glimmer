package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

// fakeMinLeaf is a Widget with a fixed natural size and configurable Hints.Min
// — minimal helper for the Container propagation tests below.
type fakeMinLeaf struct {
	*core.BaseWidget
	natural render.Size
}

func newFakeMinLeaf(id string, w, h int) *fakeMinLeaf {
	return &fakeMinLeaf{BaseWidget: core.NewBaseWidget(id), natural: render.Size{W: w, H: h}}
}

func (f *fakeMinLeaf) Measure(c render.Constraints) render.Size {
	return f.ClampToHints(f.natural, c)
}

func (f *fakeMinLeaf) Layout(r render.Rect) { f.SetBounds(r) }

// TestContainer_PropagatesChildHintsMinUpward asserts the layout-model rule:
// a Container holding a child whose Hints.Min exceeds the constraint's MaxW
// must report that minimum to its own parent rather than the constraint.
// Without this, child mins get squashed at every nested-container boundary
// and the user sees fields visually clipped instead of overflowing into a
// place where a parent could grow or scroll.
func TestContainer_PropagatesChildHintsMinUpward(t *testing.T) {
	child := newFakeMinLeaf("child", 10, 10)
	child.SetMinSize(200, 0)

	c := NewContainer("c")
	c.SetLayout(layout.NewVerticalLayout(0))
	c.AddChild(child)

	got := c.Measure(render.Constraints{MaxW: 100, MaxH: 100})
	if got.W < 200 {
		t.Fatalf("expected container to surface child Hints.Min.W=200 upward, got W=%d", got.W)
	}
}

// TestContainer_PropagatesThroughNestedContainers chains the propagation:
// a deep child's Hints.Min must climb through several Container layers
// despite each ancestor receiving a tight MaxW.
func TestContainer_PropagatesThroughNestedContainers(t *testing.T) {
	leaf := newFakeMinLeaf("leaf", 10, 10)
	leaf.SetMinSize(180, 0)

	inner := NewContainer("inner")
	inner.SetLayout(layout.NewVerticalLayout(0))
	inner.AddChild(leaf)

	outer := NewContainer("outer")
	outer.SetLayout(layout.NewVerticalLayout(0))
	outer.AddChild(inner)

	got := outer.Measure(render.Constraints{MaxW: 60, MaxH: 200})
	if got.W < 180 {
		t.Fatalf("nested containers should propagate Hints.Min upward, got W=%d", got.W)
	}
}
