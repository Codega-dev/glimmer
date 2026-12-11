package themes

import (
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The two inks the automatic ink rule chooses between: near-white for dark
// fills, near-black for light ones. Raw white/near-black are intentional —
// themes is a definer of values.
var (
	lightInk = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	darkInk  = color.RGBA{R: 0x1a, G: 0x1a, B: 0x1a, A: 0xff}
)

// Build is the public entry point for assembling a theme from a custom
// Tokens recipe. Any unset token fields are derived from the tokens that ARE
// set (aliases, surface-lift steps) so partial token sets still produce
// visually correct output.
func Build(t theme.Tokens) *theme.Theme { return buildTheme(t) }

// normalizeTokens fills in any zero-value token fields using the tokens that
// were explicitly set. This allows callers to pass a minimal set of tokens
// (e.g. only Primary, Surface, Outline) and still get a fully functional
// theme — the remaining fields are derived via Material 3 rules.
func normalizeTokens(t theme.Tokens) theme.Tokens {
	t = normalizeGeometryTokens(t)
	t = normalizeTypeTokens(t)
	t = normalizeColorTokens(t)
	return t
}

// scaleTokenGeometry multiplies every spatial token (spacing, calendar/clock/picker,
// and tooltip dimensions) by f, rounding to whole
// pixels. It deliberately skips colors, opacities, time-based tokens (motion
// durations, undo/tooltip delays in frames), and TextStyle (font sizes scale
// via render's base em, not here). f == 1 is an exact identity, so the default
// UI scale leaves a theme byte-for-byte unchanged.
func scaleTokenGeometry(t theme.Tokens, f float64) theme.Tokens {
	if f == 1 || f <= 0 {
		return t
	}
	sc := func(v int) int { return int(math.Round(float64(v) * f)) }

	t.SpacingBase = sc(t.SpacingBase)

	t.CalendarCellSize = sc(t.CalendarCellSize)
	t.CalendarCellGap = sc(t.CalendarCellGap)
	t.CalendarHeaderHeight = sc(t.CalendarHeaderHeight)
	t.CalendarMonthGap = sc(t.CalendarMonthGap)
	t.ClockFaceSize = sc(t.ClockFaceSize)
	t.ClockHandWidth = sc(t.ClockHandWidth)
	t.ClockHubRadius = sc(t.ClockHubRadius)
	t.DigitalClockRowHeight = sc(t.DigitalClockRowHeight)
	t.DigitalClockMinWidth = sc(t.DigitalClockMinWidth)
	t.DigitalClockSectionWidth = sc(t.DigitalClockSectionWidth)
	t.PickerToolbarHeight = sc(t.PickerToolbarHeight)
	t.PickerActionsHeight = sc(t.PickerActionsHeight)
	t.PickerSurfaceMaxHeight = sc(t.PickerSurfaceMaxHeight)

	t.TooltipMaxWidth = sc(t.TooltipMaxWidth)
	t.TooltipRichMaxWidth = sc(t.TooltipRichMaxWidth)
	t.TooltipArrowSize = sc(t.TooltipArrowSize)
	t.TooltipAnchorGap = sc(t.TooltipAnchorGap)

	return t
}

func buildTheme(t theme.Tokens) *theme.Theme {
	t = normalizeTokens(t)
	// Scale geometry to the active UI scale AFTER normalization (so derived
	// values are scaled too) and BEFORE the Style tables are built — every
	// table reads token geometry, so this one pass cascades to all of them.
	// Font geometry is scaled separately by render's baseEmPx, so TextStyle
	// is left untouched here to avoid double-scaling.
	t = scaleTokenGeometry(t, render.UIScale())

	// The field-chrome shapes text inputs, combos and the editor share now
	// live in theme (OutlinedField / FilledField / BareField), derived at draw
	// time from these same tokens.
	const pill = 100 // BorderRadius value that always produces a pill

	// ── Build ───────────────────────────────────────────────────────────────
	th := &theme.Theme{
		Tokens: t,
		Icons:  material.Set,

		// Scrollbars: no gutter stripe, a Primary thumb. The tint marks the
		// bar by itself, so the track stays clear (Theme.ScrollbarColors).
		ScrollArea: theme.ScrollAreaStyles{
			Track: &render.Style{BackgroundColor: rgba(color.RGBA{})},
			Thumb: &render.Style{BackgroundColor: rgba(render.WithOpacity(t.Primary, render.ScrollbarThumbRestOpacity))},
		},

		Editor: buildEditorStyles(t),

		Calendar: buildCalendarStyles(t),

		Clock: buildClockStyles(t),
	}

	// ── Derived interaction-state colours ───────────────────────────────────
	// One rule (render.HoverColor / PressedColor / DisabledFill / DisabledContent)
	// derives every role's states from its fill, stored here so widgets pull
	// rather than recompute. Editing the seed re-runs this on the next build.
	states := func(base, on color.RGBA) theme.RoleStates {
		return theme.RoleStates{
			Hover:    render.HoverColor(base),
			Selected: render.ApplyStateLayer(base, on, render.StateSelectedOpacity),
		}
	}
	th.PrimaryStates = states(t.Primary, t.OnPrimary)

	// ── Categorical palette tones ───────────────────────────────────────────
	// The ten Strong / Soft / Ink tones derived from Tokens.Categorical
	// against Surface, cached once so charts and avatars read a slot.
	th.CacheCategoricalTones()

	populateDefaultWidgetSet(th, catalog.All())

	return th
}

// ── Low-level color helpers ─────────────────────────────────────────────────

func rgba(c color.RGBA) *color.RGBA { return &c }

func shade(c color.RGBA, amount float64) color.RGBA {
	return render.MixRGB(c, color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: c.A}, amount)
}

// inkFor returns the automatic ink for a fill: whichever of the light and
// dark inks has the higher contrast ratio on the fill.
func inkFor(fill color.RGBA) color.RGBA {
	return render.BestInk(fill, lightInk, darkInk)
}

// pair resolves one fill/on-colour pair by a single rule: an authored ink wins,
// a zero ink derives from inkFor, then the fill's lightness moves (hue and
// saturation kept) until the pair reaches TextContrastMin. The authored ink
// wins; the fill moves.
func pair(fill, on color.RGBA) (color.RGBA, color.RGBA) {
	if on == (color.RGBA{}) {
		on = inkFor(fill)
	}
	fill = render.EnsureContrast(fill, on, render.TextContrastMin)
	return fill, on
}

// ── Accent-family derivation (mode-aware palette generator) ─────────────────

// IsDarkTokens reports whether t describes a dark theme — the luma of Surface
// below 0.5.
func IsDarkTokens(t theme.Tokens) bool {
	return render.Luma(t.SurfaceDim) < 0.5
}

// DeriveAccentFamily computes the On / Container / On-Container tones of an
// accent family (Primary, Error) from its base hue. dark selects the container
// direction: a dark theme drops the container to a low tone and raises its
// on-color; a light theme does the reverse. on is the automatic ink: whichever
// of the light and dark inks reads better on the base.
//
// Container and on-container are tone-shifts (render.WithLightness) rather than
// RGB lerps toward white/black: they keep the base's hue and saturation, so the
// container reads as a tinted Primary instead of the gray a white-lerp produces.
//
// buildTheme uses its `on` result to derive OnPrimary from Primary; the
// container/on-container results feed status-container derivation and the Theme
// page's read-only derived-tone preview. (Primary itself no longer has a
// container fill — see the Surface state ladder.)
// Raw white/black are intentional: the themes package defines values and is
// exempt from the no-raw-color rule.
func DeriveAccentFamily(base color.RGBA, dark bool) (on, container, onContainer color.RGBA) {
	on = inkFor(base)
	// The container fill keeps the seed's hue but clamps chroma (ToneShift) so a
	// fully-saturated seed doesn't yield an electric fill at a low tone, while a
	// near-gray seed still reads as tinted. On-container is the same hue at the
	// opposite tone extreme (full saturation) so content stays legible.
	if dark {
		container = render.ToneShift(base, 0.30, 0.5)
		onContainer = render.WithLightness(base, 0.90)
	} else {
		container = render.ToneShift(base, 0.90, 0.5)
		onContainer = render.WithLightness(base, 0.18)
	}
	return on, container, onContainer
}

// DeriveInversePrimary computes the Primary tone that stays legible on the
// opposite-brightness InverseSurface (the snackbar action-text colour): a light
// primary on a light theme's dark chip, a darker primary on a dark theme's light
// one. It is a tone-shift of Primary (chroma-clamped, like the container) so it
// tracks the seed — buildTheme uses it, and the Theme page reuses it to preview
// the Inverse Primary stop on the Primary ramp.
func DeriveInversePrimary(primary color.RGBA, dark bool) color.RGBA {
	if dark {
		return render.ToneShift(primary, 0.45, 0.5)
	}
	return render.ToneShift(primary, 0.80, 0.5)
}

// SurfaceLadder derives the four non-Surface elevation tones from the Surface
// base, which sits in the MIDDLE of the ladder: SurfaceDim and Low are
// recessed (below Surface), High and Highest are elevated (above it). Dim
// is always the darkest tone and Highest the lightest, in both light and dark
// themes. The Theme page's Surface ramp uses this to recompute the ladder when
// the editable Surface seed changes.
//
// The step is an EVEN, ABSOLUTE luminance offset (±8 / ±16 per channel), not a
// percentage tint/shade toward white/black. Percentage-tint collapses in a light
// theme: tinting an already-near-white Surface 10% toward white barely moves it,
// so High and Highest read identical to Surface. Fixed offsets keep all five
// tones a visible, uniform tone-step apart. (A near-white Surface seed still has
// only so much headroom above it; the offsets clamp, but the spacing stays far
// better than the old formula, and a mid-light seed — the shipped default — gets
// a perfectly even ramp.)
func SurfaceLadder(surface color.RGBA) (dim, low, high, highest color.RGBA) {
	return offsetTone(surface, -16), offsetTone(surface, -8), offsetTone(surface, 8), offsetTone(surface, 16)
}

// offsetTone shifts every colour channel by delta (clamped to 0..255), keeping
// the hue while moving the tone lighter (delta > 0) or darker (delta < 0).
func offsetTone(c color.RGBA, delta int) color.RGBA {
	clamp := func(v int) uint8 {
		switch {
		case v < 0:
			return 0
		case v > 255:
			return 255
		default:
			return uint8(v)
		}
	}
	return color.RGBA{R: clamp(int(c.R) + delta), G: clamp(int(c.G) + delta), B: clamp(int(c.B) + delta), A: c.A}
}
