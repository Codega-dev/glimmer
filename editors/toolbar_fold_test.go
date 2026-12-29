package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// A run that holds actions besides toggles gives up its buttons one by one. Behind
// one icon, that of its first command, nobody would look for the others.
func TestToolbar_AMixedRunSpills(t *testing.T) {
	tb := NewEditorToolbar(NewEditorFromSource("e", "Text.", MarkdownFlavor{}))
	whole := tb.Measure(render.Constraints{}).W
	tb.Layout(render.Rect{W: whole - 1, H: 36})
	for i, c := range tb.cmds {
		if c.Label == "Image" && !tb.btns[i].(*inputs.Button).IsVisible() {
			t.Error("Image folded with the end of its run")
		}
	}
	if !tb.Bar().IsOverflowing() {
		t.Error("nothing says that there is more")
	}
}

// The bar is as high as the theme has it, with its buttons in the middle.
func TestToolbar_BarHeight(t *testing.T) {
	tb := NewEditorToolbar(NewEditorFromSource("e", "Text.", MarkdownFlavor{}))
	tok := theme.Active().Tokens
	h := tb.Measure(render.Constraints{MaxW: 1200}).H
	if want := tok.Space(9); h != want {
		t.Fatalf("the bar is %d high, want %d", h, want)
	}
	tb.Layout(render.Rect{W: 1200, H: h})
	b := tb.btns[0].Bounds()
	if above, below := b.Y, h-b.Y-b.H; above != below || above == 0 {
		t.Errorf("a button has %d above and %d below", above, below)
	}
}
