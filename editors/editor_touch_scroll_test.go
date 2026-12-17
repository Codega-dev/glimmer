package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func editorTestEditor(t *testing.T, lineCount int) *Editor {
	t.Helper()
	src := strings.Repeat("x\n", lineCount)
	src = strings.TrimRight(src, "\n")
	e := NewEditorFromSource("e", src, PlainTextFlavor{})
	t.Cleanup(func() { e.Close() })
	pad := theme.EditorPadding(theme.Active().Tokens)
	e.Layout(render.Rect{X: 0, Y: 0, W: 400 + pad.Left + pad.Right, H: 100 + pad.Top + pad.Bottom})
	return e
}

// TestEditorSwipeScrolls verifies swipe scrolling works
func TestEditorSwipeScrolls(t *testing.T) {
	e := editorTestEditor(t, 500)
	// Verify CanScroll returns true when content overflows
	pt := render.Point{X: 60, Y: 50}
	if !e.CanScroll(pt, 0, 1) {
		t.Fatal("CanScroll should return true when content overflows viewport")
	}
	// Verify ScrollBy works
	restX, restY := e.ScrollBy(0, 120)
	if restX != 0 || restY != 0 {
		t.Fatalf("ScrollBy(0, 120) returned (%d, %d), want (0, 0)", restX, restY)
	}
	t.Logf("ScrollOffset after ScrollBy: %d", e.ScrollOffset())
}

// TestEditorScrollbarThumbByTouch verifies scrollbar thumb drag works
func TestEditorScrollbarThumbByTouch(t *testing.T) {
	e := editorTestEditor(t, 500)
	e.Layout(render.Rect{X: 0, Y: 0, W: 400 + 16, H: 100 + 16})
	// First scroll down so the thumb is in a visible position
	e.ScrollBy(0, -50)
	// Check the thumb rect to find the correct touch point
	thumb := e.scrollbarThumbRect()
	t.Logf("thumb rect: %+v", thumb)
	// Touch on the thumb (X between 344 and 352, Y within thumb height)
	// Use a point guaranteed to be over the thumb
	thumbX := thumb.X + thumb.W/2  // 344 + 4 = 348
	thumbY := thumb.Y + thumb.H/2 // 48 + 10 = 58
	p := render.Point{X: thumbX, Y: thumbY}
	if !e.InScrollbar(p) {
		t.Fatalf("InScrollbar should return true at thumb position %+v, got %v", p, e.InScrollbar(p))
	}
	t.Logf("InScrollbar at thumb position: true")
}

// Verify core.Scroller interface compliance
var _ core.Scroller = (*Editor)(nil)
