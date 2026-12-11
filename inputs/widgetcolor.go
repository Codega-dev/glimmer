package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// WidgetColor is the shared MUI-style color role used by Checkbox, Radio,
// ButtonGroup, and any other widget that takes a `color` prop. Maps to
// the corresponding token role via tokenPair.
type WidgetColor int

const (
	WidgetColorPrimary WidgetColor = iota // tokens.Primary / tokens.OnPrimary
	WidgetColorSuccess                    // tokens.Success / tokens.OnSuccess
	WidgetColorWarning                    // tokens.Warning / tokens.OnWarning
	WidgetColorError                      // tokens.Error / tokens.OnError
	WidgetColorInfo                       // tokens.Info / tokens.OnInfo
	// WidgetColorDefault is the neutral surface tone — MUI's
	// color="default". Appended last so it does not shift the zero value
	// (WidgetColorPrimary) that other widgets rely on as their default.
	WidgetColorDefault // tokens.SurfaceHigh / tokens.OnSurface
)

// tokenPair returns the (foreground, background) tone for a WidgetColor.
// Foreground is the on-color tone (e.g. OnPrimary); background is the
// fill tone (e.g. Primary). Centralised so every widget that takes a
// color prop resolves the same way.
func tokenPair(c WidgetColor) (fg, bg color.RGBA) {
	tk := theme.Active().Tokens
	switch c {
	case WidgetColorSuccess:
		return tk.OnSuccess, tk.Success
	case WidgetColorWarning:
		return tk.OnWarning, tk.Warning
	case WidgetColorError:
		return tk.OnError, tk.Error
	case WidgetColorInfo:
		return tk.OnInfo, tk.Info
	case WidgetColorDefault:
		return tk.OnSurface, tk.SurfaceHigh
	default:
		return tk.OnPrimary, tk.Primary
	}
}

// statusTones returns the four tones a status-coloured surface paints with
// for role c, read from tokens t:
//   - fill / on: the saturated role and its on-colour (a Filled chip);
//   - soft / onSoft: the role's pale container and the ink that reads on it,
//     which is also the shade the role takes as text or a border on a
//     surface (an Outlined chip, a Soft chip).
//
// Success, Warning, Error and Info read their *Container / On*Container
// tokens. Primary has no container token, so its soft pair is derived by the
// rule the themes normaliser applies to the status containers: Primary mixed
// over the page (render.SoftOver), and Primary moved toward OnSurface until it
// reads render.TextContrastMin on that fill and on every surface tone
// (render.TowardContrast). Default is the neutral pair: an OnSurface wash at
// render.SoftContainerOpacity — translucent, so it follows whatever surface
// the chip sits on — under OnSurface ink.
//
// tokenPair stays the (on, fill) resolver for the other WidgetColor widgets;
// statusTones is the chip's, where a status colour used as text or a border
// takes the On*Container shade.
func statusTones(t theme.Tokens, c WidgetColor) (fill, on, soft, onSoft color.RGBA) {
	switch c {
	case WidgetColorSuccess:
		return t.Success, t.OnSuccess, t.SuccessContainer, t.OnSuccessContainer
	case WidgetColorWarning:
		return t.Warning, t.OnWarning, t.WarningContainer, t.OnWarningContainer
	case WidgetColorError:
		return t.Error, t.OnError, t.ErrorContainer, t.OnErrorContainer
	case WidgetColorInfo:
		return t.Info, t.OnInfo, t.InfoContainer, t.OnInfoContainer
	case WidgetColorDefault:
		wash := neutralWash(t, 0)
		return wash, t.OnSurface, wash, t.OnSurface
	default:
		soft = render.SoftOver(t.Surface, t.Primary, render.SoftToneWeight, render.SoftToneMinContrast)
		onSoft = render.TowardContrast(t.Primary, t.OnSurface, render.TextContrastMin,
			soft, t.SurfaceDim, t.SurfaceLow, t.Surface, t.SurfaceHigh, t.SurfaceHighest)
		return t.Primary, t.OnPrimary, soft, onSoft
	}
}

// neutralWash is the Default role's chip body: OnSurface at
// render.SoftContainerOpacity plus a state layer's opacity (0 at rest,
// render.StateHoverOpacity / StatePressedOpacity / StateSelectedOpacity for
// the interaction states). The state layer adds to the wash's opacity rather
// than being layered over it with render.ApplyStateLayer, which would treat
// the translucent fill as opaque.
func neutralWash(t theme.Tokens, stateOpacity float64) color.RGBA {
	return render.WithOpacity(t.OnSurface, render.SoftContainerOpacity+stateOpacity)
}
