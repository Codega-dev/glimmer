package render

import (
	"image/color"
)

// TextContrastMin is the minimum WCAG contrast ratio for text and its fill.
const TextContrastMin = 4.5

// MarkContrastMin is the minimum WCAG contrast ratio for non-text marks.
const MarkContrastMin = 3.0

// SoftToneWeight is the default share of a status accent mixed over the page
// for a soft (*Container) fill.
const SoftToneWeight = 0.22

// SoftToneMinContrast is the minimum ratio a soft (*Container) fill must hold
// against the page it sits on.
const SoftToneMinContrast = 1.20

// ContrastRatio reports the WCAG 2.x contrast ratio of two opaque colours,
// from their relative luminances. Equal colours give 1; black on white gives 21.
func ContrastRatio(a, b color.RGBA) float64 {
	la := RelLuminance(a)
	lb := RelLuminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// BestInk returns whichever of the light and dark inks has the higher contrast
// ratio on fill. A tie takes the dark ink.
func BestInk(fill, light, dark color.RGBA) color.RGBA {
	if ContrastRatio(fill, dark) >= ContrastRatio(fill, light) {
		return dark
	}
	return light
}

// EnsureContrast moves fill's HSL lightness away from ink — darker under a
// light ink, lighter under a dark ink — in steps of 0.005 until the pair
// reaches min, or lightness reaches 0 or 1. Hue and saturation are kept.
func EnsureContrast(fill, ink color.RGBA, min float64) color.RGBA {
	if ContrastRatio(fill, ink) >= min {
		return fill
	}
	darken := Luma(ink) >= 0.5
	h, s, l := RGBToHSL(fill)
	const step = 0.005
	for {
		if darken {
			l -= step
		} else {
			l += step
		}
		if l <= 0 {
			return HSLToRGB(h, s, 0, fill.A)
		}
		if l >= 1 {
			return HSLToRGB(h, s, 1, fill.A)
		}
		moved := HSLToRGB(h, s, l, fill.A)
		if ContrastRatio(moved, ink) >= min {
			return moved
		}
	}
}

// TowardContrast mixes c toward target in 1% steps until c reaches min against
// every colour in against. It returns target if no step passes.
func TowardContrast(c, target color.RGBA, min float64, against ...color.RGBA) color.RGBA {
	for t := 0.0; t <= 1.0+1e-9; t += 0.01 {
		candidate := MixRGB(c, target, t)
		ok := true
		for _, a := range against {
			if ContrastRatio(candidate, a) < min {
				ok = false
				break
			}
		}
		if ok {
			return candidate
		}
	}
	return target
}

// SoftOver mixes accent over page at weight, raising the weight in 1% steps
// (capped at 0.5) until the result's ratio to page reaches minPageContrast. It
// returns the first passing weight's mix, or the 0.5-capped mix if none passes.
func SoftOver(page, accent color.RGBA, weight, minPageContrast float64) color.RGBA {
	for w := weight; w <= 0.5+1e-9; w += 0.01 {
		mixed := MixRGB(page, accent, w)
		if ContrastRatio(mixed, page) >= minPageContrast {
			return mixed
		}
	}
	return MixRGB(page, accent, 0.5)
}
