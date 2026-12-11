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

// TestButtonIcon_TintsToTextColor guards the "icon buttons render white"
// regression: a Material icon rasterises to a white mask, so it must be
// tinted to the button's resolved text colour. SetStartIcon/SetEndIcon set
// IconTint; SetIconName and the icon variant must do the same or an icon-only
// button paints white instead of following the font colour.
func TestButtonIcon_TintsToTextColor(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	t.Run("SetIconName", func(t *testing.T) {
		b := inputs.NewButton("i", "")
		b.SetVariant(theme.ButtonIcon)
		b.SetIconName(theme.IconDelete)
		if !b.Label.IconTint {
			t.Error("SetIconName left IconTint=false; icon paints white instead of the text colour")
		}
	})

	t.Run("IconNameThenVariant", func(t *testing.T) {
		b := inputs.NewButton("i", "")
		b.Label.IconName = theme.IconDelete
		b.SetVariant(theme.ButtonIcon)
		if !b.Label.IconTint {
			t.Error("icon variant left IconTint=false for a pre-set IconName")
		}
	})

	t.Run("VariantThenIconNameField", func(t *testing.T) {
		// The order generated .glimmer.go Build() emits: ApplyVariant("Icon")
		// first, then a direct IconName field write. SetVariant's one-shot pass
		// ran while IconName was empty, so tint is reconciled at Layout instead.
		b := inputs.NewButton("i", "")
		b.SetVariant(theme.ButtonIcon)
		b.Label.IconName = theme.IconDelete // direct field write, no setter
		b.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})
		if !b.Label.IconTint {
			t.Error("variant-then-IconName-field left IconTint=false after Layout; icon paints white")
		}
	})

	t.Run("RawIconThenVariant", func(t *testing.T) {
		b := inputs.NewButton("i", "")
		b.Label.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
		b.SetVariant(theme.ButtonIcon)
		if !b.Label.IconTint {
			t.Error("icon variant left IconTint=false for a raw Label.Icon")
		}
	})
}
