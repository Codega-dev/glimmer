package datetime

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func segWithin30(a, b color.RGBA) bool {
	dr := int(a.R) - int(b.R)
	if dr < 0 {
		dr = -dr
	}
	dg := int(a.G) - int(b.G)
	if dg < 0 {
		dg = -dg
	}
	db := int(a.B) - int(b.B)
	if db < 0 {
		db = -db
	}
	return dr <= 30 && dg <= 30 && db <= 30
}

func segIsError(px, err color.RGBA) bool {
	if px.A == 0 {
		return false
	}
	// The Caption-role asterisk sits partly above the field box, over
	// transparent layer pixels, so its ink is premultiplied: compare the
	// straight colour, not the premultiplied channels.
	if px.A < 255 {
		a := uint32(px.A)
		px = color.RGBA{
			R: uint8(uint32(px.R) * 255 / a),
			G: uint8(uint32(px.G) * 255 / a),
			B: uint8(uint32(px.B) * 255 / a),
			A: 255,
		}
	}
	return segWithin30(px, err)
}

func TestSegmentedFieldAsteriskIsErrorTone(t *testing.T) {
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

			fields := []struct {
				name string
				seg  *segmentedField
			}{
				{"DateField", NewDateField("due-d").segmentedField},
				{"TimeField", NewTimeField("due-t").segmentedField},
				{"DateTimeField", NewDateTimeField("due-dt").segmentedField},
			}
			for _, tc := range fields {
				tc.seg.SetLabel("Due")
				tc.seg.SetRequired(true)
				sz := tc.seg.Measure(render.Constraints{})
				tc.seg.Layout(render.Rect{W: sz.W, H: sz.H})
				surf := canvas.NewCPUSurface(sz.W, sz.H)
				tc.seg.Draw(surf)
				img := surf.Image()

				// The frame floats the label centred on its top border: find the
				// border row (the first inked row in a column clear of the label
				// and the corners) and the label's left edge (the leftmost ink
				// above that row) on the render, not at hand-drawn constants.
				borderY := -1
				for y := 0; y < sz.H && borderY < 0; y++ {
					if img.RGBAAt(sz.W-8, y).A != 0 {
						borderY = y
					}
				}
				lx := -1
				for y := 0; y < borderY; y++ {
					for x := 0; x < sz.W; x++ {
						if img.RGBAAt(x, y).A != 0 && (lx < 0 || x < lx) {
							lx = x
						}
					}
				}
				if borderY < 0 || lx < 0 {
					t.Fatalf("%s %s: no border row (%d) or label ink (%d) found", th.name, tc.name, borderY, lx)
				}
				caption := theme.UIText(theme.UITextStyleCaption)
				capH, capAscent := theme.UITextMetrics(theme.UITextStyleCaption)
				labelW := render.MeasureRichText("Due", caption)
				astX0 := lx + labelW
				astW := render.MeasureRichText(" *", caption)
				astX1 := astX0 + astW
				emailX0, emailX1 := lx, lx+labelW
				ly := borderY - capH/2 + capAscent
				// Caption-role baseline metrics: scan a band around the
				// label baseline covering the Caption line height.
				yTop := ly - capH
				yBottom := ly + 2
				if yTop < 0 {
					yTop = 0
				}
				if yBottom > img.Bounds().Dy() {
					yBottom = img.Bounds().Dy()
				}
				what := th.name + " " + tc.name
				hasErrorIn := func(x0, x1 int) bool {
					for y := yTop; y < yBottom; y++ {
						for x := x0; x < x1; x++ {
							if segIsError(img.RGBAAt(x, y), tok.Error) {
								return true
							}
						}
					}
					return false
				}
				if !hasErrorIn(astX0, astX1) {
					t.Errorf("%s: no Error-toned asterisk ink in x [%d,%d) y [%d,%d)", what, astX0, astX1, yTop, yBottom)
				}
				if hasErrorIn(emailX0, emailX1) {
					t.Errorf("%s: label ink contains Error pixels in x [%d,%d)", what, emailX0, emailX1)
				}
				// The asterisk rect must not be empty: find any Error ink there.
				ink := false
				for y := yTop; y < yBottom && !ink; y++ {
					for x := astX0; x < astX1; x++ {
						px := img.RGBAAt(x, y)
						if px.A != 0 && segIsError(px, tok.Error) {
							ink = true
							break
						}
					}
				}
				if !ink {
					t.Errorf("%s: asterisk rect has no Error ink", what)
				}
			}
		})
	}
}
