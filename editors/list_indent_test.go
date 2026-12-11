package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// caretInLeaf parks the collapsed caret at offset 1 of leaf.
func caretInLeaf(e *Editor, leaf Node) {
	p := Position{NodeID: leaf.NodeID(), Offset: 1}
	e.Selection = Range{Anchor: p, Focus: p}
}

// topList returns the document's first block as a *ListNode (helper for the
// indent tests, which all start from a single top-level list).
func topList(t *testing.T, e *Editor) *ListNode {
	t.Helper()
	kids := e.Doc.Children()
	if len(kids) == 0 {
		t.Fatal("doc has no blocks")
	}
	ln, ok := kids[0].(*ListNode)
	if !ok {
		t.Fatalf("first block is %T, want *ListNode", kids[0])
	}
	return ln
}

// TestIndentListItem_CreatesSubBullet is the regression for "sub bullets don't
// work; Tab escapes the editor." Tab on a non-first item nests it under the
// previous item as a sub-list, and the gesture round-trips to nested markdown.
func TestIndentListItem_CreatesSubBullet(t *testing.T) {
	e := NewEditorFromSource("e", "- a\n- b", MarkdownFlavor{})
	defer e.Close()

	leaves := LeavesInOrder(e.Doc) // [a, b]
	if len(leaves) != 2 {
		t.Fatalf("expected 2 leaves, got %d", len(leaves))
	}
	caretInLeaf(e, leaves[1]) // into "b"

	// Route through the flavor keymap exactly as OnKeyDown does. Match returns
	// true → handled → focus stays in the editor (no escape).
	if !e.Flavor.Keymap().Match(core.KeyTab, 0, e) {
		t.Fatal("Tab in the second item was not handled (would escape the editor)")
	}

	list := topList(t, e)
	if len(list.Children()) != 1 {
		t.Fatalf("top list should have 1 item after indent, got %d", len(list.Children()))
	}
	itemA, ok := list.Children()[0].(*ListItemNode)
	if !ok {
		t.Fatalf("top item is %T, want *ListItemNode", list.Children()[0])
	}
	sub, ok := trailingSubList(itemA, false)
	if !ok {
		t.Fatal("item 'a' has no trailing sub-list after indent")
	}
	if len(sub.Children()) != 1 {
		t.Fatalf("sub-list should hold the indented item, got %d children", len(sub.Children()))
	}

	if got, want := e.Source(), "- a\n  - b"; got != want {
		t.Errorf("nested markdown round-trip:\n got %q\nwant %q", got, want)
	}
}

// TestIndentListItem_FirstItemFallsThrough verifies Tab on the first item is
// NOT consumed (nothing to nest under), so focus traversal still works there.
func TestIndentListItem_FirstItemFallsThrough(t *testing.T) {
	e := NewEditorFromSource("e", "- a\n- b", MarkdownFlavor{})
	defer e.Close()
	caretInLeaf(e, LeavesInOrder(e.Doc)[0]) // into "a"

	if e.Flavor.Keymap().Match(core.KeyTab, 0, e) {
		t.Error("Tab on the first item should fall through (return false), not indent")
	}
}

// TestOutdentListItem_PromotesBackToParentLevel verifies Shift+Tab reverses an
// indent: the nested item returns to the top list right after its parent.
func TestOutdentListItem_PromotesBackToParentLevel(t *testing.T) {
	e := NewEditorFromSource("e", "- a\n  - b", MarkdownFlavor{})
	defer e.Close()

	// Caret into the nested "b".
	leaves := LeavesInOrder(e.Doc)
	caretInLeaf(e, leaves[len(leaves)-1])

	if !e.Flavor.Keymap().Match(core.KeyTab, core.ModShift, e) {
		t.Fatal("Shift+Tab on a nested item was not handled")
	}
	if got, want := e.Source(), "- a\n- b"; got != want {
		t.Errorf("outdent round-trip:\n got %q\nwant %q", got, want)
	}
}

// TestOutdentListItem_TopLevelFallsThrough verifies Shift+Tab on a top-level
// item (not nested) falls through rather than trapping the key.
func TestOutdentListItem_TopLevelFallsThrough(t *testing.T) {
	e := NewEditorFromSource("e", "- a\n- b", MarkdownFlavor{})
	defer e.Close()
	caretInLeaf(e, LeavesInOrder(e.Doc)[1])

	if e.Flavor.Keymap().Match(core.KeyTab, core.ModShift, e) {
		t.Error("Shift+Tab on a top-level item should fall through")
	}
}

// TestIndentListItem_UndoRestores verifies the nesting is one undo step.
func TestIndentListItem_UndoRestores(t *testing.T) {
	e := NewEditorFromSource("e", "- a\n- b", MarkdownFlavor{})
	defer e.Close()
	caretInLeaf(e, LeavesInOrder(e.Doc)[1])
	if !e.indentListItemAtCaret() {
		t.Fatal("indent failed")
	}
	if e.Source() != "- a\n  - b" {
		t.Fatalf("after indent: %q", e.Source())
	}
	e.Undo()
	if got, want := e.Source(), "- a\n- b"; got != want {
		t.Errorf("after undo:\n got %q\nwant %q", got, want)
	}
}
