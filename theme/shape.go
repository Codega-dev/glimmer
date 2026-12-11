package theme

import "github.com/ricochet2200/glimmer/render"

// Soft is a fixed corner radius, not a proportion of the widget's size: a
// rounded corner is the same set of pixels wherever it appears, so every
// widget sharing the role shares the identical curve. It aliases RadiusMd
// to keep Soft on the Material 3 fixed scale with menu chips and dialogs rather
// than inventing a parallel number.
const softFixedRadius = RadiusMd

// The fixed corner-radius scale. Most widgets pick a corner shape by ROLE
// (render.Sharp/Soft/Pill, resolved from their own size by ShapeRadius); these
// are for the surfaces whose radius does not scale with their size — a menu
// card, a tooltip chip, a dialog — where Material 3 pins an absolute value. They live
// here rather than in themes/build.go because migrated widgets derive their own
// chrome and need the same scale the theme builder uses.
const (
	RadiusXS   = 2
	RadiusSm   = 4
	RadiusMd   = 8
	RadiusLg   = 12
	RadiusXL   = 16
	RadiusFull = 999
)

// ShapeRadius resolves a shape role plus a widget's size to a corner radius.
// ShapeInherit (the role's zero value) resolves to the active theme's global
// Shape token, so a widget that doesn't pin its own family follows the app-wide
// default; every other role is a pure function of (role, w, h). Soft is a fixed
// radius — the same curve on every widget large enough to hold it — clamped to
// half the short dimension so a tiny widget gets a smaller circle rather than
// an ellipse. Pill fully rounds the short axis — a stadium, or a circle when
// the widget's aspect is square. Non-positive sizes return 0.
func ShapeRadius(role render.ShapeRole, w, h int) int {
	if w <= 0 || h <= 0 {
		return 0
	}
	if role == render.ShapeInherit {
		role = Active().Tokens.Shape
	}
	m := w
	if h < m {
		m = h
	}
	switch role {
	case render.Soft:
		// Fixed curve; the clamp is physical (a corner cannot be rounder
		// than its widget), never stylistic.
		if r := softFixedRadius; r <= m/2 {
			return r
		}
		return m / 2
	case render.Pill:
		return m / 2
	default: // Sharp
		return 0
	}
}
