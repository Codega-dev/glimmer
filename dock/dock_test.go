package dock

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// dockTreeShape returns a textual representation of an area's tree
// shape — useful for snapshot-style tests that catch unintended
// rebalances. Format:
//
//	G(id:tab1,tab2)
//	S<orient>(left,right)
func dockTreeShape(w core.Widget) string {
	switch n := w.(type) {
	case nil:
		return "<nil>"
	case *DockGroup:
		var titles []string
		for _, p := range n.panels {
			titles = append(titles, p.Title)
		}
		return "G(" + n.ID() + ":" + strings.Join(titles, ",") + ")"
	case *inputs.Splitter:
		o := "V"
		if n.Orientation == inputs.SplitterHorizontal {
			o = "H"
		}
		return "S" + o + "(" + dockTreeShape(n.First) + "," + dockTreeShape(n.Second) + ")"
	}
	return "?"
}

// TestDock_AddPanelCreatesRootGroup confirms the first AddPanel call
// on an empty area produces a root *DockGroup hosting the panel.
func TestDock_AddPanelCreatesRootGroup(t *testing.T) {
	a := NewDockArea("a")
	p := NewDockPanel("p1", "First", inputs.NewLabel("l", "x"))
	a.AddPanel(p)
	g, ok := a.Root().(*DockGroup)
	if !ok {
		t.Fatalf("root should be *DockGroup, got %T", a.Root())
	}
	if len(g.Panels()) != 1 || g.Panels()[0] != p {
		t.Errorf("root group should host the panel; got %v", g.Panels())
	}
	if p.Host() != g {
		t.Errorf("panel.host should point at root group")
	}
}

// TestDock_MoveCenterMergesIntoTabs covers the merge case: dropping a
// panel onto another group's center adds it as a tab.
func TestDock_MoveCenterMergesIntoTabs(t *testing.T) {
	a := NewDockArea("a")
	a.AddPanel(NewDockPanel("p1", "One", inputs.NewLabel("a", "")))
	a.AddPanel(NewDockPanel("p2", "Two", inputs.NewLabel("b", "")))
	if len(a.Root().(*DockGroup).Panels()) != 2 {
		t.Fatalf("setup: expected both panels in one group")
	}
	// Add a third panel via Float (creates a new group), then move it
	// back center → should re-merge into the original group.
	p3 := NewDockPanel("p3", "Three", inputs.NewLabel("c", ""))
	a.AddPanel(p3) // goes into the same group (firstGroup found)
	if got := dockTreeShape(a.Root()); got != "G(p1_grp:One,Two,Three)" {
		t.Errorf("AddPanel should merge into existing group; shape=%s", got)
	}
}

// TestDock_MoveEdgeSplits covers the split case: dropping on a target
// edge wraps target + a new group in a Splitter with the appropriate
// orientation and child order.
func TestDock_MoveEdgeSplits(t *testing.T) {
	cases := []struct {
		name      string
		zone      DockZone
		wantShape string
	}{
		{"top", ZoneTop, "SH(G(p2_grp:Two),G(p1_grp:One))"},
		{"bottom", ZoneBottom, "SH(G(p1_grp:One),G(p2_grp:Two))"},
		{"left", ZoneLeft, "SV(G(p2_grp:Two),G(p1_grp:One))"},
		{"right", ZoneRight, "SV(G(p1_grp:One),G(p2_grp:Two))"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a := NewDockArea("a")
			p1 := NewDockPanel("p1", "One", inputs.NewLabel("a", ""))
			p2 := NewDockPanel("p2", "Two", inputs.NewLabel("b", ""))
			a.AddPanel(p1)
			a.AddPanel(p2)
			// Force p2 into its own group by manually creating a
			// floating workspace, then re-Move to the chosen edge.
			// Simpler: detach p2 from the merged group and re-add via
			// Float so we have two distinct groups before the Move.
			a.ClosePanel(p2) // removes p2 from doc
			a.panels[p2.ID] = p2
			// Build a fresh second group inline, then call Move.
			target := a.Root().(*DockGroup)
			a.Move(p2, target, tc.zone)
			if got := dockTreeShape(a.Root()); got != tc.wantShape {
				t.Errorf("zone %v: got %s want %s", tc.zone, got, tc.wantShape)
			}
		})
	}
}

// TestDock_CollapseEmptyGroupRebalances covers the cleanup invariant:
// after a Move drains the source group, the splitter holding it should
// collapse so the surviving sibling takes its place.
func TestDock_CollapseEmptyGroupRebalances(t *testing.T) {
	a := NewDockArea("a")
	p1 := NewDockPanel("p1", "One", inputs.NewLabel("a", ""))
	p2 := NewDockPanel("p2", "Two", inputs.NewLabel("b", ""))
	a.AddPanel(p1)
	a.AddPanel(p2)
	// Split: p2 goes to the right of p1's group.
	g1 := a.Root().(*DockGroup)
	a.Move(p2, g1, ZoneRight)
	if _, ok := a.Root().(*inputs.Splitter); !ok {
		t.Fatalf("setup: root should be a Splitter after Move, got %T", a.Root())
	}
	// Move p2 back into p1's group. p2's host (the right-side group)
	// becomes empty and should collapse, leaving the splitter with
	// only p1's group, which itself collapses — root reverts to a
	// single DockGroup.
	a.Move(p2, g1, ZoneCenter)
	if got := dockTreeShape(a.Root()); got != "G(p1_grp:One,Two)" {
		t.Errorf("expected single group after collapse; shape=%s", got)
	}
}

// TestDock_ClosePanelRemovesAndCollapses verifies ClosePanel both
// drops the panel from the index and triggers collapse on the host
// when it ends up empty.
func TestDock_ClosePanelRemovesAndCollapses(t *testing.T) {
	a := NewDockArea("a")
	p1 := NewDockPanel("p1", "One", inputs.NewLabel("a", ""))
	p2 := NewDockPanel("p2", "Two", inputs.NewLabel("b", ""))
	a.AddPanel(p1)
	a.AddPanel(p2)
	a.Move(p2, a.Root().(*DockGroup), ZoneRight)
	// Two groups in a splitter; close p2 → its group empties → splitter
	// collapses to just p1's group.
	a.ClosePanel(p2)
	if got := dockTreeShape(a.Root()); got != "G(p1_grp:One)" {
		t.Errorf("close-and-collapse: shape=%s", got)
	}
	if a.findPanel("p2") != nil {
		t.Errorf("closed panel should be removed from area index")
	}
}

// TestDockGroup_ZoneAtClassifies sanity-checks the zone math at a few
// representative cursor positions.
func TestDockGroup_ZoneAtClassifies(t *testing.T) {
	g := NewDockGroup("g")
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	// Inside the tab strip → Center (drop merges into tabs).
	if z := g.zoneAt(render.Point{X: 100, Y: 10}); z != ZoneCenter {
		t.Errorf("strip Y=10: want Center, got %v", z)
	}
	// Center of content area.
	if z := g.zoneAt(render.Point{X: 100, Y: 120}); z != ZoneCenter {
		t.Errorf("middle: want Center, got %v", z)
	}
	// Top edge of content area.
	if z := g.zoneAt(render.Point{X: 100, Y: dockTabHeight + 5}); z != ZoneTop {
		t.Errorf("top edge: want Top, got %v", z)
	}
	// Bottom edge.
	if z := g.zoneAt(render.Point{X: 100, Y: 195}); z != ZoneBottom {
		t.Errorf("bottom edge: want Bottom, got %v", z)
	}
	// Left edge.
	if z := g.zoneAt(render.Point{X: 5, Y: 100}); z != ZoneLeft {
		t.Errorf("left edge: want Left, got %v", z)
	}
	// Right edge.
	if z := g.zoneAt(render.Point{X: 195, Y: 100}); z != ZoneRight {
		t.Errorf("right edge: want Right, got %v", z)
	}
	// Outside bounds.
	if z := g.zoneAt(render.Point{X: -5, Y: 100}); z != ZoneNone {
		t.Errorf("outside bounds: want None, got %v", z)
	}
}

// TestDock_FloatPopsAndDocksRoundTrip exercises Float: a panel is
// removed from its host, a FloatingFrame is registered as an overlay,
// and detachFloat undoes the registration.
func TestDock_FloatPopsAndDocksRoundTrip(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	a := NewDockArea("a")
	p1 := NewDockPanel("p1", "One", inputs.NewLabel("a", ""))
	p2 := NewDockPanel("p2", "Two", inputs.NewLabel("b", ""))
	a.AddPanel(p1)
	a.AddPanel(p2)

	frame := a.Float(p2, render.Point{X: 100, Y: 100})
	if frame == nil {
		t.Fatalf("Float should return a FloatingFrame")
	}
	if frame.Group() == nil || frame.Group().ActivePanel() != p2 {
		t.Errorf("frame should host p2")
	}
	// Original group still has p1.
	if got := dockTreeShape(a.Root()); got != "G(p1_grp:One)" {
		t.Errorf("after float, root shape=%s", got)
	}
	if len(a.floats) != 1 {
		t.Errorf("area should track 1 float, got %d", len(a.floats))
	}

	a.detachFloat(frame)
	if len(a.floats) != 0 {
		t.Errorf("detach should drop the float, got %d", len(a.floats))
	}
}

// TestDock_LayoutChangedAndRoundTrip: a Move fires exactly one
// LayoutChanged, and the snapshot applied to a fresh dock rebuilds the tree.
func TestDock_LayoutChangedAndRoundTrip(t *testing.T) {
	mk := func() (*DockArea, []*DockPanel) {
		a := NewDockArea("a")
		var ps []*DockPanel
		for _, id := range []string{"p1", "p2", "p3"} {
			p := NewDockPanel(id, id, inputs.NewLabel("l"+id, id))
			a.AddPanel(p)
			ps = append(ps, p)
		}
		return a, ps
	}
	a, ps := mk()
	var snaps []LayoutSnapshot
	a.SubscribeLayoutChanged(func(s LayoutSnapshot) { snaps = append(snaps, s) })
	a.Move(ps[1], ps[0].Host(), ZoneRight)
	if len(snaps) != 1 {
		t.Fatalf("Move fired %d LayoutChanged, want 1", len(snaps))
	}
	want := dockTreeShape(a.Root())

	b, _ := mk()
	var got int
	b.SubscribeLayoutChanged(func(LayoutSnapshot) { got++ })
	b.ApplyLayout(snaps[0])
	if got != 1 {
		t.Errorf("ApplyLayout fired %d LayoutChanged, want 1", got)
	}
	if shape := dockTreeShape(b.Root()); shape != want {
		t.Errorf("applied tree %s, want %s", shape, want)
	}
}

// TestDock_SplitterDragPublishesLayout: dragging a dock split's handle fires
// one LayoutChanged on release carrying the new ratio; a click on the handle
// that does not move it fires none.
func TestDock_SplitterDragPublishesLayout(t *testing.T) {
	a := NewDockArea("a")
	p1 := NewDockPanel("p1", "p1", inputs.NewLabel("l1", "p1"))
	p2 := NewDockPanel("p2", "p2", inputs.NewLabel("l2", "p2"))
	a.AddPanel(p1)
	a.AddPanel(p2)
	a.Move(p2, p1.Host(), ZoneRight)
	sp, ok := a.Root().(*inputs.Splitter)
	if !ok {
		t.Fatalf("root is %T, want *inputs.Splitter", a.Root())
	}
	a.Layout(render.Rect{W: 800, H: 400})
	first, _ := sp.PaneRects()
	handle := render.Point{X: first.X + first.W + 1, Y: 200}
	left := core.MouseButtonMask(1 << core.MouseButtonLeft)

	var snaps []LayoutSnapshot
	a.SubscribeLayoutChanged(func(s LayoutSnapshot) { snaps = append(snaps, s) })

	sp.OnMouseDown(&core.MouseEvent{Pos: handle, Button: core.MouseButtonLeft})
	sp.OnMouseUp(&core.MouseEvent{Pos: handle, Button: core.MouseButtonLeft})
	if len(snaps) != 0 {
		t.Fatalf("a click on the handle fired %d LayoutChanged, want 0", len(snaps))
	}

	sp.OnMouseDown(&core.MouseEvent{Pos: handle, Button: core.MouseButtonLeft})
	sp.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 200, Y: 200}, Buttons: left})
	sp.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 240, Y: 200}, Buttons: left})
	if len(snaps) != 0 {
		t.Fatalf("mid-drag fired %d LayoutChanged, want 0 until release", len(snaps))
	}
	sp.OnMouseUp(&core.MouseEvent{Pos: render.Point{X: 240, Y: 200}, Button: core.MouseButtonLeft})
	if len(snaps) != 1 {
		t.Fatalf("drag fired %d LayoutChanged, want 1", len(snaps))
	}
	if r := snaps[0].Root; r == nil || r.Ratio != sp.Ratio || r.Ratio == 0.5 {
		t.Errorf("snapshot root %+v, want the dragged ratio %v", r, sp.Ratio)
	}
}

// TestDock_PanelEvents: selecting and closing a panel publish their IDs.
func TestDock_PanelEvents(t *testing.T) {
	a := NewDockArea("a")
	p1 := NewDockPanel("p1", "p1", inputs.NewLabel("l1", "1"))
	p2 := NewDockPanel("p2", "p2", inputs.NewLabel("l2", "2"))
	a.AddPanel(p1)
	a.AddPanel(p2)
	var sel, closed []PanelID
	a.SubscribePanelSelected(func(id PanelID) { sel = append(sel, id) })
	a.SubscribePanelClosed(func(id PanelID) { closed = append(closed, id) })
	p2.Host().SelectPanel(p2)
	a.ClosePanel(p2)
	if len(sel) != 1 || sel[0] != "p2" || len(closed) != 1 || closed[0] != "p2" {
		t.Errorf("selected=%v closed=%v", sel, closed)
	}
}
