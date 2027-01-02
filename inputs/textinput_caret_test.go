package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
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

// TestMultilineClickPicksPaintedLine clicks the vertical middle of each
// painted line of a multi-line field and expects a caret in that line's
// rune range. The click Y comes from the painted origin — valueBox +
// valuePadTop — the same origin drawBody paints from, so a field given
// more height than its natural size still resolves clicks to the line
// under the pointer.
func TestMultilineClickPicksPaintedLine(t *testing.T) {
	ranges := [][2]int{{0, 3}, {4, 7}, {8, 13}} // "one", "two", "three"
	run := func(t *testing.T, ti *TextInput) {
		st := ti.themedStyle()
		left, _ := ti.textContentBounds(st)
		for i, r := range ranges {
			x := ti.Bounds().X + left + 4
			y := ti.Bounds().Y + ti.valueBox(st).Y + ti.valuePadTop(st) + i*render.UITextHeight + render.UITextHeight/2
			if got := ti.caretFromXY(x, y); got < r[0] || got > r[1] {
				t.Errorf("click on painted line %d gave rune %d, want %d-%d", i, got, r[0], r[1])
			}
		}
	}
	newField := func(t *testing.T, labelled bool) *TextInput {
		ti := NewTextInput("ti")
		ti.Multiline = true
		ti.MinRows = 3
		ti.SetText("one\ntwo\nthree")
		if labelled {
			ti.SetLabel("Notes")
		}
		return ti
	}
	t.Run("stretched", func(t *testing.T) {
		applyDefaultTheme(t)
		ti := newField(t, false)
		ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 160})
		if got := ti.verticalOffset(ti.themedStyle()); got <= 0 {
			t.Fatalf("verticalOffset = %d, want > 0 for a stretched field", got)
		}
		run(t, ti)
	})
	t.Run("natural", func(t *testing.T) {
		applyDefaultTheme(t)
		ti := newField(t, false)
		ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: ti.Measure(render.Constraints{MaxW: 200}).H})
		run(t, ti)
	})
	t.Run("labelled", func(t *testing.T) {
		applyDefaultTheme(t)
		ti := newField(t, true)
		ti.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 160})
		run(t, ti)
	})
}
