package dispatch

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestOnContextMenu_FiresOnRightClick verifies that the dispatcher
// synthesizes OnContextMenu when a right-button down/up lands on the same
// target. Left-click is also tested to confirm OnContextMenu only fires for
// the right button.
func TestOnContextMenu_FiresOnRightClick(t *testing.T) {
	target := core.NewBaseWidget("t")
	target.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	root.SetChildren([]core.Widget{target})
	target.SetParent(root)

	contextCalls := 0
	clickCalls := 0
	target.OnContextMenu = func(_ *core.MouseEvent) { contextCalls++ }
	target.OnClick = func(_ *core.MouseEvent) { clickCalls++ }

	d := NewDispatcher()
	d.handleMouseDown(root, core.MouseButtonRight, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())
	d.handleMouseUp(root, core.MouseButtonRight, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())

	if contextCalls != 1 {
		t.Fatalf("expected OnContextMenu once on right-click, got %d", contextCalls)
	}
	if clickCalls != 1 {
		t.Fatalf("expected OnClick to also fire once on right-click, got %d", clickCalls)
	}
}

func TestOnContextMenu_DoesNotFireOnLeftClick(t *testing.T) {
	target := core.NewBaseWidget("t")
	target.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	root.SetChildren([]core.Widget{target})
	target.SetParent(root)

	contextCalls := 0
	target.OnContextMenu = func(_ *core.MouseEvent) { contextCalls++ }

	d := NewDispatcher()
	d.handleMouseDown(root, core.MouseButtonLeft, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())
	d.handleMouseUp(root, core.MouseButtonLeft, render.ScreenPoint{X: 10, Y: 10}, 0, time.Now())

	if contextCalls != 0 {
		t.Fatalf("OnContextMenu should not fire on left-click, got %d", contextCalls)
	}
}

func TestOnContextMenu_BubblesUntilHandled(t *testing.T) {
	parent := core.NewBaseWidget("parent")
	parent.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	child := core.NewBaseWidget("child")
	child.SetBounds(render.Rect{X: 10, Y: 10, W: 50, H: 50})
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 100})
	root.SetChildren([]core.Widget{parent})
	parent.SetParent(root)
	parent.SetChildren([]core.Widget{child})
	child.SetParent(parent)

	parentCalls := 0
	childCalls := 0
	parent.OnContextMenu = func(_ *core.MouseEvent) { parentCalls++ }
	child.OnContextMenu = func(ev *core.MouseEvent) { childCalls++; ev.Handled = true }

	d := NewDispatcher()
	d.handleMouseDown(root, core.MouseButtonRight, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())
	d.handleMouseUp(root, core.MouseButtonRight, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())

	if childCalls != 1 {
		t.Fatalf("expected child OnContextMenu once, got %d", childCalls)
	}
	if parentCalls != 0 {
		t.Fatalf("parent should not see OnContextMenu when child handles it, got %d", parentCalls)
	}
}
