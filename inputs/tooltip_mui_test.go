package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installTooltipTheme stages a minimal theme with TooltipMaxWidth and
// TooltipLeaveDelay set so the helpers in tooltip.go resolve sensibly.
func installTooltipTheme(t *testing.T, leaveDelay int) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			TooltipMaxWidth:   180,
			TooltipLeaveDelay: leaveDelay,
			InverseSurface:    color.RGBA{R: 0x32, G: 0x2f, B: 0x35, A: 0xff},
			InverseOnSurface:  color.RGBA{R: 0xf5, G: 0xef, B: 0xf7, A: 0xff},
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestTooltip_MaxWidthReadsTokenWhenUnset(t *testing.T) {
	installTooltipTheme(t, 0)
	tt := NewToolTip("tt", "hello")
	if got := tt.effectiveMaxWidth(); got != 180 {
		t.Errorf("effectiveMaxWidth() = %d, want 180 (from token)", got)
	}
	tt.MaxWidth = 240
	if got := tt.effectiveMaxWidth(); got != 240 {
		t.Errorf("explicit MaxWidth should override token, got %d", got)
	}
}

func TestTooltip_LeaveDelayDeferDismiss(t *testing.T) {
	installTooltipTheme(t, 5)
	parent := core.NewBaseWidget("p")
	parent.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	tt := AttachToolTip(parent, "tip")
	// Force visible so we can verify hover-leave delays the dismiss.
	tt.parent = parent
	tt.HoverDelay = 1
	parent.OnHover(&core.HoverEvent{Entered: true})
	tt.Update() // hoverFrame=1 >= HoverDelay=1 → visible
	if !tt.Visible() {
		t.Fatalf("tooltip should be visible after hover delay")
	}
	parent.OnHover(&core.HoverEvent{Entered: false})
	if !tt.Visible() {
		t.Errorf("tooltip should still be visible during leave-delay countdown")
	}
	for i := 0; i < 6; i++ {
		tt.Update()
	}
	if tt.Visible() {
		t.Errorf("tooltip should dismiss after leave-delay frames elapse")
	}
}

func TestTooltip_DisableFocusListenerSuppressesShow(t *testing.T) {
	installTooltipTheme(t, 0)
	parent := core.NewBaseWidget("p")
	tt := AttachToolTip(parent, "tip")
	tt.DisableFocusListener = true
	parent.OnFocus(&core.FocusEvent{Gained: true})
	if tt.Visible() {
		t.Errorf("DisableFocusListener=true should not show tooltip on focus")
	}
}

func TestTooltip_FocusActivatesShowsTooltip(t *testing.T) {
	installTooltipTheme(t, 0)
	parent := core.NewBaseWidget("p")
	tt := AttachToolTip(parent, "tip")
	parent.OnFocus(&core.FocusEvent{Gained: true})
	if !tt.Visible() {
		t.Errorf("focus activation should show the tooltip")
	}
}
