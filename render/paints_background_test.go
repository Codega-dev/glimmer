package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestPaintsBackgroundBorderMatchesRender is the regression for the
// full-size-layer-of-nothing bug: a style whose background and border paint
// no pixel must report false from PaintsBackgroundBorder, and a CPU render
// of RenderBackgroundBorder onto a cleared surface must leave a
// non-transparent pixel exactly when the predicate is true.
func TestPaintsBackgroundBorderMatchesRender(t *testing.T) {
	opaque := color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}
	clear := color.RGBA{}
	redOpaque := color.RGBA{R: 0xff, A: 0xff}

	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i := range src.Pix {
		src.Pix[i] = 0xff
	}

	cases := []struct {
		name  string
		style *Style
		want  bool
	}{
		{"nil style", nil, false},
		{"nil colour", &Style{}, false},
		{"transparent colour", &Style{BackgroundColor: &clear}, false},
		{"opaque colour", &Style{BackgroundColor: &opaque}, true},
		{"border only", &Style{BorderWidth: 2, BorderColor: &opaque}, true},
		{"border with transparent colour", &Style{BorderWidth: 2, BorderColor: &clear}, false},
		{"gradient", &Style{BackgroundGradient: &Gradient{Start: opaque, End: redOpaque}}, true},
		{"image", &Style{BackgroundImage: src}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.style.PaintsBackgroundBorder(); got != tc.want {
				t.Fatalf("PaintsBackgroundBorder() = %v, want %v", got, tc.want)
			}
			s := canvas.NewCPUSurface(24, 24)
			RenderBackgroundBorder(s, tc.style, Rect{X: 0, Y: 0, W: 24, H: 24})
			if got := hasNonTransparentPixel(s.Image()); got != tc.want {
				t.Fatalf("render left a non-transparent pixel = %v, want %v (predicate/render disagree)", got, tc.want)
			}
		})
	}
}

// hasNonTransparentPixel reports whether img holds any pixel with alpha != 0.
func hasNonTransparentPixel(img *image.RGBA) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.RGBAAt(x, y).A != 0 {
				return true
			}
		}
	}
	return false
}
