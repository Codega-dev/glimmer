package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestKanbanSettingsInset pins Board settings' padding to the compact
// popover/form inset: 8px on every side at base 4 (10px at base 5), read
// through its effective padding so Build and any style overlay cannot drift
// apart.
func TestKanbanSettingsInset(t *testing.T) {
	prev := theme.Active()
	defer func() { theme.SetTheme(prev) }()

	for _, tc := range []struct {
		base int
		want int
	}{
		{base: 4, want: 8},
		{base: 5, want: 10},
	} {
		theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: tc.base}})
		kb := editorBoard()
		kb.OpenSettings()
		e := kb.settings
		if e == nil {
			t.Fatal("Board settings not open")
		}
		if pad := e.EffectivePadding(); pad.Left != tc.want || pad.Top != tc.want ||
			pad.Right != tc.want || pad.Bottom != tc.want {
			t.Errorf("base %d: settings padding = %+v, want %d on every side", tc.base, pad, tc.want)
		}
	}
}
