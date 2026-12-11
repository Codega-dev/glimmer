package render

import (
	"encoding/json"
	"fmt"
)

// ShapeRole names a widget's corner-shape family. The author picks the family
// once; the widget derives the actual corner radius from its own size (see
// theme.ShapeRadius). Splitting the two means the magnitude of the rounding
// follows the widget's size automatically, while the family stays a deliberate
// semantic choice that size alone cannot decide.
//
//	ShapeInherit — follow the theme's global default (theme.Tokens.Shape)
//	Sharp        — square corners (radius 0)
//	Soft         — gently rounded; radius scales continuously with the size
//	Pill         — stadium: short axis fully rounded (radius = min(w,h)/2);
//	               on a square aspect this is a circle
//
// ShapeInherit is the zero value: a widget that doesn't pin its own family
// follows the app-wide default token, so a single theme dropdown can restyle
// every general surface. Intrinsic shapes (a chip is a pill, an avatar a
// circle — Pill on a squared aspect) pin their family explicitly and ignore
// the global default.
//
// Because Pill resolves to min(w,h)/2, a Pill nested inside another and inset
// by p on each side is exactly concentric with it: the inner radius equals the
// outer radius minus p. For Soft/Sharp nesting that must stay parallel, use
// InnerRadius.
type ShapeRole int

const (
	ShapeInherit ShapeRole = iota // follow theme.Tokens.Shape
	Sharp
	Soft
	Pill
)

// String renders the role's name. Used by the by-name JSON encoding so persisted
// themes stay readable and survive any future reordering of the constants.
func (r ShapeRole) String() string {
	switch r {
	case Sharp:
		return "Sharp"
	case Soft:
		return "Soft"
	case Pill:
		return "Pill"
	default:
		return "Inherit"
	}
}

// shapeRoleByName is the inverse of String for decoding.
func shapeRoleByName(name string) ShapeRole {
	switch name {
	case "Sharp":
		return Sharp
	case "Soft":
		return Soft
	case "Pill":
		return Pill
	case "Round":
		// Accepted when reading files saved before shape roles; never written.
		return Pill
	default:
		return ShapeInherit
	}
}

// MarshalJSON encodes the role by name (e.g. "Soft") rather than its integer
// value, so theme files persisted by a consumer (the host stores Tokens as JSON)
// are human-readable and independent of the constants' ordering.
func (r ShapeRole) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.String())
}

// UnmarshalJSON accepts the by-name form, and tolerates a bare integer —
// accepted when reading files saved before shape roles; never written.
func (r *ShapeRole) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		*r = shapeRoleByName(name)
		return nil
	}
	var n int
	if err := json.Unmarshal(data, &n); err == nil {
		*r = ShapeRole(n)
		return nil
	}
	return fmt.Errorf("render: cannot unmarshal %q into ShapeRole", string(data))
}

// InnerRadius returns the corner radius a shape inset by inset must use to stay
// concentric (parallel curves at a constant gap) with an outer shape of radius
// outer. Floors at 0 so a small outer radius never yields a negative inner one.
func InnerRadius(outer, inset int) int {
	if outer < inset {
		return 0
	}
	return outer - inset
}
