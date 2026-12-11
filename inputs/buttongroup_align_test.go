package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// paintEmptyMember paints btn's own chrome with no content: the same member
// (same variant, size and connected-corner snapshots) with blanked text, laid
// out at the same bounds. Diffing against it isolates the content ink even
// when connected members paint square seams while a fresh standalone button
// would paint full rounding.
func paintEmptyMember(btn *inputs.Button, w, h int) *image.RGBA {
	saved := btn.Text
	btn.Text = ""
	btn.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	s := canvas.NewCPUSurface(w, h)
	btn.Draw(s)
	img := s.Image()
	btn.Text = saved
	return img
}

func TestVerticalButtonGroupKeepsLabelsLeft(t *testing.T) {
	alignLightTheme(t)
	checkLeft := func(t *testing.T, name string, bg *inputs.ButtonGroup) {
		t.Helper()
		bg.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 200})
		for i := 0; i < bg.Len(); i++ {
			btn := bg.Button(i)
			if btn == nil {
				continue
			}
			if btn.Label.Align != inputs.TextAlignLeft {
				t.Errorf("%s: member %d Align = %v, want TextAlignLeft", name, i, btn.Label.Align)
			}
			w, h := btn.Bounds().W, btn.Bounds().H
			if w <= 0 || h <= 0 {
				t.Fatalf("%s: member %d has empty bounds %+v", name, i, btn.Bounds())
			}
			ink := contentBox(paintButton(btn, w, h), paintEmptyMember(btn, w, h))
			if ink.IsEmpty() {
				t.Fatalf("%s: member %d painted no content ink", name, i)
			}
			btn.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
			padLeft := 0
			if st := btn.EffectiveStyle(); st != nil {
				padLeft = st.Padding.Left
			}
			if !within1(ink.X, padLeft) {
				t.Errorf("%s: member %d ink starts at x = %d, want left padding %d", name, i, ink.X, padLeft)
			}
		}
	}
	// Vertical set before AddButton.
	bg1 := inputs.NewButtonGroup("bg1", theme.ButtonFilled)
	bg1.Vertical = true
	bg1.AddButton("a", "HOME")
	bg1.AddButton("b", "INBOX")
	checkLeft(t, "vertical-first", bg1)
	// Vertical set after AddButton.
	bg2 := inputs.NewButtonGroup("bg2", theme.ButtonFilled)
	bg2.AddButton("a", "HOME")
	bg2.AddButton("b", "INBOX")
	bg2.Vertical = true
	checkLeft(t, "vertical-after", bg2)

	// Horizontal members stay centred.
	alignLightTheme(t)
	bg3 := inputs.NewButtonGroup("bg3", theme.ButtonFilled)
	ha := bg3.AddButton("a", "HOME")
	hb := bg3.AddButton("b", "INBOX")
	bg3.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 60})
	for i, btn := range []*inputs.Button{ha, hb} {
		if btn.Label.Align == inputs.TextAlignLeft {
			t.Errorf("horizontal member %d is left-aligned, want centred (Align=%v)", i, btn.Label.Align)
		}
		w, h := btn.Bounds().W, btn.Bounds().H
		if w <= 0 || h <= 0 {
			t.Fatalf("horizontal member %d has empty bounds %+v", i, btn.Bounds())
		}
		ink := contentBox(paintButton(btn, w, h), paintEmptyMember(btn, w, h))
		if ink.IsEmpty() {
			t.Fatalf("horizontal member %d painted no content ink", i)
		}
		if got, want := ink.X+ink.W/2, w/2; !within1(got, want) {
			t.Errorf("horizontal member %d ink centre = %d, want within 1px of %d", i, got, want)
		}
	}
}
