package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// TestChatMessageGapIsTight pins the chat message gap to the GapUnitTight
// role with no pixel change: 4px at the default base 4, 5 at base 5.
func TestChatMessageGapIsTight(t *testing.T) {
	for _, tc := range []struct {
		base int
		want int
	}{
		{base: 4, want: 4},
		{base: 5, want: 5},
	} {
		prev := theme.Active()
		theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: tc.base}})
		func() {
			defer theme.SetTheme(prev)
			tok := theme.Active().Tokens
			if got := tok.Space(theme.GapUnitTight); got != tc.want {
				t.Errorf("base %d: Space(GapUnitTight) = %d, want %d", tc.base, got, tc.want)
			}
			c := NewChat("chat-gap")
			vl, ok := c.transcript.LayoutEngine().(*layout.VerticalLayout)
			if !ok {
				t.Fatalf("base %d: transcript layout = %T, want *layout.VerticalLayout", tc.base, c.transcript.LayoutEngine())
			}
			if vl.Spacing != tc.want {
				t.Errorf("base %d: transcript gap = %d, want %d", tc.base, vl.Spacing, tc.want)
			}
			if vl.Spacing != tok.Space(theme.GapUnitTight) {
				t.Errorf("base %d: transcript gap = %d, want Space(GapUnitTight) %d", tc.base, vl.Spacing, tok.Space(theme.GapUnitTight))
			}
		}()
	}
}
