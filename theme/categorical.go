package theme

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// PaletteInkContrastMin is the minimum WCAG contrast ratio a categorical
// palette's Ink holds on its Soft fill. It sits above render.TextContrastMin
// (4.5) because tag text is small and often bold-free: the extra headroom
// keeps a label chip legible after anti-aliasing thins its strokes.
const PaletteInkContrastMin = 5.0

// CategoricalTone is one categorical palette slot resolved against a theme's
// page (Surface):
//   - Strong is the mark colour — a chart line, dot or bar — at least
//     render.MarkContrastMin against the page, with the authored hue kept;
//   - Soft is the low-emphasis fill of a tag or avatar: Strong mixed over the
//     page at render.SoftToneWeight, raised until it separates from the page
//     by render.SoftToneMinContrast;
//   - Ink is the text and icon colour drawn on Soft, at least
//     PaletteInkContrastMin on it.
//
// **invariant:** every CategoricalTone a Tokens value derives meets those
// three targets whatever hue the slot holds, so a user-chosen colour cannot
// break the guarantee.
type CategoricalTone struct {
	Strong color.RGBA
	Soft   color.RGBA
	Ink    color.RGBA
}

// CategoricalTone derives the tone of palette slot slot from the tokens: the
// slot is taken modulo CategoricalCount (a negative slot is made positive
// first), and a zero slot uses DefaultCategorical for the tokens' ground.
// This is the uncached form for callers that hold only tokens; a widget with
// the built Theme reads (*Theme).CategoricalTone instead.
func (t Tokens) CategoricalTone(slot int) CategoricalTone {
	slot = categoricalSlot(slot)
	hue := t.Categorical[slot]
	if hue == (color.RGBA{}) {
		hue = DefaultCategorical(IsDarkGround(t))[slot]
	}
	return deriveCategoricalTone(hue, t.Surface, CategoricalToward(t))
}

// CategoricalTones derives all ten palette tones of t, in slot order.
func CategoricalTones(t Tokens) [CategoricalCount]CategoricalTone {
	var out [CategoricalCount]CategoricalTone
	for i := range out {
		out[i] = t.CategoricalTone(i)
	}
	return out
}

// CategoricalTone returns the theme's tone for palette slot slot (wrapped as
// Tokens.CategoricalTone wraps it), read from the tones the builder cached
// by CacheCategoricalTones. A Theme that was never cached — one assembled
// by hand rather than by themes.Build — derives the tone from its tokens.
func (t *Theme) CategoricalTone(slot int) CategoricalTone {
	if !t.categoricalCached {
		return t.Tokens.CategoricalTone(slot)
	}
	return t.categorical[categoricalSlot(slot)]
}

// CacheCategoricalTones derives the ten palette tones from t.Tokens and
// stores them on t, so (*Theme).CategoricalTone reads a slot instead of
// re-deriving it on every paint. The theme builder calls it once, after the
// tokens are final; like every derived-once slot, a later edit to the
// built Theme's Tokens is not reflected until the theme is rebuilt.
func (t *Theme) CacheCategoricalTones() {
	t.categorical = CategoricalTones(t.Tokens)
	t.categoricalCached = true
}

// categoricalSlot folds any slot number into [0, CategoricalCount): the
// slot taken modulo the palette length, a negative remainder made positive
// (so slot -1 is slot 1, as SeriesColor has always wrapped).
func categoricalSlot(slot int) int {
	slot %= CategoricalCount
	if slot < 0 {
		slot = -slot
	}
	return slot
}

// deriveCategoricalTone resolves one authored hue against the page. Strong
// and Ink mix toward toward (CategoricalToward: away from the page) only
// until they reach their targets, so a hue that already meets its target is
// kept, and mixing toward black or white keeps its hue.
func deriveCategoricalTone(hue, page, toward color.RGBA) CategoricalTone {
	strong := render.TowardContrast(hue, toward, render.MarkContrastMin, page)
	soft := render.SoftOver(page, strong, render.SoftToneWeight, render.SoftToneMinContrast)
	ink := render.TowardContrast(strong, toward, PaletteInkContrastMin, soft)
	return CategoricalTone{Strong: strong, Soft: soft, Ink: ink}
}
