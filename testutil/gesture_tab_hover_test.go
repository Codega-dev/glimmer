package testutil

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// TestGesture_TabDragHoverSwitchesTabThenDrops drives the production
// dispatcher + DragController end to end: press a draggable, hold over an
// inactive tab's header past the dwell, and the strip must open that tab;
// moving into the fresh content and releasing must still complete the
// drop on the outer target. This is the framework half of cross-tab
// dragging — the drop landing in the right page is the host's job, but
// the tab opening under the drag, without stealing the drop, is
// glimmer's contract.
//
// The hold jiggles ±1px per frame on purpose: the dispatcher only routes
// drag events on cursor movement, so a pixel-still hold delivers no
// hover reports — the dwell accrues across move events, and the jiggle
// mirrors the micro-movement of a real held hand.
func TestGesture_TabDragHoverSwitchesTabThenDrops(t *testing.T) {
	const mime = "x-tab-gesture"
	root := core.NewBaseWidget("tab-gesture-root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})

	outerBase := core.NewBaseWidget("tab-gesture-outer")
	outerBase.SetBounds(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	drops := 0
	outer := dnd.NewDropTarget(outerBase, []string{mime}, func(*core.DropEvent) bool {
		drops++
		return true
	})

	tv := inputs.NewTabView("tab-gesture-tv")
	tv.AddTab("One", NewFakeLeaf("tab-gesture-one", 400, 200))
	tv.AddTab("Two", NewFakeLeaf("tab-gesture-two", 400, 200))

	srcBase := core.NewBaseWidget("tab-gesture-src")
	srcBase.SetBounds(render.Rect{X: 10, Y: 10, W: 120, H: 40})
	src := dnd.NewDraggable(srcBase, mime, nil)

	root.AddChild(outer)
	outer.SetParent(root)
	outer.AddChild(tv)
	tv.SetParent(outer)
	root.AddChild(src)
	src.SetParent(root)
	tv.Layout(render.Rect{X: 50, Y: 100, W: 500, H: 350})
	if tv.Active() != 0 {
		t.Fatalf("setup: active tab = %d, want 0", tv.Active())
	}
	btn := tv.HeaderButton(1)
	if btn == nil {
		t.Fatal("setup: tab 1 has no header button")
	}
	bb := btn.Bounds()
	hx, hy := bb.X+bb.W/2, bb.Y+bb.H/2

	d, si := newGestureDispatcher(t)
	frame := func() {
		d.DispatchFrame(root)
		si.NextFrame()
	}
	// Press on the source, then cross the drag threshold.
	si.MoveTo(70, 30)
	frame()
	si.SetButton(core.MouseButtonLeft, true)
	frame()
	si.MoveTo(100, 30)
	frame()

	// Park over the inactive header and hold past the 400ms dwell. Each
	// frame moves a pixel so the dispatcher keeps routing drag events.
	si.MoveTo(hx, hy)
	frame()
	for i := 0; i < 8; i++ {
		if i%2 == 0 {
			si.MoveTo(hx+1, hy)
		} else {
			si.MoveTo(hx, hy)
		}
		frame()
		time.Sleep(100 * time.Millisecond)
	}
	if tv.Active() != 1 {
		t.Fatalf("active tab = %d after holding the header, want 1", tv.Active())
	}

	// The opened tab must be droppable: move into its content and release.
	page := tv.Stack().ActivePage()
	if page == nil {
		t.Fatal("no active page after the switch")
	}
	pb := page.Bounds()
	si.MoveTo(pb.X+pb.W/2, pb.Y+pb.H/2)
	frame()
	si.SetButton(core.MouseButtonLeft, false)
	frame()
	if drops != 1 {
		t.Fatalf("outer target drops = %d, want 1 (the opened tab must stay droppable)", drops)
	}
}
