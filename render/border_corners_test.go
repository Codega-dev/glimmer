package render

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestPerCornerBorderLeavesSeeThroughFillClear pins that a border with
// mismatched corner radii paints only its ring: the border colour must not
// show through a nil, transparent or translucent fill.
func TestPerCornerBorderLeavesSeeThroughFillClear(t *testing.T) {
	border := color.RGBA{A: 136} // a translucent Outline token
	clear := color.RGBA{}
	tint := color.RGBA{R: 200, A: 60}
	for _, tc := range []struct {
		name string
		fill *color.RGBA
		w, h int
	}{
		{"nil fill", nil, 80, 40},
		{"transparent fill", &clear, 80, 40},
		{"translucent fill", &tint, 80, 40},
		{"nil fill, radius too large to split", nil, 18, 18},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Rect{W: tc.w, H: tc.h}
			got := canvas.NewCPUSurface(tc.w, tc.h)
			RenderBackgroundBorder(got, &Style{
				BackgroundColor: tc.fill, BorderColor: &border, BorderWidth: 1,
				BorderRadiusTL: 8, BorderRadiusBL: 8,
			}, r)
			// The same fill with no border is what the middle must look like.
			want := canvas.NewCPUSurface(tc.w, tc.h)
			RenderBackgroundBorder(want, &Style{
				BackgroundColor: tc.fill, BorderRadiusTL: 8, BorderRadiusBL: 8,
			}, r)
			cx, cy := tc.w/2, tc.h/2
			if g, w := got.Image().RGBAAt(cx, cy), want.Image().RGBAAt(cx, cy); g != w {
				t.Errorf("centre = %v, want the fill alone %v", g, w)
			}
			// The ring itself is there, once, on every side and square corner.
			if tc.fill == nil {
				for _, p := range [][2]int{{cx, 0}, {cx, tc.h - 1}, {0, cy}, {tc.w - 1, cy}} {
					if a := got.Image().RGBAAt(p[0], p[1]).A; a < 130 || a > 142 {
						t.Errorf("border alpha at %v = %d, want about 136", p, a)
					}
				}
				if a := got.Image().RGBAAt(0, 0).A; a > 20 {
					t.Errorf("rounded corner pixel alpha = %d, want nearly clear", a)
				}
			}
		})
	}
}
