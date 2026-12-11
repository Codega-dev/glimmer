package themes

import (
	"image/color"

	"github.com/ricochet2200/glimmer/theme"
)

// Light returns the Material 3 light-mode reference theme built from the
// purple (#6750A4) seed colour. All colour values come from the Material 3 reference
// palette for that seed.
func Light() *theme.Theme {
	return buildTheme(LightTokens())
}

// LightTokens returns the logical (UI-scale-1) token recipe for the Light
// theme. Exposed so a host can keep an editable, scale-independent source of
// truth and rebuild the theme at different UI scales without losing edits.
func LightTokens() theme.Tokens {
	t := theme.Tokens{
		// ── Primary ──────────────────────────────────────────────────────────
		// OnPrimary is derived from Primary by a tone-shift in buildTheme
		// (single-seed); only the seed is authored here.
		Primary:   color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		OnPrimary: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		// ── Error ─────────────────────────────────────────────────────────────
		Error:   color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff},
		OnError: color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		// ── Surface ──────────────────────────────────────────────────────────
		// Elevation reads as light: the canvas is a soft gray "ground" and every
		// step up the container ramp moves toward white, as if lit from above.
		// This inverts the Material 3 reference light palette (which darkens as it
		// rises); dark.go already ascends toward light, so both themes now tell
		// the same "higher = lighter" story. The tonal steps are the same five
		// neutrals, only reordered, so downstream contrast is unchanged.
		SurfaceDim: color.RGBA{R: 0xde, G: 0xd8, B: 0xe0, A: 0xff}, // light-gray canvas / ground
		OnSurface:  color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},

		// ── Surface variants ─────────────────────────────────────────────────
		// SurfaceVariant is the recessed/quiet fill — the one tone *below* the
		// ground — so it stays distinct now that the ground itself is gray.
		SurfaceVariant:   color.RGBA{R: 0xd6, G: 0xd0, B: 0xd8, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		// Evenly-spaced tonal ramp: each channel steps in equal increments (+8 per
		// step) from the SurfaceDim ground up to the near-white SurfaceHighest,
		// so every elevation is a distinct tone. The ground and resting Surface sit a
		// touch grayer than pure white to leave the near-white top room to separate.
		// Matches SurfaceLadder's ±8/±16 so the authored ladder and a re-seeded one agree.
		SurfaceLow:     color.RGBA{R: 0xe6, G: 0xe0, B: 0xe8, A: 0xff},
		Surface:        color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff},
		SurfaceHigh:    color.RGBA{R: 0xf6, G: 0xf0, B: 0xf8, A: 0xff},
		SurfaceHighest: color.RGBA{R: 0xfe, G: 0xf8, B: 0xff, A: 0xff}, // near-white / most raised

		// ── Outline ──────────────────────────────────────────────────────────
		Outline:        color.RGBA{R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
		OutlineVariant: color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},

		// ── Inverse ──────────────────────────────────────────────────────────
		// InversePrimary is derived from Primary in buildTheme (rides the Primary
		// swatch); the surface inverses are a brightness flip of Surface.
		InverseSurface:   color.RGBA{R: 0x32, G: 0x2f, B: 0x35, A: 0xff},
		InverseOnSurface: color.RGBA{R: 0xf5, G: 0xef, B: 0xf7, A: 0xff},

		// ── Utility ──────────────────────────────────────────────────────────
		Scrim:  color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Shadow: color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},

		// ── Semantic severity + aliases ──────────────────────────────────────
		// Warning is a bright amber: it reads as a warning, with the dark ink by
		// the automatic ink rule. OnWarning is left unset so it derives.
		Warning: color.RGBA{R: 0xf0, G: 0xa8, B: 0x00, A: 0xff},
		Success: color.RGBA{R: 0x2e, G: 0x88, B: 0x4f, A: 0xff},
		Info:    color.RGBA{R: 0x21, G: 0x6e, B: 0xdb, A: 0xff},
		OnInfo:  color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},

		// ── Categorical palette ──────────────────────────────────────────────
		// The ten series / tag / avatar hues, authored as the STRONG tone;
		// theme.CategoricalTone derives the mark, soft-fill and ink tones.
		Categorical: theme.DefaultCategorical(false),

		// ── Spacing (4dp grid) ───────────────────────────────────────────────
		SpacingBase: 4,
	}
	return t
}
