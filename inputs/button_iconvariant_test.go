package inputs_test

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestButtonIconVariant_Square verifies the styling-only ButtonIcon variant:
// a no-text icon button sizes into a square through the normal Button/Label path
// (no dedicated icon-only render mode), and its corner shape follows the theme's
// global Shape (ShapeInherit) rather than being pinned to a circle — so with a
// Pill theme the square becomes a circle, with Soft a rounded square.
func TestButtonIconVariant_Square(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := inputs.NewButton("ib", "")
	b.SetVariant(theme.ButtonIcon)
	b.Label.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))

	if b.EffectiveStyle() == nil {
		t.Fatal("icon variant produced a nil resolved style")
	}
	if b.Shape() != render.ShapeInherit {
		t.Errorf("icon variant shape = %v, want ShapeInherit (follows the theme)", b.Shape())
	}

	sz := b.Measure(render.Constraints{MaxW: 200, MaxH: 200})
	if sz.W != sz.H {
		t.Errorf("no-text icon button measured %dx%d, want square (circular container)", sz.W, sz.H)
	}
}

// TestButtonIconVariant_TextGrowsIntoPill confirms the variant is styling only:
// adding a label is allowed and widens the button into a pill rather than
// being suppressed (a separate icon-only type would hide it).
func TestButtonIconVariant_TextGrowsIntoPill(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := inputs.NewButton("ib", "")
	b.SetVariant(theme.ButtonIcon)
	b.Label.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	square := b.Measure(render.Constraints{MaxW: 400, MaxH: 200})

	b.Label.Text = "Label"
	pill := b.Measure(render.Constraints{MaxW: 400, MaxH: 200})

	if pill.W <= square.W {
		t.Errorf("with a label the icon variant should grow wider: square=%d, pill=%d", square.W, pill.W)
	}
	if pill.W <= pill.H {
		t.Errorf("labelled icon variant measured %dx%d, want a wider-than-tall pill", pill.W, pill.H)
	}
}
