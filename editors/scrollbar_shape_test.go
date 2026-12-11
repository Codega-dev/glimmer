package editors

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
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
	s := canvas.NewCPUSurface(700, 500)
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

func TestScrollbarShape_Editor(t *testing.T) {
	for name, role := range shapeRoles {
		t.Run(name, func(t *testing.T) {
			shapeTheme(t, role)
			src := ""
			for i := 0; i < 200; i++ {
				src += "line of text\n\n"
			}
			e := NewEditorFromSource("e", src, MarkdownFlavor{})
			t.Cleanup(e.Close)
			e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
			if !e.scrollbarVisible() {
				t.Fatal("document does not overflow; no scrollbar")
			}
			surf := newShapeSurface()
			e.Draw(surf)
			thumb := e.scrollbarThumbRect()
			behind := surf.Image().RGBAAt(thumb.X-2, thumb.Y+thumb.H/2)
			assertThumbShape(t, surf.Image(), thumb, behind, role)
		})
	}
}
