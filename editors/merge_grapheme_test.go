package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// A deleted family emoji crosses a replica boundary as ONE deletion carrying
// the emoji's own text: Backspace deletes the whole grapheme cluster as a
// single OpDeleteRange, the op marshals and arrives at the second replica as
// that same op, and both replicas serialize the same document.
func TestMerge_GraphemeDeletionArrivesAsOneOp(t *testing.T) {
	const family = "👨\u200d👩\u200d👧\u200d👦"
	docA, docB, logA, logB := mergePair("x" + family + "y")

	var forwarded []Op
	logA.OnRemote(func(op Op) { forwarded = append(forwarded, op) })

	ed := NewEditor("m", MarkdownFlavor{})
	defer ed.Close()
	ed.Doc = docA
	ed.OpLog = logA
	leaf := LeavesInOrder(ed.Doc)[0]
	after := Position{NodeID: leaf.NodeID(), Offset: 1 + len([]rune(family))}
	ed.Selection = Range{Anchor: after, Focus: after}
	ed.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})

	if len(forwarded) != 1 {
		t.Fatalf("deleting one visible character broadcast %d ops, want 1", len(forwarded))
	}
	del, ok := forwarded[0].(*OpDeleteRange)
	if !ok {
		t.Fatalf("forwarded op is %T, want *OpDeleteRange", forwarded[0])
	}
	if span := del.Range.Focus.Offset - del.Range.Anchor.Offset; span != len([]rune(family)) {
		t.Errorf("the deletion spans %d code points, want the emoji's %d", span, len([]rune(family)))
	}

	// The peer receives it through the wire format, as a real transport would.
	data, err := MarshalOp(forwarded[0])
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	back, err := UnmarshalOp(data, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
	if err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	logB.Receive(back)

	if sA, sB := (MarkdownFlavor{}).Serialize(docA), (MarkdownFlavor{}).Serialize(docB); sA != sB {
		t.Errorf("diverged:\n  A: %q\n  B: %q", sA, sB)
	} else if sA != "xy" {
		t.Errorf("replicas serialized %q, want %q", sA, "xy")
	}
	var received *OpDeleteRange
	for _, op := range logB.History() {
		if d, ok := op.(*OpDeleteRange); ok {
			received = d
		}
	}
	if received == nil {
		t.Fatal("the second replica's history holds no deletion")
	}
	if span := received.Range.Focus.Offset - received.Range.Anchor.Offset; span != len([]rune(family)) {
		t.Errorf("the replica applied a %d code point deletion, want the emoji's %d", span, len([]rune(family)))
	}
	if len(logB.History()) != 1 {
		t.Errorf("the replica recorded %d ops, want the one deletion", len(logB.History()))
	}
}
