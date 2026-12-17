package render

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestUITextZoomed: k of 1 is the plain UI text, and a smaller k is narrower
// and paints narrower ink.
func TestUITextZoomed(t *testing.T) {
	if got, want := MeasureUITextZoomed("Label", 1), MeasureUITextWidth("Label"); got != want {
		t.Errorf("k=1 width = %d, want %d", got, want)
	}
	full, half := MeasureUITextZoomed("Label", 1), MeasureUITextZoomed("Label", 0.5)
	if half >= full {
		t.Errorf("k=0.5 width %d is not below k=1 width %d", half, full)
	}
	ink := func(k float64) int {
		s := canvas.NewCPUSurface(120, 40)
		DrawUITextZoomed(s, "Label", 2, 28, color.RGBA{A: 255}, k)
		right := 0
		img := s.Image()
		for y := 0; y < 40; y++ {
			for x := 0; x < 120; x++ {
				if img.RGBAAt(x, y).A != 0 {
					right = max(right, x)
				}
			}
		}
		return right
	}
	if a, b := ink(1), ink(0.5); b >= a {
		t.Errorf("ink at k=0.5 reaches x=%d, not left of k=1's x=%d", b, a)
	}
}
