package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// Note: this file is package inputs_test (not inputs) because themes imports
// inputs for catalog registration, so an internal inputs test cannot import
// themes without an import cycle. Every other theme-based inputs test uses
// inputs_test for the same reason.

func reqWithin30(a, b color.RGBA) bool {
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

// reqIsAsteriskInk reports whether px is Error-toned asterisk ink: distinctly
// reddish (R well above G/B) and R near the Error token's R. Small floated
// labels (the Caption role) and the dark theme render "*" with no solid centre
// pixel — every asterisk pixel is an AA blend of Error over the field fill —
// so strict within30 of Error per channel misses them (dark blends sit
// nearer the Outline gray than the light-pink Error), while redness still
// separates them from every other chrome tone (Primary is bluish,
// OnSurfaceVariant/Outline/backgrounds are gray).
func reqIsAsteriskInk(px color.RGBA, tok theme.Tokens) bool {
	if px.A == 0 {
		return false
	}
	mx := int(px.G)
	if int(px.B) > mx {
		mx = int(px.B)
	}
	if int(px.R)-mx < 20 {
		return false
	}
	dr := int(px.R) - int(tok.Error.R)
	if dr < 0 {
		dr = -dr
	}
	return dr <= 60
}

func reqPaint(ti *inputs.TextInput, width, height int) *image.RGBA {
	ti.Layout(render.Rect{W: width, H: height})
	surf := canvas.NewCPUSurface(width, height)
	ti.Draw(surf)
	return surf.Image()
}

func reqMeasureHeight(ti *inputs.TextInput) int {
	sz := ti.Measure(render.Constraints{})
	if sz.H <= 0 {
		return 60
	}
	return sz.H
}

// reqCheckAsterisk verifies the required asterisk is Error-toned and the
// Email label carries no Error, for an enabled field.
func reqCheckAsterisk(t *testing.T, img *image.RGBA, attr render.TextAttr, focused bool, what string) {
	t.Helper()
	tok := theme.Active().Tokens
	padL := tok.Space(4)
	labelW := render.MeasureRichText("Email", attr)
	astW := render.MeasureRichText(" *", attr)
	emailX0, emailX1 := padL, padL+labelW
	astX0, astX1 := padL+labelW, padL+labelW+astW
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	if emailX0 < 0 {
		emailX0 = 0
	}
	if astX0 < 0 {
		astX0 = 0
	}
	if emailX1 > W {
		emailX1 = W
	}
	if astX1 > W {
		astX1 = W
	}
	// Error-toned (reddish, Error-R) pixels anywhere must lie in the asterisk
	// X span: the label carries none, and no other chrome is red.
	foundAst := false
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if !reqIsAsteriskInk(img.RGBAAt(x, y), tok) {
				continue
			}
			if x < astX0 || x >= astX1 {
				t.Errorf("%s: Error-toned pixel at (%d,%d) outside asterisk x [%d,%d)", what, x, y, astX0, astX1)
			}
			foundAst = true
		}
	}
	if !foundAst {
		t.Errorf("%s: no Error-toned asterisk ink in x [%d,%d)", what, astX0, astX1)
	}
	// Label-colour checks use the top two-thirds to exclude the bottom
	// border/underline, which share the focused Primary tone. The scan
	// starts below the top chrome (ring plus its AA fringe), which shares
	// the label's tone range on a transparent Outlined body.
	labelCol := tok.OnSurfaceVariant
	if focused {
		labelCol = tok.Primary
	}
	yLim := H * 2 / 3
	yStart := 8
	hasLabelIn := func(x0, x1 int) bool {
		for y := yStart; y < yLim; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if px.A == 0 {
					continue
				}
				if reqWithin30(px, labelCol) {
					return true
				}
			}
		}
		return false
	}
	if !hasLabelIn(emailX0, emailX1) {
		t.Errorf("%s: Email rect x [%d,%d) has no label-colour ink", what, emailX0, emailX1)
	}
	if hasLabelIn(astX0, astX1) {
		t.Errorf("%s: asterisk rect x [%d,%d) contains label-colour pixels", what, astX0, astX1)
	}
}

// reqCheckDisabled verifies a disabled required field shows no Error and
// both label and asterisk still paint (in the disabled tone).
func reqCheckDisabled(t *testing.T, img *image.RGBA, attr render.TextAttr, what string) {
	t.Helper()
	tok := theme.Active().Tokens
	padL := tok.Space(4)
	labelW := render.MeasureRichText("Email", attr)
	astW := render.MeasureRichText(" *", attr)
	emailX0, emailX1 := padL, padL+labelW
	astX0, astX1 := padL+labelW, padL+labelW+astW
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	if emailX1 > W {
		emailX1 = W
	}
	if astX1 > W {
		astX1 = W
	}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			if reqIsAsteriskInk(img.RGBAAt(x, y), tok) {
				t.Fatalf("%s: disabled field has Error-toned pixel at (%d,%d)", what, x, y)
			}
		}
	}
	// Both rects must contain ink in the top two-thirds (proves the asterisk
	// painted instead of vanishing). Ink = non-transparent pixel differing
	// from the transparent ground: the surface is never prefilled, so the
	// Outlined body's transparency reads as ground here.
	bgOf := func(x0, x1 int) color.RGBA {
		return color.RGBA{}
	}
	// Threshold 4, not 12: disabled ink is the on-colour at 38% alpha, and
	// over the transparent Outlined body that composites to single-digit
	// RGB (opaque ground would lift it near the token).
	differs := func(a, b color.RGBA) bool {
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
		return dr > 4 || dg > 4 || db > 4
	}
	yLim := H * 2 / 3
	emailBG, astBG := bgOf(emailX0, emailX1), bgOf(astX0, astX1)
	emailInk, astInk := false, false
	var emailPx, astPx color.RGBA
	for y := 0; y < yLim && (!emailInk || !astInk); y++ {
		for x := emailX0; x < emailX1 && !emailInk; x++ {
			px := img.RGBAAt(x, y)
			if px.A != 0 && differs(px, emailBG) {
				emailInk, emailPx = true, px
			}
		}
		for x := astX0; x < astX1 && !astInk; x++ {
			px := img.RGBAAt(x, y)
			if px.A != 0 && differs(px, astBG) {
				astInk, astPx = true, px
			}
		}
	}
	if !emailInk {
		t.Errorf("%s: disabled Email rect has no ink", what)
	}
	if !astInk {
		t.Errorf("%s: disabled asterisk rect has no ink (want disabled-tone *)", what)
	}
	if emailInk && astInk && !reqWithin30(emailPx, astPx) {
		t.Errorf("%s: disabled asterisk %v does not match label ink %v", what, astPx, emailPx)
	}
}

func TestRequiredAsteriskIsErrorTone(t *testing.T) {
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

			variants := []struct {
				name string
				v    theme.TextInputVariant
				bare bool
			}{
				{"Outlined", theme.TextInputOutlined, false},
				{"Filled", theme.TextInputFilled, false},
				{"Bare", theme.TextInputBare, true},
			}
			for _, vv := range variants {
				for _, focused := range []bool{true, false} {
					// The resting label paints in the Body role, the
					// floated label in the Caption role.
					state := "idle"
					attr := theme.UIText(theme.UITextStyleBody)
					if focused {
						state = "floated"
						attr = theme.UIText(theme.UITextStyleCaption)
					}
					ti := inputs.NewTextInput("req-" + vv.name + state)
					ti.SetVariant(vv.v)
					ti.SetLabel("Email")
					ti.Required = true
					ti.SetFocused(focused)
					h := reqMeasureHeight(ti)
					img := reqPaint(ti, 300, h)
					what := th.name + " " + vv.name + " " + state
					if vv.bare {
						// Bare hides its label (labelOnly), so no label ink
						// paints; Outlined/Filled cover the red-asterisk
						// contract. Assert no Error-toned pixels leak.
						tok := theme.Active().Tokens
						for y := 0; y < img.Bounds().Dy(); y++ {
							for x := 0; x < img.Bounds().Dx(); x++ {
								if reqIsAsteriskInk(img.RGBAAt(x, y), tok) {
									t.Fatalf("%s: Bare hidden label leaked Error-toned pixel at (%d,%d)", what, x, y)
								}
							}
						}
						continue
					}
					reqCheckAsterisk(t, img, attr, focused, what)
				}
				ti := inputs.NewTextInput("req-" + vv.name + "-disabled")
				ti.SetVariant(vv.v)
				ti.SetLabel("Email")
				ti.Required = true
				ti.SetEnabled(false)
				h := reqMeasureHeight(ti)
				img := reqPaint(ti, 300, h)
				what := th.name + " " + vv.name + " disabled"
				if vv.bare {
					continue
				}
				reqCheckDisabled(t, img, theme.UIText(theme.UITextStyleBody), what)
			}

			cb := inputs.NewComboBox("req-cb", []string{"a@x.com", "b@x.com"})
			cb.SetLabel("Email")
			cb.SetRequired(true)
			cb.Trigger().SetFocused(true)
			h := reqMeasureHeight(cb.Trigger())
			cimg := reqPaint(cb.Trigger(), 300, h)
			reqCheckAsterisk(t, cimg, theme.UIText(theme.UITextStyleCaption), true, th.name+" ComboBox")

			n := inputs.NewNumberInput("req-num")
			n.SetLabel("Email")
			n.SetRequired(true)
			n.Input().SetFocused(true)
			nh := reqMeasureHeight(n.Input())
			nimg := reqPaint(n.Input(), 300, nh)
			reqCheckAsterisk(t, nimg, theme.UIText(theme.UITextStyleCaption), true, th.name+" NumberInput")
		})
	}
}
