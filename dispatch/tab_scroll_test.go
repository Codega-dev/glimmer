package dispatch_test

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// Tab shows what it leads to: a widget below the fold of a scrolling container scrolls
// into view, however deep it is, and back again.
func TestTabScrollsIntoView(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	root := inputs.NewContainer("root")
	root.SetLayout(layout.NewVerticalLayout(0))
	root.OverflowY = inputs.OverflowAuto
	list := core.NewBaseWidget("list")
	list.SetLayout(layout.NewVerticalLayout(0))
	for i := range 20 {
		row := core.NewBaseWidget(fmt.Sprintf("row%d", i))
		row.SetLayout(layout.NewVerticalLayout(0))
		field := testutil.NewFakeLeaf(fmt.Sprintf("field%d", i), 60, 30)
		field.Base().Focusable = true
		row.AddChild(field)
		list.AddChild(row)
	}
	root.AddChild(list)
	root.Layout(render.Rect{W: 200, H: 200})

	shown := func() {
		t.Helper()
		if b := d.Focused().Bounds(); b.Y < 0 || b.Bottom() > 200 {
			t.Fatalf("%s is at %+v, off the screen", d.Focused().ID(), b)
		}
	}
	for range 20 {
		d.SimulateKeyDown(root, core.KeyTab, 0)
		shown()
	}
	if d.Focused().ID() != "field19" {
		t.Fatalf("20 Tabs lead to %s", d.Focused().ID())
	}
	d.SimulateKeyDown(root, core.KeyTab, 0) // around to the first
	shown()
	d.SimulateKeyDown(root, core.KeyTab, core.ModShift)
	shown()
}
