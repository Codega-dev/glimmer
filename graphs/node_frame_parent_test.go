package graphs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestGraphNodeFrame_InnerParentImplementsCursorTransformer is the
// regression guard for the bug where clicks inside a graph node delivered
// screen-space ev.Pos instead of node-local. The dispatcher walks the
// receiving widget's Parent() chain looking for CursorTransformers; if
// the inner widget's Parent() returns the bare *BaseWidget (because the
// frame doesn't override AddChild) the frame's TransformCursor is never
// found, the cursor is left in screen space, and positional hit-tests
// (e.g. a Tree's "+ Add row") silently fail.
func TestGraphNodeFrame_InnerParentImplementsCursorTransformer(t *testing.T) {
	g := NewGraph("g")
	inner := core.NewBaseWidget("inner")
	if err := g.AddNode(&GraphNode{NodeID: "n", W: 80, H: 40, Widget: inner}); err != nil {
		t.Fatalf("AddNode: %v", err)
	}
	parent := inner.Parent()
	if parent == nil {
		t.Fatal("inner widget has no parent after AddNode")
	}
	type cursorTransformer interface {
		TransformCursor(render.ScreenPoint) render.Point
	}
	if _, ok := parent.(cursorTransformer); !ok {
		t.Errorf("inner.Parent() = %T; want a CursorTransformer (the graph node frame) so the dispatcher's per-widget Pos transform finds it", parent)
	}
	// LocalToScreen is the inverse — overlay widgets nested in the node
	// (a ComboBox dropdown, a Tooltip) walk up the parent chain calling
	// it to map their node-local rect back to screen pixels for painting.
	// Without this, popups draw at the local-space rect on the screen
	// image and end up visually offset by the node's screen origin.
	type screenSpaceTransformer interface {
		LocalToScreen(render.Point) render.ScreenPoint
	}
	st, ok := parent.(screenSpaceTransformer)
	if !ok {
		t.Fatalf("inner.Parent() = %T; want a ScreenSpaceTransformer too so popup overlays inside the node paint at the right screen coords", parent)
	}
	// LocalToScreen(TransformCursor(screen)) must round-trip back to the
	// screen point. The types now make that round-trip auditable: the
	// inner call returns a Point (in local space), the outer call lifts
	// it back to a ScreenPoint.
	probe := render.ScreenPoint{X: 17, Y: 23}
	ct := parent.(cursorTransformer)
	if got := st.LocalToScreen(ct.TransformCursor(probe)); got != probe {
		t.Errorf("LocalToScreen(TransformCursor(%v)) = %v, want %v (transforms must be inverses)", probe, got, probe)
	}
}
