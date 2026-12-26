package render

import (
	"image/color"
	"math"
)

// Material 3 state-layer opacities. Applied as a semi-transparent overlay of the
// "on-" color over the surface color, giving the standardised hover/focus/
// pressed cues without needing per-state colour swatches.
//
// These live in render (the lowest drawing layer) so widgets and theme share one
// definition — theme derives a custom variant's hover/pressed states from
// its resolved Normal style without layering another package between them.
const (
	StateHoverOpacity    = 0.08
	StateFocusOpacity    = 0.10
	StatePressedOpacity  = 0.10
	StateDraggedOpacity  = 0.16
	StateSelectedOpacity = 0.12

	// Disabled appearance: content (text, icons) at 38% of on-surface;
	// container fill at 12% of on-surface.
	DisabledContentOpacity   = 0.38
	DisabledContainerOpacity = 0.12

	// SoftContainerOpacity is the blend strength for a "soft" / tonal
	// container — a role color mixed into the surface to make a tinted fill
	// (the soft status-chip / badge look). Heavier than a hover state layer
	// so the tint reads, light enough that the saturated role color stays
	// legible as the label drawn on top.
	SoftContainerOpacity = 0.16

	// HaloOpacity is the strength of a selection/highlight halo drawn
	// around a line or shape in the primary role (≈ 0x60 of 0xff).
	HaloOpacity = 0.3765

	// DropZoneOpacity is the strength of the primary wash over a drop target
	// while something is dragged onto it (≈ 0x40 of 0xff).
	DropZoneOpacity = 0.2510

	// SelectionWashOpacity is the strength of the "select all" tint behind
	// an edit buffer; the hue is the text colour itself (≈ 0x40 of 0xff).
	SelectionWashOpacity = 0.2510

	// ScrimOpacity is the Material 3 modal backdrop strength (≈ 0x90 of 0xff).
	ScrimOpacity = 0.5647

	// SelectionFallbackOpacity is the primary-role text selection wash used
	// when the theme's Editor.Selection is unset.
	SelectionFallbackOpacity = 0.5

	// SkeletonShimmerOpacity is the strength of the moving highlight band on
	// a skeleton placeholder.
	SkeletonShimmerOpacity = 0.5

	// PendingFillOpacity is the strength of a placeholder fill standing in
	// for data still in flight (present but not yet real).
	PendingFillOpacity = 0.6

	// ActiveIndicatorOpacity is the strength of a primary-role indicator
	// drawn over a control while it is hovered or dragged.
	ActiveIndicatorOpacity = 0.6

	// SelectionWeakOpacity is the label-selection wash fallback.
	SelectionWeakOpacity = 0.3

	// EdgePreviewOpacity is the strength of the in-progress connector
	// preview when the palette gives no colour of its own (≈ 0xa0 of 0xff).
	EdgePreviewOpacity = 0.6275

	// ScrollbarThumbRestOpacity is the strength of a resting scrollbar
	// thumb: present enough to find, quiet enough not to compete with the
	// content it scrolls. A hovered or dragged thumb rises to
	// ActiveIndicatorOpacity.
	ScrollbarThumbRestOpacity = 0.38

	// FindMatchOpacity is the strength of the find-bar match highlight
	// wash used when the theme leaves Editor.FindMatch unset (≈ 0x55).
	FindMatchOpacity = 0.3333
)

// ApplyStateLayer blends a state-layer of colour on over base at the given
// opacity. The correct Material 3 formula is:
//
//	result = base*(1-opacity) + on*opacity
//
// The alpha channel of base is preserved; only RGB is blended.
func ApplyStateLayer(base, on color.RGBA, opacity float64) color.RGBA {
	return MixRGB(base, on, opacity)
}

// WithOpacity returns c at the given opacity (0..1), keeping its chroma: only
// the alpha channel scales. That is glimmer's straight-alpha convention, the
// same one theme.withAlpha follows, and canvas.Premultiply converts it for the
// rasteriser at the drawing seam — so scaling RGB here as well would fade the
// colour twice. Used for disabled containers (12 % on-surface), content (38 %
// on-surface), and every translucent state-layer / drag wash.
func WithOpacity(c color.RGBA, opacity float64) color.RGBA {
	if opacity <= 0 {
		return color.RGBA{A: 0}
	}
	if opacity >= 1 {
		return c
	}
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: uint8(float64(c.A)*opacity + 0.5)}
}

// WithAlpha returns c with its alpha channel set to a, chroma unchanged.
func WithAlpha(c color.RGBA, a uint8) color.RGBA {
	c.A = a
	return c
}

// Opaque returns c with its alpha channel forced to fully opaque.
func Opaque(c color.RGBA) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

// ── Interaction-state derivation (the single source of truth) ───────────────
//
// Hover/pressed/disabled colours are derived from a fill colour by these rules,
// so the look of a state is defined in one place rather than recomputed per
// widget. The shift is luminance-aware: a dark fill lightens toward contrast on
// hover, a light fill darkens — so a single rule stays visible on both saturated
// fills (buttons) and near-white surfaces (list rows). Pressed shifts the
// opposite way; disabled desaturates the fill and fades content.

const (
	// HoverShift / PressedShift are the blend strengths toward the contrasting
	// (hover) and same-luminance-extreme (pressed) directions.
	HoverShift   = 0.10
	PressedShift = 0.14
	// SelectedShift is the blend strength for the persistent "active / selected"
	// cue — the same contrasting direction as hover but stronger, so a chosen
	// fill reads distinctly from both its resting tone and the transient hover
	// preview (and opposite the pressed shift).
	SelectedShift = 0.20
	// DeepPressedShift is the blend strength for the deep pressed cue — the
	// same contrasting direction as hover but stronger, for fills near a
	// luminance extreme where PressedColor has no room to move.
	DeepPressedShift = 0.20
	// DisabledDesaturate is how far a disabled fill collapses toward its
	// luminance-gray (0 = unchanged, 1 = fully gray).
	DisabledDesaturate = 0.80
	// DisabledFillFade dims a desaturated disabled fill slightly so it also
	// reads as lower-emphasis, not just gray.
	DisabledFillFade = 0.92
)

// Luma is the relative luminance of c in [0,1] (Rec. 709 weights).
func Luma(c color.RGBA) float64 {
	return (0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B)) / 255
}

// RelLuminance is the sRGB relative luminance used for contrast decisions
// (e.g. WCAG contrast ratio). Unlike Luma, it first linearises each channel
// (undoes the sRGB gamma curve) before weighting, so it differs from Luma's
// plain gamma-encoded weighting — do not use them interchangeably. A fully
// transparent colour reports mid-grey so an unconfigured token set (every
// field zero) does not read as "dark".
func RelLuminance(c color.RGBA) float64 {
	if c.A == 0 {
		return 0.5
	}
	lin := func(v uint8) float64 {
		f := float64(v) / 255
		if f <= 0.04045 {
			return f / 12.92
		}
		return math.Pow((f+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// MixRGB blends a toward b by t (0..1), preserving a's alpha.
func MixRGB(a, b color.RGBA, t float64) color.RGBA {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return color.RGBA{R: b.R, G: b.G, B: b.B, A: a.A}
	}
	lerp := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{R: lerp(a.R, b.R), G: lerp(a.G, b.G), B: lerp(a.B, b.B), A: a.A}
}

// Lighten mixes c toward white by amount; Darken mixes toward black.
func Lighten(c color.RGBA, amount float64) color.RGBA {
	return MixRGB(c, color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: c.A}, amount)
}
func Darken(c color.RGBA, amount float64) color.RGBA {
	return MixRGB(c, color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: c.A}, amount)
}

// Desaturate mixes c toward its luminance-gray by amount (0 = unchanged,
// 1 = fully gray), preserving perceived brightness.
func Desaturate(c color.RGBA, amount float64) color.RGBA {
	g := uint8(Luma(c) * 255)
	return MixRGB(c, color.RGBA{R: g, G: g, B: g, A: c.A}, amount)
}

// HoverColor shifts a fill toward the contrasting direction (lighten a dark
// fill, darken a light one) so the hover cue stays visible on any fill.
func HoverColor(base color.RGBA) color.RGBA {
	if Luma(base) < 0.5 {
		return Lighten(base, HoverShift)
	}
	return Darken(base, HoverShift)
}

// PressedColor shifts a fill the opposite way from HoverColor (darken a dark
// fill, lighten a light one), so pressed reads distinctly from hover.
func PressedColor(base color.RGBA) color.RGBA {
	if Luma(base) < 0.5 {
		return Darken(base, PressedShift)
	}
	return Lighten(base, PressedShift)
}

// SelectedColor shifts a fill the same direction as HoverColor but further, so
// the persistent "active / selected" cue reads distinctly from the resting
// tone, the hover preview, and the (opposite-direction) pressed shift.
func SelectedColor(base color.RGBA) color.RGBA {
	if Luma(base) < 0.5 {
		return Lighten(base, SelectedShift)
	}
	return Darken(base, SelectedShift)
}

// DeepPressedColor shifts a fill in the same direction as HoverColor but
// further, by DeepPressedShift. It is the pressed cue for fills near a
// luminance extreme, where PressedColor has no room to move: a light fill
// near white cannot lighten enough to read, and a dark fill near black cannot
// darken enough, so pressed follows hover's direction instead and goes
// stronger.
func DeepPressedColor(base color.RGBA) color.RGBA {
	if Luma(base) >= 0.5 {
		return Darken(base, DeepPressedShift)
	}
	return Lighten(base, DeepPressedShift)
}

// DisabledFill desaturates a fill toward gray and fades it slightly, so a
// disabled control's background reads as inert.
func DisabledFill(base color.RGBA) color.RGBA {
	return WithOpacity(Desaturate(base, DisabledDesaturate), DisabledFillFade)
}

// DisabledContent fades an on-color to the Material 3 disabled-content emphasis (38%).
func DisabledContent(on color.RGBA) color.RGBA {
	return WithOpacity(on, DisabledContentOpacity)
}
