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

// zoomTransformer is a CursorTransformer that maps screen points into a
// node-local space with a fixed origin and zoom 2 — the same shape a graph node
// frame uses. Lets the resize tests exercise a Resizable widget laid out inside
// a coordinate-remapping subtree.
type zoomTransformer struct {
	*core.BaseWidget
}

func (z *zoomTransformer) TransformCursor(p render.ScreenPoint) render.Point {
	return render.Point{X: (p.X - 100) / 2, Y: (p.Y - 50) / 2}
}

func newTransformedResizable() (*zoomTransformer, *core.BaseWidget) {
	zoom := &zoomTransformer{BaseWidget: core.NewBaseWidget("z")}
	zoom.SetSelf(zoom)
	zoom.SetBounds(render.Rect{X: 100, Y: 50, W: 400, H: 200})
	c := core.NewBaseWidget("c")
	c.Resizable = true
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})
	zoom.AddChild(c)
	return zoom, c
}

func TestRuntimeResize_TransformedParent_HitsPaintedHandle(t *testing.T) {
	zoom, c := newTransformedResizable()
	_ = zoom

	handle := HandleRect(c)
	local := render.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2}
	// TransformCursor maps p to ((p.X-100)/2, (p.Y-50)/2), so its inverse
	// places the local handle at (100+2*x, 50+2*y) on screen.
	painted := render.Point{X: 100 + 2*local.X, Y: 50 + 2*local.Y}

	h, captured, _ := newHandler()
	if !h.TryStart(c, &core.MouseEvent{Pos: painted, Button: core.MouseButtonLeft}) {
		t.Fatalf("expected resize drag to start at the painted handle %+v (local %+v)", painted, local)
	}
	if !h.Active() {
		t.Fatalf("Active should be true mid-drag")
	}
	if *captured != core.Widget(c) {
		t.Fatalf("expected captureMouse called with child, got %v", *captured)
	}
	if got := h.current.startMouse; got != local {
		t.Fatalf("startMouse should hold the local-space press, got %+v want %+v", got, local)
	}
	h.Finish()

	fresh, _, _ := newHandler()
	if fresh.TryStart(c, &core.MouseEvent{Pos: local, Button: core.MouseButtonLeft}) {
		t.Fatalf("press at the untransformed handle position must not start a drag")
	}
	if fresh.Active() {
		t.Fatalf("Active must remain false")
	}
}

func TestRuntimeResize_TransformedParent_DeltaInLocalSpace(t *testing.T) {
	zoom, c := newTransformedResizable()
	_ = zoom
	c.Hints.Preferred.W = 200

	handle := HandleRect(c)
	local := render.Point{X: handle.X + handle.W/2, Y: handle.Y + handle.H/2}
	start := render.Point{X: 100 + 2*local.X, Y: 50 + 2*local.Y}

	h, _, _ := newHandler()
	if !h.TryStart(c, &core.MouseEvent{Pos: start, Button: core.MouseButtonLeft}) {
		t.Fatalf("expected resize drag to start at the painted handle")
	}
	// 40 screen px right is 20 node-local px at zoom 2.
	h.ApplyDelta(render.Point{X: start.X + 40, Y: start.Y})
	if c.Hints.Preferred.W != 220 {
		t.Errorf("Preferred.W should grow by exactly 20 (40 screen px at zoom 2): got %d", c.Hints.Preferred.W)
	}
	if c.Hints.Preferred.H != 100 {
		t.Errorf("Preferred.H should be unchanged, got %d", c.Hints.Preferred.H)
	}
	h.Finish()
}
