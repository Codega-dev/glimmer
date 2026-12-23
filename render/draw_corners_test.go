package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestPaintRoundedClippedEqualCornersUnchanged pins the exported helper against
// the sequence it replaced: paint into an area-sized layer at a local origin,
// then stamp it onto dst through DrawSurfaceClipped with a RoundedRectCorners
// clip. Equal corners take the identical code path inside PaintRoundedClipped,
// so the output must be byte-identical to the manual sequence — the contract
// every caller that used to pass four equal radii still relies on.
func TestPaintRoundedClippedEqualCornersUnchanged(t *testing.T) {
	const w, h, radius = 64, 48, 10
	g := &Gradient{Start: color.RGBA{R: 0xff, G: 0x40, A: 0xff}, End: color.RGBA{B: 0xff, A: 0xff}}
	area := image.Rect(4, 6, 4+w, 6+h)
	paint := func(layer canvas.Surface, local image.Rectangle) {
		drawGradient(layer, local, g)
	}

	got := canvas.NewCPUSurface(w+12, h+16)
	PaintRoundedClipped(got, area, Corners{TL: radius, TR: radius, BR: radius, BL: radius}, paint)

	want := canvas.NewCPUSurface(w+12, h+16)
	layer := want.NewLayer(area.Dx(), area.Dy())
	paint(layer, image.Rect(0, 0, area.Dx(), area.Dy()))
	var clip canvas.Path
	clip.RoundedRectCorners(area, radius, radius, radius, radius)
	want.DrawSurfaceClipped(layer, area.Min, &clip)

	gotImg, wantImg := got.Image(), want.Image()
	b := gotImg.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if gp, wp := gotImg.RGBAAt(x, y), wantImg.RGBAAt(x, y); gp != wp {
				t.Fatalf("pixel (%d,%d): PaintRoundedClipped = %v, manual clip = %v", x, y, gp, wp)
			}
		}
	}

	// Sanity: the clip actually engaged — the top-left corner pixel lies inside
	// the corner square but outside the arc (transparent), the centre is painted.
	if c := gotImg.RGBAAt(area.Min.X+1, area.Min.Y+1); c.A != 0 {
		t.Fatalf("corner pixel (%d,%d) = %v, want transparent (clip did not engage)", area.Min.X+1, area.Min.Y+1, c)
	}
	if c := gotImg.RGBAAt(area.Min.X+w/2, area.Min.Y+h/2); c.A != 0xff {
		t.Fatalf("centre pixel (%d,%d) = %v, want opaque", area.Min.X+w/2, area.Min.Y+h/2, c)
	}
}
