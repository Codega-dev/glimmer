package render

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

func clearRoundedLayerPoolForTest() {
	roundedLayerMu.Lock()
	for k, list := range roundedLayerPool {
		for _, l := range list {
			canvas.ReleaseLayer(l)
		}
		delete(roundedLayerPool, k)
	}
	roundedLayerCount = 0
	roundedLayerMu.Unlock()
}

// TestRoundedGradientReusesLayer: N paints of one rounded gradient size ask
// the destination backend for a layer once, then reuse the cleared scratch.
func TestRoundedGradientReusesLayer(t *testing.T) {
	clearRoundedLayerPoolForTest()
	t.Cleanup(clearRoundedLayerPoolForTest)

	dst := &layerCountingSurface{CPUSurface: canvas.NewCPUSurface(120, 90)}
	area := image.Rect(6, 5, 6+72, 5+52)
	corners := Corners{TL: 12, TR: 12, BR: 12, BL: 12}
	g := &Gradient{
		Start: color.RGBA{R: 220, G: 60, B: 30, A: 255},
		End:   color.RGBA{R: 30, G: 80, B: 220, A: 255},
	}
	paints := 0
	paint := func(layer canvas.Surface, local image.Rectangle) {
		paints++
		drawGradient(layer, local, g)
	}
	const n = 8
	for i := 0; i < n; i++ {
		PaintRoundedClipped(dst, area, corners, paint)
	}
	if paints != n {
		t.Fatalf("paint callback ran %d times, want %d", paints, n)
	}
	if dst.newLayers != 1 {
		t.Fatalf("backend saw %d layers for %d identical paints, want 1", dst.newLayers, n)
	}
}

// foreignRoundedSurface is a second backend: it wraps CPU pixels but accepts
// only its own layers, the way the GPU and CPU backends reject each other's.
type foreignRoundedSurface struct {
	*canvas.CPUSurface
	newLayers int
}

func (s *foreignRoundedSurface) NewLayer(w, h int) canvas.Surface {
	s.newLayers++
	return &foreignRoundedSurface{CPUSurface: canvas.NewCPUSurface(w, h)}
}

func (s *foreignRoundedSurface) OwnsLayer(src canvas.Surface) bool {
	_, ok := src.(*foreignRoundedSurface)
	return ok
}

func (s *foreignRoundedSurface) DrawSurfaceClipped(src canvas.Surface, at image.Point, clip *canvas.Path) {
	if l, ok := src.(*foreignRoundedSurface); ok {
		s.CPUSurface.DrawSurfaceClipped(l.CPUSurface, at, clip)
	}
}

// TestPaintRoundedClippedHonorsLayerOwnership: the scratch pool never hands a
// backend a layer made by another, even for the same size.
func TestPaintRoundedClippedHonorsLayerOwnership(t *testing.T) {
	clearRoundedLayerPoolForTest()
	t.Cleanup(clearRoundedLayerPoolForTest)

	cpu := &layerCountingSurface{CPUSurface: canvas.NewCPUSurface(80, 70)}
	foreign := &foreignRoundedSurface{CPUSurface: canvas.NewCPUSurface(80, 70)}
	area := image.Rect(3, 4, 3+50, 4+40)
	corners := Corners{TL: 8, TR: 8, BR: 8, BL: 8}
	paint := func(layer canvas.Surface, local image.Rectangle) {
		layer.FillRect(local, color.RGBA{R: 40, G: 120, B: 80, A: 255})
	}

	PaintRoundedClipped(cpu, area, corners, paint)
	PaintRoundedClipped(cpu, area, corners, paint)
	if cpu.newLayers != 1 {
		t.Fatalf("cpu backend saw %d layers, want 1 reused", cpu.newLayers)
	}
	PaintRoundedClipped(foreign, area, corners, paint)
	if foreign.newLayers != 1 {
		t.Fatalf("foreign backend allocated %d layers on first paint, want 1", foreign.newLayers)
	}
	PaintRoundedClipped(foreign, area, corners, paint)
	if foreign.newLayers != 1 {
		t.Fatalf("foreign backend saw %d layers on second paint, want its own 1 reused", foreign.newLayers)
	}
	PaintRoundedClipped(cpu, area, corners, paint)
	if cpu.newLayers != 1 {
		t.Fatalf("cpu backend saw %d layers after foreign paint, want its own 1 reused", cpu.newLayers)
	}
}

// releaseCountingSurface records canvas.ReleaseLayer calls on its layers so
// the pool's bounded eviction can be observed.
type releaseCounter struct{ released int }

type releaseCountingSurface struct {
	*canvas.CPUSurface
	rel *releaseCounter
}

type releaseCountingLayer struct {
	*canvas.CPUSurface
	rel *releaseCounter
}

func (l *releaseCountingLayer) Release() { l.rel.released++ }

func (s *releaseCountingSurface) NewLayer(w, h int) canvas.Surface {
	return &releaseCountingLayer{CPUSurface: canvas.NewCPUSurface(w, h), rel: s.rel}
}

func (s *releaseCountingSurface) OwnsLayer(src canvas.Surface) bool {
	_, ok := src.(*releaseCountingLayer)
	return ok
}

func (s *releaseCountingSurface) DrawSurfaceClipped(src canvas.Surface, at image.Point, clip *canvas.Path) {
	if l, ok := src.(*releaseCountingLayer); ok {
		s.CPUSurface.DrawSurfaceClipped(l.CPUSurface, at, clip)
	}
}

// TestRoundedLayerPoolBoundedReleasesEvictions: filling the pool with more
// distinct sizes than its bound evicts and releases a layer rather than
// growing without limit.
func TestRoundedLayerPoolBoundedReleasesEvictions(t *testing.T) {
	clearRoundedLayerPoolForTest()
	t.Cleanup(clearRoundedLayerPoolForTest)

	rel := &releaseCounter{}
	dst := &releaseCountingSurface{CPUSurface: canvas.NewCPUSurface(400, 400), rel: rel}
	paint := func(layer canvas.Surface, local image.Rectangle) {
		layer.FillRect(local, color.RGBA{A: 255})
	}
	for i := 0; i < roundedLayerPoolMax+3; i++ {
		w := (i + 1) * roundedLayerBucket
		h := (i + 1) * roundedLayerBucket
		area := image.Rect(1, 1, 1+w, 1+h)
		PaintRoundedClipped(dst, area, Corners{TL: 4, TR: 4, BR: 4, BL: 4}, paint)
	}
	if rel.released < 3 {
		t.Fatalf("pool evicted %d layers (released), want at least 3 to keep it bounded", rel.released)
	}
	roundedLayerMu.Lock()
	count := roundedLayerCount
	roundedLayerMu.Unlock()
	if count > roundedLayerPoolMax {
		t.Fatalf("pool holds %d layers, want at most %d", count, roundedLayerPoolMax)
	}
}
