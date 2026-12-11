package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
)

func dragHoverTabView(t *testing.T, closable bool) (*TabView, render.Rect) {
	t.Helper()
	tv := NewTabView("tv-hover")
	tv.Closable = closable
	tv.AddTab("One", newTabPage("page-one"))
	tv.AddTab("Two", newTabPage("page-two"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	if tv.Active() != 0 {
		t.Fatalf("setup: active tab = %d, want 0", tv.Active())
	}
	btn := tv.HeaderButton(1)
	if btn == nil {
		t.Fatal("setup: tab 1 has no header button")
	}
	return tv, btn.Bounds()
}

func headerCenter(r render.Rect) render.Point {
	return render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
}

func TestTabView_DragHoverSwitchesTabAfterDwell(t *testing.T) {
	tv, bounds := dragHoverTabView(t, false)
	at := headerCenter(bounds)
	t0 := time.Now()
	tv.OnDragHover(at, "x-test", t0)
	if tv.Active() != 0 {
		t.Fatalf("switched before any dwell (active=%d)", tv.Active())
	}
	for i := 1; i <= 4; i++ {
		tv.OnDragHover(at, "x-test", t0.Add(time.Duration(i*100)*time.Millisecond))
	}
	if tv.Active() != 1 {
		t.Fatalf("active tab = %d after 400ms dwell, want 1", tv.Active())
	}
}

func TestTabView_DragHoverBriefHoldDoesNotSwitch(t *testing.T) {
	tv, bounds := dragHoverTabView(t, false)
	t0 := time.Now()
	tv.OnDragHover(headerCenter(bounds), "x-test", t0)
	tv.OnDragHover(headerCenter(bounds), "x-test", t0.Add(100*time.Millisecond))
	if tv.Active() != 0 {
		t.Fatalf("active tab = %d after 100ms, want 0", tv.Active())
	}
	// Leaving the strip for the content area disarms the dwell.
	tv.OnDragHover(render.Point{X: 300, Y: 300}, "x-test", t0.Add(150*time.Millisecond))
	tv.OnDragHover(headerCenter(bounds), "x-test", t0.Add(600*time.Millisecond))
	if tv.Active() != 0 {
		t.Fatalf("active tab = %d after re-hover without fresh dwell, want 0", tv.Active())
	}
}

func TestTabView_DragHoverActiveTabNeverArms(t *testing.T) {
	tv, _ := dragHoverTabView(t, false)
	btn0 := tv.HeaderButton(0)
	t0 := time.Now()
	for i := 0; i < 10; i++ {
		tv.OnDragHover(headerCenter(btn0.Bounds()), "x-test", t0.Add(time.Duration(i*100)*time.Millisecond))
	}
	if tv.Active() != 0 {
		t.Fatalf("active tab = %d after dwelling on itself, want 0", tv.Active())
	}
}

func TestTabView_DragHoverGapRestartsDwell(t *testing.T) {
	tv, bounds := dragHoverTabView(t, false)
	at := headerCenter(bounds)
	t0 := time.Now()
	tv.OnDragHover(at, "x-test", t0)
	// A silence wider than the gap restarts the clock instead of
	// switching on the stale start.
	tv.OnDragHover(at, "x-test", t0.Add(500*time.Millisecond))
	if tv.Active() != 0 {
		t.Fatalf("active tab = %d after gapped hover, want 0", tv.Active())
	}
	for i := 1; i <= 4; i++ {
		tv.OnDragHover(at, "x-test", t0.Add(500*time.Millisecond+time.Duration(i*100)*time.Millisecond))
	}
	if tv.Active() != 1 {
		t.Fatalf("active tab = %d after fresh dwell, want 1", tv.Active())
	}
}

func TestTabView_DragHoverSkipsActionTabs(t *testing.T) {
	tv, _ := dragHoverTabView(t, false)
	idx := tv.AddActionTab("Settings", func() {})
	tv.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	btn := tv.HeaderButton(idx)
	if btn == nil {
		t.Fatal("setup: action tab has no header button")
	}
	t0 := time.Now()
	for i := 0; i <= 6; i++ {
		tv.OnDragHover(headerCenter(btn.Bounds()), "x-test", t0.Add(time.Duration(i*100)*time.Millisecond))
	}
	if tv.Active() != 0 {
		t.Fatalf("active tab = %d after dwelling on action tab, want 0", tv.Active())
	}
}

// dwellHover pumps hovers 100ms apart over at, returning the clock after
// the last pump. Five pumps span 400ms — exactly the switch dwell — so
// callers asserting a switch pump at least that many; callers asserting
// no switch pump fewer.
func dwellHover(tv *TabView, at render.Point, mime string, t0 time.Time, pumps int) time.Time {
	now := t0
	for i := 0; i < pumps; i++ {
		tv.OnDragHover(at, mime, now)
		now = now.Add(100 * time.Millisecond)
	}
	// The final pump armed the last instant without evaluating it against
	// a successor, so re-report the final instant once: the last 100ms
	// still counts as hovering.
	tv.OnDragHover(at, mime, now)
	return now
}

func TestTabView_DragHoverVerticalRailSwitches(t *testing.T) {
	tv := NewTabView("tv-hover-vertical")
	tv.Vertical = true // SidebarTabs shape: set before the first AddTab.
	tv.AddTab("Home", newTabPage("v-home"))
	tv.AddTab("Search", newTabPage("v-search"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	if tv.Active() != 0 {
		t.Fatalf("setup: active tab = %d, want 0", tv.Active())
	}
	btn := tv.HeaderButton(1)
	if btn == nil {
		t.Fatal("setup: tab 1 has no header button")
	}
	dwellHover(tv, headerCenter(btn.Bounds()), "x-test", time.Now(), 5)
	if tv.Active() != 1 {
		t.Fatalf("active tab = %d after dwelling on rail entry, want 1", tv.Active())
	}
}

func TestTabView_DragHoverNestedSwitchesInnerOnly(t *testing.T) {
	inner := NewTabView("tv-hover-inner")
	inner.AddTab("A", newTabPage("inner-a"))
	inner.AddTab("B", newTabPage("inner-b"))
	outer := NewTabView("tv-hover-outer")
	outer.AddTab("First", inner)
	outer.AddTab("Second", newTabPage("outer-second"))
	outer.Layout(render.Rect{X: 0, Y: 0, W: 800, H: 600})
	ibtn := inner.HeaderButton(1)
	if ibtn == nil {
		t.Fatal("setup: inner tab 1 has no header button")
	}
	at := headerCenter(ibtn.Bounds())
	// The cursor sits on the inner header, which is content — not a
	// header — for the outer strip, so only the inner dwell may arm.
	outer.OnDragHover(at, "x-test", time.Now())
	now := time.Now()
	for i := 0; i <= 5; i++ {
		when := now.Add(time.Duration(i*100) * time.Millisecond)
		inner.OnDragHover(at, "x-test", when)
		outer.OnDragHover(at, "x-test", when)
	}
	if inner.Active() != 1 {
		t.Fatalf("inner active tab = %d, want 1", inner.Active())
	}
	if outer.Active() != 0 {
		t.Fatalf("outer active tab = %d, want 0 (must not follow the inner hover)", outer.Active())
	}
}

func TestTabView_DragHoverSweepOnlyDwellerWins(t *testing.T) {
	tv := NewTabView("tv-hover-sweep")
	tv.AddTab("A", newTabPage("sweep-a"))
	tv.AddTab("B", newTabPage("sweep-b"))
	tv.AddTab("C", newTabPage("sweep-c"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	var changed []int
	unsub := tv.SubscribeTabChanged(func(idx int) { changed = append(changed, idx) })
	defer unsub()
	t0 := time.Now()
	// Sweep across B without dwelling: two pumps, 100ms apart.
	now := t0
	for i := 0; i < 2; i++ {
		tv.OnDragHover(headerCenter(tv.HeaderButton(1).Bounds()), "x-test", now)
		now = now.Add(100 * time.Millisecond)
	}
	// Then dwell on C.
	dwellHover(tv, headerCenter(tv.HeaderButton(2).Bounds()), "x-test", now, 5)
	if tv.Active() != 2 {
		t.Fatalf("active tab = %d, want 2 (the dwelled tab)", tv.Active())
	}
	if len(changed) != 1 || changed[0] != 2 {
		t.Fatalf("tabChanged events = %v, want exactly [2] (the sweep must not flicker)", changed)
	}
}

func TestTabView_DragHoverIgnoresPayloadType(t *testing.T) {
	tv, bounds := dragHoverTabView(t, false)
	at := headerCenter(bounds)
	dwellHover(tv, at, "application/x-first", time.Now(), 5)
	if tv.Active() != 1 {
		t.Fatalf("active tab = %d after first-mime dwell, want 1", tv.Active())
	}
	dwellHover(tv, headerCenter(tv.HeaderButton(0).Bounds()), "application/x-second", time.Now(), 5)
	if tv.Active() != 0 {
		t.Fatalf("active tab = %d after second-mime dwell, want 0 (hover is payload-agnostic)", tv.Active())
	}
}

func TestTabView_DragHoverZeroTimeIsSafe(t *testing.T) {
	tv, bounds := dragHoverTabView(t, false)
	at := headerCenter(bounds)
	for i := 0; i < 3; i++ {
		tv.OnDragHover(at, "x-test", time.Time{})
	}
	if tv.Active() != 0 {
		t.Fatalf("active tab = %d after zero-time hovers, want 0", tv.Active())
	}
}

func TestTabView_DragHoverCloseButtonCountsAsHeader(t *testing.T) {
	tv, _ := dragHoverTabView(t, true)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	if len(tv.closeButtons) < 2 || tv.closeButtons[1] == nil {
		t.Fatal("setup: tab 1 has no close button")
	}
	cb := tv.closeButtons[1].Bounds()
	at := render.Point{X: cb.X + cb.W/2, Y: cb.Y + cb.H/2}
	t0 := time.Now()
	for i := 0; i <= 5; i++ {
		tv.OnDragHover(at, "x-test", t0.Add(time.Duration(i*100)*time.Millisecond))
	}
	if tv.Active() != 1 {
		t.Fatalf("active tab = %d after dwelling on close button, want 1", tv.Active())
	}
}

// hoverFakeTarget is a DropTarget stand-in proving the TabView observes
// hovers without stealing the drop: the controller must keep resolving
// to this outer target while the nested TabView switches tabs.
type hoverFakeTarget struct {
	*core.BaseWidget
	mimes []string
}

func (f *hoverFakeTarget) AcceptedTypes() []string       { return f.mimes }
func (f *hoverFakeTarget) OnDragEnter(_ *core.DragEvent) {}
func (f *hoverFakeTarget) OnDragOver(ev *core.DragEvent) { ev.Accept = true }
func (f *hoverFakeTarget) OnDragLeave(_ *core.DragEvent) {}
func (f *hoverFakeTarget) OnDrop(_ *core.DropEvent) bool { return true }

type hoverFakeSource struct {
	*core.BaseWidget
	payload *dnd.Payload
}

func (s *hoverFakeSource) StartDrag(_ render.Point) *dnd.Payload { return s.payload }

func TestTabView_DragHoverViaControllerKeepsOuterTarget(t *testing.T) {
	const mime = "x-tab-hover"
	root := core.NewBaseWidget("hover-root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 1000, H: 1000})

	outerBase := core.NewBaseWidget("hover-outer")
	outerBase.SetBounds(render.Rect{X: 0, Y: 0, W: 1000, H: 1000})
	outer := &hoverFakeTarget{BaseWidget: outerBase, mimes: []string{mime}}

	tv := NewTabView("hover-tv")
	tv.AddTab("One", newTabPage("hover-one"))
	tv.AddTab("Two", newTabPage("hover-two"))

	srcBase := core.NewBaseWidget("hover-src")
	srcBase.SetBounds(render.Rect{X: 0, Y: 500, W: 50, H: 50})
	src := &hoverFakeSource{BaseWidget: srcBase, payload: &dnd.Payload{Type: mime}}

	root.AddChild(outer)
	outer.SetParent(root)
	outer.AddChild(tv)
	tv.SetParent(outer)
	root.AddChild(src)
	src.SetParent(root)
	tv.Layout(render.Rect{X: 100, Y: 100, W: 600, H: 400})

	btn := tv.HeaderButton(1)
	if btn == nil {
		t.Fatal("setup: tab 1 has no header button")
	}
	at := headerCenter(btn.Bounds())

	ctrl := dnd.NewController()
	t0 := time.Now()
	ctrl.OnMouseDown(src, render.Point{X: 10, Y: 510})
	ctrl.OnMouseMove(root, render.Point{X: 30, Y: 510}, t0)
	if !ctrl.Active() {
		t.Fatal("setup: drag did not activate past threshold")
	}
	for i := 0; i <= 5; i++ {
		ctrl.OnMouseMove(root, at, t0.Add(time.Duration(i*100)*time.Millisecond))
	}
	if tv.Active() != 1 {
		t.Fatalf("active tab = %d after controller-driven dwell, want 1", tv.Active())
	}
	if got := ctrl.CurrentTarget(); got != core.Widget(outer) {
		t.Fatalf("drop target changed to %v, want the outer target", got)
	}
}
