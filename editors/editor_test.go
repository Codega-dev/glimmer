package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestEditor_Smoke(t *testing.T) {
	smokeTest(t, "Editor", NewEditor("e", PlainTextFlavor{}))
}

func TestEditor_FromSource(t *testing.T) {
	e := NewEditorFromSource("e", "hello\nworld", PlainTextFlavor{})
	if got := e.Source(); got != "hello\nworld" {
		t.Fatalf("source roundtrip: got %q want %q", got, "hello\nworld")
	}
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) != 2 {
		t.Fatalf("expected 2 leaves, got %d", len(leaves))
	}
	if leaves[0].Text() != "hello" || leaves[1].Text() != "world" {
		t.Fatalf("leaf texts wrong: %q / %q", leaves[0].Text(), leaves[1].Text())
	}
}

func TestEditor_InsertText(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	leaves := LeavesInOrder(e.Doc)
	first := leaves[0]
	e.Selection = Range{
		Anchor: Position{NodeID: first.NodeID(), Offset: 1},
		Focus:  Position{NodeID: first.NodeID(), Offset: 1},
	}
	e.InsertText(e.Selection.Focus, "XY")
	if got := e.Source(); got != "aXYbc" {
		t.Fatalf("after insert: %q", got)
	}
	if e.Selection.Focus.Offset != 3 {
		t.Fatalf("caret should advance to offset 3, got %d", e.Selection.Focus.Offset)
	}
}

func TestEditor_DeleteRange(t *testing.T) {
	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	leaf := LeavesInOrder(e.Doc)[0]
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 1},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 4},
	})
	if got := e.Source(); got != "aef" {
		t.Fatalf("after delete: %q", got)
	}
	if e.Selection.Focus.Offset != 1 {
		t.Fatalf("caret should be at offset 1, got %d", e.Selection.Focus.Offset)
	}
}

func TestEditor_DeleteRange_CrossLeaf(t *testing.T) {
	// Two-line cross-leaf delete: select from offset 2 of line 1 to
	// offset 2 of line 2. Result should fuse the surviving prefix
	// + suffix into a single line "abij".
	e := NewEditorFromSource("e", "abcdef\nghij", PlainTextFlavor{})
	leaves := LeavesInOrder(e.Doc)
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 2},
		Focus:  Position{NodeID: leaves[1].NodeID(), Offset: 2},
	})
	if got := e.Source(); got != "abij" {
		t.Fatalf("after cross-leaf delete: %q want %q", got, "abij")
	}
	// Caret lands at the original start offset (2) inside the
	// surviving (joined) start leaf.
	if e.Selection.Focus.Offset != 2 {
		t.Fatalf("caret offset: %d want 2", e.Selection.Focus.Offset)
	}
}

func TestEditor_DeleteRange_CrossLeaf_WithInteriorLines(t *testing.T) {
	// Three-line span with one interior block that gets removed.
	e := NewEditorFromSource("e", "alpha\nbeta\ngamma", PlainTextFlavor{})
	leaves := LeavesInOrder(e.Doc)
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 2},
		Focus:  Position{NodeID: leaves[2].NodeID(), Offset: 3},
	})
	if got := e.Source(); got != "alma" {
		t.Fatalf("got %q want %q", got, "alma")
	}
}

func TestEditor_DeleteRange_CrossLeaf_UndoRestores(t *testing.T) {
	src := "abcdef\nghij\nklmn"
	e := NewEditorFromSource("e", src, PlainTextFlavor{})
	leaves := LeavesInOrder(e.Doc)
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 3},
		Focus:  Position{NodeID: leaves[2].NodeID(), Offset: 1},
	})
	// Undo should peel off every constituent op: join, removes,
	// trims — and end at the original source.
	for i := 0; i < 6; i++ {
		e.Undo()
		if e.Source() == src {
			return
		}
	}
	t.Fatalf("after Undo loop, source = %q want %q", e.Source(), src)
}

func TestEditor_SplitNode(t *testing.T) {
	e := NewEditorFromSource("e", "abcdef", PlainTextFlavor{})
	leaf := LeavesInOrder(e.Doc)[0]
	e.SplitNode(Position{NodeID: leaf.NodeID(), Offset: 3})
	if got := e.Source(); got != "abc\ndef" {
		t.Fatalf("after split: %q", got)
	}
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) != 2 || leaves[0].Text() != "abc" || leaves[1].Text() != "def" {
		t.Fatalf("split produced wrong leaves: %d, %q/%q", len(leaves),
			leaves[0].Text(), leaves[1].Text())
	}
}

func TestEditor_JoinNodes(t *testing.T) {
	e := NewEditorFromSource("e", "abc\ndef", PlainTextFlavor{})
	leaves := LeavesInOrder(e.Doc)
	e.JoinNodes(leaves[1].NodeID())
	if got := e.Source(); got != "abcdef" {
		t.Fatalf("after join: %q", got)
	}
	// Caret should land at the boundary (offset 3 in the merged leaf).
	if e.Selection.Focus.Offset != 3 {
		t.Fatalf("caret should be at offset 3 after join, got %d", e.Selection.Focus.Offset)
	}
}

func TestEditor_UndoRedo(t *testing.T) {
	e := NewEditorFromSource("e", "abc", PlainTextFlavor{})
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 3},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 3},
	}
	e.InsertText(e.Selection.Focus, "XYZ")
	if got := e.Source(); got != "abcXYZ" {
		t.Fatalf("after insert: %q", got)
	}
	e.Undo()
	if got := e.Source(); got != "abc" {
		t.Fatalf("after undo: %q want %q", got, "abc")
	}
}

func TestEditor_KeymapBackspaceJoinsParagraphs(t *testing.T) {
	e := NewEditorFromSource("e", "abc\ndef", PlainTextFlavor{})
	// Place caret at the start of the second leaf.
	leaves := LeavesInOrder(e.Doc)
	e.Selection = Range{
		Anchor: Position{NodeID: leaves[1].NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaves[1].NodeID(), Offset: 0},
	}
	// Simulate Backspace via the keymap.
	if !defaultEditorKeymap.Match(core.KeyBackspace, 0, e) {
		t.Fatalf("backspace binding not matched")
	}
	if got := e.Source(); got != "abcdef" {
		t.Fatalf("after backspace at start: %q", got)
	}
}

// TestOpInsertText_Roundtrip verifies the inverse-then-apply identity.
func TestOpInsertText_Roundtrip(t *testing.T) {
	flavor := PlainTextFlavor{}
	doc := flavor.Parse("abc")
	leaf := LeavesInOrder(doc)[0]
	op := &OpInsertText{
		NodeID:   leaf.NodeID(),
		Offset:   1,
		Text:     "X",
		AuthorID: "test",
		Stamp:    1,
	}
	inverse := op.Inverse(doc)
	if err := op.Apply(doc); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got := flavor.Serialize(doc); got != "aXbc" {
		t.Fatalf("apply produced %q", got)
	}
	if err := inverse.Apply(doc); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	if got := flavor.Serialize(doc); got != "abc" {
		t.Fatalf("inverse should restore: %q", got)
	}
}

func TestOpDeleteRange_Roundtrip(t *testing.T) {
	flavor := PlainTextFlavor{}
	doc := flavor.Parse("abcdef")
	leaf := LeavesInOrder(doc)[0]
	op := &OpDeleteRange{
		Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 1},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: 4},
		},
		AuthorID: "test",
		Stamp:    1,
	}
	inverse := op.Inverse(doc)
	if err := op.Apply(doc); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got := flavor.Serialize(doc); got != "aef" {
		t.Fatalf("apply produced %q", got)
	}
	if err := inverse.Apply(doc); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	if got := flavor.Serialize(doc); got != "abcdef" {
		t.Fatalf("inverse should restore: %q", got)
	}
}

func TestOpSplitNode_Roundtrip(t *testing.T) {
	flavor := PlainTextFlavor{}
	doc := flavor.Parse("abcdef")
	leaf := LeavesInOrder(doc)[0]
	op := &OpSplitNode{
		LeafID:     leaf.NodeID(),
		Offset:     3,
		NewBlockID: nextNodeID(),
		NewLeafID:  nextNodeID(),
		AuthorID:   "test",
		Stamp:      1,
	}
	inverse := op.Inverse(doc)
	if err := op.Apply(doc); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if got := flavor.Serialize(doc); got != "abc\ndef" {
		t.Fatalf("apply produced %q", got)
	}
	if err := inverse.Apply(doc); err != nil {
		t.Fatalf("apply inverse: %v", err)
	}
	if got := flavor.Serialize(doc); got != "abcdef" {
		t.Fatalf("inverse should restore: %q", got)
	}
}

func TestNodeID_Unique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id := nextNodeID()
		if seen[id] {
			t.Fatalf("duplicate id %q", id)
		}
		seen[id] = true
	}
}

func TestPosition_NextPrev(t *testing.T) {
	doc := PlainTextFlavor{}.Parse("ab\ncd")
	leaves := LeavesInOrder(doc)
	if len(leaves) != 2 {
		t.Fatalf("expected 2 leaves, got %d", len(leaves))
	}
	start := Position{NodeID: leaves[0].NodeID(), Offset: 0}
	one := NextPosition(doc, start)
	if one.Offset != 1 || one.NodeID != leaves[0].NodeID() {
		t.Fatalf("next from start: %+v", one)
	}
	two := NextPosition(doc, one)
	if two.Offset != 2 || two.NodeID != leaves[0].NodeID() {
		t.Fatalf("next from offset 1: %+v", two)
	}
	// At end of leaf 0; next should jump to start of leaf 1.
	three := NextPosition(doc, two)
	if three.NodeID != leaves[1].NodeID() || three.Offset != 0 {
		t.Fatalf("next from end of leaf 0: %+v want leaf1 offset 0", three)
	}
	// Prev from leaf 1 offset 0 should jump to end of leaf 0.
	back := PrevPosition(doc, three)
	if back.NodeID != leaves[0].NodeID() || back.Offset != 2 {
		t.Fatalf("prev from leaf1 offset 0: %+v want leaf0 offset 2", back)
	}
}

func TestPlainTextFlavor_Roundtrip(t *testing.T) {
	flavor := PlainTextFlavor{}
	cases := []string{
		"",
		"hello",
		"hello\nworld",
		"line1\nline2\nline3",
	}
	for _, src := range cases {
		doc := flavor.Parse(src)
		got := flavor.Serialize(doc)
		if got != src {
			t.Errorf("roundtrip: %q -> %q", src, got)
		}
	}
}
