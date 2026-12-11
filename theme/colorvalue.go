package theme

import "image/color"

// This file gives [ColorValue] the string form it was missing. Before it, the
// codebase carried two unrelated color models: a string ("token:Theme/Primary"
// or "#RRGGBB") used by pickers, props maps and generated source, and the
// ColorValue struct used by StyleLayer — with no converter between them, so a
// picker could not drive a StyleLayer slot at all.
//
// They are now one model with two views: ColorValue is the authored value, and
// its String form is how that value is persisted. Encode with [ColorValue.String]
// and decode with [ParseColorValue]; nothing else should assemble or take apart
// a color string.
//
// SCOPE: ColorValue names a swatch in the built-in Theme palette. Its string
// form is palette-qualified ("token:Theme/…") so that persisted data already has
// room for other palettes — when a second palette gains a mechanism, ColorValue
// widens without a data migration. Until then [ParseColorValue] reports ok=false
// for a ref naming some other palette rather than silently resolving it as a
// theme token.

// TokenColor builds a ColorValue bound to theme token t. Prefer it over a struct
// literal: it keeps the "at most one of Token/Literal carries the intent"
// invariant that a hand-written literal can quietly violate.
func TokenColor(t ColorToken) ColorValue { return ColorValue{Token: t} }

// LiteralColor builds a ColorValue holding a fixed color — the "custom color"
// half of a picker, as opposed to a palette selection.
func LiteralColor(c color.RGBA) ColorValue { return ColorValue{Literal: c} }

// IsToken reports whether v is bound to a theme token rather than a fixed color.
func (v ColorValue) IsToken() bool { return v.Token != "" }

// IsZero reports whether v carries no intent — neither a token nor a non-zero
// literal. A zero ColorValue is the natural "unset" sentinel a widget style
// FIELD uses to mean "fall back to my derived default" (e.g. inputs.Notice's
// colour fields overlaying the Severity/Surface-derived tone). It is distinct
// from an explicit transparent, which is vanishingly rare for a style slot.
func (v ColorValue) IsZero() bool {
	return v.Token == "" && v.Literal == (color.RGBA{})
}

// Or returns v resolved against the active tokens when it carries intent, else
// the already-derived fallback. It is how an optional style FIELD overlays the
// colour a widget derived from its variant and state without needing a pointer:
// a zero ColorValue means "keep the derived default."
func (v ColorValue) Or(derived color.RGBA) color.RGBA {
	if v.IsZero() {
		return derived
	}
	return v.Resolve(Active().Tokens)
}

// ColorValueForColor captures a resolved color back into an authorable
// ColorValue, preferring a theme token when one currently resolves to c (so the
// value keeps following the theme) and falling back to a literal otherwise. It
// is the natural inverse of [ColorValue.Resolve]: a consumer that only has the
// flattened color a style resolved to — e.g. snapshotting a built-in's effective
// style into an editable layer — uses it to recover the token binding where one
// exists. On a tie between tokens (same value) the first wins; the resolved
// color is identical regardless.
func ColorValueForColor(c color.RGBA) ColorValue {
	if tok, ok := TokenForColor(c); ok {
		return TokenColor(tok)
	}
	return LiteralColor(c)
}

// String renders v in the shared storage form: a palette-qualified token
// reference when it is token-bound, else "#RRGGBBAA". It is the exact inverse of
// [ParseColorValue].
func (v ColorValue) String() string {
	if v.IsToken() {
		return RefForToken(v.Token)
	}
	return FormatHexColor(v.Literal)
}

// ParseColorValue decodes the storage form produced by [ColorValue.String].
//
// A token reference names its swatch in canonical form — "token:Theme/Primary" —
// resolving to the [ColorToken], so persisted values load unchanged and
// re-save canonically. A literal accepts 6 or 8 hex digits.
//
// ok is false for anything that is neither: an unknown swatch, a ref naming a
// palette other than the built-in theme (see the scope note above), or a
// malformed literal. Callers should keep their previous value in that case
// rather than fall back to transparent black.
func ParseColorValue(s string) (ColorValue, bool) {
	if IsColorRef(s) {
		tok, ok := TokenForRef(s)
		if !ok {
			return ColorValue{}, false
		}
		return TokenColor(tok), true
	}
	c, ok := ParseHexColor(s)
	if !ok {
		return ColorValue{}, false
	}
	return LiteralColor(c), true
}
