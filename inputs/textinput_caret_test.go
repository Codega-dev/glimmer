package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/predicate"
)

// Text a widget puts into a field to go on from is not selected: the next
// letter goes in after it and replaces nothing.
func TestTypingGoesOnAfterTextPutIn(t *testing.T) {
	for _, c := range []struct {
		name, want string
		build      func(t *testing.T) (root core.Widget, in *TextInput, set func())
	}{
		{"the text a menu puts in a chat", "/!", func(t *testing.T) (core.Widget, *TextInput, func()) {
			installChatTheme(t)
			c := NewChat("chat")
			return c, c.input, func() { c.SetComposerText("/") }
		}},
		{"a message sent before", "hello!", func(t *testing.T) (core.Widget, *TextInput, func()) {
			installChatTheme(t)
			c := NewChat("chat")
			c.SubscribeSend(func(ChatSubmission) {})
			sendText(t, c, "hello")
			return c, c.input, func() { c.input.OnKeyDown(&core.KeyEvent{Key: core.KeyArrowUp}) }
		}},
		{"a corrected field of an expression", "status!", func(t *testing.T) (core.Widget, *TextInput, func()) {
			installCardTheme(t)
			b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
			return b, b.input, func() { b.applyFix("statsu", predicate.ExprError{End: 6, Suggest: "status"}) }
		}},
		{"a completed field of an expression", "status!", func(t *testing.T) (core.Widget, *TextInput, func()) {
			installCardTheme(t)
			b := NewExpressionBar("e", exprTestSchema(), predicate.Node{})
			return b, b.input, func() { b.acceptCompletion("st", 0, 2, "status") }
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, in, set := c.build(t)
			r := newPickRig(t, root, 500, 600)
			dispatch.SetFocus(in)
			set()
			r.typeText("!")
			if in.Text() != c.want {
				t.Errorf("typing on gives %q, want %q", in.Text(), c.want)
			}
		})
	}
}
