package render

import (
	"math"
	"testing"
)

// TestSetUIScale_ScalesEmAndMetrics verifies that SetUIScale grows the
// physical base em and the derived text metrics, while leaving FontSize
// semantics (the logical reference) stable. Always resets to 1.0 so sibling
// tests see the default scale.
func TestSetUIScale_ScalesEmAndMetrics(t *testing.T) {
	t.Cleanup(func() { SetUIScale(1.0) })

	baseEm1 := BaseEm()
	height1 := BasicTextHeight
	uiHeight1 := UITextHeight
	logicalRef := basicTextHeightLogical
	// At scale 1, an em for the reference height equals the base em.
	if got := emForHeight(logicalRef); math.Abs(got-baseEm1) > 0.001 {
		t.Fatalf("scale 1: emForHeight(ref)=%v want baseEm=%v", got, baseEm1)
	}

	SetUIScale(2.0)

	if UIScale() != 2.0 {
		t.Fatalf("UIScale()=%v want 2.0", UIScale())
	}
	if got := BaseEm(); math.Abs(got-baseEm1*2) > 0.001 {
		t.Fatalf("scale 2: BaseEm()=%v want %v", got, baseEm1*2)
	}
	// FontSize reference unit must NOT change — only the rasterized em scales.
	if basicTextHeightLogical != logicalRef {
		t.Fatalf("logical FontSize reference drifted: %d != %d", basicTextHeightLogical, logicalRef)
	}
	// emForHeight for the reference height now equals the doubled em.
	if got := emForHeight(logicalRef); math.Abs(got-baseEm1*2) > 0.001 {
		t.Fatalf("scale 2: emForHeight(ref)=%v want %v", got, baseEm1*2)
	}
	// Physical metrics roughly double (allow rounding slack).
	if BasicTextHeight <= height1 {
		t.Fatalf("scale 2: BasicTextHeight=%d did not grow from %d", BasicTextHeight, height1)
	}
	if d := math.Abs(float64(BasicTextHeight) - float64(height1)*2); d > 2 {
		t.Errorf("scale 2: BasicTextHeight=%d want ~%d", BasicTextHeight, height1*2)
	}
	if d := math.Abs(float64(UITextHeight) - float64(uiHeight1)*2); d > 2 {
		t.Errorf("scale 2: UITextHeight=%d want ~%d", UITextHeight, uiHeight1*2)
	}

	SetUIScale(1.0)
	if BaseEm() != baseEm1 || BasicTextHeight != height1 || UITextHeight != uiHeight1 {
		t.Fatalf("reset to 1.0 did not restore metrics: em=%v h=%d ui=%d", BaseEm(), BasicTextHeight, UITextHeight)
	}
}

// TestSetUIScale_IgnoresNonPositive guards the no-op path.
func TestSetUIScale_IgnoresNonPositive(t *testing.T) {
	t.Cleanup(func() { SetUIScale(1.0) })
	SetUIScale(1.0)
	em := BaseEm()
	SetUIScale(0)
	SetUIScale(-3)
	if BaseEm() != em {
		t.Fatalf("non-positive scale changed BaseEm: %v != %v", BaseEm(), em)
	}
}
