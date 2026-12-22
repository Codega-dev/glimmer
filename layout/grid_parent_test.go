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

func assertGridCellParents(t *testing.T, c *gridParentContainer, cells []core.Widget) {
	t.Helper()
	for _, cell := range cells {
		p := cell.Parent()
		if p != core.Widget(c) {
			t.Errorf("%s: Parent() = %v (%T), want container %v", cell.(*core.BaseWidget).ID(), p, p, c)
			continue
		}
		if _, ok := p.(*gridParentContainer); !ok {
			t.Errorf("%s: Parent() is not *gridParentContainer (only its Base())", cell.(*core.BaseWidget).ID())
		}
	}
}

// TestGridCellParentIsContainerWidget guards the Epic 1113.5 fix: a grid cell's
// Parent() must be the container widget itself (the value AddChild would
// install), not the embedded *BaseWidget. Covers cells added before and after
// SetLayout, via both Add and AddAt, and containers whose self is registered
// either before or after SetLayout.
func TestGridCellParentIsContainerWidget(t *testing.T) {
	// Container whose self is registered BEFORE SetLayout, as New* constructors
	// do. This case fails if SetLayout passes the embedded *BaseWidget: no
	// later SetSelf re-bind can mask it.
	early := newGridParentContainer("early")
	eg := NewGridLayout(2, 0, 0)
	earlyBeforeAdd := core.NewBaseWidget("earlyBeforeAdd")
	earlyBeforeAt := core.NewBaseWidget("earlyBeforeAt")
	eg.Add(earlyBeforeAdd)
	eg.AddAt(0, 1, earlyBeforeAt)

	early.SetLayout(eg)

	earlyAfterAdd := core.NewBaseWidget("earlyAfterAdd")
	earlyAfterAt := core.NewBaseWidget("earlyAfterAt")
	eg.Add(earlyAfterAdd)
	eg.AddAt(1, 0, earlyAfterAt)

	assertGridCellParents(t, early, []core.Widget{
		earlyBeforeAdd, earlyBeforeAt, earlyAfterAdd, earlyAfterAt,
	})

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

	assertGridCellParents(t, c, []core.Widget{beforeAdd, beforeAt, afterAdd, afterAt})

	// Repaint on a cell must mark the container.
	core.ClearSubtreeRepaint(c)
	if c.Base().NeedsRepaint() {
		t.Fatalf("container still needs repaint after ClearSubtreeRepaint")
	}
	beforeAdd.Repaint()
	if !c.Base().NeedsRepaint() {
		t.Errorf("Repaint on a cell did not mark the container")
	}
}
