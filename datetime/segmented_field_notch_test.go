package datetime

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func notchNear(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol && d(a.A, b.A) <= tol
}

// TestSegmentedFieldNotchIsAGap: a focused outlined DateField with a floated
// label, laid on a SurfaceHigh surface, shows that surface where its top
// border crosses the label's gap (the notch is cleared, not a ground-coloured
// patch), and the border either side of the gap is intact. Plan 678; the
// notch is the TextInput frame's since Plan 693, so the border row and the
// gap are found on the render rather than at the old Y=12.
func TestSegmentedFieldNotchIsAGap(t *testing.T) {
	for _, th := range []struct {
		name string
		mk   func() *theme.Theme
	}{
		{"light", themes.Light},
		{"dark", themes.Dark},
	} {
		t.Run(th.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(th.mk())
			t.Cleanup(func() { theme.SetTheme(prev) })
			tok := theme.Active().Tokens

			const label = "Birthday"
			f := NewDateField("d")
			f.SetLabel(label)
			f.OnFocus(&core.FocusEvent{Gained: true})
			h := f.Measure(render.Constraints{}).H
			r := render.Rect{X: 20, Y: 20, W: 240, H: h}
			f.Layout(r)
			s := canvas.NewCPUSurface(300, h+40)
			s.FillRect(s.Bounds(), tok.SurfaceHigh)
			f.Draw(s)
			img := s.Image()

			// The outlined box's top border is the frame's 2dp ring (focused):
			// its first row is the first inked row in a column clear of the
			// label and the rounded corners.
			borderY := -1
			for y := r.Y; y < r.Y+h && borderY < 0; y++ {
				if !notchNear(img.RGBAAt(r.X+r.W-8, y), tok.SurfaceHigh, 1) {
					borderY = y
				}
			}
			if borderY < 0 {
				t.Fatal("no top border found")
			}
			// The notch's 2px halo ends: the outermost parent-coloured pixels
			// on the border row between the rounded corners.
			left, right := -1, -1
			for x := r.X + 8; x < r.X+r.W-8; x++ {
				if notchNear(img.RGBAAt(x, borderY), tok.SurfaceHigh, 1) {
					if left < 0 {
						left = x
					}
					right = x
				}
			}
			if lw := render.MeasureRichText(label, theme.UIText(theme.UITextStyleCaption)); left < 0 || right-left+1 < lw {
				t.Fatalf("notch [%d,%d] on the border row is narrower than the label (%d)", left, right, lw)
			}
			for _, x := range []int{left, left + 1, right - 1, right} {
				for _, y := range []int{borderY, borderY + 1} {
					if got := img.RGBAAt(x, y); !notchNear(got, tok.SurfaceHigh, 1) {
						t.Errorf("notch at (%d,%d) = %v, want the parent's SurfaceHigh %v (a gap, not a patch)", x, y, got, tok.SurfaceHigh)
					}
				}
			}
			for _, x := range []int{left - 2, right + 2} {
				if got := img.RGBAAt(x, borderY); !notchNear(got, tok.Primary, 3) {
					t.Errorf("border beside the notch at (%d,%d) = %v, want Primary %v", x, borderY, got, tok.Primary)
				}
			}
		})
	}
}
