package theme

import (
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/render"
)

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

// IsZero reports whether v never paints: a gradient interpolates between at
// least two stops, so fewer than two never produce pixels.
func (v GradientValue) IsZero() bool { return len(v.Stops) < 2 }

// Resolve returns the render.Gradient v describes: Angle carries through as
// authored, and each stop becomes one render.GradientStop in the order given
// (render sorts), its colour resolved against tk with the stop's Opacity
// applied.
func (v GradientValue) Resolve(tk Tokens) render.Gradient {
	stops := make([]render.GradientStop, 0, len(v.Stops))
	for _, s := range v.Stops {
		stops = append(stops, render.GradientStop{Offset: s.Offset, Color: s.resolvedColor(tk)})
	}
	return render.Gradient{Angle: v.Angle, Stops: stops}
}

// resolvedColor is the colour the stop paints: its ColorValue resolved
// against tk with Opacity applied. Opacity 0 (the zero value) and every
// negative value leave the resolved alpha untouched — opaque — while a
// positive one scales it, clamped at 1.
func (s GradientStopValue) resolvedColor(tk Tokens) color.RGBA {
	c := s.Color.Resolve(tk)
	if s.Opacity <= 0 || s.Opacity >= 1 {
		return c
	}
	c.A = uint8(math.Round(float64(c.A) * s.Opacity))
	return c
}
