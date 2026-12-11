package themes_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// builtCategoricalThemes are the two shipped themes the categorical palette
// tests run over, with the ground DefaultCategorical is chosen for.
func builtCategoricalThemes() []struct {
	name string
	th   *theme.Theme
	dark bool
} {
	return []struct {
		name string
		th   *theme.Theme
		dark bool
	}{
		{"light", themes.Light(), false},
		{"dark", themes.Dark(), true},
	}
}

// hexRGB formats an opaque colour as #rrggbb for the logged tables.
func hexRGB(c color.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// TestCategoricalDefaultsAndOrder pins the shipped palette: both built themes
// carry ten non-zero slots equal to DefaultCategorical for their ground, in
// the owner-approved order (slots 6-10 reordered for colour-vision
// separation), and the built Theme caches exactly the tones its tokens
// derive.
func TestCategoricalDefaultsAndOrder(t *testing.T) {
	wantNames := [theme.CategoricalCount]string{
		"Indigo", "Teal", "Orange", "Pink", "Purple",
		"Brown", "Lime", "Red", "Cyan", "Green",
	}
	if theme.CategoricalNames != wantNames {
		t.Errorf("CategoricalNames = %v, want %v", theme.CategoricalNames, wantNames)
	}
	for _, tc := range builtCategoricalThemes() {
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.th.Tokens
			want := theme.DefaultCategorical(tc.dark)
			for i, c := range tok.Categorical {
				if c == (color.RGBA{}) {
					t.Errorf("slot %d (%s) is zero", i, wantNames[i])
				}
				if c != want[i] {
					t.Errorf("slot %d (%s) = %s, want DefaultCategorical %s", i, wantNames[i], hexRGB(c), hexRGB(want[i]))
				}
			}
			derived := theme.CategoricalTones(tok)
			for i := range derived {
				if got := tc.th.CategoricalTone(i); got != derived[i] {
					t.Errorf("cached tone %d = %+v, want the derived %+v", i, got, derived[i])
				}
			}
		})
	}
}

// TestCategoricalStrongMarksContrast requires every slot's Strong tone to
// hold render.MarkContrastMin (3:1) against Surface in both themes while
// keeping its authored hue within 3 degrees (HSL).
func TestCategoricalStrongMarksContrast(t *testing.T) {
	for _, tc := range builtCategoricalThemes() {
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.th.Tokens
			for i := 0; i < theme.CategoricalCount; i++ {
				tone := tc.th.CategoricalTone(i)
				if r := render.ContrastRatio(tone.Strong, tok.Surface); r < render.MarkContrastMin {
					t.Errorf("slot %d (%s) Strong %s: %.2f:1 against Surface, want >= %.1f",
						i, theme.CategoricalNames[i], hexRGB(tone.Strong), r, render.MarkContrastMin)
				}
				if d := hueDiff(tone.Strong, tok.Categorical[i]); d > 3 {
					t.Errorf("slot %d (%s) Strong %s drifted %.2f degrees from authored %s, want <= 3",
						i, theme.CategoricalNames[i], hexRGB(tone.Strong), d, hexRGB(tok.Categorical[i]))
				}
			}
		})
	}
}

// TestCategoricalSoftAndInk requires every Soft tone to be Strong mixed over
// Surface by render.SoftOver (so it separates from the page by at least
// SoftToneMinContrast) and every Ink to hold PaletteInkContrastMin (5:1) on
// its Soft, in both themes. It logs the hex table the categorical-palette kb
// page quotes (go test -v -run TestCategoricalSoftAndInk ./themes/).
func TestCategoricalSoftAndInk(t *testing.T) {
	type cell struct {
		tone                theme.CategoricalTone
		strong, soft, inkOn float64
	}
	var rows [2][theme.CategoricalCount]cell
	for ti, tc := range builtCategoricalThemes() {
		t.Run(tc.name, func(t *testing.T) {
			page := tc.th.Tokens.Surface
			for i := 0; i < theme.CategoricalCount; i++ {
				tone := tc.th.CategoricalTone(i)
				name := theme.CategoricalNames[i]
				want := render.SoftOver(page, tone.Strong, render.SoftToneWeight, render.SoftToneMinContrast)
				if tone.Soft != want {
					t.Errorf("slot %d (%s) Soft %s, want SoftOver(Surface, Strong) %s", i, name, hexRGB(tone.Soft), hexRGB(want))
				}
				soft := render.ContrastRatio(tone.Soft, page)
				if soft < render.SoftToneMinContrast {
					t.Errorf("slot %d (%s) Soft %s: %.2f:1 against Surface, want >= %.2f",
						i, name, hexRGB(tone.Soft), soft, render.SoftToneMinContrast)
				}
				ink := render.ContrastRatio(tone.Ink, tone.Soft)
				if ink < theme.PaletteInkContrastMin {
					t.Errorf("slot %d (%s) Ink %s: %.2f:1 on Soft %s, want >= %.1f",
						i, name, hexRGB(tone.Ink), ink, hexRGB(tone.Soft), theme.PaletteInkContrastMin)
				}
				rows[ti][i] = cell{tone: tone, strong: render.ContrastRatio(tone.Strong, page), soft: soft, inkOn: ink}
			}
		})
	}
	var b strings.Builder
	b.WriteString("\n| Slot | Hue | Light Strong | Light Soft | Light Ink | Dark Strong | Dark Soft | Dark Ink |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for i := 0; i < theme.CategoricalCount; i++ {
		fmt.Fprintf(&b, "| %d | %s |", i+1, theme.CategoricalNames[i])
		for ti := range rows {
			c := rows[ti][i]
			fmt.Fprintf(&b, " `%s` %.2f | `%s` %.2f | `%s` %.2f |",
				hexRGB(c.tone.Strong), c.strong, hexRGB(c.tone.Soft), c.soft, hexRGB(c.tone.Ink), c.inkOn)
		}
		b.WriteString("\n")
	}
	t.Log(b.String())
}

// TestCategoricalCustomSlot builds each theme with slot 3 set to a pale
// yellow — a colour that fails the mark target on the light page as
// authored — and requires the derived tones to meet every target anyway:
// a user colour cannot break the guarantee.
func TestCategoricalCustomSlot(t *testing.T) {
	pale := color.RGBA{R: 0xFF, G: 0xF3, B: 0xA0, A: 0xFF}
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", themes.LightTokens()},
		{"dark", themes.DarkTokens()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.tok
			tok.Categorical[3] = pale
			th := themes.Build(tok)
			if th.Tokens.Categorical[3] != pale {
				t.Fatalf("built slot 3 = %s, want the authored %s", hexRGB(th.Tokens.Categorical[3]), hexRGB(pale))
			}
			tone := th.CategoricalTone(3)
			page := th.Tokens.Surface
			if tc.name == "light" && render.ContrastRatio(pale, page) >= render.MarkContrastMin {
				t.Fatalf("the pale yellow already passes on the light page; the test no longer exercises the move")
			}
			if r := render.ContrastRatio(tone.Strong, page); r < render.MarkContrastMin {
				t.Errorf("Strong %s: %.2f:1 against Surface, want >= %.1f", hexRGB(tone.Strong), r, render.MarkContrastMin)
			}
			if d := hueDiff(tone.Strong, pale); d > 3 {
				t.Errorf("Strong %s drifted %.2f degrees from the authored hue, want <= 3", hexRGB(tone.Strong), d)
			}
			if r := render.ContrastRatio(tone.Soft, page); r < render.SoftToneMinContrast {
				t.Errorf("Soft %s: %.2f:1 against Surface, want >= %.2f", hexRGB(tone.Soft), r, render.SoftToneMinContrast)
			}
			if r := render.ContrastRatio(tone.Ink, tone.Soft); r < theme.PaletteInkContrastMin {
				t.Errorf("Ink %s: %.2f:1 on Soft %s, want >= %.1f", hexRGB(tone.Ink), r, hexRGB(tone.Soft), theme.PaletteInkContrastMin)
			}
		})
	}
}
