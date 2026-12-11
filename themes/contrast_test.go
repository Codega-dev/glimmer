package themes_test

import (
	"image/color"
	"math"
	"math/rand"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

var (
	testWhiteInk = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	testDarkInk  = color.RGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}
)

// TestEveryRolePairMeetsTextContrast requires every ContrastPairs entry of
// both built themes to hold at least its minimum ratio.
func TestEveryRolePairMeetsTextContrast(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"Light", themes.Build(themes.LightTokens()).Tokens},
		{"Dark", themes.Build(themes.DarkTokens()).Tokens},
	} {
		for _, cp := range themes.ContrastPairs(tc.tok) {
			if got := render.ContrastRatio(cp.Fill, cp.Ink); got < cp.Min {
				t.Errorf("%s %s ratio %.3f < min %.1f (fill %v ink %v)",
					tc.name, cp.Name, got, cp.Min, cp.Fill, cp.Ink)
			}
		}
	}
}

// fixableSameInk reports whether pinning the ink to the fill still admits a
// passing fill: the rule keeps an authored ink and moves only the fill, so a
// fill whose same-as-fill ink admits no passing lightness is outside any
// fill-only rule's reach (not even black or white passes there) and the seeded
// bad-ink arm redraws it.
func fixableSameInk(f color.RGBA) bool {
	return render.ContrastRatio(render.EnsureContrast(f, f, render.TextContrastMin), f) >= render.TextContrastMin
}

// TestSeededThemesMeetTextContrast builds 300 deterministic pseudo-random
// themes per base (LightTokens, DarkTokens): five role fills each, once with
// On-colours left zero (the ink derives) and once with deliberately bad
// authored On-colours (equal to the fill, redrawn while unfixable). Every
// built pair of every build is >= 4.5, and the bad authored inks are kept.
func TestSeededThemesMeetTextContrast(t *testing.T) {
	rng := rand.New(rand.NewSource(674))
	setRole := func(tok *theme.Tokens, i int, c color.RGBA) {
		switch i {
		case 0:
			tok.Primary = c
		case 1:
			tok.Error = c
		case 2:
			tok.Warning = c
		case 3:
			tok.Success = c
		case 4:
			tok.Info = c
		}
	}
	getPair := func(tok theme.Tokens, i int) (fill, ink color.RGBA) {
		switch i {
		case 0:
			return tok.Primary, tok.OnPrimary
		case 1:
			return tok.Error, tok.OnError
		case 2:
			return tok.Warning, tok.OnWarning
		case 3:
			return tok.Success, tok.OnSuccess
		default:
			return tok.Info, tok.OnInfo
		}
	}
	draw := func() color.RGBA {
		return color.RGBA{R: uint8(rng.Intn(256)), G: uint8(rng.Intn(256)), B: uint8(rng.Intn(256)), A: 0xff}
	}
	for seed := 0; seed < 300; seed++ {
		raw := make([]color.RGBA, 5)
		for i := range raw {
			raw[i] = draw()
		}
		fixable := make([]color.RGBA, 5)
		for i, f := range raw {
			for !fixableSameInk(f) {
				f = draw()
			}
			fixable[i] = f
		}
		for _, base := range []theme.Tokens{themes.LightTokens(), themes.DarkTokens()} {
			// Zero-ink arm: the full cube, the ink derives.
			tok := base
			for i, f := range raw {
				setRole(&tok, i, f)
			}
			built := themes.Build(tok).Tokens
			for _, cp := range themes.ContrastPairs(built) {
				if got := render.ContrastRatio(cp.Fill, cp.Ink); got < cp.Min {
					t.Errorf("seed %d zero-ink %s ratio %.3f < min %.1f", seed, cp.Name, got, cp.Min)
				}
			}
			// Bad-ink arm: the ink is pinned to the fill and must be kept while
			// the fill moves to a passing tone.
			tok = base
			for i, f := range fixable {
				setRole(&tok, i, f)
			}
			tok.OnPrimary, tok.OnError, tok.OnWarning, tok.OnSuccess, tok.OnInfo =
				fixable[0], fixable[1], fixable[2], fixable[3], fixable[4]
			built = themes.Build(tok).Tokens
			for i := 0; i < 5; i++ {
				_, ink := getPair(built, i)
				if ink != fixable[i] {
					t.Errorf("seed %d bad-ink role %d: authored ink %v not kept (%v)", seed, i, fixable[i], ink)
				}
			}
			for _, cp := range themes.ContrastPairs(built) {
				if got := render.ContrastRatio(cp.Fill, cp.Ink); got < cp.Min {
					t.Errorf("seed %d bad-ink %s ratio %.3f < min %.1f", seed, cp.Name, got, cp.Min)
				}
			}
		}
	}
}

// TestAuthoredInkKept pins that authored inks win: dark OnError and light
// OnInfo stay exactly as authored, and their fills stay unchanged (they
// already pass, so the fill does not move).
func TestAuthoredInkKept(t *testing.T) {
	dt := themes.Build(themes.DarkTokens()).Tokens
	if want := (color.RGBA{R: 0x60, G: 0x14, B: 0x10, A: 0xff}); dt.OnError != want {
		t.Errorf("dark OnError = %v, want authored %v", dt.OnError, want)
	}
	if want := (color.RGBA{R: 0xf2, G: 0xb8, B: 0xb5, A: 0xff}); dt.Error != want {
		t.Errorf("dark Error = %v, want unchanged %v", dt.Error, want)
	}
	lt := themes.Build(themes.LightTokens()).Tokens
	if lt.OnInfo != testWhiteInk {
		t.Errorf("light OnInfo = %v, want authored white", lt.OnInfo)
	}
	if want := (color.RGBA{R: 0x21, G: 0x6e, B: 0xdb, A: 0xff}); lt.Info != want {
		t.Errorf("light Info = %v, want unchanged %v", lt.Info, want)
	}
}

// hueDiff is the absolute HSL hue distance in degrees.
func hueDiff(a, b color.RGBA) float64 {
	ha, _, _ := render.RGBToHSL(a)
	hb, _, _ := render.RGBToHSL(b)
	d := math.Abs(ha - hb)
	if d > 180 {
		d = 360 - d
	}
	return d
}

// TestLightSuccessNudged pins the rule's minimal fix: built light Success
// differs from authored #2e884f (the rule moved it), keeps its hue within 1
// degree, and white on it lands in [4.5, 4.7) — the smallest passing nudge,
// not a large shift.
func TestLightSuccessNudged(t *testing.T) {
	lt := themes.Build(themes.LightTokens()).Tokens
	authored := color.RGBA{R: 0x2e, G: 0x88, B: 0x4f, A: 0xff}
	if lt.Success == authored {
		t.Errorf("light Success unchanged %v: the pair rule should nudge it", lt.Success)
	}
	if d := hueDiff(lt.Success, authored); d > 1 {
		t.Errorf("light Success hue drifted %.3f deg, want within 1 deg", d)
	}
	if got := render.ContrastRatio(lt.Success, testWhiteInk); got < 4.5 || got >= 4.7 {
		t.Errorf("white on light Success = %.3f, want in [4.5, 4.7)", got)
	}
}

// TestWarningIsBrightAmberWithDarkInk pins Warning: light is the bright amber
// #f0a800 with the dark ink, and dark keeps its #f2d58a with the dark ink,
// both at >= 4.5.
func TestWarningIsBrightAmberWithDarkInk(t *testing.T) {
	lt := themes.Build(themes.LightTokens()).Tokens
	if want := (color.RGBA{R: 0xf0, G: 0xa8, B: 0x00, A: 0xff}); lt.Warning != want {
		t.Errorf("light Warning = %v, want bright amber %v", lt.Warning, want)
	}
	if lt.OnWarning != testDarkInk {
		t.Errorf("light OnWarning = %v, want dark ink %v", lt.OnWarning, testDarkInk)
	}
	if got := render.ContrastRatio(lt.Warning, lt.OnWarning); got < 4.5 {
		t.Errorf("light Warning ratio %.3f < 4.5", got)
	}
	dt := themes.Build(themes.DarkTokens()).Tokens
	if want := (color.RGBA{R: 0xf2, G: 0xd5, B: 0x8a, A: 0xff}); dt.Warning != want {
		t.Errorf("dark Warning = %v, want unchanged %v", dt.Warning, want)
	}
	if dt.OnWarning != testDarkInk {
		t.Errorf("dark OnWarning = %v, want dark ink %v", dt.OnWarning, testDarkInk)
	}
	if got := render.ContrastRatio(dt.Warning, dt.OnWarning); got < 4.5 {
		t.Errorf("dark Warning ratio %.3f < 4.5", got)
	}
}

// TestSoftContainersOverPage pins the soft derivation: each *Container equals
// SoftOver(Surface, accent, SoftToneWeight, SoftToneMinContrast) and separates
// from Surface by >= SoftToneMinContrast; light Warning's weight rose above
// 0.22; each container keeps its accent's hue recognisable — within 15 degrees
// in light, and in dark within 21 degrees, where the near-black page pulls the
// mix's hue angle while the family stays recognisable (dark Error measures
// 20.1, dark Success 16.1 under this formula).
func TestSoftContainersOverPage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tok    theme.Tokens
		hueTol float64
	}{
		{"Light", themes.Build(themes.LightTokens()).Tokens, 15},
		{"Dark", themes.Build(themes.DarkTokens()).Tokens, 21},
	} {
		pairs := []struct {
			name      string
			accent    color.RGBA
			container color.RGBA
		}{
			{"Error", tc.tok.Error, tc.tok.ErrorContainer},
			{"Warning", tc.tok.Warning, tc.tok.WarningContainer},
			{"Success", tc.tok.Success, tc.tok.SuccessContainer},
			{"Info", tc.tok.Info, tc.tok.InfoContainer},
		}
		for _, p := range pairs {
			want := render.SoftOver(tc.tok.Surface, p.accent, render.SoftToneWeight, render.SoftToneMinContrast)
			if p.container != want {
				t.Errorf("%s %s container = %v, want SoftOver = %v", tc.name, p.name, p.container, want)
			}
			if got := render.ContrastRatio(p.container, tc.tok.Surface); got < render.SoftToneMinContrast {
				t.Errorf("%s %s container separates %.3f, want >= %.2f",
					tc.name, p.name, got, render.SoftToneMinContrast)
			}
			if d := hueDiff(p.container, p.accent); d > tc.hueTol {
				t.Errorf("%s %s container hue drifted %.1f deg, want within %.0f",
					tc.name, p.name, d, tc.hueTol)
			}
		}
	}
	// Light Warning needs more than SoftToneWeight: 0.22 over the light page
	// does not reach SoftToneMinContrast, so SoftOver raised the weight.
	lt := themes.Build(themes.LightTokens()).Tokens
	if got := render.ContrastRatio(render.MixRGB(lt.Surface, lt.Warning, render.SoftToneWeight), lt.Surface); got >= render.SoftToneMinContrast {
		t.Errorf("test setup: light Warning at %.2f already separates (%.3f)", render.SoftToneWeight, got)
	}
	if lt.WarningContainer == render.MixRGB(lt.Surface, lt.Warning, render.SoftToneWeight) {
		t.Errorf("light Warning container used the base weight: SoftOver should have raised it")
	}
}

// TestOnContainerReadsEverywhere requires each On*Container to read >= 4.5 on
// its container and on all five surface tones, in both themes — so the shade
// works as bare text or a border on any surface, not just on its own fill.
func TestOnContainerReadsEverywhere(t *testing.T) {
	for _, tc := range []struct {
		name string
		tok  theme.Tokens
	}{
		{"Light", themes.Build(themes.LightTokens()).Tokens},
		{"Dark", themes.Build(themes.DarkTokens()).Tokens},
	} {
		tones := []color.RGBA{tc.tok.SurfaceDim, tc.tok.SurfaceLow, tc.tok.Surface, tc.tok.SurfaceHigh, tc.tok.SurfaceHighest}
		pairs := []struct {
			name      string
			container color.RGBA
			on        color.RGBA
		}{
			{"Error", tc.tok.ErrorContainer, tc.tok.OnErrorContainer},
			{"Warning", tc.tok.WarningContainer, tc.tok.OnWarningContainer},
			{"Success", tc.tok.SuccessContainer, tc.tok.OnSuccessContainer},
			{"Info", tc.tok.InfoContainer, tc.tok.OnInfoContainer},
		}
		for _, p := range pairs {
			for _, bg := range append([]color.RGBA{p.container}, tones...) {
				if got := render.ContrastRatio(p.on, bg); got < render.TextContrastMin {
					t.Errorf("%s On%sContainer %.3f on %v, want >= %.1f",
						tc.name, p.name, got, bg, render.TextContrastMin)
				}
			}
		}
	}
}
