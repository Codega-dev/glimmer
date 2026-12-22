package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// layerCountingSurface wraps a CPU surface and tallies NewLayer calls, so a
// benchmark or test can observe scratch-layer reuse directly.
type layerCountingSurface struct {
	*canvas.CPUSurface
	newLayers int
}

func (c *layerCountingSurface) NewLayer(w, h int) canvas.Surface {
	c.newLayers++
	return c.CPUSurface.NewLayer(w, h)
}

// BenchmarkRoundedGradient measures a rounded gradient surface paint: the
// exact shape every card, hero area and gradient button paints each frame.
func BenchmarkRoundedGradient(b *testing.B) {
	dst := &layerCountingSurface{CPUSurface: canvas.NewCPUSurface(160, 120)}
	g := &Gradient{
		Start: color.RGBA{R: 0xf0, G: 0x40, B: 0x20, A: 0xff},
		End:   color.RGBA{R: 0x20, G: 0x60, B: 0xf0, A: 0xff},
	}
	area := image.Rect(8, 8, 152, 112)
	corners := Corners{TL: 14, TR: 14, BR: 14, BL: 14}
	paint := func(layer canvas.Surface, local image.Rectangle) {
		drawGradient(layer, local, g)
	}
	// Warm the gradient layer cache and the rounded scratch layer.
	PaintRoundedClipped(dst, area, corners, paint)
	layersAfterWarm := dst.newLayers
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		PaintRoundedClipped(dst, area, corners, paint)
	}
	b.ReportMetric(float64(dst.newLayers-layersAfterWarm)/float64(b.N), "layers/op")
}
