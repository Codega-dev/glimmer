package editors

import (
	"strings"
	"testing"
)

func atomicMutationEditor(t *testing.T, kids ...Node) (*Editor, *ParagraphNode) {
	t.Helper()
	p := inlinePara(kids...)
	e := newInlineLeafEditor(t, p)
	return e, p
}

// atomicChildSummary renders the paragraph's direct children as a compact
// string so a test can assert the exact leaf sequence.
func atomicChildSummary(n Node) string {
	parts := make([]string, 0, len(n.Children()))
	for _, ch := range n.Children() {
		switch {
		case isHardBreak(ch):
			parts = append(parts, "<br>")
		case isTextRun(ch):
			parts = append(parts, ch.Text())
		default:
			if _, ok := ch.(*EmbedNode); ok {
				parts = append(parts, "<embed>")
			} else {
				parts = append(parts, "<"+ch.Type()+">")
			}
		}
	}
	return strings.Join(parts, "|")
}

func atomicChildSnapshot(n Node) string {
	var b strings.Builder
	for _, ch := range n.Children() {
		b.WriteString(ch.NodeID())
		b.WriteByte('|')
		b.WriteString(ch.Type())
		b.WriteByte('|')
		b.WriteString(ch.Text())
		b.WriteByte(';')
	}
	return b.String()
}

func TestTypingAtInlineEmbedEdgeKeepsText(t *testing.T) {
	t.Run("offset 0 inserts before the embed", func(t *testing.T) {
		before := NewTextRunNode("aa")
		emb := inlineEmbed()
		after := NewTextRunNode("bb")
		e, p := atomicMutationEditor(t, before, emb, after)

		e.InsertText(Position{NodeID: emb.NodeID(), Offset: 0}, "X")

		if got, want := atomicChildSummary(p), "aaX|<embed>|bb"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		if e.Selection.Focus.NodeID != before.NodeID() || e.Selection.Focus.Offset != 3 {
			t.Fatalf("caret = %+v, want %s:3", e.Selection.Focus, before.NodeID())
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("offset 1 inserts after the embed", func(t *testing.T) {
		before := NewTextRunNode("aa")
		emb := inlineEmbed()
		after := NewTextRunNode("bb")
		e, p := atomicMutationEditor(t, before, emb, after)

		e.InsertText(Position{NodeID: emb.NodeID(), Offset: 1}, "Y")

		if got, want := atomicChildSummary(p), "aa|<embed>|Ybb"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		if e.Selection.Focus.NodeID != after.NodeID() || e.Selection.Focus.Offset != 1 {
			t.Fatalf("caret = %+v, want %s:1", e.Selection.Focus, after.NodeID())
		}
		assertInlineLeafInvariants(t, e)
	})
}

func TestInsertTextAtEmbedWithNoRunCreatesOne(t *testing.T) {
	t.Run("copies the nearest text run's attrs", func(t *testing.T) {
		before := NewTextRunNode("aa")
		before.SetAttr("bold", true)
		emb := inlineEmbed()
		e, p := atomicMutationEditor(t, before, emb)

		e.InsertText(Position{NodeID: emb.NodeID(), Offset: 1}, "X")

		if got, want := atomicChildSummary(p), "aa|<embed>|X"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		kids := p.Children()
		if len(kids) != 3 {
			t.Fatalf("children = %d, want 3", len(kids))
		}
		run, ok := kids[2].(*TextRunNode)
		if !ok {
			t.Fatalf("last child = %T, want *TextRunNode", kids[2])
		}
		if bold, _ := run.Attr("bold").(bool); !bold {
			t.Fatalf("created run attrs = %v, want bold inherited", run.Attrs())
		}
		if e.Selection.Focus.NodeID != run.NodeID() || e.Selection.Focus.Offset != 1 {
			t.Fatalf("caret = %+v, want %s:1", e.Selection.Focus, run.NodeID())
		}
	})

	t.Run("block with no text run carries no attrs", func(t *testing.T) {
		emb := inlineEmbed()
		other := inlineEmbed()
		e, p := atomicMutationEditor(t, emb, other)

		e.InsertText(Position{NodeID: emb.NodeID(), Offset: 0}, "hi")

		if got, want := atomicChildSummary(p), "hi|<embed>|<embed>"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		run, ok := p.Children()[0].(*TextRunNode)
		if !ok {
			t.Fatalf("first child = %T, want *TextRunNode", p.Children()[0])
		}
		if len(run.Attrs()) != 0 {
			t.Fatalf("created run attrs = %v, want none", run.Attrs())
		}
		if e.Selection.Focus.NodeID != run.NodeID() || e.Selection.Focus.Offset != 2 {
			t.Fatalf("caret = %+v, want %s:2", e.Selection.Focus, run.NodeID())
		}
	})
}

func TestSelectionAcrossHardBreakDeletesIt(t *testing.T) {
	a := NewTextRunNode("aaa")
	br := NewHardBreakNode()
	b := NewTextRunNode("bbb")
	e, p := atomicMutationEditor(t, a, br, b)

	e.DeleteRange(Range{
		Anchor: Position{NodeID: a.NodeID(), Offset: 1},
		Focus:  Position{NodeID: b.NodeID(), Offset: 2},
	})

	if got, want := atomicChildSummary(p), "a|b"; got != want {
		t.Fatalf("children = %q, want %q", got, want)
	}
}

func TestSelectingTheLineAfterABreakKeepsTheBreak(t *testing.T) {
	a := NewTextRunNode("a")
	br := NewHardBreakNode()
	b := NewTextRunNode("bbb")
	e, p := atomicMutationEditor(t, a, br, b)

	e.DeleteRange(Range{
		Anchor: Position{NodeID: b.NodeID(), Offset: 0},
		Focus:  Position{NodeID: b.NodeID(), Offset: 3},
	})

	if got, want := atomicChildSummary(p), "a|<br>|"; got != want {
		t.Fatalf("children = %q, want %q", got, want)
	}
	assertInlineLeafInvariants(t, e)
}

func TestSelectionAcrossTwoBreaksLeavesNoEmptyPair(t *testing.T) {
	a := NewTextRunNode("aaa")
	br1 := NewHardBreakNode()
	b := NewTextRunNode("bbb")
	br2 := NewHardBreakNode()
	c := NewTextRunNode("ccc")
	br3 := NewHardBreakNode()
	d := NewTextRunNode("ddd")
	e, p := atomicMutationEditor(t, a, br1, b, br2, c, br3, d)

	e.DeleteRange(Range{
		Anchor: Position{NodeID: a.NodeID(), Offset: 0},
		Focus:  Position{NodeID: c.NodeID(), Offset: 3},
	})

	if got, want := atomicChildSummary(p), "|<br>|ddd"; got != want {
		t.Fatalf("children = %q, want %q", got, want)
	}
	assertInlineLeafInvariants(t, e)
}

func TestDeleteRangeEndpointsOnEmbed(t *testing.T) {
	build := func(t *testing.T) (*Editor, *ParagraphNode, *TextRunNode, *EmbedNode, *TextRunNode) {
		t.Helper()
		before := NewTextRunNode("aa")
		emb := inlineEmbed()
		after := NewTextRunNode("bb")
		e, p := atomicMutationEditor(t, before, emb, after)
		return e, p, before, emb, after
	}

	t.Run("start offset 0 includes the embed", func(t *testing.T) {
		e, p, _, emb, after := build(t)
		e.DeleteRange(Range{
			Anchor: Position{NodeID: emb.NodeID(), Offset: 0},
			Focus:  Position{NodeID: after.NodeID(), Offset: 1},
		})
		if got, want := atomicChildSummary(p), "aa|b"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("start offset 1 excludes the embed", func(t *testing.T) {
		e, p, _, emb, after := build(t)
		e.DeleteRange(Range{
			Anchor: Position{NodeID: emb.NodeID(), Offset: 1},
			Focus:  Position{NodeID: after.NodeID(), Offset: 1},
		})
		if got, want := atomicChildSummary(p), "aa|<embed>|b"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("end offset 0 excludes the embed", func(t *testing.T) {
		e, p, before, emb, _ := build(t)
		e.DeleteRange(Range{
			Anchor: Position{NodeID: before.NodeID(), Offset: 1},
			Focus:  Position{NodeID: emb.NodeID(), Offset: 0},
		})
		if got, want := atomicChildSummary(p), "a|<embed>|bb"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("end offset 1 includes the embed", func(t *testing.T) {
		e, p, before, emb, _ := build(t)
		e.DeleteRange(Range{
			Anchor: Position{NodeID: before.NodeID(), Offset: 1},
			Focus:  Position{NodeID: emb.NodeID(), Offset: 1},
		})
		if got, want := atomicChildSummary(p), "a|bb"; got != want {
			t.Fatalf("children = %q, want %q", got, want)
		}
		assertInlineLeafInvariants(t, e)
	})
}

func TestAtomicLeafEditsUndoInOneStep(t *testing.T) {
	t.Run("insert beside embed needing a new run", func(t *testing.T) {
		before := NewTextRunNode("aa")
		emb := inlineEmbed()
		e, p := atomicMutationEditor(t, before, emb)
		want := atomicChildSnapshot(p)

		e.InsertText(Position{NodeID: emb.NodeID(), Offset: 1}, "X")
		if got, wantSummary := atomicChildSummary(p), "aa|<embed>|X"; got != wantSummary {
			t.Fatalf("after insert children = %q, want %q", got, wantSummary)
		}
		if !e.Undo() {
			t.Fatal("Undo returned false")
		}
		if got := atomicChildSnapshot(p); got != want {
			t.Fatalf("after one undo children = %q, want %q", got, want)
		}
	})

	t.Run("delete across break with tidy", func(t *testing.T) {
		a := NewTextRunNode("xaaa")
		br := NewHardBreakNode()
		b := NewTextRunNode("bbb")
		e, p := atomicMutationEditor(t, a, br, b)
		want := atomicChildSnapshot(p)

		e.DeleteRange(Range{
			Anchor: Position{NodeID: a.NodeID(), Offset: 1},
			Focus:  Position{NodeID: b.NodeID(), Offset: 3},
		})
		kids := p.Children()
		if len(kids) != 1 || kids[0].Text() != "x" {
			t.Fatalf("after delete children = %q, want single run %q", atomicChildSummary(p), "x")
		}
		if !e.Undo() {
			t.Fatal("Undo returned false")
		}
		if got := atomicChildSnapshot(p); got != want {
			t.Fatalf("after one undo children = %q, want %q", got, want)
		}
		assertInlineLeafInvariants(t, e)
	})

	t.Run("delete range ending on embed", func(t *testing.T) {
		before := NewTextRunNode("aa")
		emb := inlineEmbed()
		after := NewTextRunNode("bb")
		e, p := atomicMutationEditor(t, before, emb, after)
		want := atomicChildSnapshot(p)

		e.DeleteRange(Range{
			Anchor: Position{NodeID: before.NodeID(), Offset: 1},
			Focus:  Position{NodeID: emb.NodeID(), Offset: 1},
		})
		if got, wantSummary := atomicChildSummary(p), "a|bb"; got != wantSummary {
			t.Fatalf("after delete children = %q, want %q", got, wantSummary)
		}
		if !e.Undo() {
			t.Fatal("Undo returned false")
		}
		if got := atomicChildSnapshot(p); got != want {
			t.Fatalf("after one undo children = %q, want %q", got, want)
		}
	})
}

func TestDeleteRangeWithoutAtomicLeafUnchanged(t *testing.T) {
	a := NewTextRunNode("aa")
	b := NewTextRunNode("bb")
	e, p := atomicMutationEditor(t, a, b)

	e.DeleteRange(Range{
		Anchor: Position{NodeID: a.NodeID(), Offset: 0},
		Focus:  Position{NodeID: b.NodeID(), Offset: 2},
	})

	kids := p.Children()
	if len(kids) != 2 {
		t.Fatalf("children = %d, want the two empty-after-trim runs left in place", len(kids))
	}
	for i, ch := range kids {
		if !isTextRun(ch) || ch.RuneCount() != 0 {
			t.Fatalf("child %d = %T %q, want empty text run", i, ch, ch.Text())
		}
	}
}
