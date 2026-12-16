package testutil

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
)

// AssertRunsInked draws w (already laid out by the caller) on a CPU surface the
// size of its Bounds' max corner and fails for any run w reports through
// [core.TextPainter] whose Box, clipped to the surface, holds a single colour:
// text that reports but does not paint. A widget that is not a TextPainter, or
// reports no runs, passes.
func AssertRunsInked(t testing.TB, w core.Widget) {
	t.Helper()
	tp, ok := w.(core.TextPainter)
	if !ok {
		t.Fatalf("%T does not implement core.TextPainter", w)
		return
	}
	runs := tp.PaintedText()
	b := w.Bounds()
	if b.X+b.W <= 0 || b.Y+b.H <= 0 {
		return
	}
	surf := canvas.NewCPUSurface(b.X+b.W, b.Y+b.H)
	w.Draw(surf)
	img := surf.Image()
	for i, r := range runs {
		box := image.Rect(r.Box.X, r.Box.Y, r.Box.X+r.Box.W, r.Box.Y+r.Box.H).Intersect(img.Bounds())
		if box.Empty() {
			t.Errorf("%T run %d %q: Box %+v lies off the surface", w, i, r.Text, r.Box)
			continue
		}
		first := img.RGBAAt(box.Min.X, box.Min.Y)
		inked := false
		for y := box.Min.Y; y < box.Max.Y && !inked; y++ {
			for x := box.Min.X; x < box.Max.X; x++ {
				if img.RGBAAt(x, y) != first {
					inked = true
					break
				}
			}
		}
		if !inked {
			t.Errorf("%T run %d %q: Box %+v holds a single colour; the run reports text it does not paint", w, i, r.Text, r.Box)
		}
	}
}
