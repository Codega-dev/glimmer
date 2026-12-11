package mainwindow

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/core"
)

// TestKeyTranslationSample pins that the boundary maps a representative set of
// core keys to the correct ebiten codes — a guard against a silent drift where
// a core.Key is renamed or remapped and input quietly breaks.
func TestKeyTranslationSample(t *testing.T) {
	cases := []struct {
		c core.Key
		e ebiten.Key
	}{
		{core.KeyA, ebiten.KeyA},
		{core.KeyEnter, ebiten.KeyEnter},
		{core.KeyKPEnter, ebiten.KeyKPEnter},
		{core.KeyArrowLeft, ebiten.KeyArrowLeft},
		{core.KeyShiftLeft, ebiten.KeyShiftLeft},
		{core.KeyF5, ebiten.KeyF5},
		{core.Key0, ebiten.Key0},
		{core.KeyKPAdd, ebiten.KeyKPAdd},
		{core.KeyControl, ebiten.KeyControl},
	}
	for _, tc := range cases {
		if got := coreKeyToEbiten[tc.c]; got != tc.e {
			t.Errorf("coreKeyToEbiten[%v] = %v, want %v", tc.c, got, tc.e)
		}
		if got := ebitenKeyToCore[tc.e]; got != tc.c {
			t.Errorf("ebitenKeyToCore[%v] = %v, want %v", tc.e, got, tc.c)
		}
	}
}

// TestModifierKeysMapped guards that the modifier keys dispatch's readModifiers
// relies on are present in the map — a missing entry would make IsKeyPressed
// always report the modifier up, silently disabling shortcuts.
func TestModifierKeysMapped(t *testing.T) {
	for _, k := range []core.Key{core.KeyShift, core.KeyControl, core.KeyAlt} {
		if _, ok := coreKeyToEbiten[k]; !ok {
			t.Errorf("modifier %v missing from coreKeyToEbiten", k)
		}
	}
}
