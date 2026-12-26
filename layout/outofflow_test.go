package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

type outOfFlowStub struct {
	*fakeLeaf
	laidOut bool
}

func (s *outOfFlowStub) OutOfFlow() bool { return true }
func (s *outOfFlowStub) Layout(r render.Rect) {
	s.laidOut = true
	s.fakeLeaf.Layout(r)
}

func TestOutOfFlowChildTakesNoSlot(t *testing.T) {
	// Baseline: A, B alone.
	a1 := newFakeLeaf("a", 100, 30)
	b1 := newFakeLeaf("b", 100, 40)
	root1 := core.NewBaseWidget("root")
	root1.SetLayout(NewVerticalLayout(8))
	root1.AddChild(a1)
	root1.AddChild(b1)
	sz1 := root1.Measure(render.Constraints{MaxW: 200, MaxH: 200})
	root1.Layout(render.Rect{W: 200, H: 200})

	// With X between A and B.
	a2 := newFakeLeaf("a", 100, 30)
	x := &outOfFlowStub{fakeLeaf: newFakeLeaf("x", 100, 999)}
	b2 := newFakeLeaf("b", 100, 40)
	root2 := core.NewBaseWidget("root")
	root2.SetLayout(NewVerticalLayout(8))
	root2.AddChild(a2)
	root2.AddChild(x)
	root2.AddChild(b2)
	sz2 := root2.Measure(render.Constraints{MaxW: 200, MaxH: 200})
	root2.Layout(render.Rect{W: 200, H: 200})

	if sz2 != sz1 {
		t.Fatalf("measure with out-of-flow child = %v, want %v", sz2, sz1)
	}
	if a2.Bounds() != a1.Bounds() || b2.Bounds() != b1.Bounds() {
		t.Fatalf("A/B bounds with X = %v/%v, want %v/%v", a2.Bounds(), b2.Bounds(), a1.Bounds(), b1.Bounds())
	}
	if x.laidOut {
		t.Fatal("out-of-flow child's Layout was called")
	}
	if x.Bounds() != (render.Rect{}) {
		t.Fatalf("out-of-flow child bounds = %v, want untouched zero", x.Bounds())
	}
}
