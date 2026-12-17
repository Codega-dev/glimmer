package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// wrappedSentence soft-wraps into several visual lines at the narrow width
// the vertical-move tests lay out at, giving the caret lines to move between.
const wrappedSentence = "the quick brown fox jumps over the lazy dog again and again"

// newVerticalTestEditor builds a laid-out, focused markdown editor for src at
// width w. A narrow width soft-wraps paragraphs; the active dispatcher and
// focus match what the key-driven exploratory tests run under.
func newVerticalTestEditor(t *testing.T, src string, w int) *Editor {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: w, H: 400})
	e.focused = true
	return e
}

// wrapsOf returns the visual lines the layout cache recorded for leaf's
// enclosing paragraph block.
func wrapsOf(t *testing.T, e *Editor, leaf Node) []render.WrapLine {
	t.Helper()
	block := BlockOf(e.Doc, leaf.NodeID())
	if block == nil {
		t.Fatalf("leaf %q has no enclosing block", leaf.NodeID())
	}
	lo, ok := e.layoutCache[block.NodeID()]
	if !ok {
		t.Fatalf("block %q was not laid out", block.NodeID())
	}
	return lo.Wraps
}

// requireWrappedLines fails unless the paragraph wrapped into at least two
// visual lines at the test width, so a layout regression can't masquerade as
// a movement regression.
func requireWrappedLines(t *testing.T, wraps []render.WrapLine) {
	t.Helper()
	if len(wraps) < 2 {
		t.Fatalf("paragraph did not wrap into at least 2 visual lines, got %d: %+v", len(wraps), wraps)
	}
}

// TestArrowDownMovesWithinWrappedParagraph: from a middle line, Down steps to
// the next visual line of the same paragraph. The geometric search compares
// leaf origins, which a paragraph's lines all share, so it used to jump the
// whole paragraph instead.
func TestArrowDownMovesWithinWrappedParagraph(t *testing.T) {
	e := newVerticalTestEditor(t, wrappedSentence+"\n\nsecond paragraph.", 160)
	leaf := LeavesInOrder(e.Doc)[0]
	wraps := wrapsOf(t, e, leaf)
	requireWrappedLines(t, wraps)
	e.Selection = collapsedAt(leaf.NodeID(), 0)

	pressKey(e, core.KeyArrowDown, 0)

	got := e.Selection.Focus
	if got.NodeID != leaf.NodeID() {
		t.Fatalf("ArrowDown left the paragraph: %+v, want a position on visual line 2", got)
	}
	if got.Offset != wraps[1].RuneStart {
		t.Errorf("ArrowDown from line 1 column 0: offset %d, want %d (line 2's start)", got.Offset, wraps[1].RuneStart)
	}
}

// TestArrowDownInLoneWrappedParagraphMoves: with no block below to jump to,
// the geometric search found no target and Down did not move at all; the
// visual-line move still steps to line 2.
func TestArrowDownInLoneWrappedParagraphMoves(t *testing.T) {
	e := newVerticalTestEditor(t, wrappedSentence, 160)
	leaf := LeavesInOrder(e.Doc)[0]
	wraps := wrapsOf(t, e, leaf)
	requireWrappedLines(t, wraps)
	e.Selection = collapsedAt(leaf.NodeID(), 0)

	pressKey(e, core.KeyArrowDown, 0)

	got := e.Selection.Focus
	if got.NodeID != leaf.NodeID() || got.Offset != wraps[1].RuneStart {
		t.Errorf("lone wrapped paragraph: ArrowDown = %+v, want (%s, %d)", got, leaf.NodeID(), wraps[1].RuneStart)
	}
}

// TestArrowDownCrossesHardBreak: a hard break ends a visual line just like a
// soft wrap does; Down steps onto the break's second line instead of leaving
// the paragraph.
func TestArrowDownCrossesHardBreak(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, _ := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	// The helper parks the caret at the paragraph's start: line 1, column 0.

	pressKey(e, core.KeyArrowDown, 0)

	got := e.Selection.Focus
	if got.NodeID != runB.NodeID() || got.Offset != 0 {
		t.Errorf("ArrowDown across a hard break = %+v, want (%s, 0)", got, runB.NodeID())
	}
}

// TestArrowUpCrossesHardBreak: Up from the break's second line steps back
// onto the first.
func TestArrowUpCrossesHardBreak(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, _ := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	e.Selection = collapsedAt(runB.NodeID(), 0)

	pressKey(e, core.KeyArrowUp, 0)

	got := e.Selection.Focus
	if got.NodeID != runA.NodeID() || got.Offset != 0 {
		t.Errorf("ArrowUp across a hard break = %+v, want (%s, 0)", got, runA.NodeID())
	}
}

// TestArrowDownOntoEmptyLineBetweenBreaks: two breaks in a row leave an empty
// line between them; Down from line 1 must land on that line rather than skip
// over it.
func TestArrowDownOntoEmptyLineBetweenBreaks(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb1 := NewHardBreakNode()
	empty := NewTextRunNode("")
	hb2 := NewHardBreakNode()
	runC := NewTextRunNode("bbb")
	e, _ := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb1, empty, hb2, runC)
	// The helper parks the caret at the paragraph's start: line 1, column 0.

	pressKey(e, core.KeyArrowDown, 0)

	got := e.Selection.Focus
	if got.NodeID != empty.NodeID() || got.Offset != 0 {
		t.Errorf("ArrowDown onto the empty line = %+v, want (%s, 0)", got, empty.NodeID())
	}
}

// TestArrowDownKeepsColumn: the target rune is the one nearest the caret's
// current X, so the caret keeps its rune column. Two equal-length lines put
// the same column the same distance from each line's start, which is what
// makes the carried-over distance exact.
func TestArrowDownKeepsColumn(t *testing.T) {
	runA := NewTextRunNode("aaaaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("aaaaa")
	e, _ := newHardBreakEditor(t, MarkdownFlavor{}, runA, hb, runB)
	e.Selection = collapsedAt(runA.NodeID(), 3)

	pressKey(e, core.KeyArrowDown, 0)

	got := e.Selection.Focus
	if got.NodeID != runB.NodeID() || got.Offset != 3 {
		t.Errorf("column-keeping ArrowDown = %+v, want (%s, 3)", got, runB.NodeID())
	}
}

// TestArrowDownFromLastLineLeavesParagraph: the nothing-changed rule — from
// the paragraph's last line, Down keeps today's cross-block behaviour and
// lands on the next block's leaf.
func TestArrowDownFromLastLineLeavesParagraph(t *testing.T) {
	e := newVerticalTestEditor(t, wrappedSentence+"\n\nsecond paragraph.", 160)
	blocks := e.Doc.Children()
	if len(blocks) != 2 {
		t.Fatalf("document did not parse into two paragraphs, got %d", len(blocks))
	}
	leaf := LeavesInOrder(blocks[0])[0]
	next := LeavesInOrder(blocks[1])[0]
	wraps := wrapsOf(t, e, leaf)
	requireWrappedLines(t, wraps)
	last := wraps[len(wraps)-1]
	e.Selection = collapsedAt(leaf.NodeID(), last.RuneStart)

	pressKey(e, core.KeyArrowDown, 0)

	got := e.Selection.Focus
	if got.NodeID != next.NodeID() {
		t.Errorf("ArrowDown from the last line = %+v, want the next block's leaf %s", got, next.NodeID())
	}
}

// TestArrowUpFromFirstLineLeavesParagraph: from the paragraph's first line,
// Up keeps today's cross-block behaviour and lands on the previous block's
// leaf.
func TestArrowUpFromFirstLineLeavesParagraph(t *testing.T) {
	e := newVerticalTestEditor(t, "first paragraph.\n\n"+wrappedSentence, 160)
	blocks := e.Doc.Children()
	if len(blocks) != 2 {
		t.Fatalf("document did not parse into two paragraphs, got %d", len(blocks))
	}
	prev := LeavesInOrder(blocks[0])[0]
	leaf := LeavesInOrder(blocks[1])[0]
	wraps := wrapsOf(t, e, leaf)
	requireWrappedLines(t, wraps)
	e.Selection = collapsedAt(leaf.NodeID(), 0)

	pressKey(e, core.KeyArrowUp, 0)

	got := e.Selection.Focus
	if got.NodeID != prev.NodeID() {
		t.Errorf("ArrowUp from the first line = %+v, want the previous block's leaf %s", got, prev.NodeID())
	}
}

// TestArrowDownStillReachesNextListItem: list navigation stays the geometric
// search's job — a single-line item's paragraph carries one visual line, so
// the new move must not intercept the press.
func TestArrowDownStillReachesNextListItem(t *testing.T) {
	e := newVerticalTestEditor(t, "- one\n- two", 600)
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) < 2 {
		t.Fatalf("list did not parse into two item leaves, got %d", len(leaves))
	}
	first, second := leaves[0], leaves[1]
	e.Selection = collapsedAt(first.NodeID(), 0)

	pressKey(e, core.KeyArrowDown, 0)

	got := e.Selection.Focus
	if got.NodeID != second.NodeID() {
		t.Errorf("ArrowDown across list items = %+v, want item 2's leaf %s", got, second.NodeID())
	}
}

// TestArrowDownStillEntersTable: an arrow press from a block above a
// focusable embed enters the embed through the keymap's embed path, ahead of
// any caret move — the visual-line move must not steal that press.
func TestArrowDownStillEntersTable(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	stub := newStubFocusableEmbed("tbl")
	above := paraText("above")
	tblPara, _ := paraEmbed(stub)
	e := focusEmbedDoc(t, above, tblPara)
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Selection = collapsedAt(above.Children()[0].NodeID(), 0)

	pressKey(e, core.KeyArrowDown, 0)

	if stub.enterCount != 1 || stub.enteredEdge != EmbedEdgeTop {
		t.Fatalf("EnterFromEdge: count=%d edge=%d, want 1/EmbedEdgeTop", stub.enterCount, stub.enteredEdge)
	}
	if dispatch.Focused() != core.Widget(stub.widget) {
		t.Fatal("focus should move to the embed widget")
	}
}

// TestShiftArrowDownExtendsByVisualLine: Shift+Arrow runs the same move
// through extendFocus, so a selection grows one visual line at a time with
// the anchor held.
func TestShiftArrowDownExtendsByVisualLine(t *testing.T) {
	e := newVerticalTestEditor(t, wrappedSentence, 160)
	leaf := LeavesInOrder(e.Doc)[0]
	wraps := wrapsOf(t, e, leaf)
	requireWrappedLines(t, wraps)
	e.Selection = collapsedAt(leaf.NodeID(), 0)

	pressKey(e, core.KeyArrowDown, core.ModShift)

	sel := e.Selection
	if sel.IsCollapsed() {
		t.Fatal("Shift+ArrowDown left the selection collapsed")
	}
	if sel.Anchor.NodeID != leaf.NodeID() || sel.Anchor.Offset != 0 {
		t.Errorf("anchor moved: %+v, want (%s, 0)", sel.Anchor, leaf.NodeID())
	}
	if sel.Focus.NodeID != leaf.NodeID() || sel.Focus.Offset != wraps[1].RuneStart {
		t.Errorf("focus = %+v, want (%s, %d) — line 2's start", sel.Focus, leaf.NodeID(), wraps[1].RuneStart)
	}
}
