package dock

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// layoutTwoGroups builds an area with p1 left and p2 right (a splitter of
// two groups) laid out at 600×400, and returns the area plus both groups.
func layoutTwoGroups(t *testing.T) (*DockArea, *DockPanel, *DockPanel) {
	t.Helper()
	a := NewDockArea("a")
	p1 := NewDockPanel("p1", "One", inputs.NewLabel("l1", "one"))
	p2 := NewDockPanel("p2", "Two", inputs.NewLabel("l2", "two"))
	a.AddPanel(p1)
	a.AddPanel(p2)
	a.Move(p2, a.Root().(*DockGroup), ZoneRight)
	if _, ok := a.Root().(*inputs.Splitter); !ok {
		t.Fatalf("setup: root should be a Splitter, got %T", a.Root())
	}
	a.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	return a, p1, p2
}

// TestDockGroup_StartDragTabStrip verifies the source contract: a press on
// a tab arms a panel drag carrying that tab's panel ID with a visible
// ghost; a press off the strip (or on an empty group) cancels.
func TestDockGroup_StartDragTabStrip(t *testing.T) {
	a, p1, _ := layoutTwoGroups(t)
	_ = a
	g := p1.Host()
	tab := g.tabRect(0)
	at := render.Point{X: tab.X + tab.W/2, Y: tab.Y + tab.H/2}
	payload := g.StartDrag(at)
	if payload == nil {
		t.Fatalf("StartDrag on tab strip returned nil — the tab is not draggable")
	}
	if payload.Type != DockPanelMime {
		t.Errorf("payload type = %q, want %q", payload.Type, DockPanelMime)
	}
	if id, _ := payload.Data.(string); id != p1.ID {
		t.Errorf("payload data = %v, want panel ID %q", payload.Data, p1.ID)
	}
	if payload.Ghost == nil {
		t.Error("tab drag must carry a ghost so the gesture stays visible")
	}
	// Content area: below the strip — not draggable.
	b := g.Bounds()
	if p := g.StartDrag(render.Point{X: b.X + b.W/2, Y: b.Y + dockTabHeight + 10}); p != nil {
		t.Errorf("StartDrag in content area = %+v, want nil", p)
	}
	// Empty group: nothing to drag.
	empty := NewDockGroup("empty")
	empty.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	if p := empty.StartDrag(render.Point{X: 100, Y: 10}); p != nil {
		t.Errorf("StartDrag on empty group = %+v, want nil", p)
	}
}

// TestDockGroup_StartDragResolvesTab checks a multi-tab group ships the
// pressed tab's panel, not the active one.
func TestDockGroup_StartDragResolvesTab(t *testing.T) {
	a, p1, p2 := layoutTwoGroups(t)
	_ = a
	dst := p1.Host()
	a.Move(p2, dst, ZoneCenter)
	if len(dst.Panels()) != 2 {
		t.Fatalf("setup: expected 2 tabs, got %d", len(dst.Panels()))
	}
	for i, want := range []*DockPanel{p1, p2} {
		tab := dst.tabRect(i)
		at := render.Point{X: tab.X + tab.W/2, Y: tab.Y + tab.H/2}
		payload := dst.StartDrag(at)
		if payload == nil {
			t.Fatalf("StartDrag on tab %d returned nil", i)
		}
		if id, _ := payload.Data.(string); id != want.ID {
			t.Errorf("tab %d payload = %v, want %q", i, payload.Data, want.ID)
		}
	}
}

// TestDock_TabDragMovesPanelAcrossGroups drives a real tab → other-group
// gesture through the production dispatcher and drag controller: the
// panel must land in the target group, and the cue must be visible on
// every active frame.
func TestDock_TabDragMovesPanelAcrossGroups(t *testing.T) {
	a, _, p2 := layoutTwoGroups(t)
	src := p2.Host()
	var dst *DockGroup
	for _, g := range []*DockGroup{a.Root().(*inputs.Splitter).First.(*DockGroup), a.Root().(*inputs.Splitter).Second.(*DockGroup)} {
		if g != src {
			dst = g
		}
	}
	if dst == nil {
		t.Fatalf("setup: no second group beside %s", src.ID())
	}

	tab := src.tabRect(0)
	from := render.Point{X: tab.X + tab.W/2, Y: tab.Y + tab.H/2}
	db := dst.Bounds()
	to := render.Point{X: db.X + db.W/2, Y: db.Y + dockTabHeight + (db.H-dockTabHeight)/2}

	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	ctrl := dnd.NewController()
	d.AttachDragLayer(ctrl)

	const steps = 8
	var gesture testutil.Gesture
	gesture.Steps = append(gesture.Steps, testutil.Step{Kind: testutil.GesturePress, X: from.X, Y: from.Y, Button: core.MouseButtonLeft})
	for i := 1; i <= steps; i++ {
		gesture.Steps = append(gesture.Steps, testutil.Step{Kind: testutil.GestureMove,
			X: from.X + (to.X-from.X)*i/steps, Y: from.Y + (to.Y-from.Y)*i/steps})
	}
	gesture.Steps = append(gesture.Steps, testutil.Step{Kind: testutil.GestureRelease, X: to.X, Y: to.Y, Button: core.MouseButtonLeft})

	visibleFrames := 0
	problems := testutil.RunGesture(t, a, 600, 400, gesture, func(testutil.Frame) {
		if ctrl.Active() {
			visibleFrames++
			if !ctrl.DragFeedbackVisible() {
				t.Errorf("drag active but INVISIBLE — no ghost and no target preview")
			}
		}
	}, d, si)
	for _, p := range problems {
		t.Error(p)
	}
	if visibleFrames == 0 {
		t.Fatalf("the drag never went active — the tab press did not arm a drag")
	}
	if p2.Host() != dst {
		t.Fatalf("panel %q host = %v, want target group %s", p2.ID, hostID(p2.Host()), dst.ID())
	}
	found := false
	for _, p := range dst.Panels() {
		if p == p2 {
			found = true
		}
	}
	if !found {
		t.Errorf("target group %s does not list panel %q after the drop", dst.ID(), p2.ID)
	}
	if got := dockTreeShape(a.Root()); got != "G(p1_grp:One,Two)" {
		t.Errorf("shape after drop = %s, want G(p1_grp:One,Two)", got)
	}
}

func hostID(g *DockGroup) string {
	if g == nil {
		return "<nil>"
	}
	return g.ID()
}
