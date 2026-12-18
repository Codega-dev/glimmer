package core_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
)

func TestChordTextOffMac(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformOther))

	cases := []struct {
		name string
		key  core.Key
		mods core.Modifiers
		want string
	}{
		{"primary shift Z", core.KeyZ, core.ModPrimary | core.ModShift, "Ctrl+Shift+Z"},
		{"ctrl shift S", core.KeyS, core.ModCtrl | core.ModShift, "Ctrl+Shift+S"},
		{"plain F8", core.KeyF8, 0, "F8"},
		{"alt left", core.KeyArrowLeft, core.ModAlt, "Alt+Left"},
	}
	for _, tc := range cases {
		if got := core.ChordText(tc.key, tc.mods); got != tc.want {
			t.Errorf("%s: ChordText(%v, %v) = %q, want %q", tc.name, tc.key, tc.mods, got, tc.want)
		}
	}
}

func TestChordTextOnMac(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))

	cases := []struct {
		name string
		key  core.Key
		mods core.Modifiers
		want string
	}{
		{"primary B", core.KeyB, core.ModPrimary, "⌘B"},
		{"primary shift Z", core.KeyZ, core.ModPrimary | core.ModShift, "⇧⌘Z"},
		{"meta shift left", core.KeyArrowLeft, core.ModMeta | core.ModShift, "⇧⌘←"},
		{"alt backspace", core.KeyBackspace, core.ModAlt, "⌥⌫"},
		{"all modifiers A", core.KeyA, core.ModCtrl | core.ModAlt | core.ModShift | core.ModMeta, "⌃⌥⇧⌘A"},
		{"ctrl K", core.KeyK, core.ModCtrl, "⌃K"},
	}
	for _, tc := range cases {
		if got := core.ChordText(tc.key, tc.mods); got != tc.want {
			t.Errorf("%s: ChordText(%v, %v) = %q, want %q", tc.name, tc.key, tc.mods, got, tc.want)
		}
	}
}

func TestChordTextRendersInUIFont(t *testing.T) {
	platforms := []struct {
		name     string
		platform core.Platform
	}{
		{"other", core.PlatformOther},
		{"mac", core.PlatformMac},
	}
	for _, p := range platforms {
		t.Run(p.name, func(t *testing.T) {
			t.Cleanup(core.SetPlatformForTest(p.platform))

			keys := make([]core.Key, 0, int(core.KeyKPEqual)+1)
			for k := core.KeyNone; k <= core.KeyKPEqual; k++ {
				keys = append(keys, k)
			}
			keys = append(keys, core.KeyPageUp, core.KeyPageDown)

			const allMods = core.ModShift | core.ModCtrl | core.ModAlt | core.ModMeta | core.ModPrimary
			for _, k := range keys {
				if core.KeyName(k) == "" {
					continue
				}
				for mods := core.Modifiers(0); mods <= allMods; mods++ {
					text := core.ChordText(k, mods)
					if missing := canvas.MissingUIGlyphs(text); len(missing) > 0 {
						t.Errorf("ChordText(%v, %d) = %q has missing glyphs %q", k, mods, text, string(missing))
					}
				}
			}
		})
	}
}
