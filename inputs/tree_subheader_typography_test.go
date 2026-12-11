package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// withSubheaderStyle installs a Title text style for the duration of a test and
// restores the previous one. Header bands resolve their face from Title — the
// role already documented for section headers — so that is what a test retunes.
func withSubheaderStyle(t *testing.T, ts theme.TextStyle) {
	t.Helper()
	tk := theme.Active().Tokens
	prev := tk.UITextStyles[theme.UITextStyleTitle]
	tk.UITextStyles[theme.UITextStyleTitle] = ts
	theme.Active().Tokens = tk
	t.Cleanup(func() {
		tk := theme.Active().Tokens
		tk.UITextStyles[theme.UITextStyleTitle] = prev
		theme.Active().Tokens = tk
	})
}

// A table's header strip and its mid-list section headings must both follow the
// Title text style token. This is the regression for both hand-picking the
// bold UI face at a fixed size: retuning the role moved nothing.
func TestSubheaderText_FollowsItsTypographyToken(t *testing.T) {
	const title = "Functions — util.go"

	withSubheaderStyle(t, theme.TextStyle{FontSize: 12, Weight: 400})
	small := measureSubheaderText(title)
	_, smallH := subheaderTextBox(render.Rect{X: 0, Y: 0, W: 400, H: 40})

	withSubheaderStyle(t, theme.TextStyle{FontSize: 24, Weight: 700})
	large := measureSubheaderText(title)
	_, largeH := subheaderTextBox(render.Rect{X: 0, Y: 0, W: 400, H: 40})

	if large <= small {
		t.Errorf("header width did not follow the token: 12px measured %d, 24px measured %d", small, large)
	}
	if largeH <= smallH {
		t.Errorf("header line box did not follow the token: 12px is %d tall, 24px is %d tall", smallH, largeH)
	}
}

// The baseline is derived from the resolved face, not a fixed nudge: text stays
// optically centred in its row box at any size the token names.
func TestSubheaderBaseline_CentresAtEverySize(t *testing.T) {
	box := render.Rect{X: 0, Y: 100, W: 400, H: 40}
	for _, size := range []int{10, 14, 20, 28} {
		withSubheaderStyle(t, theme.TextStyle{FontSize: size, Weight: 500})
		top, h := subheaderTextBox(box)
		gapAbove := top - box.Y
		gapBelow := box.Bottom() - (top + h)
		if d := gapAbove - gapBelow; d < -1 || d > 1 {
			t.Errorf("size %d: line box off-centre — %dpx above, %dpx below", size, gapAbove, gapBelow)
		}
		base := subheaderBaseline(box)
		if base <= top || base > top+h {
			t.Errorf("size %d: baseline %d outside its own line box [%d,%d]", size, base, top, top+h)
		}
	}
}

// Measuring and painting must resolve the SAME face. They diverged before: the
// width came from the regular face while the glyphs were painted bold, so an
// aligned title sat off its column and the rename caret fell short of the text.
func TestSubheaderMeasure_MatchesTheFaceItPaints(t *testing.T) {
	const title = "Status"
	withSubheaderStyle(t, theme.TextStyle{FontSize: 14, Weight: 700})

	a := subheaderAttr()
	if a == nil {
		t.Fatal("Subheader style resolved to no attr — the header is back on a hardcoded face")
	}
	got := measureSubheaderText(title)
	attr := render.EnsureAttrDefaults(*a)
	want := render.MeasureRichText(title, attr)
	if got != want {
		t.Errorf("header measured %d but paints at %d — the two must share one attr", got, want)
	}
	if plain := render.MeasureUITextWidth(title); got == plain && want != plain {
		t.Errorf("header still measuring with the default UI face (%d)", plain)
	}
}

// The token's weight must reach the glyphs, not just its size. A theme that
// sets Weight but sees regular text has no way to tell the difference from a
// theme that was ignored entirely.
func TestSubheaderText_FollowsItsTokenWeight(t *testing.T) {
	const title = "Functions — util.go"

	withSubheaderStyle(t, theme.TextStyle{FontSize: 14, Weight: 400})
	regular := measureSubheaderText(title)

	withSubheaderStyle(t, theme.TextStyle{FontSize: 14, Weight: 700})
	bold := measureSubheaderText(title)

	if bold <= regular {
		t.Errorf("weight is not reaching the face: 400 measured %d, 700 measured %d "+
			"— a heavier cut must be wider at the same size", regular, bold)
	}
}
