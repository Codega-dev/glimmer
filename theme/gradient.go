package theme

import (
	"image/color"
	"math"
	"strconv"
	"strings"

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

// OpacityTransparent is the smallest stored Opacity: it resolves to alpha 0.
// A stop that was fully transparent stays transparent through an edit
// round-trip — an Opacity of exactly 0 would mean opaque.
const OpacityTransparent = 0.001

// GradientValueFor turns an edited render.Gradient back into a GradientValue,
// keeping what the edit did not touch: every stop whose offset and resolved
// colour equal those of a not-yet-used stop of prev (prev's stops resolved
// under the active theme's tokens) is that prev stop, unchanged — its token
// binding and its exact Opacity survive. Any other stop is mapped fresh: its
// colour with alpha forced to opaque goes through ColorValueForColor, so it
// stays token-bound when it equals a token's current value (as colours are
// recovered today), and its alpha gives the Opacity: 255 is 0 (opaque), 0 is
// OpacityTransparent, anything else alpha/255. So an unchanged gradient maps
// back to prev exactly, and a transparent stop never turns opaque.
//
// A gradient with no Stops is first read as the two-stop shorthand
// [Start@0, End@1], with Angle 90 for Direction "horizontal" and 180
// otherwise.
func GradientValueFor(g render.Gradient, prev GradientValue) GradientValue {
	stops := g.Stops
	angle := g.Angle
	if len(stops) == 0 {
		stops = []render.GradientStop{{Offset: 0, Color: g.Start}, {Offset: 1, Color: g.End}}
		if g.Direction == "horizontal" {
			angle = 90
		} else {
			angle = 180
		}
	}
	tk := Active().Tokens
	used := make([]bool, len(prev.Stops))
	out := GradientValue{Angle: angle}
	for _, s := range stops {
		matched := false
		for i := range prev.Stops {
			if used[i] {
				continue
			}
			if prev.Stops[i].Offset == s.Offset && prev.Stops[i].resolvedColor(tk) == s.Color {
				used[i] = true
				out.Stops = append(out.Stops, prev.Stops[i])
				matched = true
				break
			}
		}
		if !matched {
			out.Stops = append(out.Stops, stopValueFor(s))
		}
	}
	return out
}

// stopValueFor maps one rendered stop back to a stored stop: the alpha gives
// the Opacity (255 is opaque 0, 0 is OpacityTransparent, anything else
// alpha/255) and the colour with alpha forced to opaque goes through
// ColorValueForColor, so a token binding is recovered where a token currently
// holds that colour.
func stopValueFor(s render.GradientStop) GradientStopValue {
	opacity := 0.0
	switch {
	case s.Color.A == 0:
		opacity = OpacityTransparent
	case s.Color.A != 255:
		opacity = float64(s.Color.A) / 255
	}
	opaque := s.Color
	opaque.A = 255
	return GradientStopValue{Offset: s.Offset, Color: ColorValueForColor(opaque), Opacity: opacity}
}

// String renders v in the storage form: the empty string when v has no stops;
// otherwise "<angle>deg" followed by, per stop, ";<colour> <offset>", with
// " <opacity>" appended when the stop's Opacity is not 0. Numbers are
// formatted with strconv.FormatFloat(x, 'g', -1, 64); a [ColorValue] string
// carries no space or semicolon, so the form is unambiguous. It is the exact
// inverse of [ParseGradientValue] for values with finite numbers.
func (v GradientValue) String() string {
	if len(v.Stops) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(strconv.FormatFloat(v.Angle, 'g', -1, 64))
	b.WriteString("deg")
	for _, s := range v.Stops {
		b.WriteByte(';')
		b.WriteString(s.Color.String())
		b.WriteByte(' ')
		b.WriteString(strconv.FormatFloat(s.Offset, 'g', -1, 64))
		if s.Opacity != 0 {
			b.WriteByte(' ')
			b.WriteString(strconv.FormatFloat(s.Opacity, 'g', -1, 64))
		}
	}
	return b.String()
}

// ParseGradientValue decodes the storage form produced by [GradientValue.String].
// The empty string is the zero value. ok is false for a malformed string, an
// unknown colour, or a non-finite number.
func ParseGradientValue(s string) (GradientValue, bool) {
	if s == "" {
		return GradientValue{}, true
	}
	anglePart, stopsPart, ok := strings.Cut(s, ";")
	if !ok {
		return GradientValue{}, false
	}
	angleStr, ok := strings.CutSuffix(anglePart, "deg")
	if !ok {
		return GradientValue{}, false
	}
	angle, ok := parseGradientFloat(angleStr)
	if !ok {
		return GradientValue{}, false
	}
	v := GradientValue{Angle: angle}
	for _, stopStr := range strings.Split(stopsPart, ";") {
		fields := strings.Fields(stopStr)
		if len(fields) != 2 && len(fields) != 3 {
			return GradientValue{}, false
		}
		c, ok := ParseColorValue(fields[0])
		if !ok {
			return GradientValue{}, false
		}
		offset, ok := parseGradientFloat(fields[1])
		if !ok {
			return GradientValue{}, false
		}
		stop := GradientStopValue{Offset: offset, Color: c}
		if len(fields) == 3 {
			opacity, ok := parseGradientFloat(fields[2])
			if !ok {
				return GradientValue{}, false
			}
			stop.Opacity = opacity
		}
		v.Stops = append(v.Stops, stop)
	}
	return v, true
}

// parseGradientFloat is ParseFloat plus the finiteness check the storage form
// promises: ParseFloat accepts "NaN" and "Inf" as valid numbers, and a
// gradient carrying one of those paints nothing.
func parseGradientFloat(s string) (float64, bool) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, false
	}
	return f, true
}
