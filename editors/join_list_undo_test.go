package editors

import "testing"

// Backspace behind a list puts the paragraph at the end of its last item, and undo
// puts it back.
func TestJoinBehindAListIsUndone(t *testing.T) {
	const src = "- one\n\ntwo **b**"
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	e.JoinNodes(LeavesInOrder(e.Doc)[1].NodeID())
	if got := e.Source(); got != "- onetwo **b**" {
		t.Fatalf("joined: %q", got)
	}
	e.Undo()
	if got := e.Source(); got != src {
		t.Errorf("undone: %q", got)
	}
}
