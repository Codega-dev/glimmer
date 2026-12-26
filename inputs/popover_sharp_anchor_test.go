package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestPopoverSharpAnchorUsesThemeShape: a Popover whose anchor resolves
// to a zero radius draws its paper with the theme default shape role's
// radius (resolved from the paper); with a Sharp theme Shape the radius
// is zero.
func TestPopoverSharpAnchorUsesThemeShape(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })

	th := *prev
	th.Tokens.Shape = render.Soft
	theme.SetTheme(&th)

	anchor := core.NewBaseWidget("a")
	anchor.SetShape(render.Sharp)
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	content := newFixed("content", 100, 60)
	pop := NewPopover("pop", anchor, content)
	pop.Layout(render.Rect{})

	// The paper is 100 wide and tall enough that Soft resolves to its
	// fixed radius; a Sharp anchor would otherwise give radius 0.
	if got, want := pop.paperRadius(), theme.ShapeRadius(render.Soft, pop.Bounds().W, pop.Bounds().H); got != want || got == 0 {
		t.Fatalf("paper radius = %d, want theme default shape radius %d", got, want)
	}

	th.Tokens.Shape = render.Sharp
	theme.SetTheme(&th)
	if got := pop.paperRadius(); got != 0 {
		t.Fatalf("paper radius with Sharp theme Shape = %d, want 0", got)
	}
}
