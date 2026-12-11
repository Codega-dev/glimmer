package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// Overflow needs no opt-in: any vertical rail whose rows exceed the grant
// pans on wheel with top/bottom chevrons. A 12-step rail in a 250px grant
// must report overflow, shift on wheel, and offer chevron slots — all on the
// default Standard variant.
func TestTabView_VerticalScrollablePansOnWheel(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	for i := 0; i < 12; i++ {
		tv.AddTab("Step", core.NewBaseWidget("c"))
	}
	// Small grant: natural rail (~12 rows) exceeds 250px.
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 250})
	if tv.stripMaxScrollY <= 0 {
		t.Fatalf("overflowing vertical rail should report overflow (maxScrollY=%d)", tv.stripMaxScrollY)
	}
	if !tv.StripOverflows() {
		t.Fatal("StripOverflows must report true on an overflowing rail")
	}
	if _, _, ok := tv.scrollArrowSlots(); !ok {
		t.Fatal("scrollArrowSlots must be ok on an overflowing vertical rail")
	}
	baseY := tv.HeaderButton(0).Bounds().Y
	if tv.OnWheel == nil {
		t.Fatal("OnWheel must be set")
	}
	tv.OnWheel(&core.WheelEvent{Pos: render.Point{X: 10, Y: 10}, DY: -3})
	if tv.scrollY <= 0 {
		t.Fatalf("wheel should advance scrollY, got %d", tv.scrollY)
	}
	if got := tv.HeaderButton(0).Bounds().Y; got >= baseY {
		t.Fatalf("scrollY should shift first tab up; baseY=%d got=%d", baseY, got)
	}
}

// Chevron clicks pan the vertical rail and clamp to the legal range.
func TestTabView_VerticalScrollableArrowClick(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	for _, label := range []string{"AAAA", "BBBB", "CCCC", "DDDD", "EEEE", "FFFF", "GGGG", "HHHH"} {
		tv.AddTab(label, core.NewBaseWidget(label))
	}
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})
	// At rest the top edge paints no arrow — the first row owns the rail top
	// edge-to-edge — so a click there falls through instead of scrolling.
	top, _, ok := tv.scrollArrowSlots()
	if !ok {
		t.Fatal("scrollArrowSlots must be ok on an overflowing vertical rail")
	}
	clickAt(tv, top.X+top.W/2, top.Y+top.H/2)
	if tv.scrollY != 0 {
		t.Fatalf("clicking the inactive top edge must not scroll, got scrollY=%d", tv.scrollY)
	}
	_, bottom, _ := tv.scrollArrowSlots()
	clickAt(tv, bottom.X+bottom.W/2, bottom.Y+bottom.H/2)
	if tv.scrollY <= 0 {
		t.Fatalf("clicking the bottom chevron must advance scrollY, got %d", tv.scrollY)
	}
	top, _, _ = tv.scrollArrowSlots()
	clickAt(tv, top.X+top.W/2, top.Y+top.H/2)
	if tv.scrollY != 0 {
		t.Fatalf("clicking the top chevron must return scrollY to 0, got %d", tv.scrollY)
	}
}

// The step rail overflows with no configuration either: it pans on scrollY
// with chevrons like the button rail, and its bounds stay the visible
// viewport so hit-testing never reaches a scrolled-out step.
func TestTabView_VerticalScrollableKeepsStepperVisuals(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.SetStepper(true)
	for i := 0; i < 12; i++ {
		tv.AddTab("Step", core.NewBaseWidget("c"))
	}
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 250})
	if tv.stripMaxScrollY <= 0 {
		t.Fatalf("stepper rail should report overflow with no opt-in (maxScrollY=%d)", tv.stripMaxScrollY)
	}
	if sb, vb := tv.Steps().Bounds(), tv.Bounds(); sb.Y < vb.Y || sb.Bottom() > vb.Bottom() {
		t.Fatalf("step rail bounds %+v should stay inside the viewport %+v", sb, vb)
	}
	tv.scrollY = tv.stripMaxScrollY
	tv.Layout(tv.Bounds())
	if n := tv.Steps().node(0).Bounds(); n.Y >= tv.Bounds().Y {
		t.Fatalf("scrolling to the end should pan the first step above the viewport, got y=%d", n.Y)
	}
	if _, _, ok := tv.scrollArrowSlots(); !ok {
		t.Fatal("overflowing stepper rail must offer chevron slots")
	}
}

// A fitting rail behaves like main_rail: no arrows, no offset, content
// hugged — overflow affordances appear only when needed.
func TestTabView_VerticalScrollableFitsNoArrows(t *testing.T) {
	tv := NewTabView("tv")
	tv.Vertical = true
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	if tv.stripMaxScrollY != 0 {
		t.Errorf("fitting rail maxScrollY = %d, want 0", tv.stripMaxScrollY)
	}
	if tv.StripOverflows() {
		t.Error("StripOverflows must report false on a fitting rail")
	}
	if _, _, ok := tv.scrollArrowSlots(); ok {
		t.Error("fitting rail must not offer chevron slots")
	}
}
