package inputs

import "testing"

// TestTabStop_LabelEmbeddersStayTabbed guards the embedding trap:
// composites built on *Label (Button, Link, Chip-through-Button) are
// interactive, so their constructors must clear the SkipTabStop a bare
// label sets. A composite that silently leaves the Tab order strands
// keyboard users with no way to reach it.
func TestTabStop_LabelEmbeddersStayTabbed(t *testing.T) {
	if l := NewLabel("l", "x"); !l.SkipTabStop {
		t.Error("bare Label should skip the Tab order")
	}
	if b := NewButton("b", "x"); b.SkipTabStop {
		t.Error("Button must join the Tab order, not inherit the label opt-out")
	}
	if l := NewLink("l", "x"); l.SkipTabStop {
		t.Error("Link must join the Tab order, not inherit the label opt-out")
	}
	if c := NewChip("c", "x"); c.SkipTabStop {
		t.Error("Chip must join the Tab order, not inherit the label opt-out")
	}
}
