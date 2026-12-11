package datetime

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// segTypeTheme installs the default light theme at base (0 keeps 18).
func segTypeTheme(t *testing.T, base int) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	tk := themes.LightTokens()
	if base > 0 {
		tk.BaseFontSize = base
	}
	theme.SetTheme(themes.Build(tk))
}

// TestSegmentedFieldTextRoles: the floated label and the supporting text of a
// segmented field paint in the Caption role — the label's ink midline on a
// border row, the supporting row Caption's line height + 2, and the field's
// label and helper pixels those of a TextInput with the same label and
// helper — at the default base and at 22.
func TestSegmentedFieldTextRoles(t *testing.T) {
	const label, helper = "Due date", "Day first"
	const borderY = 12 // a border row for the standalone label draw below
	prevCapH := 0
	for _, base := range []int{0, 22} {
		segTypeTheme(t, base)
		tok := theme.Active().Tokens
		caption := theme.UIText(theme.UITextStyleCaption)
		capH, capA := theme.UITextMetrics(theme.UITextStyleCaption)
		if capH <= prevCapH {
			t.Errorf("base %d: Caption line %d does not grow past %d", base, capH, prevCapH)
		}
		prevCapH = capH

		f := NewDateField("d")
		f.SetLabel(label)
		plainH := f.Measure(render.Constraints{}).H
		f.SetHelperText(helper)
		if got, want := f.Measure(render.Constraints{}).H-plainH, capH+2; got != want {
			t.Errorf("base %d: supporting row = %d, want Caption line + 2 = %d", base, got, want)
		}

		// The label alone, centred on a border row the way the frame floats it:
		// its ink fits Caption's line and its midline sits on the border.
		lx, ly := tok.Space(4), borderY-capH/2+capA
		ink := canvas.NewCPUSurface(200, 40)
		render.DrawRichStyledText(ink, label, lx, ly, tok.OnSurfaceVariant, caption)
		top, bottom := -1, -1
		img := ink.Image()
		for y := 0; y < 40; y++ {
			for x := 0; x < 200; x++ {
				if img.RGBAAt(x, y).A != 0 {
					if top < 0 {
						top = y
					}
					bottom = y
					break
				}
			}
		}
		if top < 0 {
			t.Fatalf("base %d: the label paints no ink", base)
		}
		if h := bottom - top + 1; h > capH {
			t.Errorf("base %d: label ink is %d tall, want at most Caption's line %d", base, h, capH)
		}
		if mid := float64(top+bottom) / 2; mid < borderY-1 || mid > borderY+1 {
			t.Errorf("base %d: label ink midline %.1f, want within 1px of the top border %d", base, mid, borderY)
		}

		// The field paints exactly what a TextInput with the same label and
		// helper paints (the frame both draw through): over the label row —
		// the floated label and its notch, down to just below the top border
		// — and over the supporting row below the box. Since Plan 693 the
		// label and helper are the TextInput frame's, so the reference is a
		// TextInput rather than hand-placed Caption text at Y=12 / 52.
		surf, sz := renderSegmented(f.segmentedField)
		got := surf.Image()
		ref := inputs.NewTextInput("ref")
		ref.SetLabel(label)
		ref.SetHelperText(helper)
		ref.SetText("x") // a value floats the label, as the segments do
		ref.Measure(render.Constraints{})
		ref.Layout(render.Rect{W: sz.W, H: sz.H})
		refSurf := canvas.NewCPUSurface(sz.W, sz.H)
		ref.Draw(refSurf)
		want := refSurf.Image()
		boxTop := -1
		for y := 0; y < sz.H && boxTop < 0; y++ {
			if got.RGBAAt(sz.W-8, y).A != 0 {
				boxTop = y
			}
		}
		for _, r := range []struct {
			what string
			rect image.Rectangle
		}{
			{"floated label and notch", image.Rect(0, 0, sz.W, boxTop+3)},
			{"supporting row", image.Rect(0, plainH, sz.W, sz.H)},
		} {
			rr := r.rect.Intersect(got.Bounds())
		scan:
			for y := rr.Min.Y; y < rr.Max.Y; y++ {
				for x := rr.Min.X; x < rr.Max.X; x++ {
					if g, w := got.RGBAAt(x, y), want.RGBAAt(x, y); g != w {
						t.Errorf("base %d: %s: pixel (%d,%d) = %v, want the TextInput's %v", base, r.what, x, y, g, w)
						break scan
					}
				}
			}
		}
	}
}
