package editors

import (
	"testing"
)

func canonCode(s string) string {
	return MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(s))
}

func TestToggleCodeBlock_ParagraphRoundTrip(t *testing.T) {
	e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
	defer e.Close()
	e.ToggleCodeBlock()
	if !codeBlockActiveAtCaret(e) {
		t.Fatal("expected code block active at caret")
	}
	if got := e.Source(); got != canonCode("```\nabc\n```") {
		t.Fatalf("after convert: got %q want %q", got, canonCode("```\nabc\n```"))
	}
	e.ToggleCodeBlock()
	if got := e.Source(); got != canonCode("abc") {
		t.Fatalf("after unconvert: got %q want %q", got, canonCode("abc"))
	}
}

func TestToggleCodeBlock_ParagraphsMakeOneBlock(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()
	startLeaf := LeavesInOrder(blocks[0])[0]
	endLeaf := LeavesInOrder(blocks[len(blocks)-1])[0]
	e.Selection = Range{
		Anchor: Position{NodeID: startLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: endLeaf.NodeID(), Offset: endLeaf.RuneCount()},
	}
	e.ToggleCodeBlock()
	if got := e.Source(); got != canonCode("```\na\nb\n```") {
		t.Fatalf("after convert: got %q want %q", got, canonCode("```\na\nb\n```"))
	}
	e.ToggleCodeBlock()
	if got := e.Source(); got != canonCode("a\n\nb") {
		t.Fatalf("after unconvert: got %q want %q", got, canonCode("a\n\nb"))
	}
}

func TestToggleCodeBlock_MarksDropped(t *testing.T) {
	e := NewEditorFromSource("e", "**a** b", MarkdownFlavor{})
	defer e.Close()
	e.ToggleCodeBlock()
	if got := e.Source(); got != canonCode("```\na b\n```") {
		t.Fatalf("got %q want %q", got, canonCode("```\na b\n```"))
	}
}

func TestToggleCodeBlock_InfoDroppedOnUnconvert(t *testing.T) {
	e := NewEditorFromSource("e", "```go\nx\n```", MarkdownFlavor{})
	defer e.Close()
	e.ToggleCodeBlock()
	if got := e.Source(); got != canonCode("x") {
		t.Fatalf("got %q want %q", got, canonCode("x"))
	}
}

func TestToggleCodeBlock_RefusesEmbeds(t *testing.T) {
	e := NewEditorFromSource("e", "![i](u.png)", MarkdownFlavor{})
	defer e.Close()
	before := e.Source()
	e.ToggleCodeBlock()
	if got := e.Source(); got != before {
		t.Fatalf("changed: got %q want %q", got, before)
	}
}

func TestToggleCodeBlock_RefusesMixedParents(t *testing.T) {
	e := NewEditorFromSource("e", "- a\n\nb", MarkdownFlavor{})
	defer e.Close()
	// find a leaf in the list item and the trailing paragraph
	var listLeaf, paraLeaf Node
	for _, l := range LeavesInOrder(e.Doc) {
		if listLeaf == nil {
			listLeaf = l
			continue
		}
	}
	// last leaf
	leaves := LeavesInOrder(e.Doc)
	listLeaf = leaves[0]
	paraLeaf = leaves[len(leaves)-1]
	e.Selection = Range{
		Anchor: Position{NodeID: listLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: paraLeaf.NodeID(), Offset: paraLeaf.RuneCount()},
	}
	before := e.Source()
	e.ToggleCodeBlock()
	if got := e.Source(); got != before {
		t.Fatalf("changed: got %q want %q", got, before)
	}
}

func TestToggleCodeBlock_OneUndoEach(t *testing.T) {
	// convert
	e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
	defer e.Close()
	before := e.Source()
	e.ToggleCodeBlock()
	e.Undo()
	if got := e.Source(); got != before {
		t.Fatalf("convert undo: got %q want %q", got, before)
	}

	// unconvert
	e2 := NewEditorFromSource("e2", "```go\nx\n```", MarkdownFlavor{})
	defer e2.Close()
	before2 := e2.Source()
	e2.ToggleCodeBlock()
	e2.Undo()
	if got := e2.Source(); got != before2 {
		t.Fatalf("unconvert undo: got %q want %q", got, before2)
	}
}

func TestToggleCodeBlock_ReadOnlyDoesNothing(t *testing.T) {
	e := NewEditorFromSource("e", "abc", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	before := e.Source()
	e.ToggleCodeBlock()
	if got := e.Source(); got != before {
		t.Fatalf("changed: got %q want %q", got, before)
	}
}
