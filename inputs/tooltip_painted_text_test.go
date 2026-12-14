package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// shownTooltip attaches a tooltip to a sized anchor and hovers it past the
// delay, so the tooltip shows.
func shownTooltip(t *testing.T, text string) (*ToolTip, *core.BaseWidget) {
	t.Helper()
	installTooltipTheme(t, 0)
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 40, Y: 60, W: 100, H: 30})
	tt := AttachToolTip(anchor, text)
	tt.HoverDelay = 1
	anchor.OnHover(&core.HoverEvent{Entered: true})
	tt.Update()
	if !tt.Visible() {
		t.Fatal("tooltip did not show after the hover delay")
	}
	return tt, anchor
}

func TestShownTooltipReportsText(t *testing.T) {
	tt, _ := shownTooltip(t, "Copy link")
	runs := tt.PaintedText()
	if len(runs) != 1 || runs[0].Text != "Copy link" {
		t.Fatalf("runs = %+v, want one run \"Copy link\"", runs)
	}
	// The overlay pass paints the text inside the reported box.
	surf := canvas.NewCPUSurface(400, 300)
	tt.DrawOverlay(surf)
	img := surf.Image()
	box := runs[0].Box
	first := img.RGBAAt(box.X, box.Y)
	inked := false
	for y := box.Y; y < box.Y+box.H && !inked; y++ {
		for x := box.X; x < box.Right(); x++ {
			if img.RGBAAt(x, y) != first {
				inked = true
				break
			}
		}
	}
	if !inked {
		t.Fatalf("box %+v holds a single colour after DrawOverlay", box)
	}
}

func TestHiddenTooltipReportsNothing(t *testing.T) {
	installTooltipTheme(t, 0)
	tt := NewToolTip("tt", "Copy link")
	if runs := tt.PaintedText(); runs != nil {
		t.Fatalf("hidden tooltip reported %+v", runs)
	}
	shown, anchor := shownTooltip(t, "Copy link")
	anchor.OnHover(&core.HoverEvent{Entered: false})
	if shown.Visible() {
		t.Fatal("tooltip still shows after leave")
	}
	if runs := shown.PaintedText(); runs != nil {
		t.Fatalf("tooltip hidden after leave reported %+v", runs)
	}
}

func TestRichTooltipPopupReportsText(t *testing.T) {
	installTooltipTheme(t, 0)
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 40, Y: 60, W: 100, H: 30})
	tt := NewToolTip("rich", "Shared with the team")
	tt.Variant = ToolTipRich
	tt.Subhead = "Sharing"
	tt.visible = true
	p := newRichTooltipPopup(tt)
	tt.parent = anchor
	p.Draw(canvas.NewCPUSurface(400, 300))
	got := runTexts(p.PaintedText())
	if len(got) != 2 || got[0] != "Sharing" || got[1] != "Shared with the team" {
		t.Fatalf("runs = %q, want [Sharing, Shared with the team]", got)
	}
	tt.visible = false
	if runs := p.PaintedText(); runs != nil {
		t.Fatalf("hidden rich card reported %+v", runs)
	}
}
