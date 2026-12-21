package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// homeEndLineEditor lays out a paragraph built from the supplied inline leaves
// at rect and returns it with the paragraph, so Home/End tests can read the
// visual lines the layout actually cut.
func homeEndLineEditor(t *testing.T, rect render.Rect, kids ...Node) (*Editor, *ParagraphNode) {
	t.Helper()
	return newHardBreakEditorRect(t, MarkdownFlavor{}, rect, kids...)
}

// homeEndLineOf returns the index of the visual line holding a paragraph-stream
// rune index, and fails when the index sits on no line at all — a layout that
// lost a line would otherwise let a movement bug pass as "no change".
func homeEndLineOf(t *testing.T, wraps []render.WrapLine, idx int) render.WrapLine {
	t.Helper()
	for _, wl := range wraps {
		if idx >= wl.RuneStart && idx <= wl.RuneEnd {
			return wl
		}
	}
	t.Fatalf("paragraph index %d sits on no visual line: %+v", idx, wraps)
	return render.WrapLine{}
}

// TestEndStopsBeforeHardBreak: a hard break ends a visual line the way a soft
// wrap does, so End stops at that line's end. The caret's leaf-local offset is
// not the paragraph index, and an index that matches no line used to fall
// through to the paragraph's last line.
func TestEndStopsBeforeHardBreak(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	// Long enough to soft-wrap into two more lines, so "the paragraph's last
	// line" is a different place from "the line the caret is on".
	runB := NewTextRunNode("ccc ccc ccc ccc ccc ccc ccc ccc")
	e, p := homeEndLineEditor(t, render.Rect{X: 0, Y: 0, W: 160, H: 400}, runA, hb, runB)
	wraps := hardBreakWraps(t, e, p)
	if len(wraps) < 3 {
		t.Fatalf("setup: want a break line plus two wrapped lines, got %+v", wraps)
	}
	// The caret sits at the start of the first line after the break.
	e.Selection = collapsedAt(runB.NodeID(), 0)

	got := e.lineBoundary(e.Selection.Focus, true)
	// Index 35 is that line's end; inside runB it is the line's end less the
	// runes the break and the run before it consume.
	wantIdx := wraps[1].RuneEnd
	want := Position{NodeID: runB.NodeID(), Offset: wantIdx - int(runA.RuneCount()) - 1}
	if got != want {
		t.Errorf("End after a hard break = %+v, want %+v (line ends at index %d)", got, want, wantIdx)
	}

	// The caret sits at the end of the run before the break: index 3 ends the
	// break's line, so it stays on that line — End leaves the caret put, and
	// Home steps to the line's start rather than to the paragraph's.
	e.Selection = collapsedAt(runA.NodeID(), runA.RuneCount())
	if got := e.lineBoundary(e.Selection.Focus, true); got.NodeID != runA.NodeID() || got.Offset != runA.RuneCount() {
		t.Errorf("End at the end of the run before a break = %+v, want (%s, %d)", got, runA.NodeID(), runA.RuneCount())
	}
	if got := e.lineBoundary(e.Selection.Focus, false); got.NodeID != runA.NodeID() || got.Offset != 0 {
		t.Errorf("Home at the end of the run before a break = %+v, want (%s, 0)", got, runA.NodeID())
	}
}

// TestHomeAfterHardBreakGoesToLineStart: Home from the middle of the line a
// break opened steps back to that line's start, not to the paragraph's start.
func TestHomeAfterHardBreakGoesToLineStart(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, _ := homeEndLineEditor(t, render.Rect{X: 0, Y: 0, W: 600, H: 400}, runA, hb, runB)
	e.Selection = collapsedAt(runB.NodeID(), 2)

	got := e.lineBoundary(e.Selection.Focus, false)
	// The second line starts at index 4, one past the break's own index, so
	// Home lands there only when the paragraph index — not the leaf offset —
	// picks the line.
	if got.NodeID != runB.NodeID() || got.Offset != 0 {
		t.Errorf("Home on the line after a break = %+v, want (%s, 0)", got, runB.NodeID())
	}
}

// TestHomeEndOnEmptyLineBetweenBreaksStays: an empty visual line has one
// boundary, so Home and End both leave the caret where it is.
func TestHomeEndOnEmptyLineBetweenBreaksStays(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb1 := NewHardBreakNode()
	runEmpty := NewTextRunNode("")
	hb2 := NewHardBreakNode()
	runB := NewTextRunNode("ccc")
	e, p := homeEndLineEditor(t, render.Rect{X: 0, Y: 0, W: 600, H: 400}, runA, hb1, runEmpty, hb2, runB)
	wraps := hardBreakWraps(t, e, p)
	if len(wraps) != 3 || wraps[1].RuneStart != wraps[1].RuneEnd {
		t.Fatalf("setup: want an empty middle line, got %+v", wraps)
	}
	e.Selection = collapsedAt(runEmpty.NodeID(), 0)

	if got := e.lineBoundary(e.Selection.Focus, false); got.NodeID != runEmpty.NodeID() || got.Offset != 0 {
		t.Errorf("Home on an empty line = %+v, want (%s, 0)", got, runEmpty.NodeID())
	}
	if got := e.lineBoundary(e.Selection.Focus, true); got.NodeID != runEmpty.NodeID() || got.Offset != 0 {
		t.Errorf("End on an empty line = %+v, want (%s, 0)", got, runEmpty.NodeID())
	}
}

// TestHomeEndOnMultiRunParagraph: a paragraph made of several runs gives each
// leaf offsets that lag the paragraph stream. Home/End must resolve through
// the paragraph index, or they land on the wrong visual line — and on a
// boundary inside a leaf, they land at a visible wrong column.
func TestHomeEndOnMultiRunParagraph(t *testing.T) {
	runA := NewTextRunNode("alpha beta")
	runB := NewTextRunNode(" gamma delta epsilon")
	e, p := homeEndLineEditor(t, render.Rect{X: 0, Y: 0, W: 160, H: 400}, runA, runB)
	wraps := hardBreakWraps(t, e, p)
	if len(wraps) < 2 {
		t.Fatalf("setup: paragraph did not wrap into 2 visual lines: %+v", wraps)
	}
	// A caret well inside the second run, on a line that stays inside it.
	off := 6 // " gamma|" — inside runB, past the first line's end
	idx := blockRuneIndex(p, runB.NodeID(), off)
	line := homeEndLineOf(t, wraps, idx)
	if line.RuneStart < int(runA.RuneCount()) || line.RuneEnd > int(runA.RuneCount())+runB.RuneCount() {
		t.Fatalf("setup: the caret's line crosses a run boundary: %+v", line)
	}
	e.Selection = collapsedAt(runB.NodeID(), off)

	home := e.lineBoundary(e.Selection.Focus, false)
	if home.NodeID != runB.NodeID() || home.Offset != line.RuneStart-int(runA.RuneCount()) {
		t.Errorf("Home in a multi-run paragraph = %+v, want (%s, %d)", home, runB.NodeID(), line.RuneStart-int(runA.RuneCount()))
	}
	end := e.lineBoundary(e.Selection.Focus, true)
	if end.NodeID != runB.NodeID() || end.Offset != line.RuneEnd-int(runA.RuneCount()) {
		t.Errorf("End in a multi-run paragraph = %+v, want (%s, %d)", end, runB.NodeID(), line.RuneEnd-int(runA.RuneCount()))
	}
}

// TestHomeEndAtSoftWrapBoundaryUnchanged: a caret parked on the start index of
// a soft-wrapped line stays put on Home and moves to that line's end on End —
// the boundary belongs to the line it starts, not the one it ends.
func TestHomeEndAtSoftWrapBoundaryUnchanged(t *testing.T) {
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	doc := MarkdownFlavor{}.Parse(wrappedSentence)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 160, H: 400})

	leaf := LeavesInOrder(doc)[0]
	wraps := wrapsOf(t, e, leaf)
	requireWrappedLines(t, wraps)
	second := wraps[1]
	e.Selection = collapsedAt(leaf.NodeID(), second.RuneStart)

	if got := e.lineBoundary(e.Selection.Focus, false); got.Offset != second.RuneStart {
		t.Errorf("Home at a wrap boundary: offset %d, want %d (unchanged)", got.Offset, second.RuneStart)
	}
	if got := e.lineBoundary(e.Selection.Focus, true); got.Offset != second.RuneEnd {
		t.Errorf("End at a wrap boundary: offset %d, want %d", got.Offset, second.RuneEnd)
	}
}

// TestShiftEndSelectsToLineEnd: Shift+End extends to the visual line's end,
// not the paragraph's — same boundary function as plain End, same anchor.
func TestShiftEndSelectsToLineEnd(t *testing.T) {
	runA := NewTextRunNode("aaa")
	hb := NewHardBreakNode()
	runB := NewTextRunNode("bbb")
	e, p := homeEndLineEditor(t, render.Rect{X: 0, Y: 0, W: 600, H: 400}, runA, hb, runB)
	if len(hardBreakWraps(t, e, p)) != 2 {
		t.Fatalf("setup: want 2 visual lines")
	}
	anchor := Position{NodeID: runA.NodeID(), Offset: 1}
	e.Selection = Range{Anchor: anchor, Focus: anchor}

	pressKey(e, core.KeyEnd, core.ModShift)

	got := e.Selection
	if got.Anchor != anchor {
		t.Errorf("Shift+End moved the anchor: %+v, want %+v", got.Anchor, anchor)
	}
	want := Position{NodeID: runA.NodeID(), Offset: runA.RuneCount()}
	if got.Focus != want {
		t.Errorf("Shift+End focus = %+v, want %+v (the line before the break's end)", got.Focus, want)
	}
}
