package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestToolTip_NakedStaysHidden guards against the (12,12) ghost: a ToolTip
// instantiated without AttachToolTip must stay invisible no matter how many
// frames pass. The bug was hoverFrame's int zero-value (0) tripping
// Update's "currently hovering" branch and ticking into visible after
// HoverDelay frames.
func TestToolTip_NakedStaysHidden(t *testing.T) {
	tt := NewToolTip("naked", "should-not-show")
	for i := 0; i < tt.HoverDelay*3; i++ {
		tt.Update()
	}
	if tt.Visible() {
		t.Fatalf("naked tooltip became visible after %d Update() calls; expected dormant", tt.HoverDelay*3)
	}
}

func TestToolTip_AttachToMatchesAttachToolTip(t *testing.T) {
	installTooltipTheme(t, 0)

	anchorA := core.NewBaseWidget("a")
	anchorA.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	ttA := AttachToolTip(anchorA, "tip")
	ttA.HoverDelay = 3

	anchorB := core.NewBaseWidget("b")
	anchorB.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	ttB := NewToolTip("b_tooltip", "tip")
	ttB.HoverDelay = 3
	ttB.AttachTo(anchorB)

	anchorA.OnHover(&core.HoverEvent{Entered: true})
	anchorB.OnHover(&core.HoverEvent{Entered: true})
	for i := 0; i < ttA.HoverDelay; i++ {
		ttA.Update()
		ttB.Update()
		if ttA.Visible() != ttB.Visible() {
			t.Fatalf("visibility mismatch on update %d: %v vs %v", i+1, ttA.Visible(), ttB.Visible())
		}
	}
	if !ttA.Visible() || !ttB.Visible() {
		t.Fatalf("both tooltips should be visible after hover delay")
	}

	anchorA.OnHover(&core.HoverEvent{Entered: false})
	anchorB.OnHover(&core.HoverEvent{Entered: false})
	if ttA.Visible() || ttB.Visible() {
		t.Fatalf("both tooltips should hide on leave")
	}
}

func TestToolTip_AttachToTwiceIsNoOp(t *testing.T) {
	installTooltipTheme(t, 0)

	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	probeCount := 0
	anchor.OnHover = func(ev *core.HoverEvent) { probeCount++ }

	tt := NewToolTip("tt", "tip")
	tt.HoverDelay = 1
	tt.AttachTo(anchor)
	tt.AttachTo(anchor)

	anchor.OnHover(&core.HoverEvent{Entered: true})
	if probeCount != 1 {
		t.Fatalf("probe called %d times on enter, want 1", probeCount)
	}
	tt.Update()
	if !tt.Visible() {
		t.Fatalf("tooltip should be visible after hover delay")
	}

	anchor.OnHover(&core.HoverEvent{Entered: false})
	if probeCount != 2 {
		t.Fatalf("probe called %d times after enter+leave, want 2", probeCount)
	}
	if tt.Visible() {
		t.Fatalf("tooltip should hide on leave")
	}
}
