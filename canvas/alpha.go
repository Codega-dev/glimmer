package canvas

import "image/color"

// Premultiply converts a colour from glimmer's straight-alpha convention into
// the premultiplied form a rasteriser composites with. Every Surface method
// that takes a colour funnels through it, on both backends.
//
// glimmer speaks STRAIGHT alpha in color.RGBA: the theme layer's withAlpha sets
// .A and leaves RGB alone, so Primary at 0x30 keeps Primary's full chroma and
// only becomes faint. Go's color.RGBA is defined as premultiplied, where every
// channel must already be scaled down by the alpha — so those two readings
// agree only for opaque colours. Handing a straight-alpha value to a compositor
// as if it were premultiplied asks it to add more light than the alpha permits,
// and the two backends fail differently: the CPU rasteriser's 16-bit sum
// truncates to uint8 (a faint grey gridline lands near-black, and stacked
// translucent fills wander off into other hues), while the GPU clamps in float
// and washes out towards white. Converting here is what makes them agree.
//
// A colour that is not a color.RGBA is read through Color.RGBA(), which is
// premultiplied by that interface's own contract — color.NRGBA, color.Gray and
// color.Alpha all convert themselves correctly — so it passes through as is.
// Scaling those a second time is the one way to get this wrong.
func Premultiply(c color.Color) color.RGBA {
	rc, ok := c.(color.RGBA)
	if !ok {
		r, g, b, a := c.RGBA()
		return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
	}
	switch rc.A {
	case 0xff:
		return rc
	case 0:
		return color.RGBA{}
	}
	a := uint32(rc.A)
	// +127 rounds to nearest; the result can never exceed a, so the output is a
	// valid premultiplied colour for any input.
	scale := func(v uint8) uint8 { return uint8((uint32(v)*a + 127) / 255) }
	return color.RGBA{R: scale(rc.R), G: scale(rc.G), B: scale(rc.B), A: rc.A}
}
