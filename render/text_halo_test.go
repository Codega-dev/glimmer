package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestDrawTextHalo is the halo's pixel contract: over a red ground, a
// width-6 white halo drawn before the text leaves the ground visible 5px out
// from a stem, white 2px out (the halo band, half-width 3, cutting the ground
// back around the glyph), and the black text ink on the stem itself — the
// halo is drawn first, the text over it.
func TestDrawTextHalo(t *testing.T) {
	const em = 48.0
	attr := TextAttr{Proportional: true, Family: FamilySans, EmPx: em, Bold: true}
	face := canvas.CPUFace(canvas.FamilySans, em, WeightBold, false)
	const baseline, width = 70, 6
	dot := image.Point{X: 10, Y: baseline}

	red := color.RGBA{204, 51, 34, 255}
	surf := canvas.NewCPUSurface(120, 100)
	surf.FillRect(image.Rect(0, 0, 120, 100), red)
	DrawTextHalo(surf, "H", 10, baseline, attr, width, color.White)
	surf.DrawText("H", face, dot, color.RGBA{A: 0xff})

	// Probe the upper stem: above the crossbar, clear of the top corner's
	// round join, so only the stem's left edge is nearby.
	yProbe := baseline - face.CapHeight()*7/8
	img := surf.Image()

	dark := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return c.R < 128 && c.G < 128 && c.B < 128
	}
	x0 := -1
	for x := 0; x < 120; x++ {
		if dark(x, yProbe) {
			x0 = x
			break
		}
	}
	if x0 < 2 {
		t.Fatalf("no stem ink found in probe row %d", yProbe)
	}

	// 2px left of the stem's edge: inside the halo band → white.
	if got := img.RGBAAt(x0-2, yProbe); got != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("2px left of stem = %v, want white halo", got)
	}
	// 5px left: beyond the 3px half-width → the red ground shows through.
	if got := img.RGBAAt(x0-5, yProbe); got != red {
		t.Errorf("5px left of stem = %v, want red ground %v", got, red)
	}
	// The stem's centre: the black text over the halo.
	x1 := x0
	for x1+1 < 120 && dark(x1+1, yProbe) {
		x1++
	}
	cx := (x0 + x1) / 2
	if c := img.RGBAAt(cx, yProbe); c.A != 255 || c.R > 64 || c.G > 64 || c.B > 64 {
		t.Errorf("stem centre (%d,%d) = %v, want black ink", cx, yProbe, img.RGBAAt(cx, yProbe))
	}
}
