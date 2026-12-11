package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// spaceTransformer is a test CursorTransformer that maps screen points
// into a local space by subtracting a fixed origin — the same shape as a
// graph node frame bridging screen coordinates into node-local ones.
type spaceTransformer struct {
	*core.BaseWidget
	originX, originY int
}

func (s *spaceTransformer) TransformCursor(p render.ScreenPoint) render.Point {
	return render.Point{X: p.X - s.originX, Y: p.Y - s.originY}
}

func (s *spaceTransformer) LocalToScreen(p render.Point) render.ScreenPoint {
	return render.ScreenPoint{X: p.X + s.originX, Y: p.Y + s.originY}
}

// TestWidgetToScreenRect_InvertsTransformerChain is the regression guard
// for the bug where a ComboBox dropdown nested inside a graph node painted
// at its node-local rect on the screen image (visually offset) and clicks
// at the visible position mapped back to a different node-local point
// that fell outside the dropdown — so option clicks silently dismissed
// the menu.
func TestWidgetToScreenRect_InvertsTransformerChain(t *testing.T) {
	root := core.NewBaseWidget("root")
	tr := &spaceTransformer{BaseWidget: core.NewBaseWidget("tr"), originX: 100, originY: 100}
	child := core.NewBaseWidget("child")
	tr.SetParent(root)
	child.SetParent(tr)

	localRect := render.Rect{X: 20, Y: 30, W: 80, H: 40}
	want := render.ScreenRect{X: 120, Y: 130, W: 80, H: 40}
	if got := WidgetToScreenRect(child, localRect); got != want {
		t.Errorf("WidgetToScreenRect(child) = %+v, want %+v", got, want)
	}
	// No transformer ancestors: identity (the value matches localRect
	// pixel-for-pixel, but is tagged ScreenRect because we're now in
	// screen-space at the top of the tree).
	if got := WidgetToScreenRect(root, localRect); got.Rect() != localRect {
		t.Errorf("WidgetToScreenRect(root) = %+v, want %+v (unchanged)", got, localRect)
	}
}

// TestCursorInWidgetSpace_TransformsBelowATransformer is the regression
// guard for the bug where a widget inside a graph node received a
// screen-space ev.Pos that did not match its node-local Bounds — so
// positional hit-tests (e.g. a Tree's "+ Add row") silently failed.
func TestCursorInWidgetSpace_TransformsBelowATransformer(t *testing.T) {
	root := core.NewBaseWidget("root")
	tr := &spaceTransformer{BaseWidget: core.NewBaseWidget("tr"), originX: 100, originY: 100}
	child := core.NewBaseWidget("child")
	tr.SetParent(root)
	child.SetParent(tr)

	screen := render.ScreenPoint{X: 120, Y: 130}

	// child sits below one transformer, so its space is the screen point
	// remapped by that transformer.
	if got := cursorInWidgetSpace(child, screen); got != (render.Point{X: 20, Y: 30}) {
		t.Errorf("child space = %v, want {20,30}", got)
	}
	// The transformer's own handlers run in the space above it (a
	// transformer remaps for its children, not itself) — here, screen.
	if got := cursorInWidgetSpace(tr, screen); got != render.Point(screen) {
		t.Errorf("transformer space = %v, want %v (unchanged)", got, screen)
	}
	// A widget with no transformer ancestor is unaffected.
	if got := cursorInWidgetSpace(root, screen); got != render.Point(screen) {
		t.Errorf("root space = %v, want %v (unchanged)", got, screen)
	}
}
