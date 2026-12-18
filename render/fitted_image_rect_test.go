package render

import (
	"image"
	"testing"
)

// TestFittedImageRect pins the placement math factored out of drawFittedImage:
// a 200x100 image fitted into a 100x100 area per Cover, Contain and Stretch,
// plus the Tile case (repeated at natural size, so no single rectangle) and
// the degenerate inputs.
func TestFittedImageRect(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 100))
	area := image.Rect(0, 0, 100, 100)
	cases := []struct {
		name string
		area image.Rectangle
		img  image.Image
		fit  BackgroundFit
		want image.Rectangle
	}{
		// Cover scales to the larger factor (1.0 here) and centres: 200x100
		// overflows the width by 50px on each side.
		{"Cover", area, img, BackgroundCover, image.Rect(-50, 0, 150, 100)},
		// Contain scales to the smaller factor (0.5): 100x50 centred
		// vertically, 25px of slack above and below.
		{"Contain", area, img, BackgroundContain, image.Rect(0, 25, 100, 75)},
		// Stretch scales each axis independently: the full area.
		{"Stretch", area, img, BackgroundStretch, image.Rect(0, 0, 100, 100)},
		// Tile repeats at natural size; there is no single drawn rectangle.
		{"Tile", area, img, BackgroundTile, image.Rectangle{}},
		// The placement is relative to the area, not the origin: Contain in
		// an area at (10, 20) lands at (10, 45).
		{"ContainOffset", image.Rect(10, 20, 110, 120), img, BackgroundContain, image.Rect(10, 45, 110, 95)},
		// Degenerate image or area: the empty rectangle, never a bogus fit.
		{"EmptyImg", area, image.NewRGBA(image.Rect(0, 0, 0, 0)), BackgroundCover, image.Rectangle{}},
		{"EmptyArea", image.Rect(0, 0, 0, 0), img, BackgroundCover, image.Rectangle{}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := FittedImageRect(c.img, c.area, c.fit)
			if got != c.want {
				t.Errorf("FittedImageRect(%v, fit %d) = %v, want %v", c.area, c.fit, got, c.want)
			}
		})
	}
}
