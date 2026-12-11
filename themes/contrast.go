package themes

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ContrastPair is one fill/on-colour pair with the minimum WCAG contrast ratio
// the pair must hold. Role pairs (Primary, the status roles, InverseSurface)
// are built by the pair rule (an authored ink wins, a zero ink derives from
// inkFor, then the fill's lightness moves until the pair reaches Min). Soft
// pairs are built by SoftOver (the fill) and TowardContrast (the text).
// Surface pairs are report-only: the ladder is never nudged, so a surface
// below Min is a theme bug the test fails on.
type ContrastPair struct {
	Name string
	Fill color.RGBA
	Ink  color.RGBA
	Min  float64
}

// ContrastPairs lists every fill/on-colour pair of a built theme: the six
// role pairs, the four soft pairs, and the surface pairs. The normaliser's
// final pass, the contrast tests and the garnish theme editor all read this
// one list, so a pair added here is checked everywhere.
func ContrastPairs(t theme.Tokens) []ContrastPair {
	text := render.TextContrastMin
	return []ContrastPair{
		{Name: "Primary", Fill: t.Primary, Ink: t.OnPrimary, Min: text},
		{Name: "Error", Fill: t.Error, Ink: t.OnError, Min: text},
		{Name: "Warning", Fill: t.Warning, Ink: t.OnWarning, Min: text},
		{Name: "Success", Fill: t.Success, Ink: t.OnSuccess, Min: text},
		{Name: "Info", Fill: t.Info, Ink: t.OnInfo, Min: text},
		{Name: "InverseSurface", Fill: t.InverseSurface, Ink: t.InverseOnSurface, Min: text},
		{Name: "ErrorContainer", Fill: t.ErrorContainer, Ink: t.OnErrorContainer, Min: text},
		{Name: "WarningContainer", Fill: t.WarningContainer, Ink: t.OnWarningContainer, Min: text},
		{Name: "SuccessContainer", Fill: t.SuccessContainer, Ink: t.OnSuccessContainer, Min: text},
		{Name: "InfoContainer", Fill: t.InfoContainer, Ink: t.OnInfoContainer, Min: text},
		{Name: "SurfaceDim", Fill: t.SurfaceDim, Ink: t.OnSurface, Min: text},
		{Name: "SurfaceLow", Fill: t.SurfaceLow, Ink: t.OnSurface, Min: text},
		{Name: "Surface", Fill: t.Surface, Ink: t.OnSurface, Min: text},
		{Name: "SurfaceHigh", Fill: t.SurfaceHigh, Ink: t.OnSurface, Min: text},
		{Name: "SurfaceHighest", Fill: t.SurfaceHighest, Ink: t.OnSurface, Min: text},
		{Name: "SurfaceVariant", Fill: t.SurfaceVariant, Ink: t.OnSurfaceVariant, Min: text},
		{Name: "SurfaceVariantOnSurface", Fill: t.SurfaceVariant, Ink: t.OnSurface, Min: text},
	}
}
