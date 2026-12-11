package editors

import (
	"strings"
	"testing"
)

// Atomic-block edit rules: splits and merges go around embed-only blocks
// (tables, images, raw payloads), never through them. These are
// regression tests — joins across a table used to inject the embed's
// U+FFFC slot into prose or drop the table, and Enter on one minted a
// text run holding the slot char.

func tableDoc() *Editor {
	e := NewEditorFromSource("e", "before\n\n| a |\n| --- |\n| b |\n\nafter", MarkdownFlavor{})
	return e
}

func tableParaID(e *Editor) string {
	for _, ch := range e.Doc.Children() {
		if blockIsAtomic(ch) {
			return ch.NodeID()
		}
	}
	return ""
}

func TestAtomic_EnterAfterTableInsertsParagraph(t *testing.T) {
	e := tableDoc()
	defer e.Close()
	id := tableParaID(e)
	if id == "" {
		t.Fatal("no atomic table block parsed")
	}
	var embedID string
	for _, leaf := range LeavesInOrder(e.Doc) {
		if _, ok := leaf.(*EmbedNode); ok && BlockOf(e.Doc, leaf.NodeID()).NodeID() == id {
			embedID = leaf.NodeID()
		}
	}
	before := e.Source()
	e.SplitNode(Position{NodeID: embedID, Offset: 1})
	got := e.Source()
	if strings.Contains(got, "￼") {
		t.Fatalf("U+FFFC leaked after Enter on table: %q", got)
	}
	if !strings.Contains(got, "| a |") {
		t.Fatalf("table shed after Enter:\n  before: %q\n  got:    %q", before, got)
	}
	// An empty paragraph now separates the table from "after".
	blocks := e.Doc.Children()
	if len(blocks) != 4 {
		t.Fatalf("expected 4 blocks after Enter, got %d: %q", len(blocks), got)
	}
}

func TestAtomic_EnterAtTableStartInsertsBefore(t *testing.T) {
	e := tableDoc()
	defer e.Close()
	var embedID string
	for _, leaf := range LeavesInOrder(e.Doc) {
		if _, ok := leaf.(*EmbedNode); ok {
			embedID = leaf.NodeID()
			break
		}
	}
	e.SplitNode(Position{NodeID: embedID, Offset: 0})
	blocks := e.Doc.Children()
	if len(blocks) != 4 {
		t.Fatalf("expected 4 blocks, got %d: %q", len(blocks), e.Source())
	}
	if blockIsAtomic(blocks[1]) || !blockIsAtomic(blocks[2]) {
		t.Fatalf("expected fresh paragraph before the table: %q", e.Source())
	}
}

func TestAtomic_BackspaceJoinAcrossTableIsNoOp(t *testing.T) {
	e := tableDoc()
	defer e.Close()
	before := e.Source()
	// Caret at offset 0 of "after": a join would fold the table into text.
	var afterID string
	for _, leaf := range LeavesInOrder(e.Doc) {
		if leaf.Text() == "after" {
			afterID = leaf.NodeID()
		}
	}
	e.JoinNodes(afterID)
	if got := e.Source(); got != before {
		t.Fatalf("join across table mutated the doc:\n  before: %q\n  got:    %q", before, got)
	}
}

func TestAtomic_DeleteJoinsUpToTableIsNoOp(t *testing.T) {
	e := tableDoc()
	defer e.Close()
	before := e.Source()
	// Forward-delete path: joining the table block up into "before".
	id := tableParaID(e)
	var firstLeaf string
	for _, leaf := range LeavesInOrder(e.Doc) {
		if BlockOf(e.Doc, leaf.NodeID()).NodeID() == id {
			firstLeaf = leaf.NodeID()
			break
		}
	}
	e.JoinNodes(firstLeaf)
	if got := e.Source(); got != before {
		t.Fatalf("forward join into table mutated the doc:\n  before: %q\n  got:    %q", before, got)
	}
}

func TestAtomic_SelectAcrossTableRemovesItCleanly(t *testing.T) {
	e := tableDoc()
	defer e.Close()
	var beforeID, afterID string
	var beforeLen int
	for _, leaf := range LeavesInOrder(e.Doc) {
		switch leaf.Text() {
		case "before":
			beforeID = leaf.NodeID()
			beforeLen = leaf.RuneCount()
		case "after":
			afterID = leaf.NodeID()
		}
	}
	e.DeleteRange(Range{
		Anchor: Position{NodeID: beforeID, Offset: beforeLen},
		Focus:  Position{NodeID: afterID, Offset: 0},
	})
	got := e.Source()
	if strings.Contains(got, "|") || strings.Contains(got, "￼") {
		t.Fatalf("table delete left residue: %q", got)
	}
	if got != "beforeafter" {
		t.Fatalf("select-delete across table: got %q want %q", got, "beforeafter")
	}
}

func TestAtomic_MergeMovesEmbedsWhole(t *testing.T) {
	e := NewEditorFromSource("e", "before\n\nhead ![alt](u.png) tail\n\nafter", MarkdownFlavor{})
	defer e.Close()
	var beforeID string
	var tailID string
	for _, leaf := range LeavesInOrder(e.Doc) {
		switch leaf.Text() {
		case "before":
			beforeID = leaf.NodeID()
		case " tail":
			tailID = leaf.NodeID()
		}
	}
	if beforeID == "" || tailID == "" {
		t.Fatalf("setup leaves missing: %q", e.Source())
	}
	beforeLen := 0
	if l := FindNode(e.Doc, beforeID); l != nil {
		beforeLen = l.RuneCount()
	}
	// End mid-tail so the image paragraph survives as the merge source:
	// its embed must move whole, not melt into a U+FFFC run.
	e.DeleteRange(Range{
		Anchor: Position{NodeID: beforeID, Offset: beforeLen},
		Focus:  Position{NodeID: tailID, Offset: 2},
	})
	got := e.Source()
	if strings.Contains(got, "￼") {
		t.Fatalf("merge injected U+FFFC: %q", got)
	}
	if !strings.Contains(got, "![alt](u.png)") {
		t.Fatalf("merge dropped the image embed: %q", got)
	}
}

func TestAtomic_OpSplitOnEmbedFails(t *testing.T) {
	e := tableDoc()
	defer e.Close()
	var embedID string
	for _, leaf := range LeavesInOrder(e.Doc) {
		if _, ok := leaf.(*EmbedNode); ok {
			embedID = leaf.NodeID()
			break
		}
	}
	op := &OpSplitNode{LeafID: embedID, Offset: 1, NewBlockID: "nb", NewLeafID: "nl"}
	if err := op.Apply(e.Doc); err == nil {
		t.Fatal("OpSplitNode on an embed leaf should fail, not mint U+FFFC text")
	}
}

func TestBlockIsAtomic(t *testing.T) {
	if blockIsAtomic(nil) {
		t.Error("nil is not atomic")
	}
	if blockIsAtomic(NewParagraphNode()) {
		t.Error("childless paragraph is not atomic")
	}
	text := NewParagraphNode()
	text.AppendChild(NewTextRunNode("hi"))
	if blockIsAtomic(text) {
		t.Error("text paragraph is not atomic")
	}
	mixed := NewParagraphNode()
	mixed.AppendChild(NewTextRunNode("hi "))
	mixed.AppendChild(NewEmbedNode(nil))
	if blockIsAtomic(mixed) {
		t.Error("mixed paragraph is not atomic")
	}
	atom := NewParagraphNode()
	atom.AppendChild(newTableEmbed([]string{"a"}, [][]string{{"b"}}, nil))
	if !blockIsAtomic(atom) {
		t.Error("embed-only paragraph should be atomic")
	}
	raw := NewParagraphNode()
	raw.AppendChild(newRawEmbed("html", "<div/>"))
	if !blockIsAtomic(raw) {
		t.Error("raw-only paragraph should be atomic")
	}
}
