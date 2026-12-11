package theme

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// ColorValue holds either a themed token reference or a literal color.
// When Token is non-empty, Token.Resolve is used; otherwise Literal is used.
// This lets authored layers reference a palette without hard-coding values.
//
// **invariant:** at most one of Token/Literal carries the intent — callers
// that set Token should leave Literal at its zero value.
type ColorValue struct {
	Token   ColorToken
	Literal color.RGBA
}

// Resolve returns the effective color, resolving Token against tk when set.
// When Token is empty, Literal is returned directly (including the zero value).
func (v ColorValue) Resolve(tk Tokens) color.RGBA {
	if v.Token != "" {
		if c, ok := v.Token.Resolve(tk); ok {
			return c
		}
	}
	return v.Literal
}

// DimValue holds either a themed token reference or a literal int.
// When Token is non-empty, Token.Resolve is used; otherwise Literal is used.
//
// **invariant:** an explicit zero is expressed as DimValue{Literal: 0} with
// Token == ""; a widget that needs to distinguish "set to zero" from "inherit"
// uses IsZero (both fields zero) as the "inherit / derive" sentinel.
type DimValue struct {
	Token   DimToken
	Literal int
}

// Resolve returns the effective int, resolving Token against tk when set.
// When Token is empty, Literal is returned directly (including zero).
func (v DimValue) Resolve(tk Tokens) int {
	if v.Token != "" {
		if d, ok := v.Token.Resolve(tk); ok {
			return d
		}
	}
	return v.Literal
}

// IsZero reports whether v carries no intent (no token, zero literal) — the
// "unset" sentinel a widget dimension FIELD uses to fall back to its derived
// default. A field whose zero is a meaningful value must not use this sentinel.
func (v DimValue) IsZero() bool { return v.Token == "" && v.Literal == 0 }

// Or returns v resolved against the active tokens when it carries intent, else
// the already-derived fallback — the DimValue half of [ColorValue.Or], for a
// widget dimension FIELD overlaying a derived default.
func (v DimValue) Or(derived int) int {
	if v.IsZero() {
		return derived
	}
	return v.Resolve(Active().Tokens)
}

// BoxValue is a four-sided DimValue for padding and margin.
type BoxValue struct {
	Left, Top, Right, Bottom DimValue
}

// Resolve returns the render.Box with each side resolved through tk.
func (v BoxValue) Resolve(tk Tokens) render.Box {
	return render.Box{
		Left:   v.Left.Resolve(tk),
		Top:    v.Top.Resolve(tk),
		Right:  v.Right.Resolve(tk),
		Bottom: v.Bottom.Resolve(tk),
	}
}
