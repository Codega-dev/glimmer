package dialogs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/core"
)

var shapeBackdrop = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

func shapeTheme(t *testing.T, role render.ShapeRole) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary: color.RGBA{R: 0x20, G: 0x40, B: 0xc0, A: 0xff},
		Shape:   role,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func newShapeSurface() *canvas.CPUSurface {
	s := canvas.NewCPUSurface(900, 700)
	s.FillRect(s.Bounds(), shapeBackdrop)
	return s
}

func shapeDist(a, b color.RGBA) int {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) + d(a.G, b.G) + d(a.B, b.B)
}

// assertThumbShape checks the thumb painted into img inside r: under Soft the
// four corner pixels show what is behind the thumb, under Sharp they are the
// thumb colour; the centre is the thumb colour either way.
func assertThumbShape(t *testing.T, img *image.RGBA, r render.Rect, behind color.RGBA, role render.ShapeRole) {
	t.Helper()
	centre := img.RGBAAt(r.X+r.W/2, r.Y+r.H/2)
	if centre == behind {
		t.Fatalf("no thumb at %v: centre is still what is behind it", r)
	}
	for _, p := range []image.Point{
		{r.X, r.Y}, {r.X + r.W - 1, r.Y}, {r.X, r.Y + r.H - 1}, {r.X + r.W - 1, r.Y + r.H - 1},
	} {
		got := img.RGBAAt(p.X, p.Y)
		if role == render.Sharp {
			if got != centre {
				t.Errorf("sharp: corner %v = %v, want the thumb colour %v", p, got, centre)
			}
		} else if got == centre || shapeDist(got, behind)*2 > shapeDist(centre, behind) {
			t.Errorf("soft: corner %v = %v, want what is behind the thumb %v", p, got, behind)
		}
	}
}

var shapeRoles = map[string]render.ShapeRole{"soft": render.Soft, "sharp": render.Sharp}


type shapeBody struct{ *core.BaseWidget }

func (b shapeBody) Measure(render.Constraints) render.Size { return render.Size{W: 400, H: 3000} }

func TestScrollbarShape_Dialog(t *testing.T) {
	for name, role := range shapeRoles {
		t.Run(name, func(t *testing.T) {
			shapeTheme(t, role)
			d := NewDialog("d")
			d.Title = "Long"
			d.Scrollable = true
			d.SetContent(shapeBody{core.NewBaseWidget("body")})
			d.Show(900, 700)
			t.Cleanup(d.Close)
			if d.contentH <= d.bodyRect.H {
				t.Fatalf("content %d does not overflow body %d", d.contentH, d.bodyRect.H)
			}
			surf := newShapeSurface()
			d.drawSurface(surf)

			r := d.Bounds()
			trackH := d.bodyRect.H
			// The thumb spans the scrolled extent (content plus the
			// divider insets at each end), not the bare content height.
			thumbH := trackH * trackH / d.scrollExtent()
			if m := dlgSpace(dlgThumbMinHMult); thumbH < m {
				thumbH = m
			}
			trackX := r.X + r.W - (d.Padding+dlgScrollbarW())/2
			thumb := render.Rect{X: trackX + 1, Y: d.bodyRect.Y, W: dlgScrollbarW() - 2, H: thumbH}
			assertThumbShape(t, surf.Image(), thumb, surf.Image().RGBAAt(thumb.X-2, thumb.Y+thumb.H/2), role)
		})
	}
}
