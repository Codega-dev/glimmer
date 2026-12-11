package themes

import (
	"image/color"

	"github.com/ricochet2200/glimmer/theme"
)

// Dark returns the Material 3 dark-mode reference theme built from the
// purple (#6750A4) seed colour.
func Dark() *theme.Theme {
	return buildTheme(DarkTokens())
}

// DarkTokens returns the logical (UI-scale-1) token recipe for the Dark
// theme, the counterpart of LightTokens.
func DarkTokens() theme.Tokens {
	t := theme.Tokens{
		// ── Primary ──────────────────────────────────────────────────────────
		// OnPrimary is derived from Primary by a tone-shift in buildTheme
		// (single-seed); only the seed is authored here.
		Primary:   color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		OnPrimary: color.RGBA{R: 0x38, G: 0x1e, B: 0x72, A: 0xff},

		// ── Error ─────────────────────────────────────────────────────────────
		Error:   color.RGBA{R: 0xf2, G: 0xb8, B: 0xb5, A: 0xff},
		OnError: color.RGBA{R: 0x60, G: 0x14, B: 0x10, A: 0xff},

		// ── Surface ──────────────────────────────────────────────────────────
		SurfaceDim: color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff},
		OnSurface:  color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},

		// ── Surface variants ─────────────────────────────────────────────────
		SurfaceVariant:   color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},
		// Evenly-spaced tonal ramp: equal +8-per-step per-channel increments from the
		// SurfaceDim ground up to the SurfaceHighest top, so every elevation is a
		// distinct gray. Matches SurfaceLadder's ±8/±16 so the authored ladder and a
		// re-seeded one agree.
		SurfaceLow:     color.RGBA{R: 0x1c, G: 0x1a, B: 0x20, A: 0xff},
		Surface:        color.RGBA{R: 0x24, G: 0x22, B: 0x28, A: 0xff},
		SurfaceHigh:    color.RGBA{R: 0x2c, G: 0x2a, B: 0x30, A: 0xff},
		SurfaceHighest: color.RGBA{R: 0x34, G: 0x32, B: 0x38, A: 0xff},

		// ── Outline ──────────────────────────────────────────────────────────
		Outline:        color.RGBA{R: 0x93, G: 0x8f, B: 0x99, A: 0xff},
		OutlineVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},

		// ── Inverse ──────────────────────────────────────────────────────────
		// InversePrimary is derived from Primary in buildTheme (rides the Primary
		// swatch); the surface inverses are a brightness flip of Surface.
		InverseSurface:   color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		InverseOnSurface: color.RGBA{R: 0x32, G: 0x2f, B: 0x35, A: 0xff},

		// ── Utility ──────────────────────────────────────────────────────────
		Scrim:  color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},
		Shadow: color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0xff},

		// ── Semantic severity + aliases ──────────────────────────────────────
		Warning: color.RGBA{R: 0xf2, G: 0xd5, B: 0x8a, A: 0xff},
		Success: color.RGBA{R: 0x94, G: 0xd9, B: 0xa4, A: 0xff},
		Info:    color.RGBA{R: 0x9e, G: 0xca, B: 0xff, A: 0xff},
		OnInfo:  color.RGBA{R: 0x00, G: 0x33, B: 0x5b, A: 0xff},

		// ── Categorical palette ──────────────────────────────────────────────
		// The ten series / tag / avatar hues, authored as the STRONG tone;
		// theme.CategoricalTone derives the mark, soft-fill and ink tones.
		Categorical: theme.DefaultCategorical(true),

		// ── Spacing (4dp grid) ───────────────────────────────────────────────
		SpacingBase: 4,
	}
	return t
}
