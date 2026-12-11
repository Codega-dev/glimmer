package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestEditorChromeOffGridSnapped pins the editor chrome to the spacing grid:
// the toolbar fallbacks, the completion and hover popup paddings, and the
// gutter's default right padding each resolve to one grid unit — 4 at base 4,
// 5 at base 5 — so SpacingBase retunes them together.
func TestEditorChromeOffGridSnapped(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, base := range []int{4, 5} {
		theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: base}})
		s := themedToolbar()
		if s.PaddingX != base {
			t.Errorf("base %d: toolbar PaddingX = %d, want %d (Space(1))", base, s.PaddingX, base)
		}
		if s.DividerPad != base {
			t.Errorf("base %d: toolbar DividerPad = %d, want %d (GapUnitTight)", base, s.DividerPad, base)
		}
		if s.DividerVInset != base {
			t.Errorf("base %d: toolbar DividerVInset = %d, want %d (Space(1))", base, s.DividerVInset, base)
		}
		if s.ButtonGap != base {
			t.Errorf("base %d: toolbar ButtonGap = %d, want %d (GapUnitTight)", base, s.ButtonGap, base)
		}
		if got := completionPopupHorizPadding(); got != base {
			t.Errorf("base %d: completion popup padding = %d, want %d", base, got, base)
		}
		if got := hoverPopupPadding(); got != base {
			t.Errorf("base %d: hover popup padding = %d, want %d", base, got, base)
		}
		if got := gutterPaddingRightDefault(); got != base {
			t.Errorf("base %d: gutter default right padding = %d, want %d", base, got, base)
		}
	}
}
