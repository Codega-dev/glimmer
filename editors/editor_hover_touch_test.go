package editors

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestEditorHoverTextOnLongPress pins the touch fallback for hover text: with
// hover unavailable, a long-press at a word opens the hover popup with the
// HoverProvider's text, a hover leave keeps it, and the next press dismisses it.
func TestEditorHoverTextOnLongPress(t *testing.T) {
	prevHover := core.HoverReporter
	core.HoverReporter = func() bool { return false }
	t.Cleanup(func() { core.HoverReporter = prevHover })

	e := NewEditorFromSource("e", "func foo() {}", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 120})

	const want = "func foo()"
	e.HoverProvider = func(ctx context.Context, root Node, pos Position) string {
		return want
	}

	leaf := LeavesInOrder(e.Doc)[0]
	local := e.pointForPosition(Position{NodeID: leaf.NodeID(), Offset: 5})
	screen := render.Point{X: e.Bounds().X + local.X, Y: e.Bounds().Y + local.Y}

	if e.OnLongPress == nil {
		t.Fatal("editor has no OnLongPress handler")
	}
	e.OnLongPress(&core.MouseEvent{
		ID:      core.NextEventID(),
		Pos:     screen,
		Button:  core.MouseButtonLeft,
		Pointer: core.PointerTouch,
	})

	deadline := time.Now().Add(2 * time.Second)
	for e.hoverState == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if e.hoverState == nil {
		t.Fatal("long-press did not install a hover popup within 2s")
	}
	if joined := strings.Join(e.hoverState.Lines, "\n"); !strings.Contains(joined, want) {
		t.Fatalf("hover popup %q missing provider text %q", joined, want)
	}

	// The dispatcher reports the touch lift as a hover leave; the popup stays.
	if e.OnHover == nil {
		t.Fatal("editor has no OnHover handler")
	}
	e.OnHover(&core.HoverEvent{ID: core.NextEventID(), Entered: false, Pointer: core.PointerTouch})
	if e.hoverState == nil {
		t.Fatal("hover leave dismissed the long-press popup")
	}

	// The next press on the editor dismisses it.
	e.OnMouseDown(&core.MouseEvent{
		ID:      core.NextEventID(),
		Pos:     screen,
		Button:  core.MouseButtonLeft,
		Pointer: core.PointerTouch,
	})
	if e.hoverState != nil {
		t.Fatal("press on the editor left the long-press hover popup up")
	}
}

// TestEditorRestFiresNoHoverWithoutHover pins that resting the cursor does not
// open the hover popup on touch: with hover unavailable, a mouse move followed
// by more than hoverIdleThreshold frames installs nothing.
func TestEditorRestFiresNoHoverWithoutHover(t *testing.T) {
	prevHover := core.HoverReporter
	core.HoverReporter = func() bool { return false }
	t.Cleanup(func() { core.HoverReporter = prevHover })

	e := NewEditorFromSource("e", "func foo() {}", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 120})
	e.HoverProvider = func(ctx context.Context, root Node, pos Position) string {
		return "func foo()"
	}

	leaf := LeavesInOrder(e.Doc)[0]
	local := e.pointForPosition(Position{NodeID: leaf.NodeID(), Offset: 5})
	e.OnMouseMove(&core.MouseMoveEvent{
		Pos: render.Point{X: e.Bounds().X + local.X, Y: e.Bounds().Y + local.Y},
	})

	for i := 0; i < hoverIdleThreshold+5; i++ {
		e.Update()
	}
	// Give a would-be async provider call time to land before asserting.
	time.Sleep(20 * time.Millisecond)
	if e.hoverState != nil {
		t.Fatalf("resting cursor installed a hover popup without hover: %q", e.hoverState.Lines)
	}
}
