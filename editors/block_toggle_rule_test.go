package editors

import "testing"

func canonRule(s string) string {
	return MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(s))
}

func TestToggleRule_InsertAndRemove(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()

	e.ToggleRule()
	if got, want := e.Source(), canonRule("a\n\n---\n\nb"); got != want {
		t.Fatalf("after insert: source = %q, want %q", got, want)
	}
	if !ruleAfterCaretBlock(e) {
		t.Fatal("after insert: ruleAfterCaretBlock = false, want true")
	}

	e.ToggleRule()
	if got, want := e.Source(), canonRule("a\n\nb"); got != want {
		t.Fatalf("after remove: source = %q, want %q", got, want)
	}
	if ruleAfterCaretBlock(e) {
		t.Fatal("after remove: ruleAfterCaretBlock = true, want false")
	}
}

func TestToggleRule_LastBlockGetsParagraph(t *testing.T) {
	e := NewEditorFromSource("e", "a", MarkdownFlavor{})
	defer e.Close()

	e.ToggleRule()
	kids := e.Doc.Children()
	if len(kids) != 3 {
		t.Fatalf("after insert: got %d document children, want 3", len(kids))
	}
	if _, ok := kids[0].(*ParagraphNode); !ok {
		t.Fatalf("after insert: child 0 = %T, want *ParagraphNode", kids[0])
	}
	if _, ok := kids[1].(*ThematicBreakNode); !ok {
		t.Fatalf("after insert: child 1 = %T, want *ThematicBreakNode", kids[1])
	}
	last, ok := kids[2].(*ParagraphNode)
	if !ok {
		t.Fatalf("after insert: child 2 = %T, want *ParagraphNode", kids[2])
	}
	runs := last.Children()
	if len(runs) != 1 {
		t.Fatalf("trailing paragraph holds %d children, want 1", len(runs))
	}
	run, ok := runs[0].(*TextRunNode)
	if !ok || run.Text() != "" {
		t.Fatalf("trailing paragraph child = %T %q, want an empty *TextRunNode", runs[0], runs[0].Text())
	}

	e.ToggleRule()
	kids = e.Doc.Children()
	if len(kids) != 1 {
		t.Fatalf("after remove: got %d document children, want 1", len(kids))
	}
	if _, ok := kids[0].(*ParagraphNode); !ok {
		t.Fatalf("after remove: child 0 = %T, want *ParagraphNode", kids[0])
	}
}

func TestToggleRule_UsesTopLevelBlock(t *testing.T) {
	e := NewEditorFromSource("e", "- x\n- y\n\nz", MarkdownFlavor{})
	defer e.Close()

	e.ToggleRule()
	kids := e.Doc.Children()
	if len(kids) != 3 {
		t.Fatalf("after insert: got %d document children, want 3", len(kids))
	}
	if _, ok := kids[0].(*ListNode); !ok {
		t.Fatalf("child 0 = %T, want the caret's top-level *ListNode", kids[0])
	}
	if _, ok := kids[1].(*ThematicBreakNode); !ok {
		t.Fatalf("the document child directly after the list = %T, want *ThematicBreakNode", kids[1])
	}
}

func TestToggleRule_OneUndoEach(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()

	before := e.Source()
	e.ToggleRule()
	inserted := e.Source()
	if inserted != canonRule("a\n\n---\n\nb") {
		t.Fatalf("after insert: source = %q", inserted)
	}
	if !e.Undo() {
		t.Fatal("undo after insert returned false")
	}
	if got := e.Source(); got != before {
		t.Fatalf("undo after insert: source = %q, want %q", got, before)
	}

	e.ToggleRule()
	if got := e.Source(); got != inserted {
		t.Fatalf("re-insert: source = %q, want %q", got, inserted)
	}
	e.ToggleRule()
	if got := e.Source(); got != before {
		t.Fatalf("remove: source = %q, want %q", got, before)
	}
	if !e.Undo() {
		t.Fatal("undo after remove returned false")
	}
	if got := e.Source(); got != inserted {
		t.Fatalf("undo after remove: source = %q, want %q", got, inserted)
	}
}

func TestToggleRule_ReadOnlyDoesNothing(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)

	before := e.Source()
	e.ToggleRule()
	if got := e.Source(); got != before {
		t.Fatalf("read-only insert changed source to %q", got)
	}
	if len(e.Doc.Children()) != 2 {
		t.Fatalf("read-only insert changed document to %d children, want 2", len(e.Doc.Children()))
	}

	r := NewEditorFromSource("e", "a\n\n---\n\nb", MarkdownFlavor{})
	defer r.Close()
	r.SetEditable(false)
	beforeRule := r.Source()
	r.ToggleRule()
	if got := r.Source(); got != beforeRule {
		t.Fatalf("read-only remove changed source to %q", got)
	}
	if !ruleAfterCaretBlock(r) {
		t.Fatal("read-only remove dropped the rule")
	}
}
