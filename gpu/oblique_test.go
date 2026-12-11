package gpu

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestObliqueGeoM_BaselineFixedPins the shear contract: points on the
// baseline translate only, ascenders lean right by skew*height, and
// horizontal distances are preserved (so advances measured un-sheared
// stay exact on the GPU exactly as on the CPU).
func TestObliqueGeoM_BaselineFixed(t *testing.T) {
	dot := image.Pt(20, 70)
	const asc = 16
	m := obliqueGeoM(dot, asc)

	// Baseline point: translated, never shifted.
	x, y := m.Apply(100, asc)
	if x != 100+20 || y != 70 {
		t.Errorf("baseline maps to (%v,%v), want (120,70)", x, y)
	}
	// Ascender 10px above the baseline leans right by skew*10.
	x, _ = m.Apply(100, asc-10)
	want := 120 + canvas.ObliqueSkew*10
	if x < want-0.001 || x > want+0.001 {
		t.Errorf("ascender maps to x=%v, want %v", x, want)
	}
	// Horizontal advance preserved at any height.
	x0, _ := m.Apply(100, asc-7)
	x1, _ := m.Apply(160, asc-7)
	if x1-x0 != 60 {
		t.Errorf("advance under shear = %v, want 60", x1-x0)
	}
}
