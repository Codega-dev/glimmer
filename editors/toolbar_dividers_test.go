package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// Every run of commands is set off from the next by a divider. The dividers
// were all added after the last run, where the bar hides them.
func TestEditorToolbar_ADividerBetweenEveryTwoRuns(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	e.OnSave = func(string, string) {}
	tb := NewEditorToolbar(e)
	size := tb.Measure(render.Constraints{})
	tb.Layout(render.Rect{W: size.W, H: size.H})

	runs, right, divided := 0, 0, false
	for _, ch := range tb.Bar().Children() {
		b := ch.Bounds()
		if b.X < right {
			t.Errorf("%s starts at %d, before the section ahead of it ends (%d)", ch.ID(), b.X, right)
		}
		right = b.X + b.W
		if _, ok := ch.(*inputs.Separator); ok {
			divided = true
			continue
		}
		if runs > 0 && !divided {
			t.Errorf("no divider ahead of %s", ch.ID())
		}
		runs, divided = runs+1, false
	}
	if runs != len(tb.rails) || runs < 2 {
		t.Errorf("%d runs shown, want all %d", runs, len(tb.rails))
	}
}
