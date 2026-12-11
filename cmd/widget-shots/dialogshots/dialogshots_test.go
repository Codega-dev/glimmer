package dialogshots

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// scrimOverPage is the canvas pixel where the modal scrim washes the page
// fill: FillRect composites source-over, so the corner reads as the blend,
// not the raw scrim tone.
func scrimOverPage(page, scrim color.RGBA) color.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	dst.SetRGBA(0, 0, page)
	draw.Draw(dst, dst.Bounds(), image.NewUniform(canvas.Premultiply(scrim)), image.Point{}, draw.Over)
	return dst.RGBAAt(0, 0)
}

// TestDialogScenesFillTheCanvas requires every dialog shot to sit on the
// full 1060x440 canvas: the dialog and its scrim always cover the whole
// frame, never a smaller per-shot rectangle.
func TestDialogScenesFillTheCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	page := theme.Active().Tokens.SurfaceDim
	scrim := render.WithOpacity(theme.Active().Tokens.Scrim, render.ScrimOpacity)
	wantScrim := scrimOverPage(page, scrim)
	for _, s := range All() {
		if s.W != shotW || s.H != shotH {
			t.Errorf("%s: canvas %dx%d, want full %dx%d", s.Name, s.W, s.H, shotW, shotH)
		}
		sc := scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: s.Make}
		img := scenes.Render(sc)
		corners := [][2]int{{2, 2}, {s.W - 3, s.H - 3}}
		if s.Name == "dialog-non-modal" {
			// No scrim: the top of the canvas stays page fill. (The
			// bottom-anchored banner covers the bottom corner, so only
			// the top corner reads page.)
			if got := img.RGBAAt(2, 2); got != page {
				t.Errorf("%s: corner (2,2) = %v, want page fill %v (no scrim)", s.Name, got, page)
			}
			continue
		}
		if s.Name == "dialog-fullscreen" {
			// Full-screen covers the viewport with the surface and no
			// scrim: corners must still not show the page fill.
			for _, c := range corners {
				if got := img.RGBAAt(c[0], c[1]); got == page {
					t.Errorf("%s: corner (%d,%d) shows the page fill — surface should fill the canvas", s.Name, c[0], c[1])
				}
			}
			continue
		}
		for _, c := range corners {
			if got := img.RGBAAt(c[0], c[1]); got != wantScrim {
				t.Errorf("%s: corner (%d,%d) = %v, want scrim-over-page %v", s.Name, c[0], c[1], got, wantScrim)
			}
		}
	}
}
