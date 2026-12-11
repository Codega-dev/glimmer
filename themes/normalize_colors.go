package themes

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// normalizeColorTokens derives unset color roles from the authored seeds.
func normalizeColorTokens(t theme.Tokens) theme.Tokens {
	zero := color.RGBA{}
	// ── Outline family ───────────────────────────────────────────────────────
	if t.Outline == zero {
		t.Outline = render.WithOpacity(t.OnSurface, 0.5)
	}
	if t.OutlineVariant == zero {
		t.OutlineVariant = shade(t.Outline, 0.4)
	}

	// ── Surface base ─────────────────────────────────────────────────────────
	// A zero ground derives from Surface, one authored ladder spacing (-16 per
	// channel) below it, before the ladder derives from the ground. A token
	// set that lacks the ground — an old project's configs/theme.json, saved
	// under the ground's retired pre-2026-11 name, unmarshalled into
	// Tokens — would otherwise paint a transparent canvas, because the ladder
	// derives upward from the ground and nothing else derives the ground.
	if t.SurfaceDim == zero && t.Surface != zero {
		t.SurfaceDim = offsetTone(t.Surface, -16)
	}
	base := t.SurfaceDim

	// ── Surface container hierarchy ──────────────────────────────────────────
	// Even, absolute +16-per-step tone increments up from the ground
	// (SurfaceDim), so a custom theme that authors only the ground still gets
	// five plainly distinct surfaces. Matches SurfaceLadder / the hand-tuned ramps
	// in light.go / dark.go; absolute steps (not percentage tint) don't collapse
	// near white the way tinting an already-light surface toward white does.
	if t.SurfaceLow == zero {
		t.SurfaceLow = offsetTone(base, 8)
	}
	if t.Surface == zero {
		t.Surface = offsetTone(base, 16)
	}
	if t.SurfaceHigh == zero {
		t.SurfaceHigh = offsetTone(base, 24)
	}
	if t.SurfaceHighest == zero {
		t.SurfaceHighest = offsetTone(base, 32)
	}

	// ── Surface variant ──────────────────────────────────────────────────────
	if t.SurfaceVariant == zero {
		t.SurfaceVariant = t.SurfaceHigh
	}
	if t.OnSurfaceVariant == zero {
		if t.OnSurface != zero {
			t.OnSurfaceVariant = render.WithOpacity(t.OnSurface, 0.7)
		}
	}

	// ── Primary family ───────────────────────────────────────────────────────
	// Primary is the sole brand fill: filled buttons, the FAB, avatars, and thin
	// accents (selection bar, focus ring). There is no tonal "container" fill —
	// selection and other neutral chrome use a Surface state layer instead.
	// OnPrimary is resolved by the contrast final pass below.
	// InversePrimary is the Primary tone that stays legible on the opposite-
	// brightness InverseSurface (snackbar action text): a light primary on a
	// light theme's dark chip, a darker primary on a dark theme's light one.
	// Derived from Primary so it tracks the seed; it rides the Primary swatch.
	if t.InversePrimary == zero {
		t.InversePrimary = DeriveInversePrimary(t.Primary, IsDarkTokens(t))
	}

	// Link role: by Material 3 convention links ride Primary. LinkHover defaults to the
	// same hue (the underline appears on hover regardless); a theme can author
	// either independently to give links their own color.
	if t.LinkText == zero {
		t.LinkText = t.Primary
	}
	if t.LinkHover == zero {
		t.LinkHover = t.LinkText
	}

	// ── Error family ─────────────────────────────────────────────────────────
	// Error has no container role (severity uses Error/OnError directly).
	// OnError is resolved by the contrast final pass below.

	// ── Info severity ────────────────────────────────────────────────────────
	// Info is the informational status colour (alert "info", color="info").
	// Defaults to a conventional Material 3-ish blue; themes may override.
	if t.Info == zero {
		t.Info = color.RGBA{R: 0x21, G: 0x6e, B: 0xdb, A: 0xff}
	}
	// OnInfo is resolved by the contrast final pass below.

	// ── Warning / Success foregrounds ────────────────────────────────────────
	// OnWarning / OnSuccess are resolved by the contrast final pass below: the
	// automatic ink (whichever of the light and dark inks reads better) when
	// zero, an authored ink kept as-is, and the fill nudged until the pair
	// reaches TextContrastMin. These roles must not borrow OnPrimary, which
	// would couple them to the Primary family and render light-on-light on
	// amber/green in dark themes.

	// ── Inverse colors (used for tooltips, snackbars) ────────────────────────
	// InverseSurface / InverseOnSurface are a brightness flip of the Surface
	// pair (they ride the Surface group); InversePrimary is derived from Primary
	// in the Primary-family block above.
	if t.InverseSurface == zero {
		t.InverseSurface = t.OnSurface
	}
	if t.InverseOnSurface == zero {
		t.InverseOnSurface = t.SurfaceDim
	}

	// ── Contrast final pass ────────────────────────────────────────────────
	// Every role pair ContrastPairs lists is built by the one pair rule: an
	// authored ink wins, a zero ink derives from inkFor (whichever of the light
	// and dark inks reads better), then the fill's lightness moves until the
	// pair reaches TextContrastMin. The authored ink wins; the fill moves. Soft
	// pairs are derived from the final accents below; surface pairs are
	// report-only and never nudged.
	for _, cp := range ContrastPairs(t) {
		switch cp.Name {
		case "Primary":
			t.Primary, t.OnPrimary = pair(t.Primary, t.OnPrimary)
		case "Error":
			t.Error, t.OnError = pair(t.Error, t.OnError)
		case "Warning":
			t.Warning, t.OnWarning = pair(t.Warning, t.OnWarning)
		case "Success":
			t.Success, t.OnSuccess = pair(t.Success, t.OnSuccess)
		case "Info":
			t.Info, t.OnInfo = pair(t.Info, t.OnInfo)
		case "InverseSurface":
			t.InverseSurface, t.InverseOnSurface = pair(t.InverseSurface, t.InverseOnSurface)
		}
	}

	// ── Soft status containers ───────────────────────────────────────────────
	// The tonal fill + legible text a Standard (soft) Notice paints per severity:
	// the accent mixed over the page (Surface) at SoftToneWeight, raised until
	// the fill separates from the page by SoftToneMinContrast, and the accent
	// moved toward OnSurface until it reads TextContrastMin on its container
	// and as bare text or a border on every surface tone (the transparent
	// outlined forms). Extracting them to tokens makes the soft look editable
	// per severity via the two tokens themselves. Authored values win.
	softTones := []color.RGBA{t.SurfaceDim, t.SurfaceLow, t.Surface, t.SurfaceHigh, t.SurfaceHighest}
	softFill := func(accent color.RGBA) color.RGBA {
		return render.SoftOver(t.Surface, accent, render.SoftToneWeight, render.SoftToneMinContrast)
	}
	softOn := func(accent, container color.RGBA) color.RGBA {
		return render.TowardContrast(accent, t.OnSurface, render.TextContrastMin, append([]color.RGBA{container}, softTones...)...)
	}
	if t.ErrorContainer == zero {
		t.ErrorContainer = softFill(t.Error)
	}
	if t.OnErrorContainer == zero {
		t.OnErrorContainer = softOn(t.Error, t.ErrorContainer)
	}
	if t.WarningContainer == zero {
		t.WarningContainer = softFill(t.Warning)
	}
	if t.OnWarningContainer == zero {
		t.OnWarningContainer = softOn(t.Warning, t.WarningContainer)
	}
	if t.SuccessContainer == zero {
		t.SuccessContainer = softFill(t.Success)
	}
	if t.OnSuccessContainer == zero {
		t.OnSuccessContainer = softOn(t.Success, t.SuccessContainer)
	}
	if t.InfoContainer == zero {
		t.InfoContainer = softFill(t.Info)
	}
	if t.OnInfoContainer == zero {
		t.OnInfoContainer = softOn(t.Info, t.InfoContainer)
	}

	// ── Categorical palette ──────────────────────────────────────────────────
	// A zero slot takes the default hue for the theme's ground, so a recipe
	// that authors none (or only some) of the ten still gets a full palette.
	// The Strong / Soft / Ink tones are derived from the slots by
	// theme.CategoricalTone, not stored here.
	defaults := theme.DefaultCategorical(IsDarkTokens(t))
	for i, c := range t.Categorical {
		if c == zero {
			t.Categorical[i] = defaults[i]
		}
	}

	// ── Utility ──────────────────────────────────────────────────────────────
	if t.Scrim == zero {
		t.Scrim = color.RGBA{A: 0xff}
	}

	// Dialog backdrop opacity defaults to MUI's 50% scrim.
	if t.DialogBackdropOpacity == 0 {
		t.DialogBackdropOpacity = 0.50
	}

	return t
}
