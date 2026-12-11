package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestMenuPaperPadIsTight pins the menu paper's top and bottom pad to the
// tight step: 4px at base 4 (5px at base 5), read through DropdownPaperPadY,
// with MenuSurfaceChrome carrying the same pad so the two cannot drift.
func TestMenuPaperPadIsTight(t *testing.T) {
	prev := theme.Active()
	defer func() { theme.SetTheme(prev) }()

	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	if got := DropdownPaperPadY(); got != 4 {
		t.Errorf("DropdownPaperPadY() = %d at base 4, want 4", got)
	}
	tok := theme.Active().Tokens
	st := MenuSurfaceChrome(tok)
	if st.Padding.Top != DropdownPaperPadY() {
		t.Errorf("MenuSurfaceChrome Padding.Top = %d, want DropdownPaperPadY() %d", st.Padding.Top, DropdownPaperPadY())
	}
	if st.Padding.Bottom != DropdownPaperPadY() {
		t.Errorf("MenuSurfaceChrome Padding.Bottom = %d, want DropdownPaperPadY() %d", st.Padding.Bottom, DropdownPaperPadY())
	}

	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 5}})
	if got := DropdownPaperPadY(); got != 5 {
		t.Errorf("DropdownPaperPadY() = %d at base 5, want 5", got)
	}
}
