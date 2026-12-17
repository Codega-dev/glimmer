package theme

// This file gives a style field the gradient value it was missing. A
// Container has only a solid Fill, and a render.Gradient reaches a widget only
// through a per-instance render.Style — which a designer cannot edit and which
// does not follow the theme. GradientValue is the editable, persisted form:
// pure data with token-bound stops, stored as a string the way ColorValue is
// (see String and ParseGradientValue), so a gradient can live on a widget
// field, pin in a variant, and re-resolve when the theme changes.

// GradientStopValue is one stop of a [GradientValue]: a colour at an Offset,
// optionally made transparent. Opacity 0 (the zero value) means opaque; a
// positive Opacity scales the stop's resolved alpha, clamped to [0, 1] — so a
// negative Opacity is opaque and anything at or above 1 is full.
type GradientStopValue struct {
	Offset  float64
	Color   ColorValue
	Opacity float64
}

// GradientValue is a token-bound linear gradient: a CSS-convention Angle
// (0 = to top, 90 = to right, 180 = to bottom) and ordered stops. It is the
// authorable counterpart of [render.Gradient]; Resolve paints it against a
// Tokens.
type GradientValue struct {
	Angle float64
	Stops []GradientStopValue
}
