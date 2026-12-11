package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestButton_FlatShiftsTintKeepsChrome pins the Flat contract for icon
// affordances: hover and pressed never touch the background (no
// state-layer rect) — only the tint moves, and pressed reads distinctly
// from hover.
func TestButton_FlatShiftsTintKeepsChrome(t *testing.T) {
	applyDefaultTheme(t)
	b := NewButton("b", "")
	b.SetVariant(theme.ButtonText)
	b.SetStartIcon(theme.IconCheck)
	b.Flat = true
	b.Layout(render.Rect{X: 8, Y: 8, W: 40, H: 40})
	rest := b.EffectiveStyle()

	b.SetHovered(true)
	hover := b.EffectiveStyle()
	if !sameRGBA(hover.BackgroundColor, rest.BackgroundColor) {
		t.Errorf("flat hover changed the background: %v → %v", rest.BackgroundColor, hover.BackgroundColor)
	}
	if sameRGBA(hover.TextColor, rest.TextColor) {
		t.Error("flat hover must shift the tint")
	}

	b.hovered, b.pressed = true, true
	b.applyVisualState()
	press := b.EffectiveStyle()
	if !sameRGBA(press.BackgroundColor, rest.BackgroundColor) {
		t.Errorf("flat press changed the background: %v → %v", rest.BackgroundColor, press.BackgroundColor)
	}
	if sameRGBA(press.TextColor, hover.TextColor) {
		t.Error("flat press must read distinctly from flat hover")
	}
}

// TestButton_FlatPaintsNoFocusRing pins the second half of the Flat
// contract: a focused Flat badge draws pixel-identical to its
// unfocused self. Badges are indicators/handles, never focused
// controls — a persistent outline reads as an active state they don't
// have.
func TestButton_FlatPaintsNoFocusRing(t *testing.T) {
	applyDefaultTheme(t)
	draw := func(focused bool) *image.RGBA {
		b := NewButton("b", "")
		b.SetVariant(theme.ButtonText)
		b.SetStartIcon(theme.IconCheck)
		b.Flat = true
		b.Layout(render.Rect{X: 8, Y: 8, W: 40, H: 40})
		b.focused = focused
		s := canvas.NewCPUSurface(64, 64)
		b.Draw(s)
		return s.Image()
	}
	plain, focused := draw(false), draw(true)
	if plain.Bounds() != focused.Bounds() {
		t.Fatalf("bounds differ: %v vs %v", plain.Bounds(), focused.Bounds())
	}
	for y := plain.Bounds().Min.Y; y < plain.Bounds().Max.Y; y++ {
		for x := plain.Bounds().Min.X; x < plain.Bounds().Max.X; x++ {
			if plain.RGBAAt(x, y) != focused.RGBAAt(x, y) {
				t.Fatalf("focused flat button paints differently at (%d,%d): %v vs %v",
					x, y, plain.RGBAAt(x, y), focused.RGBAAt(x, y))
			}
		}
	}
}

func sameRGBA(a, b *color.RGBA) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
