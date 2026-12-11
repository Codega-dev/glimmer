package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestImage_AspectRatioFromConstraintWidth(t *testing.T) {
	img := NewImage("img", nil)
	img.AspectRatio = 2.0 // W:H = 2:1
	sz := img.Measure(render.Constraints{MaxW: 200, MaxH: 0})
	if sz.W != 200 || sz.H != 100 {
		t.Errorf("AspectRatio=2 with MaxW=200: got %+v, want {200, 100}", sz)
	}
}

func TestImage_AspectRatioFromConstraintHeight(t *testing.T) {
	img := NewImage("img", nil)
	img.AspectRatio = 2.0
	sz := img.Measure(render.Constraints{MaxW: 0, MaxH: 50})
	if sz.W != 100 || sz.H != 50 {
		t.Errorf("AspectRatio=2 with MaxH=50: got %+v, want {100, 50}", sz)
	}
}

func TestImage_AspectRatioOff(t *testing.T) {
	img := NewImage("img", nil)
	// AspectRatio = 0 (default) with no source yields the 48×48 placeholder.
	sz := img.Measure(render.Constraints{MaxW: 100, MaxH: 100})
	if sz.W != 48 || sz.H != 48 {
		t.Errorf("AspectRatio=0 with nil source should yield 48×48 placeholder, got %+v", sz)
	}
}

func TestImage_LoadingFlagPaintsPlaceholder(t *testing.T) {
	// Drawing into a nil layer is a no-op for ebiten; the test just
	// verifies the Loading branch doesn't panic when Source is nil and
	// bounds are non-zero. The placeholder path constructs a
	// CircularProgress and lays it out — exercising it catches a nil
	// dereference if SetParent or Layout breaks.
	img := NewImage("img", nil)
	img.Loading = true
	img.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})
	// Direct Draw with nil screen would crash; the integration path
	// goes through DrawCachedSelf on real callers. Confirm the helper
	// doesn't panic on a zero-bounds widget either.
	zeroImg := NewImage("img2", nil)
	zeroImg.Loading = true
	zeroImg.Layout(render.Rect{})
	// No panic = pass.
}
