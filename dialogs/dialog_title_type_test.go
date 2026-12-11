package dialogs

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// restoreBaseTheme sets the active theme to the default Light spacing and the
// Title role materialised at the given BaseFontSize (rem 1.125, weight 600,
// as the shipped theme resolves it), and restores the starting theme after the
// test. It authors the Title style directly — not through the themes package —
// because themes imports dialogs and so is not importable from a dialogs test.
func restoreBaseTheme(t *testing.T, base int) {
	t.Helper()
	prev := theme.Active()
	tk := theme.Tokens{
		SpacingBase:  4,
		BaseFontSize: base,
		// Opaque card fill and title ink so the title band's background is a
		// uniform surface (not a transparent card over a non-uniform shadow),
		// matching the Light theme the test is modelled on.
		SurfaceHigh: color.RGBA{R: 0xf6, G: 0xf0, B: 0xf8, A: 0xff},
		OnSurface:   color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
	}
	tk.UITextStyles[theme.UITextStyleTitle] = theme.TextStyle{
		FontSize: int(math.Round(float64(base) * 1.125)),
		Weight:   600,
	}
	theme.SetTheme(&theme.Theme{Tokens: tk})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestDialogTitleIsTitleRole verifies the title band's pixels are exactly the
// Title text role: the same title, x and baseline painted by
// render.DrawRichStyledText with theme.UIText(theme.UITextStyleTitle) over the
// same surface fill must match the dialog's title band pixel for pixel.
func TestDialogTitleIsTitleRole(t *testing.T) {
	restoreBaseTheme(t, 18)

	d := NewDialog("d")
	d.Title = "Configure binding"
	d.SetContent(newFakeContent("body", 300, 200))
	d.Show(800, 600)
	t.Cleanup(d.Close)

	card := d.Bounds()
	surf := canvas.NewCPUSurface(800, 600)
	d.drawSurface(surf)
	got := surf.Image()

	_, ascent := theme.UITextMetrics(theme.UITextStyleTitle)
	bandX, bandY := card.X+4, card.Y+dlgTitleTopPad()
	bandW, bandH := card.W-8, dlgTitleH()-dlgTitleTopPad()
	clip := image.Rect(bandX, bandY, bandX+bandW, bandY+bandH)

	ref := canvas.NewCPUSurface(800, 600)
	ref.FillRect(ref.Bounds(), got.RGBAAt(bandX, bandY))
	ty := card.Y + dlgTitleTopPad() + ascent
	render.DrawRichStyledText(ref, d.Title, card.X+d.Padding, ty, theme.Active().Tokens.OnSurface,
		theme.UIText(theme.UITextStyleTitle))
	want := ref.Image()

	fill := want.RGBAAt(bandX, bandY)
	inked, diff := 0, 0
	for y := clip.Min.Y; y < clip.Max.Y; y++ {
		for x := clip.Min.X; x < clip.Max.X; x++ {
			w := want.RGBAAt(x, y)
			if w != fill {
				inked++
			}
			if got.RGBAAt(x, y) != w {
				diff++
			}
		}
	}
	if inked == 0 {
		t.Fatal("reference band is a flat fill: the Title role painted nothing")
	}
	if diff != 0 {
		t.Errorf("title band differs from the Title role's paint in %d of %d pixels", diff, clip.Dx()*clip.Dy())
	}
}

// TestDialogTitleBandFollowsTheRole verifies dlgTitleH is measured from the
// Title role: top pad + the role's line height + Space(4) — 60 at the default
// base 18 and dlgTitleTopPad()+25+16 at BaseFontSize 22 — and that body
// content starts exactly one band below the card top with no header actions.
// A header action icon button stays inside the band at both bases.
func TestDialogTitleBandFollowsTheRole(t *testing.T) {
	for base, line := range map[int]int{18: 20, 22: 25} {
		t.Run(strconv.Itoa(base), func(t *testing.T) {
			restoreBaseTheme(t, base)

			if want := dlgTitleTopPad() + line + 16; dlgTitleH() != want {
				t.Errorf("base %d: dlgTitleH = %d, want %d (top pad + %d line + 16)", base, dlgTitleH(), want, line)
			}
			if base == 18 && dlgTitleH() != 60 {
				t.Errorf("base 18: dlgTitleH = %d, want 60", dlgTitleH())
			}

			d := NewDialog("d")
			d.Title = "Titled"
			d.SetContent(newFakeContent("body", 300, 200))
			d.Show(800, 600)
			t.Cleanup(d.Close)

			card := d.Bounds()
			if got := d.effectiveContent().Bounds().Y - card.Y; got != dlgTitleH() {
				t.Errorf("base %d: body content starts %d below card top, want one title band (%d)", base, got, dlgTitleH())
			}

			d2 := NewDialog("d2")
			d2.Title = "Titled"
			d2.SetContent(newFakeContent("body", 300, 200))
			close := newFakeContent("close", 40, 40)
			d2.AddHeaderAction(close)
			d2.Show(800, 600)
			t.Cleanup(d2.Close)
			b := close.Bounds()
			db := d2.Bounds()
			if b.Y < db.Y || b.Y+b.H > db.Y+dlgTitleH() {
				t.Errorf("base %d: header action Y=%d..%d not within title band %d..%d", base, b.Y, b.Y+b.H, db.Y, db.Y+dlgTitleH())
			}
		})
	}
}
