package render

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestFidelityDemo renders — entirely on the pure-Go CPU backend — the pieces the
// Surface flip had lost and this change restores: weighted text (regular vs
// bold via the go-text wght axis) and gradient/image backgrounds whose corners
// correctly follow a rounded card. Writes a PNG for eyeball review and asserts
// the rounded corners let the page background show through.
func TestFidelityDemo(t *testing.T) {
	const W, H = 520, 300
	s := canvas.NewCPUSurface(W, H)
	pageBG := color.RGBA{0x16, 0x17, 0x1b, 0xff}
	s.FillRect(image.Rect(0, 0, W, H), pageBG)

	// Regular vs bold, same size — the restored variable weight on CPU.
	white := color.RGBA{0xec, 0xec, 0xf0, 0xff}
	s.DrawText("Regular weight 400", s.NewFace(canvas.FamilySans, 24, 400, false), image.Pt(24, 44), white)
	s.DrawText("Bold weight 700", s.NewFace(canvas.FamilySans, 24, 700, false), image.Pt(24, 80), white)

	// A gradient inside a rounded card — corners must follow the card.
	grad := Rect{X: 24, Y: 108, W: 220, H: 150}
	RenderBackgroundBorder(s, &Style{
		BackgroundGradient: &Gradient{
			Direction: "vertical",
			Start:     color.RGBA{0x5b, 0x8d, 0xef, 0xff},
			End:       color.RGBA{0x9b, 0x5b, 0xef, 0xff},
		},
		BorderRadius: 22,
		BorderWidth:  2,
		BorderColor:  &color.RGBA{0xff, 0xff, 0xff, 0x40},
	}, grad)

	// An image inside a rounded card — a checker source so the rounding is obvious.
	checker := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			c := color.RGBA{0x30, 0x30, 0x38, 0xff}
			if (x/4+y/4)%2 == 0 {
				c = color.RGBA{0xe0, 0xa0, 0x40, 0xff}
			}
			checker.SetRGBA(x, y, c)
		}
	}
	imgCard := Rect{X: 276, Y: 108, W: 220, H: 150}
	RenderBackgroundBorder(s, &Style{
		BackgroundColor:    &color.RGBA{0x22, 0x22, 0x28, 0xff},
		BackgroundImage:    checker,
		BackgroundImageFit: BackgroundCover,
		BorderRadius:       22,
		BorderWidth:        2,
		BorderColor:        &color.RGBA{0xff, 0xff, 0xff, 0x40},
	}, imgCard)

	out := filepath.Join(os.TempDir(), "glimmer_fidelity_demo.png")
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, s.Image()); err != nil {
		t.Fatal(err)
	}
	t.Logf("wrote %s (%dx%d)", out, W, H)

	if got := s.Image().RGBAAt(grad.X+1, grad.Y+1); got != pageBG {
		t.Errorf("gradient card corner not rounded: got %v, want page bg %v", got, pageBG)
	}
	if got := s.Image().RGBAAt(imgCard.X+1, imgCard.Y+1); got != pageBG {
		t.Errorf("image card corner not rounded: got %v, want page bg %v", got, pageBG)
	}
}
