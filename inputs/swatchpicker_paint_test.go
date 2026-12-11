package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestSwatchPicker_TilesPaintTheirColour is the regression for the invisible
// SwatchPicker tiles (the colour picker dialog's Themes tab): each tile is a
// bare BaseWidget whose look comes only from SetDerivedStyle, and
// BaseWidget.Draw painted from the explicit style alone — so the tiles reserved
// their space and painted nothing.
func TestSwatchPicker_TilesPaintTheirColour(t *testing.T) {
	applyDefaultTheme(t)

	s := NewSwatchPicker("sp-paint")
	wantRef := theme.EncodeColorRef(theme.ThemePaletteName, "Primary")
	var primary *swatchTile
	for _, tile := range s.tiles {
		if tile.ref == wantRef {
			primary = tile
			break
		}
	}
	if primary == nil {
		t.Fatalf("no Primary tile (ref %q) among %d tiles", wantRef, len(s.tiles))
	}
	want := theme.Active().Tokens.Primary
	if primary.col != want {
		t.Fatalf("Primary tile colour = %v, want the theme Primary token %v", primary.col, want)
	}

	sz := s.Measure(render.Constraints{MaxW: 800, MaxH: 800})
	if sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("SwatchPicker measured to %+v, nothing to draw", sz)
	}
	s.Layout(render.Rect{X: 0, Y: 0, W: sz.W, H: sz.H})

	tb := primary.Bounds()
	if tb.W <= 2 || tb.H <= 2 {
		t.Fatalf("Primary tile bounds not laid out: %+v", tb)
	}

	surf := canvas.NewCPUSurface(sz.W, sz.H)
	s.Draw(surf)
	if got := surf.Image().RGBAAt(tb.X+tb.W/2, tb.Y+tb.H/2); got != want {
		t.Errorf("Primary tile centre pixel = %v, want %v", got, want)
	}
}
