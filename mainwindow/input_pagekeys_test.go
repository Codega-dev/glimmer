package mainwindow

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/core"
)

// TestPageKeysMapped pins that the input boundary translates the page keys
// both ways, so a running app delivers KeyPageUp / KeyPageDown to the dispatcher.
func TestPageKeysMapped(t *testing.T) {
	cases := []struct {
		c core.Key
		e ebiten.Key
	}{
		{core.KeyPageUp, ebiten.KeyPageUp},
		{core.KeyPageDown, ebiten.KeyPageDown},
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
