package theme

// legacyColorTokens maps a retired colour-token name to the token that
// replaced it. It is a compile-time table: an entry is added when a token is
// renamed and never removed, and a retired name is never reused for another
// token, so an old file stays unambiguous.
//
// "SurfaceContainer" (and its swatch spelling "Surface Container") named the
// ground until the 2026-11 rename to the Material 3 name [ColorSurfaceDim].
var legacyColorTokens = map[string]ColorToken{
	"SurfaceContainer":  ColorSurfaceDim,
	"Surface Container": ColorSurfaceDim,
}

// LegacyColorToken reports the current token a retired colour-token name was
// renamed to, and whether name is a retired name at all.
//
// **invariant:** it is for readers of persisted data only (a saved theme, a
// designed file, a variant file) that rewrite an old name on read so the next
// save writes the new one. [ColorToken.Resolve], [ParseColorValue] and
// [SwatchForRef] do not accept legacy names: an unmigrated reference is an
// error, like any other unknown name. The old names are never reused.
func LegacyColorToken(name string) (ColorToken, bool) {
	tok, ok := legacyColorTokens[name]
	return tok, ok
}
