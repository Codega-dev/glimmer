package action

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestChordStringFollowsPlatform pins Chord.String to core.ChordText: the
// platform's own shortcut spelling, symbols on a Mac and words elsewhere.
func TestChordStringFollowsPlatform(t *testing.T) {
	t.Run("other", func(t *testing.T) {
		t.Cleanup(core.SetPlatformForTest(core.PlatformOther))
		c := Chord{Key: core.KeyS, Mods: core.ModPrimary}
		if got := c.String(); got != "Ctrl+S" {
			t.Errorf("Chord.String() = %q, want %q", got, "Ctrl+S")
		}
	})
	t.Run("mac", func(t *testing.T) {
		t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
		if got := (Chord{Key: core.KeyS, Mods: core.ModPrimary}).String(); got != "⌘S" {
			t.Errorf("Chord.String() = %q, want %q", got, "⌘S")
		}
		if got := (Chord{Key: core.KeyZ, Mods: core.ModPrimary | core.ModShift}).String(); got != "⇧⌘Z" {
			t.Errorf("Chord.String() = %q, want %q", got, "⇧⌘Z")
		}
	})
}
