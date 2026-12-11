package theme_test

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const uitextSample = "Hello Ag 0123"

// uitextPaint paints one run on a fresh CPU surface and returns its bytes.
func uitextPaint(draw func(dst canvas.Surface)) []byte {
	s := canvas.NewCPUSurface(200, 48)
	draw(s)
	return append([]byte(nil), s.Image().Pix...)
}

// restoreTheme puts back the theme that was active before the test, which also
// re-binds (or unbinds) render's default UI face sizes.
func restoreTheme(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestSetThemeBindsBodyAndLabel: at every BaseFontSize, SetTheme makes the
// default UI face the Body role and the small face the Label role — same
// metrics, same pixels.
func TestSetThemeBindsBodyAndLabel(t *testing.T) {
	restoreTheme(t)
	for _, base := range []int{16, 18, 22} {
		tk := themes.LightTokens()
		tk.BaseFontSize = base
		theme.SetTheme(themes.Build(tk))

		body := theme.UIText(theme.UITextStyleBody)
		label := theme.UIText(theme.UITextStyleLabel)
		if h, a := theme.UITextMetrics(theme.UITextStyleBody); render.UITextHeight != h || render.UITextBaseline != a {
			t.Errorf("base %d: UITextHeight/Baseline = %d/%d, want Body's %d/%d",
				base, render.UITextHeight, render.UITextBaseline, h, a)
		}
		if h, a := theme.UITextMetrics(theme.UITextStyleLabel); render.UITextHeightSmall != h || render.UITextBaselineSmall != a {
			t.Errorf("base %d: UITextHeightSmall/BaselineSmall = %d/%d, want Label's %d/%d",
				base, render.UITextHeightSmall, render.UITextBaselineSmall, h, a)
		}
		if got, want := render.MeasureUITextWidth(uitextSample), render.MeasureRichText(uitextSample, body); got != want {
			t.Errorf("base %d: MeasureUITextWidth = %d, want Body's %d", base, got, want)
		}
		if got, want := render.MeasureUITextWidthSmall(uitextSample), render.MeasureRichText(uitextSample, label); got != want {
			t.Errorf("base %d: MeasureUITextWidthSmall = %d, want Label's %d", base, got, want)
		}
		plain := uitextPaint(func(d canvas.Surface) { render.DrawUIText(d, uitextSample, 4, 30, color.Black) })
		styled := uitextPaint(func(d canvas.Surface) { render.DrawRichStyledText(d, uitextSample, 4, 30, color.Black, body) })
		if !bytes.Equal(plain, styled) {
			t.Errorf("base %d: DrawUIText differs from the Body role's paint", base)
		}
		smallPlain := uitextPaint(func(d canvas.Surface) { render.DrawUITextSmall(d, uitextSample, 4, 30, color.Black) })
		smallStyled := uitextPaint(func(d canvas.Surface) { render.DrawRichStyledText(d, uitextSample, 4, 30, color.Black, label) })
		if !bytes.Equal(smallPlain, smallStyled) {
			t.Errorf("base %d: DrawUITextSmall differs from the Label role's paint", base)
		}
	}
}

// TestDefaultThemeKeepsTodaysMetrics: at the default BaseFontSize the binding
// is invisible — the reference metrics, and DrawUIText's bytes, are unchanged.
func TestDefaultThemeKeepsTodaysMetrics(t *testing.T) {
	restoreTheme(t)
	render.SetUITextSizes(0, 0)
	ref := uitextPaint(func(d canvas.Surface) { render.DrawUIText(d, uitextSample, 4, 30, color.Black) })

	theme.SetTheme(themes.Light())
	if render.UITextHeight != 16 || render.UITextBaseline != 12 ||
		render.UITextHeightSmall != 15 || render.UITextBaselineSmall != 11 {
		t.Errorf("Light: UIText metrics = %d/%d/%d/%d, want 16/12/15/11",
			render.UITextHeight, render.UITextBaseline, render.UITextHeightSmall, render.UITextBaselineSmall)
	}
	got := uitextPaint(func(d canvas.Surface) { render.DrawUIText(d, uitextSample, 4, 30, color.Black) })
	diff := 0
	for i := range got {
		if got[i] != ref[i] {
			diff++
		}
	}
	if diff != 0 {
		t.Errorf("Light: DrawUIText differs from the unbound reference in %d bytes, want 0", diff)
	}
}

// TestUITextInheritIsBody: text with no style is Body.
func TestUITextInheritIsBody(t *testing.T) {
	restoreTheme(t)
	theme.SetTheme(themes.Light())
	if got, want := theme.UIText(theme.UITextStyleInherit), theme.UIText(theme.UITextStyleBody); got != want {
		t.Errorf("UIText(Inherit) = %+v, want UIText(Body) = %+v", got, want)
	}
	hi, ai := theme.UITextMetrics(theme.UITextStyleInherit)
	hb, ab := theme.UITextMetrics(theme.UITextStyleBody)
	if hi != hb || ai != ab {
		t.Errorf("UITextMetrics(Inherit) = %d/%d, want Body's %d/%d", hi, ai, hb, ab)
	}
}
