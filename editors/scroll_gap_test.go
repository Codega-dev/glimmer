package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestEditorTextClearsScrollbar: an overflowing editor's text width loses
// ScrollbarGutter(scrollbarW()) — the 8px bar plus the tight gap, 12px at
// base 4 — so the text's right edge sits one tight gap clear of the thumb.
func TestEditorTextClearsScrollbar(t *testing.T) {
	e := scrollTestEditor(t, 50)
	if !e.scrollbarVisible() {
		t.Fatal("setup: 50 lines must overflow the viewport")
	}
	tok := theme.Active().Tokens
	if w := scrollbarW(); w != 8 {
		t.Fatalf("scrollbar width = %d, want 8 at base 4", w)
	}
	gutter := tok.ScrollbarGutter(scrollbarW())
	if gutter != 12 {
		t.Fatalf("gutter = %d, want 12 (8px bar + 4px tight gap at base 4)", gutter)
	}
	full := e.contentWidthFull()
	if got := e.contentWidth(); got != full-gutter {
		t.Errorf("text width = %d, want %d (full inner width %d minus the %dpx gutter)", got, full-gutter, full, gutter)
	}
	st := e.themedStyle()
	textRight := st.Padding.Left + e.gutterWidth() + e.contentWidth()
	thumb := e.scrollbarThumbRect()
	if gap := thumb.X - textRight; gap != tok.Space(theme.GapUnitTight) {
		t.Errorf("gap between text right edge %d and thumb %d = %d, want the tight gap %d",
			textRight, thumb.X, gap, tok.Space(theme.GapUnitTight))
	}
}

// TestEditorNoGutterWithoutOverflow: a document that fits keeps the full
// inner width — the gutter is claimed only while the bar shows.
func TestEditorNoGutterWithoutOverflow(t *testing.T) {
	e := scrollTestEditor(t, 2)
	if e.scrollbarVisible() {
		t.Fatal("setup: 2 lines must fit the viewport")
	}
	if got, full := e.contentWidth(), e.contentWidthFull(); got != full {
		t.Errorf("text width = %d, want the full %d: no overflow, no gutter", got, full)
	}
}
