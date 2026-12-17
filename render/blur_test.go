package render

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// lineOnWhite builds a w×h white image with a one-pixel black vertical line
// at lineX.
func lineOnWhite(w, h, lineX int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	for y := 0; y < h; y++ {
		i := y*img.Stride + lineX*4
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = 0, 0, 0
	}
	return img
}

func isWhitePixel(c color.Color) bool {
	r, g, b, a := c.RGBA()
	return r == 0xffff && g == 0xffff && b == 0xffff && a == 0xffff
}

func TestBlurSpreadsAndIsDeterministic(t *testing.T) {
	cases := []struct {
		name   string
		radius int
		nearLo int // non-white pixels must reach at least this far
		nearHi int // ... and no further than this ("about" the radius)
		far    int // no non-white pixel at or beyond this distance
	}{
		{"radius 6", 6, 4, 8, 8},
		{"radius 24 downscaled", 24, 16, 28, 30},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := lineOnWhite(120, 9, 60)
			got := BlurImage(src, tc.radius)
			if got.Bounds() != src.Bounds() {
				t.Fatalf("bounds = %v, want the source bounds", got.Bounds())
			}
			reach := 0
			for dx := 1; dx < 60; dx++ {
				for _, x := range [2]int{60 - dx, 60 + dx} {
					if !isWhitePixel(got.At(x, 4)) && dx > reach {
						reach = dx
					}
				}
			}
			if reach < tc.nearLo || reach > tc.nearHi {
				t.Errorf("non-white reach = %d px, want about %d px each side of the line", reach, tc.radius)
			}
			t.Logf("non-white reach = %d px", reach)
			for dx := tc.far; dx < 60; dx++ {
				for _, x := range [2]int{60 - dx, 60 + dx} {
					if !isWhitePixel(got.At(x, 4)) {
						t.Fatalf("non-white pixel %d px from the line, want none beyond %d px", dx, tc.far)
					}
				}
			}
			again := BlurImage(src, tc.radius)
			if again.Bounds() != got.Bounds() || !bytes.Equal(again.Pix, got.Pix) {
				t.Fatal("two blur runs are not byte-identical")
			}
		})
	}
}

func TestBlurEdgeCases(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for i := range src.Pix {
		src.Pix[i] = byte(i * 7 % 256)
	}
	for _, radius := range []int{0, -3} {
		got := BlurImage(src, radius)
		if got == src {
			t.Errorf("radius %d returned the source itself", radius)
		}
		if got.Bounds() != src.Bounds() {
			t.Errorf("radius %d bounds = %v, want %v", radius, got.Bounds(), src.Bounds())
		}
		if !bytes.Equal(got.Pix, src.Pix) {
			t.Errorf("radius %d did not return a copy of src", radius)
		}
	}

	empty := image.NewRGBA(image.Rect(0, 0, 0, 0))
	if got := BlurImage(empty, 3); got.Bounds() != empty.Bounds() {
		t.Errorf("empty src bounds = %v, want %v", got.Bounds(), empty.Bounds())
	}
	offset := image.NewRGBA(image.Rect(2, 3, 2, 3))
	if got := BlurImage(offset, 1); got.Bounds() != offset.Bounds() {
		t.Errorf("empty offset src bounds = %v, want %v", got.Bounds(), offset.Bounds())
	}

	// A fully transparent border must not darken the opaque centre: over
	// premultiplied RGBA the transparent pixels contribute zero, so every
	// pixel the blur gives an alpha keeps the centre's white colour.
	transparent := image.NewRGBA(image.Rect(0, 0, 9, 9))
	i := (4*transparent.Stride + 4*4)
	transparent.Pix[i], transparent.Pix[i+1], transparent.Pix[i+2], transparent.Pix[i+3] = 255, 255, 255, 255
	got := BlurImage(transparent, 2)
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			r, g, b, a := got.At(x, y).RGBA()
			if a == 0 {
				continue
			}
			// Premultiplied result: each colour channel tracks its alpha, so
			// a white centre fades rather than becoming a saturated halo.
			for _, ch := range []uint32{r, g, b} {
				if int(ch) > int(a)+2*257 || int(ch) < int(a)-2*257 {
					t.Fatalf("pixel (%d,%d) = (%d,%d,%d) at alpha %d: the transparent border darkened it", x, y, r/257, g/257, b/257, a/257)
				}
			}
		}
	}
}

func TestBlurredImageCaches(t *testing.T) {
	blurMu.Lock()
	clear(blurCache)
	blurCount = 0
	blurMu.Unlock()

	src := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for i := range src.Pix {
		src.Pix[i] = byte(i * 13 % 256)
	}
	a := BlurredImage(src, 2)
	b := BlurredImage(src, 2)
	if a == nil || a != b {
		t.Fatalf("same src and radius returned different results (%v, %v)", a, b)
	}
	c := BlurredImage(src, 5)
	if c == a {
		t.Fatal("a different radius returned the same result")
	}

	// A src whose dynamic type is not comparable cannot key the map, so it
	// is blurred without caching: two calls hand back different results.
	nc := nonComparableImage{buf: []byte{1, 2, 3}}
	d := BlurredImage(nc, 2)
	e := BlurredImage(nc, 2)
	if d == nil || d == e {
		t.Fatal("a non-comparable src was cached")
	}
}

// nonComparableImage implements image.Image by value but holds a slice, so
// its dynamic type is not comparable and cannot key the blur cache.
type nonComparableImage struct {
	buf []byte
}

func (n nonComparableImage) ColorModel() color.Model { return color.RGBAModel }
func (n nonComparableImage) Bounds() image.Rectangle { return image.Rect(0, 0, 8, 8) }
func (n nonComparableImage) At(x, y int) color.Color { return color.RGBA{255, 0, 0, 255} }
