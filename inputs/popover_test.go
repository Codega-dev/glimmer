package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// fixedSizeWidget is a minimal content widget with a fixed natural size.
type fixedSizeWidget struct {
	*core.BaseWidget
	w, h int
}

func (f *fixedSizeWidget) Measure(render.Constraints) render.Size {
	return render.Size{W: f.w, H: f.h}
}

func newFixed(id string, w, h int) *fixedSizeWidget {
	return &fixedSizeWidget{BaseWidget: core.NewBaseWidget(id), w: w, h: h}
}

func newAnchor(r render.Rect) core.Widget {
	a := core.NewBaseWidget("anchor")
	a.SetBounds(r)
	return a
}

// TestPopover_AnchorsBelow: the paper sits flush below the trigger, takes the
// anchor width when MatchAnchorWidth, and is sized to content + menu padding;
// the content is laid into the body region.
func TestPopover_AnchorsBelow(t *testing.T) {
	anchor := newAnchor(render.Rect{X: 10, Y: 20, W: 100, H: 40}) // bottom = 60
	content := newFixed("content", 80, 90)
	pop := NewPopover("pop", anchor, content)
	pop.MatchAnchorWidth = true
	pop.Layout(render.Rect{})

	b := pop.Bounds()
	if b.X != 10 || b.Y != 60 {
		t.Errorf("popover at (%d,%d), want (10,60) flush below anchor", b.X, b.Y)
	}
	if b.W != 100 {
		t.Errorf("popover W=%d, want 100 (match anchor width)", b.W)
	}
	if want := 90 + 2*DropdownPaperPadY(); b.H != want {
		t.Errorf("popover H=%d, want %d (content + 2*paddingY)", b.H, want)
	}
	if cb := content.Bounds(); cb.Y != 60+DropdownPaperPadY() {
		t.Errorf("content Y=%d, want %d (inside body region)", cb.Y, 60+DropdownPaperPadY())
	}
}

// TestPopover_FlipsAbove: when there's no room below but room above, the paper
// flips above the trigger.
func TestPopover_FlipsAbove(t *testing.T) {
	anchor := newAnchor(render.Rect{X: 0, Y: 200, W: 100, H: 30}) // bottom = 230
	content := newFixed("content", 80, 100)                       // naturalH = 116
	pop := NewPopover("pop", anchor, content)
	pop.screenH = 240 // belowRoom = 10 < 116, topRoom = 200 → flip above

	pop.Layout(render.Rect{})

	naturalH := 100 + 2*DropdownPaperPadY()
	if b := pop.Bounds(); b.Y != 200-naturalH {
		t.Errorf("flipped popover Y=%d, want %d (above anchor)", b.Y, 200-naturalH)
	}
}

// TestPopover_FixedDoesNotShrink: in Fixed mode (pickers) the paper keeps its
// full natural height even when the room below is tight — it does not shrink
// (which would crop a calendar). It still anchors below when there's any room.
func TestPopover_FixedDoesNotShrink(t *testing.T) {
	anchor := newAnchor(render.Rect{X: 0, Y: 100, W: 100, H: 30}) // bottom = 130
	content := newFixed("content", 300, 400)                      // naturalH = 416
	pop := NewPopover("pop", anchor, content)
	pop.Fixed = true
	pop.screenH = 500 // belowRoom = 370 < 416 but topRoom = 100 < 416 → stays below, fixed
	pop.screenW = 600
	pop.Layout(render.Rect{})

	if want := 400 + 2*DropdownPaperPadY(); pop.Bounds().H != want {
		t.Errorf("Fixed popover H=%d, want %d (no shrink)", pop.Bounds().H, want)
	}
}

// TestPopover_FixedClampsHorizontally: a Fixed popover anchored near the right
// edge is pulled left so it stays on screen.
func TestPopover_FixedClampsHorizontally(t *testing.T) {
	anchor := newAnchor(render.Rect{X: 540, Y: 10, W: 60, H: 20}) // bottom = 30
	content := newFixed("content", 200, 100)
	pop := NewPopover("pop", anchor, content)
	pop.Fixed = true
	pop.screenW = 600
	pop.screenH = 800
	pop.Layout(render.Rect{})

	if b := pop.Bounds(); b.X != 600-200 {
		t.Errorf("Fixed popover X=%d, want %d (clamped to stay on a 600px screen)", b.X, 600-200)
	}
}

// TestPopover_NonFixedShrinksToRoomBelow: a scrollable dropdown/menu (Fixed
// false) too tall for the room below the anchor is capped to that room — the
// content then scrolls instead of running off-screen. This is the long-field-
// picker-menu case.
func TestPopover_NonFixedShrinksToRoomBelow(t *testing.T) {
	anchor := newAnchor(render.Rect{X: 0, Y: 100, W: 100, H: 30}) // bottom = 130
	content := newFixed("content", 300, 400)                      // naturalH = 416
	pop := NewPopover("pop", anchor, content)
	pop.screenW = 600
	// belowRoom = 500-130 = 370 < naturalH, but topRoom (100) < belowRoom, so it
	// stays below and caps to the room below rather than overflowing.
	pop.screenH = 500
	pop.Layout(render.Rect{})

	if want := 500 - 130 - 4; pop.Bounds().H != want {
		t.Errorf("non-Fixed popover H=%d, want %d (capped to room below → scrolls)", pop.Bounds().H, want)
	}
}

// TestPopover_NonFixedClampsHorizontally: a menu opened at a right-side cursor
// (a zero-size anchor near the right edge) is pulled left to stay on screen even
// though it is not Fixed — horizontal clamping now applies to every popover.
func TestPopover_NonFixedClampsHorizontally(t *testing.T) {
	anchor := newAnchor(render.Rect{X: 540, Y: 10, W: 0, H: 0}) // cursor-anchored menu
	content := newFixed("content", 200, 100)
	pop := NewPopover("pop", anchor, content)
	pop.screenW = 600
	pop.screenH = 800
	pop.Layout(render.Rect{})

	if b := pop.Bounds(); b.X != 600-200 {
		t.Errorf("non-Fixed popover X=%d, want %d (clamped onto a 600px screen)", b.X, 600-200)
	}
}

// TestPopoverBelowUnchanged: PopoverBelow (explicit or zero-value Placement)
// paper rects equal the previous computation for the existing popover test
// cases — the PopoverEnd branch must not move the default path by a pixel.
func TestPopoverBelowUnchanged(t *testing.T) {
	// Anchors-below case (mirrors TestPopover_AnchorsBelow).
	anchor := newAnchor(render.Rect{X: 10, Y: 20, W: 100, H: 40}) // bottom = 60
	mk := func(p PopoverPlacement) *Popover {
		pop := NewPopover("pop", anchor, newFixed("content", 80, 90))
		pop.MatchAnchorWidth = true
		pop.Placement = p
		return pop
	}
	below, zero := mk(PopoverBelow), mk(PopoverPlacement(0))
	if below.paperRect() != zero.paperRect() {
		t.Errorf("explicit Below %v != zero Placement %v", below.paperRect(), zero.paperRect())
	}
	below.Layout(render.Rect{})
	if got := below.Bounds(); got != (render.Rect{X: 10, Y: 60, W: 100, H: 90 + 2*DropdownPaperPadY()}) {
		t.Errorf("Below paper=%v, want flush-below 100×content rect", got)
	}

	// Flip-above case (mirrors TestPopover_FlipsAbove).
	anchor2 := newAnchor(render.Rect{X: 0, Y: 200, W: 100, H: 30}) // bottom = 230
	mk2 := func(p PopoverPlacement) *Popover {
		pop := NewPopover("pop", anchor2, newFixed("content", 80, 100)) // naturalH = 100+2*pad
		pop.screenH = 240
		pop.Placement = p
		return pop
	}
	if mk2(PopoverBelow).paperRect() != mk2(PopoverPlacement(0)).paperRect() {
		t.Error("explicit Below != zero Placement for the flip-above case")
	}
	naturalH := 100 + 2*DropdownPaperPadY()
	if got := mk2(PopoverBelow).paperRect(); got != (render.Rect{X: 0, Y: 200 - naturalH, W: 80, H: naturalH}) {
		t.Errorf("Below flip-above paper=%v, want above-anchor rect", got)
	}

	// Horizontal-clamp case (mirrors TestPopover_NonFixedClampsHorizontally).
	anchor3 := newAnchor(render.Rect{X: 540, Y: 10, W: 0, H: 0})
	mk3 := func(p PopoverPlacement) *Popover {
		pop := NewPopover("pop", anchor3, newFixed("content", 200, 100))
		pop.screenW = 600
		pop.screenH = 800
		pop.Placement = p
		return pop
	}
	if mk3(PopoverBelow).paperRect() != mk3(PopoverPlacement(0)).paperRect() {
		t.Error("explicit Below != zero Placement for the clamp case")
	}
	if got := mk3(PopoverBelow).paperRect(); got.X != 600-200 {
		t.Errorf("Below clamped paper X=%d, want %d", got.X, 600-200)
	}
}

// TestPopover_DismissFiresHook: Dismiss (and click-outside) route through
// OnDismiss exactly once.
func TestPopover_DismissFiresHook(t *testing.T) {
	installPopupLayer(t) // install a popup layer so ShowPopup/DismissPopup are live
	anchor := newAnchor(render.Rect{X: 0, Y: 0, W: 50, H: 20})
	pop := NewPopover("pop", anchor, newFixed("content", 50, 20))
	fired := 0
	pop.SetOnDismiss(func() { fired++ })

	pop.Show()
	pop.Dismiss()
	pop.Dismiss() // idempotent — already removed

	if fired != 1 {
		t.Errorf("OnDismiss fired %d times, want exactly 1", fired)
	}
}

// TestPopover_ChildrenIsContent: the content is exposed as the popover's child
// so the dispatcher hit-tests clicks into it.
func TestPopover_ChildrenIsContent(t *testing.T) {
	content := newFixed("content", 10, 10)
	pop := NewPopover("pop", newAnchor(render.Rect{}), content)
	kids := pop.Children()
	if len(kids) != 1 || kids[0] != core.Widget(content) {
		t.Errorf("Children()=%v, want [content] for hit-testing", kids)
	}
}

// installPopupLayer attaches a fresh popup layer to a fresh active dispatcher
// for the test's lifetime, so popup.ShowPopup and popup.HitTest are live.
func installPopupLayer(t *testing.T) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
}

// wrappingWidget is w wide, or as wide as it may be, and taller for it.
type wrappingWidget struct {
	*core.BaseWidget
	w, h int
}

func (f *wrappingWidget) Measure(c render.Constraints) render.Size {
	if c.MaxW > 0 && c.MaxW < f.w {
		return render.Size{W: c.MaxW, H: f.h * f.w / c.MaxW}
	}
	return render.Size{W: f.w, H: f.h}
}

// A popover wider than the screen takes the screen's width when its content can
// be that narrow. It used to keep its natural width, and a phone showed the
// left part of it.
func TestPopover_NarrowsToTheScreen(t *testing.T) {
	anchor := newAnchor(render.Rect{X: 100, Y: 20, W: 40, H: 40})
	pop := NewPopover("pop", anchor, &wrappingWidget{BaseWidget: core.NewBaseWidget("c"), w: 400, h: 100})
	pop.Draw(canvas.NewCPUSurface(200, 600))
	if b := pop.Bounds(); b.X != 0 || b.W != 200 || b.H != 200+2*DropdownPaperPadY() {
		t.Errorf("popover = %+v, want the screen's width of 200 and the content's height at it", b)
	}
	// Content that cannot shrink is left whole.
	pop = NewPopover("pop", anchor, newFixed("fixed", 400, 100))
	pop.Draw(canvas.NewCPUSurface(200, 600))
	if b := pop.Bounds(); b.W != 400 {
		t.Errorf("popover of fixed content is %d wide, want its 400", b.W)
	}
}
