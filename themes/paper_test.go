package themes_test

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// paperSources are the screen themes the tests print with: the two glimmer
// ships, and ones whose Primary is too light for white paper or far from it.
func paperSources() map[string]theme.Tokens {
	with := func(t theme.Tokens, primary, on color.RGBA) theme.Tokens {
		t.Primary, t.OnPrimary = primary, on
		return t
	}
	black := color.RGBA{A: 0xff}
	return map[string]theme.Tokens{
		"light":         themes.LightTokens(),
		"dark":          themes.DarkTokens(),
		"teal":          with(themes.LightTokens(), color.RGBA{R: 0x00, G: 0x69, B: 0x6d, A: 0xff}, color.RGBA{}),
		"yellow":        with(themes.LightTokens(), color.RGBA{R: 0xff, G: 0xd6, B: 0x00, A: 0xff}, black),
		"yellow, dark":  with(themes.DarkTokens(), color.RGBA{R: 0xff, G: 0xd6, B: 0x00, A: 0xff}, black),
		"just on white": with(themes.LightTokens(), color.RGBA{R: 0x76, G: 0x76, B: 0x76, A: 0xff}, color.RGBA{}),
	}
}

// TestPaperTextReadsOnEveryPaperColour holds every colour a document sets text
// in to the text minimum on every ground paper has, not only on white: a link
// stands in a table header and a comment in a code block.
func TestPaperTextReadsOnEveryPaperColour(t *testing.T) {
	for name, src := range paperSources() {
		th := themes.Paper(src)
		tk, ed := th.Tokens, th.Editor
		grounds := map[string]color.RGBA{
			"SurfaceDim": tk.SurfaceDim, "SurfaceLow": tk.SurfaceLow, "Surface": tk.Surface,
			"SurfaceHigh": tk.SurfaceHigh, "SurfaceHighest": tk.SurfaceHighest, "SurfaceVariant": tk.SurfaceVariant,
		}
		inks := map[string]color.RGBA{
			"OnSurface": tk.OnSurface, "OnSurfaceVariant": tk.OnSurfaceVariant, "Primary": tk.Primary,
			"link": ed.LinkText, "keyword": ed.Keyword, "string": ed.String, "number": ed.Number, "comment": ed.Comment,
			"type name": ed.TypeName, "function": ed.Function, "operator": ed.Operator, "punctuation": ed.Punctuation,
		}
		if ed.LinkText.A == 0 {
			inks["link"] = tk.LinkText
		}
		for _, ts := range tk.EditorTextStyles {
			if ts.Color.A != 0 {
				inks["a heading"] = ts.Color
			}
		}
		for g, ground := range grounds {
			for i, ink := range inks {
				if got := render.ContrastRatio(ink, ground); got < render.TextContrastMin {
					t.Errorf("%s: %s %v on %s %v has contrast %.2f, want %.1f", name, i, ink, g, ground, got, render.TextContrastMin)
				}
			}
		}
		for _, p := range themes.ContrastPairs(tk) {
			if got := render.ContrastRatio(p.Fill, p.Ink); got < p.Min {
				t.Errorf("%s: pair %s has contrast %.2f, want %.1f", name, p.Name, got, p.Min)
			}
		}
	}
}

// TestPaperIsWhiteAndLeavesTheScreenAlone pins the sheet, and that a light
// theme whose colours read already prints in them.
func TestPaperIsWhiteAndLeavesTheScreenAlone(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	for name, src := range paperSources() {
		before := src
		th := themes.Paper(src)
		if tk := th.Tokens; tk.SurfaceDim != white || tk.Surface != white {
			t.Errorf("%s: the sheet is %v and %v, want white", name, tk.SurfaceDim, tk.Surface)
		}
		if src.Primary != before.Primary || src.EditorTextStyles != before.EditorTextStyles {
			t.Errorf("%s: Paper changed the tokens it was given", name)
		}
	}
	light := themes.LightTokens()
	if got := themes.Paper(light).Tokens; got.Primary != light.Primary || got.OnSurface != light.OnSurface {
		t.Errorf("the light theme prints in %v and %v, want its own %v and %v", got.Primary, got.OnSurface, light.Primary, light.OnSurface)
	}
}
