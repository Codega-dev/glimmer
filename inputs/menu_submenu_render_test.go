package inputs_test

// Pixel pin for Plan 697 submenus: in both themes the chevron glyph paints
// at the trailing edge of the "Move to" row and nowhere on plain rows,
// and the submenu paper's left edge pixel column sits Space(1) right of
// the parent paper's right edge.
//
// The surface starts transparent, so the papers (opaque fills) read as
// alpha-0xff runs against alpha-0 ground; elevation shadows land
// translucent, so edge scans key on full opacity.

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func submenuRenderItems() []menus.MenuItem {
	noop := func() {}
	return []menus.MenuItem{
		{Label: "Rename", IconName: "edit", OnClick: noop},
		{Label: "Duplicate", OnClick: noop},
		{Label: "Move to", Items: []menus.MenuItem{
			{Label: "Project A", OnClick: noop},
			{Label: "Project B", OnClick: noop},
		}},
		{Label: "Archive", OnClick: noop},
		{Label: "Delete", OnClick: noop},
	}
}

func openRenderMenu(t *testing.T, w, h int) (*inputs.Menu, *canvas.CPUSurface) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })

	m := inputs.NewMenu("m", submenuRenderItems())
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 240, H: 36})
	m.ShowAnchored(anchor)
	m.OpenSubmenu(2)
	if m.Submenu() == nil {
		t.Fatal("submenu should open")
	}
	s := canvas.NewCPUSurface(w, h)
	m.DrawOverlay(s)
	return m, s
}

// TestSubmenuRender checks the chevron and submenu-edge pixels in both themes.
func TestSubmenuRender(t *testing.T) {
	mkThemes := []struct {
		name string
		mk   func() *theme.Theme
	}{
		{"light", themes.Light},
		{"dark", themes.Dark},
	}
	for _, th := range mkThemes {
		th := th
		t.Run(th.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(th.mk())
			t.Cleanup(func() { theme.SetTheme(prev) })

			m, s := openRenderMenu(t, 420, 260)
			img := s.Image()
			tk := theme.Active().Tokens
			fill := tk.SurfaceHigh
			differs := func(x, y int) bool {
				if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
					return false
				}
				c := img.RGBAAt(x, y)
				if c.A != 0xff {
					return false
				}
				return c.R != fill.R || c.G != fill.G || c.B != fill.B
			}

			// The chevron band: the trailing 24px of the row (inside the
			// border), across the row's middle 16px where the 16px glyph
			// paints. Move to must carry ink; Duplicate must carry none.
			inkInBand := func(row int) int {
				rb := m.RowBounds(row)
				n := 0
				for y := rb.Y + rb.H/2 - 8; y < rb.Y+rb.H/2+8; y++ {
					for x := rb.Right() - 24; x < rb.Right()-3; x++ {
						if differs(x, y) {
							n++
						}
					}
				}
				return n
			}
			if got := inkInBand(2); got < 4 {
				t.Errorf("Move to trailing band has %d ink pixels, want >= 4 (chevron glyph)", got)
			}
			if got := inkInBand(1); got != 0 {
				t.Errorf("Duplicate trailing band has %d ink pixels, want 0 (no chevron)", got)
			}

			// The submenu's left edge: the first fully-opaque column past
			// the parent paper on the first submenu row's midline sits
			// Space(1) right of the parent paper's right edge.
			pp, sp := m.PaperBounds(), m.Submenu().PaperBounds()
			if want := pp.Right() + tk.Space(1); sp.X != want {
				t.Errorf("submenu paper X=%d, want parent right + Space(1)=%d", sp.X, want)
			}
			opaqueAt := func(x, y int) bool {
				if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
					return false
				}
				return img.RGBAAt(x, y).A == 0xff
			}
			padY := inputs.DropdownPaperPadY()
			midY := sp.Y + padY + (sp.H-2*padY)/4
			edge := -1
			for x := pp.Right(); x < sp.X+8; x++ {
				if opaqueAt(x, midY) {
					edge = x
					break
				}
			}
			if edge != sp.X {
				t.Errorf("submenu left edge pixel column=%d, want %d (Space(1) past parent right %d)",
					edge, sp.X, pp.Right())
			}
		})
	}
}
