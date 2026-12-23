package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// A resting label starts where the field's text starts, clear of a leading
// icon: AppShell's search field drew its icon over the S of "Search".
func TestTextInputRestingLabelClearsTheLeadingIcon(t *testing.T) {
	for _, v := range []theme.TextInputVariant{theme.TextInputOutlined, theme.TextInputFilled} {
		label := func(icon string) (x, textLeft int) {
			in := NewTextInput("search")
			in.SetVariant(v)
			in.SetLabel("Search")
			in.SetLeadingIcon(icon)
			in.Layout(render.Rect{W: 240, H: 56})
			st := in.themedStyle()
			lp, ok := in.labelPaint(st, theme.Active())
			if !ok || lp.progress != 0 {
				t.Fatalf("variant %v: no resting label (ok=%v progress=%v)", v, ok, lp.progress)
			}
			left, _ := in.textContentBounds(st)
			return lp.x, left
		}
		plain, plainText := label("")
		if plain != plainText {
			t.Errorf("variant %v: with no icon the label rests at %d, the text at %d", v, plain, plainText)
		}
		withIcon, iconText := label(theme.IconSearch)
		if withIcon != iconText || withIcon <= plain {
			t.Errorf("variant %v: with a leading icon the label rests at %d, want the text's start %d", v, withIcon, iconText)
		}
	}
}
