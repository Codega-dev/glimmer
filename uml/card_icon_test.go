package uml_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
	"github.com/ricochet2200/glimmer/uml"
)

// TestCardUnknownIconShowsPlaceholderHeader asserts a card with an unknown
// IconName takes the icon header path (not the legacy single Label) and
// paints ink in the icon slot via the theme seam's missing-icon glyph.
func TestCardUnknownIconShowsPlaceholderHeader(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })

	c := uml.Card{NodeID: "x", Header: "Title", IconName: "no_such_icon_xyz"}
	w := c.Build()
	if w == nil {
		t.Fatal("Build returned nil")
	}
	// The unknown name takes the icon header path: the row container with
	// an icon child, not the legacy single-Label header.
	iconWidget := core.FindByID(w, "uml_card_x_hdr_icon")
	if iconWidget == nil {
		t.Fatal("unknown IconName must build the icon header (uml_card_x_hdr_icon missing)")
	}
	if core.FindByID(w, "uml_card_x_hdr_text") == nil {
		t.Fatal("icon header must contain uml_card_x_hdr_text")
	}

	// An empty IconName keeps the legacy single-Label header.
	plain := uml.Card{NodeID: "e", Header: "Title"}.Build()
	if core.FindByID(plain, "uml_card_e_hdr_icon") != nil {
		t.Fatal("empty IconName must not build an icon widget")
	}
	if core.FindByID(plain, "uml_card_e_hdr") == nil {
		t.Fatal("empty IconName must keep the legacy uml_card_e_hdr label")
	}

	// Paint the unknown-icon card and require ink inside the icon slot.
	sz := w.Measure(render.Constraints{MaxW: 400})
	if sz.W <= 0 || sz.H <= 0 {
		t.Fatalf("card measured %v, want positive size", sz)
	}
	const pad = 4
	w.Layout(render.Rect{X: 0, Y: 0, W: sz.W + pad, H: sz.H + pad})
	s := canvas.NewCPUSurface(sz.W+pad, sz.H+pad)
	w.Draw(s)
	rect := iconWidget.Bounds()
	if rect.IsEmpty() {
		t.Fatal("icon widget bounds are empty")
	}
	ink := 0
	img := s.Image()
	for y := rect.Y; y < rect.Y+rect.H; y++ {
		for x := rect.X; x < rect.X+rect.W; x++ {
			if img.RGBAAt(x, y).A >= 0x80 {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Fatal("unknown card icon slot painted no ink, want the missing-icon placeholder")
	}
}
