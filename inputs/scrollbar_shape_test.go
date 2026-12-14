package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// shapeTheme installs a minimal theme with the given global shape role and
// restores the previous theme when the test ends.
func shapeTheme(t *testing.T, role render.ShapeRole) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary: color.RGBA{R: 0x20, G: 0x40, B: 0xc0, A: 0xff},
		Shape:   role,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

var shapeBackdrop = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

func newShapeSurface() *canvas.CPUSurface {
	s := canvas.NewCPUSurface(300, 300)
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

// assertThumbShape checks the thumb painted into img inside r: the centre
// composites exactly as a plain rectangle fill of col would, and the four
// corner pixels are backdrop-ish under Soft and fully filled under Sharp.
func assertThumbShape(t *testing.T, img *image.RGBA, r render.Rect, col color.RGBA, role render.ShapeRole) {
	t.Helper()
	ref := newShapeSurface()
	ref.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H), col)
	want := ref.Image().RGBAAt(r.X+r.W/2, r.Y+r.H/2)
	if got := img.RGBAAt(r.X+r.W/2, r.Y+r.H/2); got != want {
		t.Errorf("centre = %v, want %v (same blend as a rectangle fill)", got, want)
	}
	if want == shapeBackdrop {
		t.Fatalf("thumb colour %v left no mark on the backdrop; the test proves nothing", col)
	}
	for _, p := range []image.Point{
		{r.X, r.Y}, {r.X + r.W - 1, r.Y}, {r.X, r.Y + r.H - 1}, {r.X + r.W - 1, r.Y + r.H - 1},
	} {
		got := img.RGBAAt(p.X, p.Y)
		switch role {
		case render.Sharp:
			if got != want {
				t.Errorf("sharp: corner %v = %v, want the thumb colour %v", p, got, want)
			}
		default:
			if got == want || shapeDist(got, shapeBackdrop)*2 > shapeDist(want, shapeBackdrop) {
				t.Errorf("soft: corner %v = %v, want what is behind the thumb %v", p, got, shapeBackdrop)
			}
		}
	}
}

var shapeRoles = map[string]render.ShapeRole{"soft": render.Soft, "sharp": render.Sharp}

func TestScrollbarShape_ScrollState(t *testing.T) {
	for name, role := range shapeRoles {
		for _, tc := range []struct {
			axis string
			hot  bool
		}{{"vertical", false}, {"horizontal", false}, {"vertical-hover", true}, {"horizontal-hover", true}} {
			t.Run(name+"/"+tc.axis, func(t *testing.T) {
				shapeTheme(t, role)
				c := NewContainer("sc")
				c.variant = theme.ContainerPlain
				vertical := tc.axis == "vertical" || tc.axis == "vertical-hover"
				if vertical {
					c.OverflowY = OverflowAuto
					c.AddChild(newScrollBody("body", 900))
				} else {
					c.OverflowX = OverflowAuto
					c.AddChild(newFixedBox("body", 900, 20))
				}
				c.Layout(render.Rect{X: 10, Y: 10, W: 100, H: 100})
				s := &c.scroll
				var r render.Rect
				if vertical {
					if !s.showY {
						t.Fatal("no vertical bar; content did not overflow")
					}
					r = s.vThumbRect()
					s.hotY = tc.hot
				} else {
					if !s.showX {
						t.Fatal("no horizontal bar; content did not overflow")
					}
					r = s.hThumbRect()
					s.hotX = tc.hot
				}
				_, rest, hot := theme.Active().ScrollbarColors()
				col := rest
				if tc.hot {
					col = hot
				}
				surf := newShapeSurface()
				s.DrawScrollbars(surf)
				assertThumbShape(t, surf.Image(), r, col, role)
			})
		}
	}
}

func TestScrollbarShape_Dropdown(t *testing.T) {
	for name, role := range shapeRoles {
		t.Run(name, func(t *testing.T) {
			shapeTheme(t, role)
			paper := render.Rect{X: 20, Y: 20, W: 200, H: 200}
			visH, total := 100, 400
			surf := newShapeSurface()
			DrawDropdownScrollbar(surf, paper, 0, total, visH)
			thumbH := visH * visH / total
			if m := theme.Active().Tokens.Space(dropdownThumbMinUnits); thumbH < m {
				thumbH = m
			}
			r := render.Rect{X: paper.Right() - dropdownScrollbarW(), Y: paper.Y + DropdownPaperPadY(), W: dropdownScrollbarW(), H: thumbH}
			_, rest, _ := theme.Active().ScrollbarColors()
			assertThumbShape(t, surf.Image(), r, rest, role)
		})
	}
}

func TestScrollbarShape_MultilineTextInput(t *testing.T) {
	for name, role := range shapeRoles {
		t.Run(name, func(t *testing.T) {
			shapeTheme(t, role)
			ti := NewTextInput("ti")
			ti.Multiline = true
			ti.MaxRows = 3
			ti.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 100})
			st := &render.Style{Padding: render.Box{Top: 4, Right: 12, Bottom: 4, Left: 4}}
			surf := newShapeSurface()
			th := theme.Active()
			ti.drawMultilineScrollbar(surf, st, th, 10, 12)
			width := th.Tokens.Space(theme.ScrollbarUnits)
			trackTop := 10 + st.Padding.Top
			trackH := ti.fieldHeight(st) - st.Padding.Top - st.Padding.Bottom
			thumbH := trackH * ti.MaxRows / 12
			if thumbH < 16 {
				thumbH = 16
			}
			if thumbH > trackH {
				thumbH = trackH
			}
			_, textRight := ti.textContentBounds(st)
			r := render.Rect{X: textRight + th.Tokens.Space(theme.GapUnitTight), Y: trackTop, W: width, H: thumbH}
			_, rest, _ := th.ScrollbarColors()
			assertThumbShape(t, surf.Image(), r, rest, role)
		})
	}
}
