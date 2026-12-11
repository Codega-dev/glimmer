package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

func TestDrawDashedLineIsPolylineOfTwo(t *testing.T) {
	paint := func(f func(s canvas.Surface)) *image.RGBA {
		s := canvas.NewCPUSurface(80, 40)
		f(s)
		return s.Image()
	}
	col := color.RGBA{10, 20, 200, 255}
	a := paint(func(s canvas.Surface) { DrawDashedLine(s, 5, 8, 70, 30, 2, 6, 3, col) })
	b := paint(func(s canvas.Surface) {
		DrawDashedPolyline(s, [][2]float64{{5, 8}, {70, 30}}, 2, 6, 3, col)
	})
	if string(a.Pix) != string(b.Pix) {
		t.Error("DrawDashedLine and DrawDashedPolyline of the same two points differ")
	}
}
