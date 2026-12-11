package themes

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestDefaultBaseFontSizeIs18 pins the owner-approved default type scale
// (2026-11-25): BaseFontSize 18, so the Body role (0.875 rem) materializes to
// FontSize 16 — the 12px em of the default UI face.
func TestDefaultBaseFontSizeIs18(t *testing.T) {
	for _, th := range []*theme.Theme{Light(), Dark()} {
		tok := th.Tokens
		if tok.BaseFontSize != 18 {
			t.Errorf("BaseFontSize = %d, want 18", tok.BaseFontSize)
		}
		want := map[theme.UITextStyleVariant]int{
			theme.UITextStyleTitle:       20,
			theme.UITextStyleSubtitle:    18,
			theme.UITextStyleBody:        16,
			theme.UITextStyleLabel:       15,
			theme.UITextStyleCaption:     14,
			theme.UITextStyleButton:      16,
			theme.UITextStyleOverline:    14,
			theme.UITextStylePlaceholder: 16,
		}
		for v, fs := range want {
			if got := tok.UITextStyles[v].FontSize; got != fs {
				t.Errorf("UI role %d FontSize = %d, want %d", v, got, fs)
			}
		}
		if got := tok.UITextStyles[theme.UITextStyleOverline].Weight; got != 500 {
			t.Errorf("Overline Weight = %d, want 500", got)
		}
		if !tok.UITextStyles[theme.UITextStyleOverline].UpperCase {
			t.Errorf("Overline UpperCase = false, want true (caps)")
		}
		if got := tok.UITextStyles[theme.UITextStyleBody].LineHeight; got != 20 {
			t.Errorf("Body LineHeight = %d, want 20", got)
		}
	}
}

// TestBaseFontSizeStillScalesRoles pins the rem mechanism: every role still
// resolves as round(BaseFontSize × Rem) at a non-default base.
func TestBaseFontSizeStillScalesRoles(t *testing.T) {
	base := LightTokens()
	build := func(baseSize int) theme.Tokens {
		tk := base
		tk.BaseFontSize = baseSize
		return Build(tk).Tokens
	}
	want := map[int]map[theme.UITextStyleVariant]int{
		16: {
			theme.UITextStyleTitle:   18,
			theme.UITextStyleBody:    14,
			theme.UITextStyleLabel:   13,
			theme.UITextStyleCaption: 12,
		},
		22: {
			theme.UITextStyleTitle:   25,
			theme.UITextStyleBody:    19,
			theme.UITextStyleLabel:   18,
			theme.UITextStyleCaption: 17,
		},
	}
	for baseSize, roles := range want {
		tok := build(baseSize)
		for v, fs := range roles {
			if got := tok.UITextStyles[v].FontSize; got != fs {
				t.Errorf("base %d: UI role %d FontSize = %d, want %d", baseSize, v, got, fs)
			}
		}
	}
}

// TestBodyPaintsTheDefaultUIEm pins the reason for the base-18 default: under
// the default theme the Body role paints pixel-identically to unstyled UI
// text (render.DrawUIText), with equal widths.
func TestBodyPaintsTheDefaultUIEm(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(Light())
	defer theme.SetTheme(prev)

	ts := theme.Active().Tokens.UITextStyles[theme.UITextStyleBody]
	attr := render.TextAttr{
		FontSize:     ts.FontSize,
		Proportional: true,
		Family:       ts.Family,
		Weight:       ts.Weight,
	}
	strs := []string{"Hello Ag 0123 Wq", "Jan 2026", "1,204"}
	for _, s := range strs {
		rich := canvas.NewCPUSurface(300, 40)
		rich.FillRect(rich.Bounds(), theme.Active().Tokens.Surface)
		plain := canvas.NewCPUSurface(300, 40)
		plain.FillRect(plain.Bounds(), theme.Active().Tokens.Surface)
		col := theme.Active().Tokens.OnSurface
		render.DrawRichStyledText(rich, s, 8, 28, col, attr)
		render.DrawUIText(plain, s, 8, 28, col)
		if string(rich.Image().Pix) != string(plain.Image().Pix) {
			t.Errorf("Body role vs DrawUIText differ for %q", s)
		}
		if got, want := render.MeasureRichText(s, attr), render.MeasureUITextWidth(s); got != want {
			t.Errorf("MeasureRichText(%q) = %d, MeasureUITextWidth = %d, want equal", s, got, want)
		}
	}
}
