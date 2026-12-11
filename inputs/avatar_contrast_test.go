package inputs

// Unit pins for the avatar's colours. avatarContrastFg (Plan 521) is the
// glyph rule for a fill that is not a hash tone: whichever of OnPrimary and
// OnSurface has the higher WCAG contrast ratio against the fill, ties going
// to OnSurface. The hash tones (Plan 677) are the theme's ten categorical
// palette hues at two strengths, each with its own ink. The theme-level
// 4.5:1 requirement through the built themes lives in avatar_test.go's
// TestAvatarInitialsContrast (package inputs_test), which can import
// themes; this file stays internal so it can reach the unexported
// derivation directly.

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestAvatarFgSelectsHigherContrast asserts avatarContrastFg implements its
// spec over a deterministic grid of tokens and fills: the returned colour is
// the higher-contrast candidate, and exact ties resolve to OnSurface. A fill
// that is not the label's hash tone takes the same rule through avatarFg.
func TestAvatarFgSelectsHigherContrast(t *testing.T) {
	candidates := []color.RGBA{
		{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
		{R: 0x38, G: 0x1e, B: 0x72, A: 0xff},
		{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
	}
	fills := []color.RGBA{
		{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		{R: 0x80, G: 0x80, B: 0x80, A: 0xff},
		{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
		{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff},
	}
	seenTie := false
	for _, onPrimary := range candidates {
		for _, onSurface := range candidates {
			tok := theme.Tokens{OnPrimary: onPrimary, OnSurface: onSurface}
			for _, fill := range fills {
				rp := contrastRatio(onPrimary, fill)
				rs := contrastRatio(onSurface, fill)
				want := onSurface
				if rp > rs {
					want = onPrimary
				} else if rp == rs {
					seenTie = true
				}
				if got := avatarContrastFg(tok, fill); got != want {
					t.Errorf("avatarContrastFg(OnPrimary=%#v, OnSurface=%#v, fill=%#v) = %#v, want %#v (ratios %.4f vs %.4f)",
						onPrimary, onSurface, fill, got, want, rp, rs)
				}
				if got := avatarFg(tok, "", false, fill); got != want {
					t.Errorf("avatarFg(no label, fill=%#v) = %#v, want the contrast rule's %#v", fill, got, want)
				}
			}
		}
	}
	if !seenTie {
		t.Error("grid holds no exact-contrast tie; the ties-go-to-OnSurface branch is untested")
	}

}

// TestAvatarTonesFromPalette pins the palette derivation: 20 tones, tone k
// below CategoricalCount is palette slot k's Soft fill with its Ink, and
// tone k from CategoricalCount on is slot k-10's Strong hue mixed into
// Surface at the ground's second strength (0.48 light, 0.16 dark) — all 20
// fills pairwise distinct. The hand-built tokens author no Categorical
// slots, so the zero-slot default supplies the hues.
func TestAvatarTonesFromPalette(t *testing.T) {
	for _, tc := range []struct {
		name       string
		tok        theme.Tokens
		secondWash float64
	}{
		{"light", avatarContrastLightTokens(), 0.48},
		{"dark", avatarContrastDarkTokens(), 0.16},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			if avatarToneCount != 20 {
				t.Fatalf("avatarToneCount = %d, want 20 (ten palette hues x two strengths)", avatarToneCount)
			}
			tones := avatarTones(tc.tok)
			for k := 0; k < theme.CategoricalCount; k++ {
				ct := tc.tok.CategoricalTone(k)
				if tones[k].fill != ct.Soft || tones[k].ink != ct.Ink {
					t.Errorf("tone %d = %#v, want slot %d's Soft %#v with Ink %#v", k, tones[k], k, ct.Soft, ct.Ink)
				}
				second := tones[theme.CategoricalCount+k]
				if want := render.MixRGB(tc.tok.Surface, ct.Strong, tc.secondWash); second.fill != want {
					t.Errorf("tone %d fill = %#v, want slot %d's Strong at the second strength %#v",
						theme.CategoricalCount+k, second.fill, k, want)
				}
			}
			for i := 0; i < len(tones); i++ {
				for j := i + 1; j < len(tones); j++ {
					if tones[i].fill == tones[j].fill {
						t.Errorf("tones[%d] == tones[%d] (%#v): all 20 fills must be pairwise distinct", i, j, tones[i].fill)
					}
				}
			}
		})
	}
}

// avatarContrastLightTokens / avatarContrastDarkTokens mirror the built-in
// light and dark themes' Surface, Primary, OnPrimary and OnSurface (the
// only tokens avatarTones and avatarFg read; the Categorical slots are left
// zero, so they take DefaultCategorical as the built themes author it).
// They are hand-built rather
// than themes.Light()/themes.Dark() because this internal test cannot
// import the themes package: themes blank-imports inputs for catalog
// registration, so that import would be a cycle (the external
// avatar_test.go covers the same properties through themes.Light/Dark
// directly). Values match themes/light.go and themes/dark.go, which the
// token normalizer leaves untouched when explicitly set.
func avatarContrastLightTokens() theme.Tokens {
	return theme.Tokens{
		Surface:   color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff},
		Primary:   color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		OnPrimary: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		OnSurface: color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
	}
}

func avatarContrastDarkTokens() theme.Tokens {
	return theme.Tokens{
		Surface:   color.RGBA{R: 0x24, G: 0x22, B: 0x28, A: 0xff},
		Primary:   color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		OnPrimary: color.RGBA{R: 0x38, G: 0x1e, B: 0x72, A: 0xff},
		OnSurface: color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
	}
}

// TestAvatarInitialsContrastAllTones pins the legible-initials rule through
// the real derivation: every one of the 20 tones' ink reaches 4.5:1 on its
// fill in both built-in token sets, as does the Primary fallback fill's
// foreground.
func TestAvatarInitialsContrastAllTones(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", avatarContrastLightTokens()},
		{"dark", avatarContrastDarkTokens()},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.tok
			for i, tone := range avatarTones(tok) {
				if r := contrastRatio(tone.ink, tone.fill); r < 4.5 {
					t.Errorf("tone %d fill %#v: ink %#v contrast = %.2f, want >= 4.5",
						i, tone.fill, tone.ink, r)
				}
			}
			fg := avatarFg(tok, "", false, tok.Primary)
			if r := contrastRatio(fg, tok.Primary); r < 4.5 {
				t.Errorf("Primary fallback fill %#v: foreground %#v contrast = %.2f, want >= 4.5",
					tok.Primary, fg, r)
			}
		})
	}
}

// TestAvatarTonesSimilarStrength pins the similar-strength rule: every one
// of the 20 tones' contrast against Surface stays within [1.15, 2.5] in each
// built-in token set — none invisible, none loud.
func TestAvatarTonesSimilarStrength(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"light", avatarContrastLightTokens()},
		{"dark", avatarContrastDarkTokens()},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.tok
			for i, tone := range avatarTones(tok) {
				r := contrastRatio(tone.fill, tok.Surface)
				if r < 1.15 || r > 2.5 {
					t.Errorf("tone %d %#v: contrast against Surface = %.2f, want within [1.15, 2.5]",
						i, tone.fill, r)
				}
			}
		})
	}
}

// TestAvatarHashStable pins the deterministic label mapping: a fixed label
// list hashes to pinned indices in [0,20) (FNV-1a mod avatarToneCount;
// re-pinned from mod 18 by Plan 677), and avatarFill resolves the same label
// to the same colour on repeat calls.
func TestAvatarHashStable(t *testing.T) {
	tok := avatarContrastLightTokens()
	want := map[string]int{
		"RS":           2,
		"Ada Lovelace": 6,
		"user-7":       2,
		"":             1,
		"✉":            16,
	}
	for label, w := range want {
		if got := hashLabel(label); got != w {
			t.Errorf("hashLabel(%q) = %d, want pinned %d", label, got, w)
		} else if got < 0 || got >= avatarToneCount {
			t.Errorf("hashLabel(%q) = %d, want range [0,%d)", label, got, avatarToneCount)
		}
		if got := hashLabel(label); got < 0 || got >= 20 {
			t.Errorf("hashLabel(%q) = %d, want range [0,20)", label, got)
		}
		first, second := avatarFill(tok, label, false), avatarFill(tok, label, false)
		if first != second {
			t.Errorf("avatarFill(%q) unstable: first %#v, second %#v", label, first, second)
		}
	}
}
