package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

func TestDrawGradientCachedMatchesStrips(t *testing.T) {
	g := &Gradient{Start: color.RGBA{255, 0, 0, 255}, End: color.RGBA{0, 0, 255, 255}, Direction: "horizontal"}
	for _, dir := range []string{"horizontal", "vertical"} {
		g.Direction = dir
		want := canvas.NewCPUSurface(40, 30)
		paintGradientStrips(want, image.Rect(5, 4, 35, 24), g)
		got := canvas.NewCPUSurface(40, 30)
		drawGradient(canvas.NewCPUSurface(40, 30), image.Rect(5, 4, 35, 24), g) // fills the cache
		drawGradient(got, image.Rect(5, 4, 35, 24), g)                          // served from it
		assertSamePixels(t, dir, got, want)
	}
}

// foreignSurface is a second backend: CPU pixels underneath, but its blits
// accept only its own layers and the CPU blits reject them, the way the GPU
// and CPU backends reject each other's.
type foreignSurface struct{ *canvas.CPUSurface }

func (f foreignSurface) NewLayer(w, h int) canvas.Surface {
	return foreignSurface{canvas.NewCPUSurface(w, h)}
}

func (f foreignSurface) OwnsLayer(src canvas.Surface) bool {
	_, ok := src.(foreignSurface)
	return ok
}

func (f foreignSurface) DrawSurface(src canvas.Surface, at image.Point) {
	if l, ok := src.(foreignSurface); ok {
		f.CPUSurface.DrawSurface(l.CPUSurface, at)
	}
}

// TestDrawGradientCacheIsPerBackend: a gradient layer cached by one backend is
// never blitted onto another. print renders CPU pages in the same
// process as the GPU window, and a backend's DrawSurface drops a foreign layer
// without a word, so a cache keyed only on the gradient left every surface
// after the first backend's without its gradient fill.
func TestDrawGradientCacheIsPerBackend(t *testing.T) {
	gradientMu.Lock()
	clear(gradientLayers)
	gradientLayerCount = 0
	gradientMu.Unlock()

	g := &Gradient{Start: color.RGBA{0, 160, 0, 255}, End: color.RGBA{200, 0, 120, 255}, Direction: "vertical"}
	r := image.Rect(2, 3, 22, 33)
	want := canvas.NewCPUSurface(30, 40)
	paintGradientStrips(want, r, g)

	foreign := foreignSurface{canvas.NewCPUSurface(30, 40)}
	drawGradient(foreign, r, g) // the foreign backend caches its layer first
	assertSamePixels(t, "foreign", foreign.CPUSurface, want)

	cpu := canvas.NewCPUSurface(30, 40)
	drawGradient(cpu, r, g)
	assertSamePixels(t, "cpu after foreign", cpu, want)

	// A surface that cannot say which layers it owns is painted directly.
	plain := canvas.NewCPUSurface(30, 40)
	drawGradient(struct{ canvas.Surface }{plain}, r, g)
	assertSamePixels(t, "non-owner", plain, want)
}

func assertSamePixels(t *testing.T, name string, got, want *canvas.CPUSurface) {
	t.Helper()
	b := want.Image().Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if a, w := got.Image().RGBAAt(x, y), want.Image().RGBAAt(x, y); a != w {
				t.Fatalf("%s (%d,%d) = %v, want %v", name, x, y, a, w)
			}
		}
	}
}
