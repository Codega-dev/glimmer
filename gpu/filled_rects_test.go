package gpu

import (
	"image"
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// TestDrawFilledRects_NoPanicAcrossBatchBoundary exercises the ebiten fill
// batcher on an empty input, small fills, and a batch large enough to cross the
// uint16 index-space flush boundary (>16384 rects). Pixels can't be read back
// under plain `go test`, so this guards the geometry/flush bookkeeping doesn't
// panic or overflow — the subtle part of the batching.
func TestDrawFilledRects_NoPanicAcrossBatchBoundary(t *testing.T) {
	raw := ebiten.NewImage(64, 64)
	s := NewEbitenSurface(raw)
	col := color.RGBA{R: 10, G: 20, B: 30, A: 255}

	// EbitenSurface.FillRect composes single rects through the batcher: no-panic,
	// zero-area fills skipped.
	s.FillRect(image.Rect(1, 1, 3, 3), col)
	s.FillRect(image.Rect(0, 0, 0, 5), col)
	s.FillRect(image.Rect(0, 0, 5, 0), col)

	// The batcher must cross the uint16 index-space flush boundary (>16384 rects)
	// without overflowing — exercise it directly, where the flush bookkeeping and
	// the retained scratch buffers live.
	big := make([]image.Rectangle, 20_000)
	for i := range big {
		x, y := i%64, (i/64)%64
		big[i] = image.Rect(x, y, x+1, y+1)
	}
	drawFilledRectsEbiten(raw, big, col)

	if cap(filledRectVS) == 0 || cap(filledRectIS) == 0 {
		t.Fatalf("expected retained scratch capacity, got vs=%d is=%d", cap(filledRectVS), cap(filledRectIS))
	}
}
