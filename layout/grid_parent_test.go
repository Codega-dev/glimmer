package layout

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// gridParentContainer is a real container widget type that embeds BaseWidget
// and registers itself the way glimmer widgets do. Used to verify that a grid
// cell's Parent() is the outer container, not its embedded BaseWidget.
type gridParentContainer struct {
	*core.BaseWidget
	tag string
}

func newGridParentContainer(id string) *gridParentContainer {
	c := &gridParentContainer{BaseWidget: core.NewBaseWidget(id), tag: id}
	c.SetSelf(c)
	return c
}

// TestGridCellParentIsContainerWidget guards the Epic 1113.5 fix: a grid cell's
// Parent() must be the container widget itself (the value AddChild would
// install), not the embedded *BaseWidget. Covers cells added before and after
// SetLayout, via both Add and AddAt, and a container whose self is registered
// after SetLayout.
func TestGridCellParentIsContainerWidget(t *testing.T) {
	// Container whose self is registered AFTER SetLayout, to make registration
	// order irrelevant.
	c := &gridParentContainer{BaseWidget: core.NewBaseWidget("c")}
	g := NewGridLayout(2, 0, 0)

	beforeAdd := core.NewBaseWidget("beforeAdd")
	beforeAt := core.NewBaseWidget("beforeAt")
	g.Add(beforeAdd)
	g.AddAt(0, 1, beforeAt)

	// SetLayout before self registration.
	c.SetLayout(g)
	// Now register self; re-bind must reparent the already-added cells.
	c.SetSelf(c)

	afterAdd := core.NewBaseWidget("afterAdd")
	afterAt := core.NewBaseWidget("afterAt")
	g.Add(afterAdd)
	g.AddAt(1, 0, afterAt)

	cells := []*core.BaseWidget{beforeAdd, beforeAt, afterAdd, afterAt}
	for _, cell := range cells {
		p := cell.Parent()
		if p != core.Widget(c) {
			t.Errorf("%s: Parent() = %v (%T), want container %v", cell.ID(), p, p, c)
			continue
		}
		if _, ok := p.(*gridParentContainer); !ok {
			t.Errorf("%s: Parent() is not *gridParentContainer (only its Base())", cell.ID())
		}
	}

	// Repaint on a cell must mark the container.
	core.ClearSubtreeRepaint(c)
	beforeAdd.Repaint()
	if !c.Base().NeedsRepaint() {
		t.Errorf("Repaint on a cell did not mark the container")
	}
}
