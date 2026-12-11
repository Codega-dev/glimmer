package canvas

import (
	"image"
	"image/color"
	"testing"
)

func whiteSquare(n int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			img.SetRGBA(x, y, color.RGBA{0xff, 0xff, 0xff, 0xff})
		}
	}
	return img
}

// TestDrawImageRectTinted checks a white source recolours to the tint, and that
// the untinted path leaves it white.
func TestDrawImageRectTinted(t *testing.T) {
	src := whiteSquare(20)
	green := color.RGBA{0x40, 0xc0, 0x60, 0xff}

	s := NewCPUSurface(60, 60)
	s.DrawImageRectTinted(src, image.Rect(10, 10, 30, 30), green)
	if got := s.Image().RGBAAt(20, 20); got != green {
		t.Errorf("tinted white -> tint colour: got %v want %v", got, green)
	}

	s2 := NewCPUSurface(60, 60)
	s2.DrawImageRect(src, image.Rect(10, 10, 30, 30))
	white := color.RGBA{0xff, 0xff, 0xff, 0xff}
	if got := s2.Image().RGBAAt(20, 20); got != white {
		t.Errorf("untinted -> white: got %v want %v", got, white)
	}
}

// TestDrawIconCentres checks DrawIcon stamps the image centred at its natural
// size, recoloured, leaving the rest transparent.
func TestDrawIconCentres(t *testing.T) {
	s := NewCPUSurface(60, 60)
	blue := color.RGBA{0x40, 0x60, 0xd0, 0xff}
	DrawIcon(s, whiteSquare(10), 30, 30, blue)

	if got := s.Image().RGBAAt(30, 30); got != blue {
		t.Errorf("icon centre: got %v want %v", got, blue)
	}
	if got := s.Image().RGBAAt(5, 5); (got != color.RGBA{}) {
		t.Errorf("outside icon should be transparent: got %v", got)
	}
}
