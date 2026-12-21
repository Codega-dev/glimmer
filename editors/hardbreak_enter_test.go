package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// assertHardBreakEditInvariants (hardbreak_edit_test.go) checks the paragraph
// invariant of every block in doc: each HardBreakNode has a TextRunNode
// directly before and after it, and no two adjacent leaves are both empty text
// runs. Every test here that leaves a break in the tree calls it.

// blockTexts returns each block's plain text, in document order.
func blockTexts(doc Node) []string {
	var out []string
	for _, blk := range doc.Children() {
		out = append(out, blockPlainText(blk))
	}
	return out
}

// blockPlainText concatenates a block's leaf text, so a test reads a
// paragraph's content without caring how many runs it was split into.
func blockPlainText(block Node) string {
	var b strings.Builder
	for _, leaf := range LeavesInOrder(block) {
		b.WriteString(leaf.Text())
	}
	return b.String()
}

func wantBlockTexts(t *testing.T, doc Node, want ...string) {
	t.Helper()
	got := blockTexts(doc)
	if len(got) != len(want) {
		t.Fatalf("doc has %d blocks %q, want %d %q", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("block %d = %q, want %q", i, got[i], want[i])
		}
	}
}

// TestEnterAfterHardBreakConsumesIt: Enter at the start of the line after a
// hard break means "new paragraph", so it drops the break and splits instead
// of leaving the break with a trailing remainder behind.
func TestEnterAfterHardBreakConsumesIt(t *testing.T) {
	e := NewEditorFromSource("e", "a\\\nb", MarkdownFlavor{})
	defer e.Close()
	para := BlockOf(e.Doc, LeavesInOrder(e.Doc)[0].NodeID())
	setHardBreakCaret(e, para.Children()[2], 0)

	pressKey(e, core.KeyEnter, 0)

	wantBlockTexts(t, e.Doc, "a", "b")
	if n := hardBreakLeafCount(e.Doc); n != 0 {
		t.Errorf("hard break count = %d, want 0", n)
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

// TestEnterOnEmptyLineAfterTrailingBreak: Shift+Enter at the end of a line,
// then Enter, ends the paragraph there and leaves an empty one below.
func TestEnterOnEmptyLineAfterTrailingBreak(t *testing.T) {
	e := NewEditorFromSource("e", "", MarkdownFlavor{})
	defer e.Close()
	typeRunes(e, "a")
	pressKey(e, core.KeyEnter, core.ModShift)
	pressKey(e, core.KeyEnter, 0)

	wantBlockTexts(t, e.Doc, "a", "")
	if n := hardBreakLeafCount(e.Doc); n != 0 {
		t.Errorf("hard break count = %d, want 0", n)
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

// TestEnterAfterHardBreakInListItemSplitsItem: the default Enter runs, so a
// list item continues as a new item rather than gaining a second paragraph.
func TestEnterAfterHardBreakInListItemSplitsItem(t *testing.T) {
	e := NewEditorFromSource("e", "- item", MarkdownFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	setHardBreakCaret(e, leaf, 4)
	pressKey(e, core.KeyEnter, core.ModShift)
	para := BlockOf(e.Doc, leaf.NodeID())
	setHardBreakCaret(e, para.Children()[2], 0)

	pressKey(e, core.KeyEnter, 0)

	list, ok := e.Doc.Children()[0].(*ListNode)
	if !ok {
		t.Fatalf("doc child = %T, want *ListNode", e.Doc.Children()[0])
	}
	if len(list.Children()) != 2 {
		t.Fatalf("list has %d items, want 2", len(list.Children()))
	}
	if got := blockPlainText(list.Children()[0]); got != "item" {
		t.Errorf("first item = %q, want %q", got, "item")
	}
	if got := blockPlainText(list.Children()[1]); got != "" {
		t.Errorf("second item = %q, want empty", got)
	}
	if n := hardBreakLeafCount(e.Doc); n != 0 {
		t.Errorf("hard break count = %d, want 0", n)
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

// TestEnterAfterHardBreakUndoesInOneStep: dropping the break and splitting
// the paragraph are one gesture, so one undo restores the break.
func TestEnterAfterHardBreakUndoesInOneStep(t *testing.T) {
	e := NewEditorFromSource("e", "a\\\nb", MarkdownFlavor{})
	defer e.Close()
	para := BlockOf(e.Doc, LeavesInOrder(e.Doc)[0].NodeID())
	setHardBreakCaret(e, para.Children()[2], 0)

	pressKey(e, core.KeyEnter, 0)
	if !e.Undo() {
		t.Fatal("Undo() = false, want true")
	}

	wantBlockTexts(t, e.Doc, "a\nb")
	if n := hardBreakLeafCount(e.Doc); n != 1 {
		t.Errorf("hard break count after undo = %d, want 1", n)
	}
	if e.History.CanUndo(e.Author) {
		t.Error("a second undo entry was recorded; one Enter must be one undo step")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

// TestEnterElsewhereUnchanged: mid-run Enter is somebody else's business, so
// enterAfterHardBreak declines and the default binding splits as today.
func TestEnterElsewhereUnchanged(t *testing.T) {
	e := NewEditorFromSource("e", "a\\\nbc", MarkdownFlavor{})
	defer e.Close()
	para := BlockOf(e.Doc, LeavesInOrder(e.Doc)[0].NodeID())
	setHardBreakCaret(e, para.Children()[2], 1)

	if handled := e.enterAfterHardBreak(); handled {
		t.Error("enterAfterHardBreak() = true mid-run, want false")
	}
	pressKey(e, core.KeyEnter, 0)

	if len(e.Doc.Children()) != 2 {
		t.Fatalf("doc has %d blocks, want 2", len(e.Doc.Children()))
	}
	if n := hardBreakLeafCount(e.Doc); n != 1 {
		t.Errorf("hard break count = %d, want the original 1", n)
	}
	if got := blockPlainText(e.Doc.Children()[0]); got != "a\nb" {
		t.Errorf("first block = %q, want %q", got, "a\nb")
	}
	if got := blockPlainText(e.Doc.Children()[1]); got != "c" {
		t.Errorf("second block = %q, want %q", got, "c")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

// TestEnterWithSelectionAfterBreakUnchanged: a selection is not a collapsed
// caret, so the new binding declines and Enter replaces the selection.
func TestEnterWithSelectionAfterBreakUnchanged(t *testing.T) {
	e := NewEditorFromSource("e", "a\\\nbcd", MarkdownFlavor{})
	defer e.Close()
	para := BlockOf(e.Doc, LeavesInOrder(e.Doc)[0].NodeID())
	run := para.Children()[2]
	e.Selection = Range{
		Anchor: Position{NodeID: run.NodeID(), Offset: 0},
		Focus:  Position{NodeID: run.NodeID(), Offset: 2},
	}

	if handled := e.enterAfterHardBreak(); handled {
		t.Error("enterAfterHardBreak() = true with a selection, want false")
	}
	pressKey(e, core.KeyEnter, 0)

	if n := hardBreakLeafCount(e.Doc); n != 1 {
		t.Errorf("hard break count = %d, want the original 1", n)
	}
	if got := blockPlainText(e.Doc.Children()[0]); got != "a\nbc" {
		t.Errorf("first block = %q, want %q", got, "a\nbc")
	}
	if got := blockPlainText(e.Doc.Children()[1]); got != "d" {
		t.Errorf("second block = %q, want %q", got, "d")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}

// TestEnterReadOnlyUnchanged: a display-only editor takes no Enter edit and
// records no undo entry.
func TestEnterReadOnlyUnchanged(t *testing.T) {
	e := NewEditorFromSource("e", "a\\\nb", MarkdownFlavor{})
	defer e.Close()
	para := BlockOf(e.Doc, LeavesInOrder(e.Doc)[0].NodeID())
	e.SetEditable(false)
	setHardBreakCaret(e, para.Children()[2], 0)
	before := e.Source()

	if handled := e.enterAfterHardBreak(); handled {
		t.Error("enterAfterHardBreak() = true read-only, want false")
	}
	pressKey(e, core.KeyEnter, 0)

	if got := e.Source(); got != before {
		t.Errorf("Source() = %q, want unchanged %q", got, before)
	}
	if n := hardBreakLeafCount(e.Doc); n != 1 {
		t.Errorf("hard break count = %d, want the original 1", n)
	}
	if e.History.CanUndo(e.Author) {
		t.Error("read-only Enter recorded an undo entry")
	}
	assertHardBreakEditInvariants(t, e.Doc)
}
