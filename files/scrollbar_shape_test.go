package files

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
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

func TestScrollbarShape_FileExplorer(t *testing.T) {
	for name, role := range shapeRoles {
		t.Run(name, func(t *testing.T) {
			shapeTheme(t, role)
			root := t.TempDir()
			for i := 0; i < 60; i++ {
				if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("f%02d.txt", i)), nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			fe := NewFileExplorer("fx")
			t.Cleanup(fe.Close)
			fe.SetRoot(root)
			fe.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 300})
			if !fe.ScrollsY() {
				t.Fatalf("rows (%d) do not overflow: the Tree should own the scrollbar", fe.TotalRowsHeight())
			}
			// Nudge the view so the thumb clears the frame's clipped corner
			// arcs and sits fully inside the body.
			fe.Tree.SetScrollOffset(0, 60)
			surf := newShapeSurface()
			fe.Draw(surf)
			img := surf.Image()

			b := fe.Bounds()
			barW := theme.Active().Tokens.Space(theme.ScrollbarUnits)
			// The Tree's thumb geometry (see inputs.ScrollState): the gutter
			// claims barW off the body's right edge and the thumb sits inset
			// by 1px on each side. This fixture has no header, filter band
			// or footer, so the body viewport is the full bounds minus the
			// gutter; short fixture names keep row ink off the right edge.
			track := b.H
			content := fe.TotalRowsHeight()
			length := track * track / content
			if length < 16 {
				length = 16 // inputs.minScrollThumb: the usable-drag floor
			}
			pos := (track - length) * fe.ScrollY / (content - track)
			thumb := render.Rect{X: b.X + b.W - barW + 1, Y: b.Y + pos, W: barW - 2, H: length}
			// The Tree's thumb is inset in its gutter (barW-2 wide); the old
			// hand-painted block filled the full gutter, so a width mismatch
			// here means the wrong scrollbar painted.
			if thumb.W != barW-2 {
				t.Fatalf("thumb width = %d, want %d", thumb.W, barW-2)
			}
			_, thumbCol, _ := theme.Active().ScrollbarColors()
			ref := newShapeSurface()
			ref.FillRect(image.Rect(0, 0, 8, 8), thumbCol)
			if got := img.RGBAAt(thumb.X+thumb.W/2, thumb.Y+thumb.H/2); got != ref.Image().RGBAAt(4, 4) {
				t.Fatalf("no Tree-owned thumb at %v (centre = %v)", thumb, got)
			}
			behind := img.RGBAAt(thumb.X-2, thumb.Y+thumb.H/2)
			assertThumbShape(t, img, thumb, behind, role)
		})
	}
}
