package inputs

import (
	"testing"
)

// TestGradientEditor_WireResolvesBuildIds pins the Build/wire split: the
// custom-drawn preview, both stop swatches, and the direction toggle must
// all resolve, or the editor renders incomplete and clicks attach to nil.
func TestGradientEditor_WireResolvesBuildIds(t *testing.T) {
	g := NewGradientEditor("wire")
	if g.preview == nil {
		t.Error("preview not resolved from Build")
	}
	if g.startSw == nil || g.endSw == nil {
		t.Error("stop swatches not resolved from Build")
	}
	if g.dir == nil {
		t.Error("direction toggle not resolved from Build")
	}
}
