package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestButtonGroup_OverflowButtonHasTooltip pins the ⋮ overflow affordance's
// hover text: every construction path through ensureOverflowBtn leaves
// Tooltip set to "More actions".
func TestButtonGroup_OverflowButtonHasTooltip(t *testing.T) {
	bg := overflowGroup()
	btn := bg.ensureOverflowBtn()
	if btn.Tooltip == "" {
		t.Fatal("overflow button Tooltip is empty, want \"More actions\"")
	}
	if btn.Tooltip != "More actions" {
		t.Fatalf("overflow button Tooltip = %q, want %q", btn.Tooltip, "More actions")
	}

	// A collapsed CollapseToMenu group resolves the same button with the
	// tooltip intact.
	nat := bg.Measure(render.Constraints{})
	bg.Layout(render.Rect{X: 0, Y: 0, W: nat.W / 2, H: nat.H})
	if !bg.IsOverflowing() {
		t.Fatal("a group granted half its natural width must overflow")
	}
	collapsed := bg.ensureOverflowBtn()
	if collapsed.Tooltip == "" {
		t.Fatal("collapsed overflow button Tooltip is empty, want \"More actions\"")
	}
	if collapsed.Tooltip != "More actions" {
		t.Fatalf("collapsed overflow button Tooltip = %q, want %q", collapsed.Tooltip, "More actions")
	}
}
