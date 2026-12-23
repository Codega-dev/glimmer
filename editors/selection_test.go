package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestCaretFromPoint_TabExpansion(t *testing.T) {
	// "\tfoo" — tab takes TabVisualWidth (4) cells, then 'f', 'o', 'o'.
	// Click at the start of 'f' should map to rune offset 1 (after the
	// tab), not offset 4.
	e := NewEditorFromSource("e", "\tfoo", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaf := LeavesInOrder(e.Doc)[0]
	lo := e.layoutCache[leaf.NodeID()]
	// X right at the visual start of 'f': after the 4-cell tab.
	clickX := lo.Origin.X + render.TabVisualWidth*render.BasicGlyphAdvance
	pos := e.caretFromPoint(render.Point{X: clickX, Y: lo.Origin.Y})
	if pos.NodeID != leaf.NodeID() {
		t.Fatalf("hit wrong leaf: got %s want %s", pos.NodeID, leaf.NodeID())
	}
	if pos.Offset != 1 {
		t.Fatalf("click at start of `f` should map to rune offset 1, got %d", pos.Offset)
	}
}

func TestCaretFromPoint_ClickWithinRuneRoundsByMidpoint(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaf := LeavesInOrder(e.Doc)[0]
	lo := e.layoutCache[leaf.NodeID()]
	// Click 1 pixel past start of 'b' (rune 1) — well before midpoint
	// of 'b', so caret should fall at offset 1 (between 'a' and 'b').
	clickX := lo.Origin.X + render.BasicGlyphAdvance + 1
	pos := e.caretFromPoint(render.Point{X: clickX, Y: lo.Origin.Y})
	if pos.Offset != 1 {
		t.Fatalf("click 1px into `b` should map to offset 1, got %d", pos.Offset)
	}
	// Click past midpoint of 'b' should round up to offset 2.
	clickX = lo.Origin.X + render.BasicGlyphAdvance + render.BasicGlyphAdvance/2 + 1
	pos = e.caretFromPoint(render.Point{X: clickX, Y: lo.Origin.Y})
	if pos.Offset != 2 {
		t.Fatalf("click past `b` midpoint should map to offset 2, got %d", pos.Offset)
	}
}

func TestExpandTabs_MeasureMatchesPaint(t *testing.T) {
	// Width of "\tfoo" should equal width of "    foo" (TabVisualWidth=4).
	a := render.MeasureTextWidth("\tfoo")
	b := render.MeasureTextWidth("    foo")
	if a != b {
		t.Fatalf("tab measurement should equal 4 spaces: %d vs %d", a, b)
	}
}

func TestMouseDown_PlacesCollapsedCaret(t *testing.T) {
	// A bare left-click should place a collapsed caret, NOT select
	// anything. The previous bug: clicking made the selection look
	// like a whole-line band (the current-line highlight was being
	// mistaken for a selection).
	e := NewEditorFromSource("e", "abcdef\nghijkl", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaves := LeavesInOrder(e.Doc)
	lo := e.layoutCache[leaves[1].NodeID()]
	clickX := e.Bounds().X + lo.Origin.X + 2*render.BasicGlyphAdvance
	clickY := e.Bounds().Y + lo.Origin.Y + render.BasicTextHeight/2
	e.OnMouseDown(&core.MouseEvent{
		Pos:    render.Point{X: clickX, Y: clickY},
		Button: core.MouseButtonLeft,
	})
	if !e.Selection.IsCollapsed() {
		t.Fatalf("a click should leave a collapsed caret, got Anchor=%+v Focus=%+v",
			e.Selection.Anchor, e.Selection.Focus)
	}
	if !e.selectDragging {
		t.Fatal("MouseDown on text should arm select-drag tracking")
	}
}

func TestMouseDownThenMouseMove_ExtendsSelection(t *testing.T) {
	// Click sets the anchor; subsequent move with button held extends
	// the selection's Focus. Without the dragging flag this regressed
	// because OnMouseMove only ran when ev.Buttons reported the button
	// pressed — which depends on dispatcher timing.
	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaf := LeavesInOrder(e.Doc)[0]
	lo := e.layoutCache[leaf.NodeID()]
	startX := e.Bounds().X + lo.Origin.X
	y := e.Bounds().Y + lo.Origin.Y + render.BasicTextHeight/2
	e.OnMouseDown(&core.MouseEvent{
		Pos:    render.Point{X: startX, Y: y},
		Button: core.MouseButtonLeft,
	})
	if !e.selectDragging {
		t.Fatal("setup: MouseDown should arm dragging")
	}
	// Move four cells right with the left button still held.
	mask := core.MouseButtonMask(0)
	mask |= 1 << core.MouseButtonLeft
	e.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: startX + 4*render.BasicGlyphAdvance, Y: y},
		Buttons: mask,
	})
	if e.Selection.IsCollapsed() {
		t.Fatal("drag should extend selection")
	}
	if e.Selection.Anchor.Offset != 0 {
		t.Fatalf("anchor should stick at click point (offset 0), got %d", e.Selection.Anchor.Offset)
	}
	if e.Selection.Focus.Offset != 4 {
		t.Fatalf("focus should follow cursor to offset 4, got %d", e.Selection.Focus.Offset)
	}
	// MouseUp should clear the dragging flag.
	e.OnMouseUp(&core.MouseEvent{
		Pos:    render.Point{X: startX + 4*render.BasicGlyphAdvance, Y: y},
		Button: core.MouseButtonLeft,
	})
	if e.selectDragging {
		t.Fatal("MouseUp should clear dragging flag")
	}
}

func TestMouseMove_WithoutPriorMouseDown_DoesNotSelect(t *testing.T) {
	// A mouse-move arriving without the editor having seen a MouseDown
	// must not extend the selection. Avoids cross-widget capture: if
	// the user is dragging on widget A and moves the cursor over the
	// editor, the editor stays inert.
	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaf := LeavesInOrder(e.Doc)[0]
	first := Position{NodeID: leaf.NodeID(), Offset: 0}
	e.Selection = Range{Anchor: first, Focus: first}
	mask := core.MouseButtonMask(0)
	mask |= 1 << core.MouseButtonLeft
	e.OnMouseMove(&core.MouseMoveEvent{
		Pos:     render.Point{X: e.Bounds().X + 50, Y: e.Bounds().Y + 5},
		Buttons: mask,
	})
	if !e.Selection.IsCollapsed() {
		t.Fatal("unprovoked mouse-move must not extend selection")
	}
}

func TestDragSelect_ExtendsFocusFromAnchor(t *testing.T) {
	// Simulating the OnMouseMove drag logic: anchor at offset 0,
	// then move to offset 3 — selection should span [0,3).
	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
	leaf := LeavesInOrder(e.Doc)[0]
	anchor := Position{NodeID: leaf.NodeID(), Offset: 0}
	e.Selection = Range{Anchor: anchor, Focus: anchor}
	// Now simulate drag: move Focus to offset 3.
	target := Position{NodeID: leaf.NodeID(), Offset: 3}
	e.Selection.Focus = target
	if e.Selection.IsCollapsed() {
		t.Fatal("selection should NOT be collapsed after drag")
	}
	if e.Selection.Anchor != anchor {
		t.Fatalf("anchor should stay at %+v, got %+v", anchor, e.Selection.Anchor)
	}
	if e.Selection.Focus != target {
		t.Fatalf("focus should be at %+v, got %+v", target, e.Selection.Focus)
	}
}

// TestSelectionCoversWholeLinePitch is the regression test for striped
// multi-line selection: paintSelection must place each line at the
// cumulative paragraph pitch and fill the full pitch, so a two-line
// selection in a 1.4-spaced paragraph is one continuous band.
func TestSelectionCoversWholeLinePitch(t *testing.T) {
	prev := theme.Active()
	th := &theme.Theme{Tokens: theme.Tokens{
		SpacingBase: 4,
		OnSurface:   color.RGBA{R: 0, G: 0, B: 0, A: 255},
		SurfaceDim:  color.RGBA{R: 255, G: 255, B: 255, A: 255},
	}}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleParagraph] = theme.TextStyle{FontSize: 16, LineSpacing: 1.4}
	th.Editor.Selection = color.RGBA{R: 255, G: 0, B: 255, A: 255}
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })

	src := "The quick brown fox jumps over the lazy dog again and again"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	// The paragraph wraps to two lines in 350 px at go-text/typesetting v0.3.0
	// and in W px at v0.3.5, where the same words set wider (internal/typesetting).
	W := typesetting.Pick(map[string]int{"v0.3.0": 350, "v0.3.5": 360})
	e.Layout(render.Rect{X: 0, Y: 0, W: W, H: 300})
	para, ok := e.Doc.Children()[0].(*ParagraphNode)
	if !ok {
		t.Fatalf("first block is %T, want *ParagraphNode", e.Doc.Children()[0])
	}
	blo := e.layoutCache[para.NodeID()]
	if len(blo.Wraps) != 2 {
		t.Fatalf("expected 2 wrap lines at W=%d, got %d (%v)", W, len(blo.Wraps), blo.Wraps)
	}
	m := metricsFor(MarkdownFlavor{})
	scale := e.blockRenderScale(para)
	heights := paragraphLineHeights(blo.Wraps, para.paragraphSpans(), scale, m, para.lineSpacingFactor())
	if len(heights) != 2 {
		t.Fatalf("heights len %d, want 2", len(heights))
	}
	lineH := m.lineHeight(scale)
	if heights[0] <= lineH {
		t.Fatalf("pitch %d should exceed natural lineH %d with spacing 1.4", heights[0], lineH)
	}

	e.Selection = Range{Anchor: FirstPosition(e.Doc), Focus: LastPosition(e.Doc)}
	e.Repaint()
	surf := canvas.NewCPUSurface(W, 300)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.Draw(surf)
	img := surf.Image()
	isSel := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return c.R > 200 && c.G < 80 && c.B > 200
	}
	// Every Y in the paragraph box must contain selection ink (gaps
	// between glyphs stay magenta; padding rows are fully magenta).
	top, total := blo.Origin.Y, 0
	for _, h := range heights {
		total += h
	}
	var rows []int
	for y := top; y < top+total; y++ {
		has := false
		for x := 0; x < W; x++ {
			if isSel(x, y) {
				has = true
				break
			}
		}
		if has {
			rows = append(rows, y)
		}
	}
	if len(rows) == 0 {
		t.Fatal("no selection band painted")
	}
	if rows[0] != top {
		t.Errorf("rect 1 starts at y=%d, want line top %d", rows[0], top)
	}
	if rows[len(rows)-1] != top+total-1 {
		t.Errorf("band ends at y=%d, want line pitch bottom %d", rows[len(rows)-1], top+total-1)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i] != rows[i-1]+1 {
			t.Fatalf("selection band has a gap between y=%d and y=%d (rect 2 does not start where rect 1 ends)",
				rows[i-1], rows[i])
		}
	}
	// Rect 2 starts where rect 1 ends: the boundary row pair straddles
	// top+heights[0].
	boundary := top + heights[0]
	if !isSel(0, boundary-1) && !isSel(100, boundary-1) {
		t.Errorf("no selection at end of rect 1 (y=%d)", boundary-1)
	}
	// heights[0] is the pitch: rect 1 has the full line pitch height.
	if heights[0] != heights[1] {
		t.Errorf("line pitches differ: %v", heights)
	}
	_ = lineH
}
