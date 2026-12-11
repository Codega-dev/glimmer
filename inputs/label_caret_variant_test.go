package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestLabel_CaretMetricFollowsVariantFace is the regression for the
// user-reported "cursor way ahead of the last character" when editing a Label
// rendered in a text style variant (TextStyleUIText et al.). The caret X is
// the width of the text before the cursor — it must be measured in the same
// face the glyphs are drawn in (the variant's family/size), not the default UI
// face. Those faces have different advances, so the error accumulates over the
// string and the caret floats past the last glyph.
func TestLabel_CaretMetricFollowsVariantFace(t *testing.T) {
	l := NewLabel("l", "")
	// A variant face that differs from the default UI face (2× em ⇒ ~2× width)
	// so the drift is unmistakable. Same shape effectiveAttr() builds for a
	// theme text style variant.
	attr := render.TextAttr{Proportional: true, Family: render.FamilySans, FontSize: 26}
	l.TextAttr = &attr

	s := "What type of project would you like to create?"
	wantRich := render.MeasureRichText(s, render.EnsureAttrDefaults(attr))
	wantUI := render.MeasureUITextWidth(s)
	if wantRich == wantUI {
		t.Fatal("setup: variant face must differ from the UI face to exercise the drift")
	}

	if got := l.textWidth(s); got != wantRich {
		t.Errorf("caret metric = %d, want variant-face %d (UI-face %d would drift the caret)", got, wantRich, wantUI)
	}
}

// TestLabel_CaretMetricDefaultFace confirms the non-variant path is unchanged:
// a plain Label still measures its caret in the default UI face.
func TestLabel_CaretMetricDefaultFace(t *testing.T) {
	l := NewLabel("l", "hello")
	s := "hello world"
	if got, want := l.textWidth(s), render.MeasureUITextWidth(s); got != want {
		t.Errorf("default-face caret metric = %d, want %d", got, want)
	}
}
