package editors

import "testing"

// Enter in a paragraph of several runs must take everything after the caret
// to the new paragraph, in order, and one undo must put it all back.
func TestSplitNode_TakesTheRestOfTheParagraph(t *testing.T) {
	const src = "aa bb **cc** dd"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.SplitNode(Position{NodeID: leaf.NodeID(), Offset: 3})
	if got, want := e.Source(), "aa \n\nbb **cc** dd"; got != want {
		t.Fatalf("Enter gave %q, want %q", got, want)
	}
	e.Undo()
	if got := e.Source(); got != src {
		t.Fatalf("undo gave %q, want %q", got, src)
	}
	e.Redo()
	if got, want := e.Source(), "aa \n\nbb **cc** dd"; got != want {
		t.Fatalf("redo gave %q, want %q", got, want)
	}
}
