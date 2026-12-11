package theme

import (
	"fmt"
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// Data-visualisation colour. Series colour is a categorical *encoding*, not a
// Material 3 accent role: two series must be told apart at a glance, which is a
// different job from "this button is the primary action". The palette is
// theme-owned — Tokens.Categorical, ten hues a theme authors and the theme
// editor shows — and the same palette colours chart series, label tags and
// avatars, so a hue means one thing on the page. Its defaults
// (DefaultCategorical) are fixed, perceptually spaced hues rather than
// rotations of Primary: a rotation keeps the theme's feel but produces
// neighbouring hues that colour-vision-deficient readers cannot separate, so
// the default order is checked for neighbour separation under simulated
// protanopia and deuteranopia. A chart mark paints a slot's Strong tone
// (CategoricalTone), derived against the theme's own Surface, which is why
// the series colours follow a theme swap without per-chart configuration.
//
// Literal colours are permitted in this file for the same reason they are in
// the palette fallback: the theme package is a *definer* of raw values. Widget
// code never writes a literal — it calls SeriesColor or CategoricalTone, or
// reads the registered "Chart Series" palette.

// ChartSeriesPaletteName is the registry key of the categorical series
// palette, registered alongside the token-derived Theme palette so a colour
// picker offers series colours as a labelled section.
const ChartSeriesPaletteName = "Chart Series"

// DefaultCategorical returns the default categorical palette for a light or
// dark ground, in slot order: indigo, teal, orange, pink, purple, brown,
// lime, red, cyan, green. Each value is the authored STRONG hue; the light
// set is a saturated mid tone, the dark set the same hue lifted so it reads
// on a near-black page (the indigo stays the indigo). CategoricalTone moves a
// hue that misses its contrast target, so these are starting points, not
// guarantees. The first five slots are the owner's order; slots 6-10 are
// reordered from it (brown, lime, red, cyan, green) so neighbouring slots
// stay apart under simulated protanopia and deuteranopia.
//
// Compile-time data: the values are baked into the binary, and a theme
// overrides them by authoring Tokens.Categorical.
func DefaultCategorical(dark bool) [CategoricalCount]color.RGBA {
	if dark {
		return [CategoricalCount]color.RGBA{
			{R: 0x92, G: 0x9E, B: 0xF2, A: 0xFF}, // indigo
			{R: 0x4F, G: 0xC3, B: 0xB3, A: 0xFF}, // teal
			{R: 0xFF, G: 0xA9, B: 0x4D, A: 0xFF}, // orange
			{R: 0xF0, G: 0x7A, B: 0xB5, A: 0xFF}, // pink
			{R: 0xC2, G: 0x8F, B: 0xE8, A: 0xFF}, // purple
			{R: 0xBE, G: 0x9A, B: 0x82, A: 0xFF}, // brown
			{R: 0xB5, G: 0xD0, B: 0x5A, A: 0xFF}, // lime
			{R: 0xFF, G: 0x87, B: 0x85, A: 0xFF}, // red
			{R: 0x4C, G: 0xC9, B: 0xEC, A: 0xFF}, // cyan
			{R: 0x7B, G: 0xC9, B: 0x6F, A: 0xFF}, // green
		}
	}
	return [CategoricalCount]color.RGBA{
		{R: 0x5E, G: 0x6A, B: 0xD2, A: 0xFF}, // indigo
		{R: 0x1F, G: 0x9E, B: 0x8F, A: 0xFF}, // teal
		{R: 0xF5, G: 0x85, B: 0x18, A: 0xFF}, // orange
		{R: 0xD6, G: 0x45, B: 0x8F, A: 0xFF}, // pink
		{R: 0x9B, G: 0x5D, B: 0xC4, A: 0xFF}, // purple
		{R: 0x9D, G: 0x75, B: 0x5D, A: 0xFF}, // brown
		{R: 0x8A, G: 0xA5, B: 0x2B, A: 0xFF}, // lime
		{R: 0xE4, G: 0x57, B: 0x56, A: 0xFF}, // red
		{R: 0x1A, G: 0xA3, B: 0xCC, A: 0xFF}, // cyan
		{R: 0x54, G: 0xA2, B: 0x4B, A: 0xFF}, // green
	}
}

// CategoricalToward returns the extreme a categorical tone mixes toward to
// gain contrast against t's page: black on a light ground, white on a dark
// one (IsDarkGround). Mixing toward either keeps the tone's hue, which is
// why CategoricalTone and the avatar's second strength move along it rather
// than along HSL lightness.
func CategoricalToward(t Tokens) color.RGBA {
	if IsDarkGround(t) {
		return color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	}
	return color.RGBA{A: 0xFF}
}

// CategoricalNames names the categorical palette's slots, in slot order.
// They name the hue, not a meaning — a categorical palette has no semantics
// to give away — and label the slots in a colour picker. Compile-time data.
var CategoricalNames = [CategoricalCount]string{
	"Indigo", "Teal", "Orange", "Pink", "Purple",
	"Brown", "Lime", "Red", "Cyan", "Green",
}

// The series palette is registered from palette.go's init rather than here,
// so the built-in Theme palette is always seeded first and stays the leading
// section of any picker. Go orders init functions by file name within a
// package, which would otherwise put this file's registration ahead of it.

// SeriesColor returns the categorical colour for series idx: the Strong tone
// of palette slot idx in the active theme, wrapping after CategoricalCount
// (a negative idx is made positive). It reads the tones the theme builder
// cached, so a chart follows a theme swap without any per-chart
// configuration.
func SeriesColor(idx int) color.RGBA {
	return Active().CategoricalTone(idx).Strong
}

// SeriesRampFor returns the full categorical ramp for the given tokens: the
// ten Strong tones of CategoricalTones(t), in slot order. It lets callers
// that already hold a Tokens value (rather than the active theme) read the
// ramp for those tokens.
func SeriesRampFor(t Tokens) []color.RGBA {
	return strongTones(CategoricalTones(t))
}

// SeriesRamp returns the full categorical ramp for the active theme: its ten
// cached Strong tones, so chart colours follow a theme swap without any
// per-chart configuration.
func SeriesRamp() []color.RGBA {
	th := Active()
	var tones [CategoricalCount]CategoricalTone
	for i := range tones {
		tones[i] = th.CategoricalTone(i)
	}
	return strongTones(tones)
}

// strongTones lists the Strong tone of each palette slot, in slot order.
func strongTones(tones [CategoricalCount]CategoricalTone) []color.RGBA {
	ramp := make([]color.RGBA, len(tones))
	for i, tone := range tones {
		ramp[i] = tone.Strong
	}
	return ramp
}

// ChartSeriesPalette builds the registered palette view of the series ramp:
// one swatch per slot, named for its position and hue ("Series 1 · Indigo").
// Re-resolved on every read, so it flips with the theme like every other
// palette builder.
func ChartSeriesPalette() Palette {
	ramp := SeriesRamp()
	sw := make([]Swatch, len(ramp))
	for i, c := range ramp {
		name := fmt.Sprintf("Series %d · %s", i+1, CategoricalNames[i])
		sw[i] = Swatch{Name: name, Color: c, Group: "Series"}
	}
	return Palette{Name: ChartSeriesPaletteName, Swatches: sw}
}

// IsDarkGround reports whether the token set paints on a dark surface, using
// the relative luminance of Surface. Widgets that must adapt a fixed asset
// (a colour ramp, a raster) to the theme ask this rather than checking a
// theme name, which a custom theme need not follow.
func IsDarkGround(tok Tokens) bool {
	return render.RelLuminance(tok.Surface) < 0.5
}
