package theme

import "math"

// Space resolves a multiple of the spacing base unit to pixels: Space(3) is three
// grid units (12dp at the default base of 4). It is the single spacing accessor —
// widgets never name individual rungs. 0.5 is the smallest rung (dense fields).
func (t Tokens) Space(mult float64) int {
	base := t.SpacingBase
	if base == 0 {
		base = 4 // an unconfigured Tokens uses the default grid unit (matches normalizeTokens)
	}
	return int(math.Round(mult * float64(base)))
}

// SpacingScale is the curated set of pickable spacing rungs (Figma base-4 style):
// the multiples of SpacingBase a host chooses from. Any multiple is legal via a
// raw-pixel escape, but authoring snaps to these.
var SpacingScale = []float64{0.5, 1, 2, 3, 4, 6, 8}
