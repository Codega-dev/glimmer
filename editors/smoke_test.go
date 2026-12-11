package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

const drawSize = 200

func smokeTest(t *testing.T, name string, w core.Widget) {
	t.Helper()
	natural := w.Measure(render.Constraints{MaxW: drawSize, MaxH: drawSize})
	if natural.W <= 0 || natural.H <= 0 {
		t.Fatalf("%s: expected non-zero natural size, got %+v", name, natural)
	}
	w.Layout(render.Rect{X: 0, Y: 0, W: drawSize, H: drawSize})
	if w.Bounds().IsEmpty() {
		t.Fatalf("%s: bounds empty after Layout", name)
	}
	img := core.NewOffscreenSurface(drawSize, drawSize)
	w.Draw(img)
}
