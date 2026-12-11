package render

import (
	"image/color"
	"math"
)

// HSL colour-space helpers live in render (the lowest drawing layer) so theme
// derivation and the charts palette share one implementation. They support
// tone-shift derivations — moving a colour's lightness while keeping its hue
// and saturation — which an RGB lerp toward white/black can't do without
// graying the colour out.

// RGBToHSL converts an RGBA to hue (0-360), saturation and lightness (0-1).
func RGBToHSL(c color.RGBA) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	l = (max + min) / 2
	d := max - min
	if d == 0 {
		return 0, 0, l
	}
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	switch max {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, s, l
}

// HSLToRGB converts hue (0-360), saturation and lightness (0-1) to an RGBA with
// the given alpha.
func HSLToRGB(h, s, l float64, a uint8) color.RGBA {
	if s == 0 {
		v := uint8(math.Round(l * 255))
		return color.RGBA{R: v, G: v, B: v, A: a}
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	hk := h / 360
	hue := func(t float64) float64 {
		if t < 0 {
			t += 1
		}
		if t > 1 {
			t -= 1
		}
		switch {
		case t < 1.0/6:
			return p + (q-p)*6*t
		case t < 1.0/2:
			return q
		case t < 2.0/3:
			return p + (q-p)*(2.0/3-t)*6
		default:
			return p
		}
	}
	to8 := func(f float64) uint8 { return uint8(math.Round(f * 255)) }
	return color.RGBA{R: to8(hue(hk + 1.0/3)), G: to8(hue(hk)), B: to8(hue(hk - 1.0/3)), A: a}
}

// WithLightness remaps c to the target HSL lightness l (0..1), keeping its hue
// and saturation. This is the tone-shift used to derive a tonal container fill
// (a pale-but-still-coloured Primary, not a grayed one) from an accent seed.
func WithLightness(c color.RGBA, l float64) color.RGBA {
	h, s, _ := RGBToHSL(c)
	return HSLToRGB(h, s, l, c.A)
}

// ToneShift is WithLightness with a saturation ceiling: it remaps c to lightness
// l but caps saturation at maxSat. A fully-saturated seed (some dark-theme
// primaries hit S=1.0) would otherwise yield an electric colour at an extreme
// tone; clamping keeps a derived container/accent muted. maxSat >= 1 leaves
// saturation untouched (equivalent to WithLightness).
func ToneShift(c color.RGBA, l, maxSat float64) color.RGBA {
	h, s, _ := RGBToHSL(c)
	if s > maxSat {
		s = maxSat
	}
	return HSLToRGB(h, s, l, c.A)
}
