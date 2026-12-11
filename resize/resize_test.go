package resize

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func newHandler() (*ResizeHandler, *core.Widget, *bool) {
	var captured core.Widget
	released := false
	h := NewHandler(
		func(w core.Widget) { captured = w },
		func() { released = true },
	)
	return h, &captured, &released
}

func TestRuntimeResize_HandleHitInsideBounds(t *testing.T) {
	c := core.NewBaseWidget("c")
	c.Resizable = true
	c.Layout(render.Rect{X: 100, Y: 200, W: 300, H: 240})
	r := HandleRect(c)
	if r.X+r.W != 100+300 || r.Y+r.H != 200+240 {
		t.Fatalf("handle should sit at SE corner of bounds: got %+v", r)
	}
	if r.W != render.RuntimeResizeHandleSize || r.H != render.RuntimeResizeHandleSize {
		t.Fatalf("handle size mismatch: got %dx%d", r.W, r.H)
	}
}

func TestRuntimeResize_StartAndApplyMutatesPreferred(t *testing.T) {
	h, captured, released := newHandler()

	c := core.NewBaseWidget("c")
	c.Resizable = true
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	handle := HandleRect(c)
	startPos := render.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2}
	if !h.TryStart(c, &core.MouseEvent{Pos: startPos, Button: core.MouseButtonLeft}) {
		t.Fatalf("expected runtime resize to start on handle hit")
	}
	if *captured != core.Widget(c) {
		t.Fatalf("expected captureMouse called with container, got %v", *captured)
	}
	if !h.Active() {
		t.Fatalf("Active should be true mid-drag")
	}

	h.ApplyDelta(render.Point{X: startPos.X + 50, Y: startPos.Y + 30})
	if c.Hints.Preferred.W != 250 {
		t.Errorf("Preferred.W: want 250, got %d", c.Hints.Preferred.W)
	}
	if c.Hints.Preferred.H != 130 {
		t.Errorf("Preferred.H: want 130, got %d", c.Hints.Preferred.H)
	}

	h.Finish()
	if h.Active() {
		t.Errorf("Active should be false after Finish")
	}
	if !*released {
		t.Errorf("expected releaseMouse called after Finish")
	}
}

func TestRuntimeResize_NoStartWhenNotResizable(t *testing.T) {
	h, _, _ := newHandler()

	c := core.NewBaseWidget("c")
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	pos := render.Point{X: 195, Y: 95}
	if h.TryStart(c, &core.MouseEvent{Pos: pos, Button: core.MouseButtonLeft}) {
		t.Fatalf("non-Resizable widget shouldn't start a resize drag")
	}
	if h.Active() {
		t.Fatalf("Active must remain false")
	}
}

func TestRuntimeResize_WalksUpToResizableAncestor(t *testing.T) {
	h, _, _ := newHandler()

	parent := core.NewBaseWidget("p")
	parent.Resizable = true
	child := core.NewBaseWidget("c")
	parent.AddChild(child)
	parent.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	child.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	handle := HandleRect(parent)
	pos := render.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2}
	if !h.TryStart(child, &core.MouseEvent{Pos: pos, Button: core.MouseButtonLeft}) {
		t.Fatalf("expected drag to start on resizable ancestor when child is hit-tested")
	}
	if got := h.current.target.Base(); got != parent.Base() {
		t.Fatalf("drag target's core.BaseWidget should match parent's, got %p want %p", got, parent.Base())
	}
	h.Finish()
}

func TestRuntimeResize_SeedsFromBoundsWhenPreferredUnset(t *testing.T) {
	h, _, _ := newHandler()

	c := core.NewBaseWidget("c")
	c.Resizable = true
	c.Layout(render.Rect{X: 0, Y: 0, W: 160, H: 80})

	handle := HandleRect(c)
	startPos := render.Point{X: handle.X + 1, Y: handle.Y + 1}
	if !h.TryStart(c, &core.MouseEvent{Pos: startPos, Button: core.MouseButtonLeft}) {
		t.Fatalf("start failed")
	}
	if h.current.startW != 160 {
		t.Errorf("startW should seed from bounds.W (160), got %d", h.current.startW)
	}
	if h.current.startH != 80 {
		t.Errorf("startH should seed from bounds.H (80), got %d", h.current.startH)
	}
	h.Finish()
}

func TestRuntimeResize_HonorsHintsMin(t *testing.T) {
	h, _, _ := newHandler()

	c := core.NewBaseWidget("c")
	c.Resizable = true
	c.SetMinSize(50, 30)
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	handle := HandleRect(c)
	startPos := render.Point{X: handle.X, Y: handle.Y}
	h.TryStart(c, &core.MouseEvent{Pos: startPos, Button: core.MouseButtonLeft})
	h.ApplyDelta(render.Point{X: startPos.X - 500, Y: startPos.Y - 500})
	if c.Hints.Preferred.W < 50 || c.Hints.Preferred.H < 30 {
		t.Errorf("Preferred should clamp at Min: %+v", c.Hints.Preferred)
	}
	h.Finish()
}
