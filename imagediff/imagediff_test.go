package imagediff

import (
	"image"
	"image/color"
	"testing"
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

var (
	white = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	black = color.RGBA{0x00, 0x00, 0x00, 0xFF}
)

func TestCompare_Identical(t *testing.T) {
	a := solid(20, 10, white)
	b := solid(20, 10, white)
	r := Compare(a, b, Tolerance{})
	if r.Changed() {
		t.Fatalf("identical images reported changed: %+v", r)
	}
	if r.ChangedPixels != 0 || r.TotalPixels != 200 {
		t.Fatalf("changed=%d total=%d, want 0/200", r.ChangedPixels, r.TotalPixels)
	}
}

func TestCompare_OnePixel(t *testing.T) {
	a := solid(20, 10, white)
	b := solid(20, 10, white)
	b.SetRGBA(5, 3, black)
	r := Compare(a, b, Tolerance{})
	if !r.Changed() {
		t.Fatal("one-pixel change not reported changed")
	}
	if r.ChangedPixels != 1 {
		t.Fatalf("ChangedPixels=%d, want 1", r.ChangedPixels)
	}
	if r.MaxChannelDelta != 255 {
		t.Fatalf("MaxChannelDelta=%d, want 255", r.MaxChannelDelta)
	}
	if want := image.Rect(5, 3, 6, 4); r.DiffBBox != want {
		t.Fatalf("DiffBBox=%v, want %v", r.DiffBBox, want)
	}
}

func TestCompare_WithinChannelTolerance(t *testing.T) {
	a := solid(8, 8, color.RGBA{100, 100, 100, 255})
	b := solid(8, 8, color.RGBA{101, 99, 100, 255}) // ±1, under default slop 2
	r := Compare(a, b, Tolerance{})
	if r.Changed() {
		t.Fatalf("sub-tolerance drift reported changed: %+v", r)
	}
}

func TestCompare_NoiseFloor(t *testing.T) {
	a := solid(10, 10, white)
	b := solid(10, 10, white)
	b.SetRGBA(0, 0, black)
	b.SetRGBA(1, 1, black) // 2 changed pixels
	r := Compare(a, b, Tolerance{NoiseFloor: 2})
	if r.Changed() {
		t.Fatalf("2 changed pixels at NoiseFloor=2 should not trip: %+v", r)
	}
	if r.ChangedPixels != 2 {
		t.Fatalf("ChangedPixels=%d, want 2 (count is raw, floor only affects Changed())", r.ChangedPixels)
	}
	r3 := Compare(a, b, Tolerance{NoiseFloor: 1})
	if !r3.Changed() {
		t.Fatal("2 changed pixels at NoiseFloor=1 should trip")
	}
}

func TestCompare_SizeMismatch(t *testing.T) {
	r := Compare(solid(20, 10, white), solid(21, 10, white), Tolerance{})
	if !r.SizeMismatch || !r.Changed() {
		t.Fatalf("size mismatch not flagged: %+v", r)
	}
	if r.Diff != nil {
		t.Fatal("Diff should be nil on size mismatch")
	}
}
