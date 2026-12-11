package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installRichTooltipTheme stages a theme with the Rich tooltip style and the
// tokens newRichTooltipPopup reads, so the rich-tooltip tests resolve sensibly
// without depending on the full themes.Build output.
func installRichTooltipTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			TooltipMaxWidth:     300,
			TooltipRichMaxWidth: 320,
			TooltipArrowSize:    6,
			TooltipAnchorGap:    4,
			Surface:             color.RGBA{R: 0xec, G: 0xe6, B: 0xf0, A: 0xff},
			OnSurface:           color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
			OnSurfaceVariant:    color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestAttachRichToolTip_Config confirms AttachRichToolTip flips the tooltip to
// rich mode and stores the subhead + actions, with a default leave delay so
// the card is reachable.
func TestAttachRichToolTip_Config(t *testing.T) {
	installRichTooltipTheme(t)
	anchor := NewLabel("anchor", "hover me")
	anchor.Layout(render.Rect{X: 10, Y: 10, W: 80, H: 24})
	btn := NewLabel("act", "Learn more") // any widget works as an action

	tt := AttachRichToolTip(anchor, "Rich title", "Supporting paragraph that explains the thing.", btn)
	if tt.Variant != ToolTipRich {
		t.Errorf("Variant: want ToolTipRich")
	}
	if tt.Subhead != "Rich title" {
		t.Errorf("Subhead: got %q", tt.Subhead)
	}
	if len(tt.Actions) != 1 {
		t.Fatalf("Actions: want 1, got %d", len(tt.Actions))
	}
	if tt.LeaveDelay <= 0 {
		t.Errorf("rich tooltip should default to a positive LeaveDelay so the card is reachable")
	}
}

// TestRichTooltipPopup_StructureAndSize confirms the rich card pre-wraps the
// subhead and supporting text, keeps the action row as its one hit-testable
// child, and sizes to a non-zero, width-capped card. The long supporting text
// must wrap to more than one line.
func TestRichTooltipPopup_StructureAndSize(t *testing.T) {
	installRichTooltipTheme(t)
	anchor := NewLabel("anchor", "hover me")
	anchor.Layout(render.Rect{X: 10, Y: 10, W: 80, H: 24})
	btn := NewLabel("act", "Learn more")
	tt := AttachRichToolTip(anchor, "Rich title",
		"A longer supporting paragraph that should wrap within the rich tooltip's max width when it exceeds the cap.", btn)

	p := newRichTooltipPopup(tt)
	if len(p.subheadLines) == 0 {
		t.Errorf("subhead should be wrapped into at least one line")
	}
	if len(p.bodyLines) < 2 {
		t.Errorf("long supporting text should wrap to multiple lines, got %d", len(p.bodyLines))
	}
	if got := len(p.Children()); got != 1 {
		t.Fatalf("rich card's only child should be the action row, got %d", got)
	}
	sz := p.cardSize()
	if sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("rich card should size to a non-zero size, got %+v", sz)
	}
	if sz.W > p.effectiveMaxWidth() {
		t.Errorf("rich card width %d should not exceed max %d", sz.W, p.effectiveMaxWidth())
	}
}

// TestRichTooltipPopup_OnDismissResets confirms closing the card clears the
// owning tooltip's visible/popup state so a later hover can re-open it.
func TestRichTooltipPopup_OnDismissResets(t *testing.T) {
	installRichTooltipTheme(t)
	anchor := NewLabel("anchor", "x")
	tt := AttachRichToolTip(anchor, "T", "body")
	tt.visible = true
	p := newRichTooltipPopup(tt)
	tt.richPopup = p

	p.OnDismiss()

	if tt.visible {
		t.Errorf("OnDismiss should clear visible")
	}
	if tt.richPopup != nil {
		t.Errorf("OnDismiss should clear richPopup")
	}
}

// TestRichTooltip_PlainPathUnaffected is a guard that a plain tooltip never
// builds a rich popup.
func TestRichTooltip_PlainPathUnaffected(t *testing.T) {
	installRichTooltipTheme(t)
	anchor := NewLabel("anchor", "x")
	tt := AttachToolTip(anchor, "plain text")
	if tt.Variant != ToolTipPlain {
		t.Errorf("AttachToolTip should leave Variant plain")
	}
	if tt.richPopup != nil {
		t.Errorf("plain tooltip must not have a rich popup")
	}
}
