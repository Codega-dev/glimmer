package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// scrollTestEditor builds a Go editor with a synthetic doc tall enough to
// overflow a 100-pixel CONTENT viewport, plus a forced layout pass. The bounds
// add the editor's own inset on top, so these tests keep reasoning about a
// 400x100 text area whatever the padding derives to.
func scrollTestEditor(t *testing.T, lineCount int) *Editor {
	t.Helper()
	src := strings.Repeat("x\n", lineCount)
	src = strings.TrimRight(src, "\n")
	e := NewEditorFromSource("e", src, PlainTextFlavor{})
	t.Cleanup(func() { e.Close() })
	pad := theme.EditorPadding(theme.Active().Tokens)
	e.Layout(render.Rect{X: 0, Y: 0, W: 400 + pad.Left + pad.Right, H: 100 + pad.Top + pad.Bottom})
	return e
}

func TestScroll_OffsetClampedToContent(t *testing.T) {
	e := scrollTestEditor(t, 50)
	e.offsetY = 999999
	e.clampScrollOffset()
	max := e.maxScrollOffset()
	if e.offsetY != max {
		t.Fatalf("clamp failed: OffsetY=%d, max=%d", e.offsetY, max)
	}
	e.offsetY = -50
	e.clampScrollOffset()
	if e.offsetY != 0 {
		t.Fatalf("negative offset should clamp to 0, got %d", e.offsetY)
	}
}

func TestScroll_NoScrollbarWhenContentFits(t *testing.T) {
	// 2 lines + viewport 100 pixels — content fits.
	e := scrollTestEditor(t, 2)
	if e.scrollbarVisible() {
		t.Fatalf("scrollbar should be hidden when content fits viewport")
	}
	if e.maxScrollOffset() != 0 {
		t.Fatalf("maxScrollOffset should be 0 when fits, got %d", e.maxScrollOffset())
	}
}

func TestScroll_ScrollbarVisibleWhenContentOverflows(t *testing.T) {
	e := scrollTestEditor(t, 50)
	if !e.scrollbarVisible() {
		t.Fatalf("scrollbar should be visible for 50 lines in 100px viewport")
	}
}

func TestScroll_WheelAdjustsOffset(t *testing.T) {
	e := scrollTestEditor(t, 50)
	if e.offsetY != 0 {
		t.Fatalf("setup: expected starting offset 0, got %d", e.offsetY)
	}
	// Negative DY scrolls down (reveals later lines) per ebiten convention.
	e.scrollByWheelDelta(-2)
	if e.offsetY <= 0 {
		t.Fatalf("expected wheel down to advance OffsetY, got %d", e.offsetY)
	}
	prev := e.offsetY
	e.scrollByWheelDelta(2)
	if e.offsetY >= prev {
		t.Fatalf("expected wheel up to reduce OffsetY, got %d (was %d)", e.offsetY, prev)
	}
}

func TestScroll_CaretFromPointAddsOffset(t *testing.T) {
	e := scrollTestEditor(t, 50)
	// Scroll a few lines down so layoutCache origins are above the
	// viewport.
	e.offsetY = 3 * render.BasicTextHeight
	// A click at the top of the text area should map to a line a few rows into
	// the doc, NOT to line 0.
	pad := theme.EditorPadding(theme.Active().Tokens)
	pos := e.caretFromPoint(render.Point{X: pad.Left + 50, Y: pad.Top})
	if pos.IsZero() {
		t.Fatal("expected non-zero caret position")
	}
	// The caret's leaf should NOT be the first leaf — the scroll should
	// have shifted us off the top.
	first := LeavesInOrder(e.Doc)[0]
	if pos.NodeID == first.NodeID() {
		t.Fatalf("click at viewport top while scrolled should not hit the first line")
	}
}

func TestScroll_RevealCaret_ScrollsDownToFollow(t *testing.T) {
	e := scrollTestEditor(t, 50)
	// Move caret to line 30 — well below the 100-pixel viewport.
	leaves := LeavesInOrder(e.Doc)
	target := Position{NodeID: leaves[30].NodeID(), Offset: 0}
	e.Selection = Range{Anchor: target, Focus: target}
	if e.offsetY != 0 {
		t.Fatalf("setup: expected starting offset 0, got %d", e.offsetY)
	}
	e.revealCaret()
	if e.offsetY == 0 {
		t.Fatalf("revealCaret should have scrolled to follow caret on line 30; OffsetY still 0")
	}
	// The caret's natural Y should fall inside the viewport now.
	natural := e.naturalPointForPosition(target)
	if natural.Y < e.offsetY || natural.Y >= e.offsetY+e.viewportHeight() {
		t.Fatalf("caret natural Y=%d is not inside viewport [%d, %d)",
			natural.Y, e.offsetY, e.offsetY+e.viewportHeight())
	}
}

func TestScroll_RevealCaret_NoOpWhenAlreadyVisible(t *testing.T) {
	e := scrollTestEditor(t, 50)
	leaves := LeavesInOrder(e.Doc)
	// Caret on line 1 — already visible at top.
	target := Position{NodeID: leaves[1].NodeID(), Offset: 0}
	e.Selection = Range{Anchor: target, Focus: target}
	e.revealCaret()
	if e.offsetY != 0 {
		t.Fatalf("revealCaret should not scroll when caret is already visible; OffsetY=%d", e.offsetY)
	}
}

func TestScroll_PointForPositionAppliesOffset(t *testing.T) {
	e := scrollTestEditor(t, 50)
	leaves := LeavesInOrder(e.Doc)
	target := Position{NodeID: leaves[10].NodeID(), Offset: 0}
	natural := e.naturalPointForPosition(target)
	e.offsetY = 5 * render.BasicTextHeight
	view := e.pointForPosition(target)
	if view.Y != natural.Y-e.offsetY {
		t.Fatalf("pointForPosition should subtract OffsetY: got %d, want %d",
			view.Y, natural.Y-e.offsetY)
	}
}

func TestScroll_ScrollbarThumbScalesWithContent(t *testing.T) {
	short := scrollTestEditor(t, 20)
	long := scrollTestEditor(t, 100)
	if !short.scrollbarVisible() || !long.scrollbarVisible() {
		t.Skip("both setups must overflow viewport for this comparison")
	}
	st := short.scrollbarThumbRect()
	lt := long.scrollbarThumbRect()
	if lt.H >= st.H {
		t.Fatalf("longer doc should produce a smaller thumb: short=%d long=%d", st.H, lt.H)
	}
}
