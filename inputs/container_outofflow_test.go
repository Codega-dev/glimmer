package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
)

type containerOutOfFlowStub struct {
	*core.BaseWidget
	laidOut bool
}

func newContainerOutOfFlowStub(id string) *containerOutOfFlowStub {
	return &containerOutOfFlowStub{BaseWidget: core.NewBaseWidget(id)}
}

func (s *containerOutOfFlowStub) OutOfFlow() bool { return true }
func (s *containerOutOfFlowStub) Measure(render.Constraints) render.Size {
	return render.Size{W: 100, H: 999}
}
func (s *containerOutOfFlowStub) Layout(r render.Rect) {
	s.laidOut = true
	s.SetBounds(r)
}

type containerFixedLeaf struct {
	*core.BaseWidget
	natural render.Size
}

func (f *containerFixedLeaf) Measure(render.Constraints) render.Size { return f.natural }
func (f *containerFixedLeaf) Layout(r render.Rect)                   { f.SetBounds(r) }

func TestContainer_OutOfFlowChildTakesNoSlot(t *testing.T) {
	make := func(withX bool) (*Container, *containerFixedLeaf, *containerFixedLeaf, *containerOutOfFlowStub) {
		c := NewContainer("c")
		c.SetLayout(layout.NewVerticalLayout(8))
		a := &containerFixedLeaf{core.NewBaseWidget("a"), render.Size{W: 100, H: 30}}
		b := &containerFixedLeaf{core.NewBaseWidget("b"), render.Size{W: 100, H: 40}}
		var x *containerOutOfFlowStub
		c.AddChild(a)
		if withX {
			x = newContainerOutOfFlowStub("x")
			c.AddChild(x)
		}
		c.AddChild(b)
		return c, a, b, x
	}

	base, a1, b1, _ := make(false)
	sz1 := base.Measure(render.Constraints{MaxW: 200, MaxH: 200})
	base.Layout(render.Rect{W: 200, H: 200})

	withX, a2, b2, x := make(true)
	sz2 := withX.Measure(render.Constraints{MaxW: 200, MaxH: 200})
	withX.Layout(render.Rect{W: 200, H: 200})

	if sz2 != sz1 {
		t.Fatalf("measure with out-of-flow child = %v, want %v", sz2, sz1)
	}
	if a2.Bounds() != a1.Bounds() || b2.Bounds() != b1.Bounds() {
		t.Fatalf("A/B bounds with X = %v/%v, want %v/%v", a2.Bounds(), b2.Bounds(), a1.Bounds(), b1.Bounds())
	}
	if x.laidOut {
		t.Fatal("out-of-flow child's Layout was called")
	}
}
