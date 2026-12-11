package canvas

import (
	"image"
	"image/color"
	"testing"
)

// TestSubSurfaceClips verifies a SubSurface confines FillRect and Fill to its
// clip while keeping the parent coordinate system — both an origin clip (left
// half) and a non-origin clip (right half), so the mask-alignment math is
// exercised in both directions.
func TestSubSurfaceClips(t *testing.T) {
	bg := color.RGBA{0x20, 0x20, 0x20, 0xff}
	red := color.RGBA{0xd0, 0x30, 0x30, 0xff}

	cases := []struct {
		name          string
		clip          image.Rectangle
		insideX, outX int
	}{
		{"left-half", image.Rect(0, 0, 50, 100), 25, 75},
		{"right-half", image.Rect(50, 0, 100, 100), 75, 25},
	}
	for _, tc := range cases {
		// FillRect through the clip.
		s := NewCPUSurface(100, 100)
		s.FillRect(image.Rect(0, 0, 100, 100), bg)
		s.SubSurface(tc.clip).FillRect(image.Rect(0, 0, 100, 100), red)
		if got := s.Image().RGBAAt(tc.insideX, 50); got != red {
			t.Errorf("%s FillRect inside clip: got %v want %v", tc.name, got, red)
		}
		if got := s.Image().RGBAAt(tc.outX, 50); got != bg {
			t.Errorf("%s FillRect outside clip: got %v want %v", tc.name, got, bg)
		}

		// Fill (path) through the clip: a full-surface rect path.
		s2 := NewCPUSurface(100, 100)
		s2.FillRect(image.Rect(0, 0, 100, 100), bg)
		var p Path
		p.RoundedRect(image.Rect(0, 0, 100, 100), 0)
		s2.SubSurface(tc.clip).Fill(&p, red)
		if got := s2.Image().RGBAAt(tc.insideX, 50); got != red {
			t.Errorf("%s Fill inside clip: got %v want %v", tc.name, got, red)
		}
		if got := s2.Image().RGBAAt(tc.outX, 50); got != bg {
			t.Errorf("%s Fill outside clip: got %v want %v", tc.name, got, bg)
		}
	}
}
