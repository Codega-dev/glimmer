package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestFillApplyTo_ImagePrecedence verifies an image fill wins over gradient and
// keeps its color as the backdrop, while a non-image fill clears any image.
func TestFillApplyTo_ImagePrecedence(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))

	var st Style
	st.BackgroundGradient = &Gradient{Start: color.RGBA{A: 0xff}}
	Fill{Image: img, Color: color.RGBA{R: 1, A: 0xff}, ImageFit: BackgroundContain}.ApplyTo(&st)
	if st.BackgroundImage != img {
		t.Fatalf("image fill: BackgroundImage not set")
	}
	if st.BackgroundImageFit != BackgroundContain {
		t.Errorf("image fill: fit = %d, want %d", st.BackgroundImageFit, BackgroundContain)
	}
	if st.BackgroundGradient != nil {
		t.Errorf("image fill: gradient should be cleared")
	}
	if st.BackgroundColor == nil || st.BackgroundColor.R != 1 {
		t.Errorf("image fill: backdrop color not retained, got %v", st.BackgroundColor)
	}

	// A solid fill onto the same style must drop the image.
	Fill{Color: color.RGBA{B: 9, A: 0xff}}.ApplyTo(&st)
	if st.BackgroundImage != nil {
		t.Errorf("solid fill: image should be cleared")
	}
}

// TestRenderBackgroundImage_NoPanic is a smoke test that the image background
// path composites without panicking for each fit. (The old background-surface
// cache — and its TestSurfaceCacheKey_ImageDistinct guard — were retired in the
// Surface flip: DrawBackgroundBorder now paints directly onto the target.)
func TestRenderBackgroundImage_NoPanic(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 6)) // non-square so cover/contain differ
	target := canvas.NewCPUSurface(20, 20)
	for _, fit := range []BackgroundFit{BackgroundCover, BackgroundContain, BackgroundStretch, BackgroundTile} {
		st := &Style{
			BackgroundColor:    &color.RGBA{A: 0xff},
			BackgroundImage:    src,
			BackgroundImageFit: fit,
			BorderRadius:       6,
			BorderWidth:        1,
			BorderColor:        &color.RGBA{R: 0xff, A: 0xff},
		}
		RenderBackgroundBorder(target, st, Rect{X: 0, Y: 0, W: 20, H: 20})
	}
}
