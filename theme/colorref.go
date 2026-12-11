package theme

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// A ColorRef is a string that binds a color slot to a named palette swatch
// (theme token) instead of a literal value: "token:<palette>/<swatch>", e.g.
// "token:Theme/Primary". It resolves through
// the palette registry ([Palettes]), so a bound color follows whatever value the
// token currently holds — including after a live SetTheme. A literal color keeps
// its "#RRGGBB(AA)" form; the "token:" prefix distinguishes the two so they can
// share the same storage slot.
const colorRefPrefix = "token:"

// IsColorRef reports whether s is a token reference rather than a literal color.
func IsColorRef(s string) bool { return strings.HasPrefix(s, colorRefPrefix) }

// ── Literal color string form ────────────────────────────────────────────────
//
// The counterpart to a ColorRef: the two share a storage slot, so they are
// encoded and decoded in one place. Every color that reaches a props map, a
// generated source file, or a picker field passes through this pair — do not
// hand-roll another hex formatter.

// FormatHexColor renders c as "#RRGGBBAA". Alpha is ALWAYS emitted: a 6-digit
// form silently drops transparency, which is how a non-opaque color used to
// survive a write and die on the next read.
func FormatHexColor(c color.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
}

// ParseHexColor accepts "#RRGGBB" / "RRGGBB" / "#RRGGBBAA" / "RRGGBBAA" (the
// leading '#' is optional). The 6-digit form yields an opaque color, so values
// already persisted in that form keep their meaning.
func ParseHexColor(s string) (color.RGBA, bool) {
	if (len(s) == 7 || len(s) == 9) && s[0] == '#' {
		s = s[1:]
	}
	if len(s) != 6 && len(s) != 8 {
		return color.RGBA{}, false
	}
	r, err1 := strconv.ParseUint(s[0:2], 16, 8)
	g, err2 := strconv.ParseUint(s[2:4], 16, 8)
	b, err3 := strconv.ParseUint(s[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return color.RGBA{}, false
	}
	a := uint64(0xff)
	if len(s) == 8 {
		var err4 error
		if a, err4 = strconv.ParseUint(s[6:8], 16, 8); err4 != nil {
			return color.RGBA{}, false
		}
	}
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: uint8(a)}, true
}

// EncodeColorRef builds the canonical "token:<palette>/<name>" reference.
func EncodeColorRef(palette, name string) string {
	return colorRefPrefix + palette + "/" + name
}

// ParseColorRef splits a reference into its palette and swatch names. ok is
// false when s is not a well-formed token reference.
func ParseColorRef(s string) (palette, name string, ok bool) {
	if !IsColorRef(s) {
		return "", "", false
	}
	body := s[len(colorRefPrefix):]
	i := strings.IndexByte(body, '/')
	if i < 0 {
		return "", "", false
	}
	return body[:i], body[i+1:], true
}

// ResolveColorRef looks up the color a reference currently points at, resolving
// the named palette against the active theme. ok is false for a malformed ref or
// an unknown palette/swatch — callers should keep their last good literal in
// that case rather than fall back to transparent black.
// A swatch resolves under either its display Name or its ColorToken
// ("Primary" in both vocabularies here) — the token vocabulary and the
// palette vocabulary are not disjoint.
//
// A reference into the built-in Theme palette resolves against the FULL token
// set, not just [RolePalette]'s curated swatches: the palette is the pickable
// subset, but every theme token is a valid, resolvable reference. Without this a
// value bound to a non-palette token (e.g. a snapshot of a button's OnPrimary
// text) would fail to resolve even though the same token resolves fine in the
// style pipeline via [ColorToken.Resolve].
func ResolveColorRef(ref string) (color.RGBA, bool) {
	if sw, ok := SwatchForRef(ref); ok {
		return sw.Color, true
	}
	if tok, ok := themeTokenOfRef(ref); ok {
		return tok.Resolve(Active().Tokens)
	}
	return color.RGBA{}, false
}

// themeTokenOfRef reports the ColorToken a Theme-palette reference names when the
// name is a valid token, even if it is not one of RolePalette's curated swatches.
// ok is false for a literal, a non-Theme palette, or a name that is not a token.
func themeTokenOfRef(ref string) (ColorToken, bool) {
	pal, name, ok := ParseColorRef(ref)
	if !ok || pal != ThemePaletteName {
		return "", false
	}
	tok := ColorToken(name)
	if _, ok := tok.Resolve(Active().Tokens); !ok {
		return "", false
	}
	return tok, true
}

// SwatchForRef resolves a reference to the swatch it names, matching on display
// Name or on ColorToken. ok is false for a malformed ref or an unknown
// palette/swatch.
func SwatchForRef(ref string) (Swatch, bool) {
	pal, name, ok := ParseColorRef(ref)
	if !ok {
		return Swatch{}, false
	}
	p, ok := PaletteByName(pal)
	if !ok {
		return Swatch{}, false
	}
	for _, sw := range p.Swatches {
		if sw.Name == name || (sw.Token != "" && string(sw.Token) == name) {
			return sw, true
		}
	}
	return Swatch{}, false
}

// RefForToken builds the canonical reference naming t in the built-in theme
// palette. It is the bridge from the ColorToken vocabulary to the palette
// vocabulary; the result resolves through [ResolveColorRef] unchanged.
func RefForToken(t ColorToken) string {
	return EncodeColorRef(ThemePaletteName, string(t))
}

// TokenForRef reports the theme ColorToken a reference names, when it names one:
// a curated swatch's provenance token, or — for the built-in Theme palette — any
// valid token name (see [ResolveColorRef]). ok is false for a literal, an
// unknown ref, or a swatch in a non-token-derived palette.
func TokenForRef(ref string) (ColorToken, bool) {
	if sw, ok := SwatchForRef(ref); ok && sw.Token != "" {
		return sw.Token, true
	}
	return themeTokenOfRef(ref)
}

// TokenForColor reports a theme token whose current value equals c — the reverse
// of [ColorToken.Resolve]. It exists so a picker can tell the user "this is
// Primary" rather than a bare hex, and so a color copied out of an already
// resolved style (where the theme kept only the value) can recover its
// provenance.
//
// It scans the full generated token set, not [RolePalette] — the palette is a
// curated subset for picking, so a resolved style routinely holds a token the
// palette doesn't offer (a button's Elevated fill is SurfaceLow).
// Provenance must still be recoverable for those.
//
// Ties are possible (two tokens may hold the same value); the first match in
// token order wins. Treat the result as a display/provenance hint, never as a
// correctness dependency — the resolved color is identical either way.
func TokenForColor(c color.RGBA) (ColorToken, bool) {
	tk := Active().Tokens
	for _, t := range AllColorTokens() {
		if rc, ok := t.Resolve(tk); ok && rc == c {
			return t, true
		}
	}
	return "", false
}

// ColorRef resolves a token reference to its current color value, or returns
// transparent black for an unknown ref. It is the value-typed companion used by
// generated build-time bindings (e.g. a widget's SetColor(theme.ColorRef(ref)));
// re-running with a different active theme yields the new value.
func ColorRef(ref string) color.RGBA {
	c, _ := ResolveColorRef(ref)
	return c
}

// ColorRefPtr resolves a token reference to a fresh *color.RGBA, or nil for an
// unknown ref. Used by generated build-time bindings into pointer color slots
// (e.g. sep.Color = theme.ColorRefPtr(ref)).
func ColorRefPtr(ref string) *color.RGBA {
	c, ok := ResolveColorRef(ref)
	if !ok {
		return nil
	}
	return &c
}
