package editors

import "testing"

// A mark on a word, and typing with a mark pending, are one step to undo each.
func TestMarkIsOneUndoStep(t *testing.T) {
	e := NewEditorFromSource("e", "onetwothree.", MarkdownFlavor{})
	id := LeavesInOrder(e.Doc)[0].NodeID()
	is := func(what, want string) {
		t.Helper()
		if got := e.Source(); got != want {
			t.Fatalf("%s: %q, want %q", what, got, want)
		}
	}
	e.ApplyMark(Range{Anchor: Position{NodeID: id, Offset: 3}, Focus: Position{NodeID: id, Offset: 6}}, "bold", true)
	is("marked", "one**two**three.")
	e.Undo()
	is("undone", "onetwothree.")
	e.Redo()
	is("redone", "one**two**three.")
	e.Undo()

	id = LeavesInOrder(e.Doc)[0].NodeID()
	e.Selection = Range{Anchor: Position{NodeID: id, Offset: 3}, Focus: Position{NodeID: id, Offset: 3}}
	e.insertTextWithMarks(e.Selection.Focus, "x", map[string]bool{"bold": true})
	is("typed", "one**x**twothree.")
	e.Undo()
	is("typing undone", "onetwothree.")
}
