package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/predicate"
)

// TestAccessRead_ExpressionBar keeps the typed predicate read-only under a
// read parent and lets it edit again at write; the inner TextInput is gated
// through the access cascade.
func TestAccessRead_ExpressionBar(t *testing.T) {
	b := NewExpressionBar("expr-read", nil, predicate.Node{})
	b.SetValue("field = value")
	before := b.Value()
	if before == "" {
		t.Fatal("precondition: SetValue stored no text")
	}
	changed := 0
	b.SubscribeChanged(func(ExprChangeEvent) { changed++ })
	p := readParent(t, b)
	b.input.OnTextInput('x')
	b.input.OnKeyDown(&core.KeyEvent{Key: core.KeyEnter})
	b.input.OnKeyDown(&core.KeyEvent{Key: core.KeyBackspace})
	if b.Value() != before || changed != 0 {
		t.Fatalf("read: value=%q changed=%d, want %q unchanged", b.Value(), changed, before)
	}
	p.SetAccess(core.AccessWrite)
	b.input.OnTextInput('x')
	if b.Value() == before || changed == 0 {
		t.Fatalf("after write: value=%q changed=%d, want an edit", b.Value(), changed)
	}
}
