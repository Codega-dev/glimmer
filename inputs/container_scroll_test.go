package inputs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// scrollBody is a minimal Widget that reports a fixed natural height from
// Measure and remembers the rect it was Layout()-ed into — a stand-in for a
// ListView/TreeView inside a scrolling Container.
type scrollBody struct {
	*core.BaseWidget
	naturalH int
}

func newScrollBody(id string, naturalH int) *scrollBody {
	return &scrollBody{BaseWidget: core.NewBaseWidget(id), naturalH: naturalH}
}

func (s *scrollBody) Measure(c render.Constraints) render.Size {
	w := c.MaxW
	if w <= 0 {
		w = 100
	}
	return render.Size{W: w, H: s.naturalH}
}

func (s *scrollBody) Layout(r render.Rect) { s.SetBounds(r) }

// fixedBox reports a fixed natural size regardless of constraints and records
// the rect it was laid into — used to prove the scroll viewport stretches its
// content across the cross axis rather than honouring the child's natural width.
type fixedBox struct {
	*core.BaseWidget
	w, h int
}

func newFixedBox(id string, w, h int) *fixedBox {
	return &fixedBox{BaseWidget: core.NewBaseWidget(id), w: w, h: h}
}

func (f *fixedBox) Measure(render.Constraints) render.Size { return render.Size{W: f.w, H: f.h} }
func (f *fixedBox) Layout(r render.Rect)                   { f.SetBounds(r) }

// scrollTheme installs a minimal theme; the tests assert against the scrollbar
// geometry it yields at the default 4dp grid — a 12dp gutter
// (ScrollbarGutter(Space(ScrollbarUnits))) and a 32px wheel step
// (Space(ScrollStepUnits)) — and restore the previous theme.
func scrollTheme(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func newVScroll(id string, naturalH int, r render.Rect) (*Container, *scrollBody) {
	c := NewContainer(id)
	c.variant = theme.ContainerPlain // chrome-free: isolate scroll geometry from the variant's padding
	c.OverflowY = OverflowAuto
	body := newScrollBody("body", naturalH)
	c.AddChild(body)
	c.Layout(r)
	return c, body
}

// TestContainerScroll_WheelShiftsContent: a wheel notch updates OffsetY and the
// content's laid-out position shifts so scrolling is visible.
func TestContainerScroll_WheelShiftsContent(t *testing.T) {
	scrollTheme(t)
	c, body := newVScroll("c", 200, render.Rect{X: 0, Y: 0, W: 100, H: 50})

	if body.Bounds().Y != 0 {
		t.Fatalf("initial body Y: got %d, want 0", body.Bounds().Y)
	}
	c.OnWheel(&core.WheelEvent{DY: -1}) // wheel down → OffsetY += step(32)
	if c.scroll.OffsetY != 32 {
		t.Fatalf("OffsetY after wheel: got %d, want 32", c.scroll.OffsetY)
	}
	if body.Bounds().Y != -32 {
		t.Fatalf("body Y after wheel: got %d, want -32", body.Bounds().Y)
	}
}

// TestContainerScroll_ThumbDrag: pressing and dragging the vertical thumb scrolls.
func TestContainerScroll_ThumbDrag(t *testing.T) {
	scrollTheme(t)
	c, body := newVScroll("c", 200, render.Rect{X: 0, Y: 0, W: 100, H: 50})

	thumbX := c.scroll.viewport.Right() + theme.Active().Tokens.Space(theme.GapUnitTight) + 4 // middle of the bar
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: thumbX, Y: 4}})
	if !c.scroll.Dragging() {
		t.Fatalf("press on the thumb should start a drag")
	}
	c.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: thumbX, Y: 38},
		Buttons: 1 << core.MouseButtonLeft,
	})
	if c.scroll.OffsetY != 150 {
		t.Fatalf("thumb drag to bottom: OffsetY = %d, want 150 (content 200 − viewport 50)", c.scroll.OffsetY)
	}
	if body.Bounds().Y != -150 {
		t.Fatalf("content should shift up with the thumb: body Y = %d, want -150", body.Bounds().Y)
	}
	c.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: thumbX, Y: 38}})
	if c.scroll.Dragging() {
		t.Fatalf("release should end the drag")
	}
}

// TestContainerScroll_DragEndViaMoveReleasesCapture: a drag that ends via a move
// reporting the button up must release mouse capture, or the UI freezes.
func TestContainerScroll_DragEndViaMoveReleasesCapture(t *testing.T) {
	scrollTheme(t)
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	c, _ := newVScroll("c", 400, render.Rect{X: 0, Y: 0, W: 100, H: 50})
	thumbX := c.scroll.viewport.Right() + theme.Active().Tokens.Space(theme.GapUnitTight) + 4
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: thumbX, Y: 4}})
	if dispatch.ActiveDispatcher().Captured() != core.Widget(c) {
		t.Fatalf("pressing the thumb should capture the mouse")
	}
	c.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: thumbX, Y: 20}, Buttons: 0})
	if c.scroll.Dragging() {
		t.Error("drag should end when a move reports the button released")
	}
	if got := dispatch.ActiveDispatcher().Captured(); got != nil {
		t.Errorf("capture must be released when the drag ends via a move, got %v", got)
	}
}

// TestContainerScroll_RelayoutsWhenContentGrows: when content grows between
// frames (a tree expands), a relayout picks up the new extent.
func TestContainerScroll_RelayoutsWhenContentGrows(t *testing.T) {
	scrollTheme(t)
	c, body := newVScroll("c", 80, render.Rect{X: 0, Y: 0, W: 100, H: 100})

	if body.Bounds().H != 80 {
		t.Fatalf("initial body H: got %d, want 80", body.Bounds().H)
	}
	body.naturalH = 400 // expansion
	c.Layout(c.Bounds())
	if body.Bounds().H != 400 {
		t.Fatalf("body H after grow: got %d, want 400", body.Bounds().H)
	}
	if !c.scroll.showY {
		t.Fatalf("vertical scrollbar should show after content grows past the viewport")
	}
}

// TestContainerScroll_ContentFillsCrossAxis: a vertically-scrolling viewport
// stretches its content to the viewport width (minus gutter) rather than
// collapsing to the child's natural width — the role ScrollArea filled.
func TestContainerScroll_ContentFillsCrossAxis(t *testing.T) {
	scrollTheme(t)
	c := NewContainer("c")
	c.variant = theme.ContainerPlain // chrome-free: isolate scroll geometry from padding
	c.OverflowY = OverflowAuto
	box := newFixedBox("box", 50, 400) // narrow + tall
	c.AddChild(box)
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 100})

	// Viewport width = 100 − 12dp gutter = 88; the box must fill it, not stay at 50.
	if box.Bounds().W != 88 {
		t.Fatalf("scroll content width: got %d, want 88 (viewport fill, not natural 50)", box.Bounds().W)
	}
	if box.Bounds().H != 400 {
		t.Fatalf("scroll content height should stay natural: got %d, want 400", box.Bounds().H)
	}
}

// TestContainerScroll_VisibleByDefault: a plain Container does not absorb or
// scroll — children may exceed bounds and no scrollbar appears.
func TestContainerScroll_VisibleByDefault(t *testing.T) {
	scrollTheme(t)
	c := NewContainer("c")
	body := newScrollBody("body", 200)
	c.AddChild(body)
	c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 50})
	if c.scroll.showX || c.scroll.showY {
		t.Fatalf("OverflowVisible container must not show scrollbars")
	}
}

// fillLeaf is as tall as it may be, and nothing when it is offered no height.
type fillLeaf struct{ *core.BaseWidget }

func newFillLeaf(id string) *fillLeaf {
	f := &fillLeaf{BaseWidget: core.NewBaseWidget(id)}
	f.SetSelf(f)
	return f
}

func (f *fillLeaf) Measure(c render.Constraints) render.Size {
	return f.ClampToHints(render.Size{W: 50, H: c.MaxH}, c)
}

// A child that takes whatever height it is offered fills the viewport of a scrolled
// container, whether or not that container stretches and however many containers are
// between the two.
func TestContainer_ScrolledContentThatFillsShows(t *testing.T) {
	for stretch, want := range []int{300, 280} {
		for depth := range 3 {
			fill := newFillLeaf("fill")
			var content core.Widget = fill
			for i := range depth {
				content = plainStack(fmt.Sprintf("level%d", i), layout.NewVerticalLayout(0), content)
			}
			scroll := plainStack("scroll", layout.NewVerticalLayout(0), content)
			scroll.OverflowY = OverflowAuto
			scroll.SetStretch(1, stretch)
			root := plainStack("root", layout.NewVerticalLayout(0), scroll, newCountedLeaf("foot", 10, 20))
			layoutRoot(root, 200, 300)
			if got := fill.Bounds().H; got != want {
				t.Errorf("stretch %d, %d containers between: the filling child is %d tall, want %d", stretch, depth, got, want)
			}
		}
	}
}
