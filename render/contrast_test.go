package render

import (
	"image/color"
	"math"
	"testing"
)

func closeTo(t *testing.T, name string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %.6f, want %.6f (tol %.6f)", name, got, want, tol)
	}
}

// TestContrastRatioKnownPairs pins the WCAG 2.x ratio: black on white is 21,
// equal colours are 1, and the WCAG reference pair #767676 on white is ~4.54.
func TestContrastRatioKnownPairs(t *testing.T) {
	black := color.RGBA{A: 0xff}
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	closeTo(t, "black/white", ContrastRatio(black, white), 21, 1e-9)
	green := color.RGBA{R: 0x2e, G: 0x88, B: 0x4f, A: 0xff}
	closeTo(t, "equal colours", ContrastRatio(green, green), 1, 1e-9)
	gray := color.RGBA{R: 0x76, G: 0x76, B: 0x76, A: 0xff}
	closeTo(t, "#767676 on white", ContrastRatio(gray, white), 4.54, 0.02)
}

// TestBestInkPicksHigher checks the automatic ink: whichever of the light and
// dark inks has the higher contrast on the fill wins, and an exact tie takes
// the dark ink.
func TestBestInkPicksHigher(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	dark := color.RGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}
	amber := color.RGBA{R: 0xf0, G: 0xa8, B: 0x00, A: 0xff}
	if got := BestInk(amber, white, dark); got != dark {
		t.Errorf("BestInk(amber) = %v, want dark ink %v", got, dark)
	}
	navy := color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff}
	if got := BestInk(navy, white, dark); got != white {
		t.Errorf("BestInk(navy) = %v, want light ink %v", got, white)
	}
	// An exact tie (the same ink twice) takes the dark argument.
	green := color.RGBA{R: 0x2e, G: 0x88, B: 0x4f, A: 0xff}
	if got := BestInk(green, white, white); got != white {
		t.Errorf("BestInk tie = %v, want the dark argument", got)
	}
	if ContrastRatio(green, white) == ContrastRatio(green, dark) {
		t.Errorf("test setup: expected %v to prefer one ink", green)
	}
}

// TestEnsureContrastKeepsHue pins the nudge: a failing green under a white ink
// moves darker, keeps its hue within 1 degree and its saturation within 0.02,
// and stops at the first passing lightness step.
func TestEnsureContrastKeepsHue(t *testing.T) {
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	green := color.RGBA{R: 0x2e, G: 0x88, B: 0x4f, A: 0xff}
	if ContrastRatio(green, white) >= TextContrastMin {
		t.Fatalf("test setup: green on white %.3f already passes", ContrastRatio(green, white))
	}
	h0, s0, l0 := RGBToHSL(green)
	got := EnsureContrast(green, white, TextContrastMin)
	if ContrastRatio(got, white) < TextContrastMin {
		t.Errorf("EnsureContrast did not reach %.1f: %.3f", TextContrastMin, ContrastRatio(got, white))
	}
	h1, s1, l1 := RGBToHSL(got)
	if l1 >= l0 {
		t.Errorf("green under white ink moved lighter (l %.4f -> %.4f), want darker", l0, l1)
	}
	dh := math.Abs(h1 - h0)
	if dh > 180 {
		dh = 360 - dh
	}
	if dh > 1 {
		t.Errorf("hue drifted %.3f deg, want within 1 deg", dh)
	}
	if math.Abs(s1-s0) > 0.02 {
		t.Errorf("saturation drifted %.4f -> %.4f, want within 0.02", s0, s1)
	}
	// Minimality: one 0.005 step back toward the original lightness fails again.
	back := HSLToRGB(h1, s1, l1+0.005, got.A)
	if ContrastRatio(back, white) >= TextContrastMin {
		t.Errorf("one step back still passes (%.3f): not the first passing step", ContrastRatio(back, white))
	}
	// A passing pair is returned unchanged.
	if same := EnsureContrast(white, color.RGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}, TextContrastMin); same != white {
		t.Errorf("passing fill moved: %v", same)
	}
}

// TestTowardContrastAgainstAll checks the walk toward target: the result reads
// min against every colour in against, lies on the c-to-target segment, and is
// the first passing 1% step.
func TestTowardContrastAgainstAll(t *testing.T) {
	c := color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	target := color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff}
	page := color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff}
	against := []color.RGBA{page, color.RGBA{R: 0xde, G: 0xd8, B: 0xe0, A: 0xff}}
	got := TowardContrast(c, target, TextContrastMin, against...)
	for i, a := range against {
		if ContrastRatio(got, a) < TextContrastMin {
			t.Errorf("result %.3f vs against[%d], want >= %.1f", ContrastRatio(got, a), i, TextContrastMin)
		}
	}
	onSegment := func(v, x, y uint8) bool {
		lo, hi := x, y
		if lo > hi {
			lo, hi = hi, lo
		}
		return v >= lo && v <= hi
	}
	if !onSegment(got.R, c.R, target.R) || !onSegment(got.G, c.G, target.G) || !onSegment(got.B, c.B, target.B) {
		t.Errorf("result %v not on the %v -> %v segment", got, c, target)
	}
	// A colour that already passes against all is returned unchanged.
	if same := TowardContrast(target, c, TextContrastMin, against...); same != target {
		t.Errorf("passing colour moved: %v", same)
	}
	// Nothing can reach 22 against black (white tops out at 21): the target is
	// returned even though it fails.
	black := color.RGBA{A: 0xff}
	white := color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	mid := color.RGBA{R: 0x77, G: 0x77, B: 0x77, A: 0xff}
	if got := TowardContrast(mid, white, 22.0, black); got != white {
		t.Errorf("impossible constraints returned %v, want target %v", got, white)
	}
}

// TestSoftOverRaisesWeight checks the soft fill: an amber over a light page
// needs more than SoftToneWeight to separate, and the mix stops at the first
// weight that reaches SoftToneMinContrast.
func TestSoftOverRaisesWeight(t *testing.T) {
	page := color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff}
	amber := color.RGBA{R: 0xf0, G: 0xa8, B: 0x00, A: 0xff}
	if ContrastRatio(MixRGB(page, amber, SoftToneWeight), page) >= SoftToneMinContrast {
		t.Fatalf("test setup: amber at %.2f already separates", SoftToneWeight)
	}
	got := SoftOver(page, amber, SoftToneWeight, SoftToneMinContrast)
	if ContrastRatio(got, page) < SoftToneMinContrast {
		t.Errorf("SoftOver did not reach %.2f: %.3f", SoftToneMinContrast, ContrastRatio(got, page))
	}
	// First-weight minimality: find the first passing 1% step independently and
	// require the exact mix at that weight.
	want := color.RGBA{}
	for w := SoftToneWeight; w <= 0.5+1e-9; w += 0.01 {
		if ContrastRatio(MixRGB(page, amber, w), page) >= SoftToneMinContrast {
			want = MixRGB(page, amber, w)
			if w <= SoftToneWeight {
				t.Errorf("amber needed no raise (first passing weight %.2f)", w)
			}
			break
		}
	}
	if got != want {
		t.Errorf("SoftOver = %v, want first passing mix %v", got, want)
	}
	// A satisfying weight is kept: black separates at SoftToneWeight already.
	black := color.RGBA{A: 0xff}
	if got := SoftOver(page, black, SoftToneWeight, SoftToneMinContrast); got != MixRGB(page, black, SoftToneWeight) {
		t.Errorf("satisfying weight not kept: %v", got)
	}
	// The cap: a page-coloured accent never separates, so the 0.5 mix returns.
	if got := SoftOver(page, page, SoftToneWeight, SoftToneMinContrast); got != MixRGB(page, page, 0.5) {
		t.Errorf("capped mix = %v, want %v", got, MixRGB(page, page, 0.5))
	}
}
