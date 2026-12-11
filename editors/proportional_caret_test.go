package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// roundTripPositions asserts that for every caret offset in the editor's
// single-leaf first paragraph, mapping Position → pixel → Position is the
// identity. Paint and click hit-test consult the same RuneOffsets slice,
// so a divergence here means the variable-width caret model is broken.
func roundTripPositions(t *testing.T, e *Editor) {
	t.Helper()
	leaf := LeavesInOrder(e.Doc)[0]
	n := leaf.RuneCount()
	for off := 0; off <= n; off++ {
		p := Position{NodeID: leaf.NodeID(), Offset: off}
		pt := e.pointForPosition(p)
		got := e.caretFromPoint(pt)
		if got.NodeID != leaf.NodeID() || got.Offset != off {
			t.Errorf("offset %d: round-trip got {%s,%d}, want {%s,%d}",
				off, got.NodeID, got.Offset, leaf.NodeID(), off)
		}
	}
}

func TestProportional_CaretRoundTrip(t *testing.T) {
	// A plain markdown line parses to one paragraph with one TextRunNode,
	// so leaf offsets and paragraph-stream indices coincide.
	e := NewEditorFromSource("e", "Hello world this is a test", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	roundTripPositions(t, e)
}

func TestProportional_HeadingCaretRoundTrip(t *testing.T) {
	// "# ..." parses to a headerLevel=1 paragraph rendered at 1.6× scale.
	// The caret model must index the scaled offsets, not a 1× grid.
	e := NewEditorFromSource("e", "# A Large Heading", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	para := e.Doc.Children()[0]
	if hl, _ := para.Attr("headerLevel").(int); hl != 1 {
		t.Fatalf("expected headerLevel 1, got %d", hl)
	}
	roundTripPositions(t, e)
}

func TestProportional_NotMonospaceGrid(t *testing.T) {
	// 'i' is narrow and 'W' wide in a proportional face: the "iii" prefix
	// must measure narrower than "WWW". A monospace grid would tie them.
	e := NewEditorFromSource("e", "iiiWWW", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	leaf := LeavesInOrder(e.Doc)[0]
	x0 := e.naturalPointForPosition(Position{NodeID: leaf.NodeID(), Offset: 0}).X
	x3 := e.naturalPointForPosition(Position{NodeID: leaf.NodeID(), Offset: 3}).X
	x6 := e.naturalPointForPosition(Position{NodeID: leaf.NodeID(), Offset: 6}).X
	iiiW := x3 - x0
	wwwW := x6 - x3
	if iiiW >= wwwW {
		t.Errorf("proportional: 'iii' width %d should be < 'WWW' width %d", iiiW, wwwW)
	}
}

func TestMonospace_GridUnchanged(t *testing.T) {
	// Regression guard: a monospace flavor keeps the fixed-cell grid —
	// every rune is exactly BasicGlyphAdvance wide regardless of glyph.
	e := NewEditorFromSource("e", "iiiWWW", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	leaf := LeavesInOrder(e.Doc)[0]
	x0 := e.naturalPointForPosition(Position{NodeID: leaf.NodeID(), Offset: 0}).X
	x3 := e.naturalPointForPosition(Position{NodeID: leaf.NodeID(), Offset: 3}).X
	x6 := e.naturalPointForPosition(Position{NodeID: leaf.NodeID(), Offset: 6}).X
	if x3-x0 != x6-x3 {
		t.Errorf("monospace grid broken: 'iii'=%d 'WWW'=%d, want equal", x3-x0, x6-x3)
	}
	if x3-x0 != 3*render.BasicGlyphAdvance {
		t.Errorf("monospace advance: got %d, want %d", x3-x0, 3*render.BasicGlyphAdvance)
	}
}

func TestProportional_WrappedSelectionPaints(t *testing.T) {
	// A proportional paragraph long enough to soft-wrap, with a selection
	// spanning the wrap, must paint without panicking — paintSelection
	// walks every wrap line and indexes RuneOffsets per line.
	e := NewEditorFromSource("e",
		"The quick brown fox jumps over the lazy dog again and again",
		MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 220, H: 200})
	leaf := LeavesInOrder(e.Doc)[0]
	n := leaf.RuneCount()
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 3},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: n - 3},
	}
	blockLO := e.layoutCache[e.Doc.Children()[0].NodeID()]
	if len(blockLO.Wraps) < 2 {
		t.Fatalf("expected the paragraph to soft-wrap, got %d line(s)", len(blockLO.Wraps))
	}
	img := core.NewOffscreenSurface(240, 200)
	e.Draw(img) // exercises paintSelection + ParagraphNode.Paint
}

func TestProportional_RuneOffsetsMonotonic(t *testing.T) {
	// The cached offset slice must be non-decreasing and one longer than
	// the rune count — caret math indexes it directly.
	e := NewEditorFromSource("e", "Proportional offsets stay sorted", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	para := e.Doc.Children()[0]
	lo := e.layoutCache[para.NodeID()]
	wantLen := blockRuneCount(para) + 1
	if len(lo.RuneOffsets) != wantLen {
		t.Fatalf("RuneOffsets len %d, want %d", len(lo.RuneOffsets), wantLen)
	}
	for i := 1; i < len(lo.RuneOffsets); i++ {
		if lo.RuneOffsets[i] < lo.RuneOffsets[i-1] {
			t.Fatalf("RuneOffsets not monotonic at %d: %v", i, lo.RuneOffsets[:i+1])
		}
	}
}

func TestProportional_ChangePlainToHeading(t *testing.T) {
	// Create a proportional editor with plain text (no heading), then apply
	// heading formatting. Cursor positions must still round-trip correctly
	// with the new scaled offsets.
	e := NewEditorFromSource("e", "This is plain text that becomes a title", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	para := e.Doc.Children()[0]

	// Verify it starts as plain text (no heading).
	if hl, _ := para.Attr("headerLevel").(int); hl != 0 {
		t.Fatalf("expected no heading initially, got headerLevel %d", hl)
	}

	// Apply H1 formatting.
	e.ToggleHeader(1)

	// After formatting, layout cache must be invalidated and repopulated.
	// Trigger a full layout refresh (as would happen on next Draw).
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})

	// Now verify the heading was applied.
	if hl, _ := para.Attr("headerLevel").(int); hl != 1 {
		t.Fatalf("expected headerLevel 1 after toggle, got %d", hl)
	}

	// Cursor positions must still round-trip with the new scale.
	roundTripPositions(t, e)
}

func TestProportional_ClickOnHeadingAfterFormatting(t *testing.T) {
	// Comprehensive test: create plain text, format as H1, then click at
	// various positions and verify click-to-caret matches paint position.
	//
	// Heading sizes now come from theme.TextStyle (editor H1 → H4), so
	// install a theme where H4 is meaningfully larger than body text;
	// otherwise the empty test-default theme leaves headings at body size
	// and the "H1 is wider" assertion below has nothing to measure.
	prevTheme := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prevTheme) })
	th := &theme.Theme{}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleH1] = theme.TextStyle{FontSize: render.BasicTextHeight * 2}
	theme.SetTheme(th)

	e := NewEditorFromSource("e", "Hello world", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	leaf := LeavesInOrder(e.Doc)[0]

	// Record the plain-text caret positions.
	plainPositions := make(map[int]render.Point)
	for off := 0; off <= leaf.RuneCount(); off++ {
		pos := Position{NodeID: leaf.NodeID(), Offset: off}
		plainPositions[off] = e.pointForPosition(pos)
	}

	// Apply H1 formatting and re-layout.
	e.ToggleHeader(1)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})

	// Verify all caret positions still round-trip after scaling.
	h1Positions := make(map[int]render.Point)
	for off := 0; off <= leaf.RuneCount(); off++ {
		pos := Position{NodeID: leaf.NodeID(), Offset: off}
		pt := e.pointForPosition(pos)
		h1Positions[off] = pt
		got := e.caretFromPoint(pt)
		if got.NodeID != leaf.NodeID() || got.Offset != off {
			t.Errorf("H1 offset %d: pointForPosition→caretFromPoint got {%s,%d}, want {%s,%d}",
				off, got.NodeID, got.Offset, leaf.NodeID(), off)
		}
	}
	// Glyph spacing should differ between plain and H1 (scaled by ~1.6x).
	// Check that letter spacing is noticeably different.
	plainSpacing := plainPositions[5].X - plainPositions[0].X // "Hello"
	h1Spacing := h1Positions[5].X - h1Positions[0].X
	if plainSpacing == 0 || h1Spacing == 0 {
		t.Errorf("positions unrealistic: plain spacing=%d, h1 spacing=%d", plainSpacing, h1Spacing)
	}
	if plainSpacing >= h1Spacing {
		t.Errorf("H1 text should be wider: plain 'Hello'=%d, H1 'Hello'=%d (want H1 > plain)", plainSpacing, h1Spacing)
	}
}
