// Package material exposes a curated subset of Google's Material Symbols
// (the "outlined" style at the regular weight, optical-size 24) as an
// IconSet. The subset is fetched by cmd/fetch-icons from a pinned
// @material-symbols/svg-400 version (see mirrorVersion there); SVGs live
// under assets/ and pre-rasterized masks under assets_png/, both embedded
// into the binary at compile time, so apps importing this package carry
// the icons with no runtime asset lookup and no encoding/xml dependency.
// A "_fill" name ships the same symbol's filled form, and a legacy name
// (star_border, launch, …) is a copy of a current symbol's outlined SVG
// under its MUI-era name. Linking the icons/svg leaf swaps the fallback
// scaling for crisp SVG rasterization (and enables custom Register SVGs to
// resolve).
//
// Material Symbols are released under Apache-2.0:
// https://github.com/google/material-design-icons
//
// Naming follows the upstream snake_case convention (e.g. "home",
// "arrow_forward", "more_vert"). Use Get to fetch a rasterised
// image.Image at a given size; identical (name, size) calls return the
// same cached image so it's safe to call from a draw loop.
//
// **invariant:** Get resolves only names embedded under assets/ or added
// through Register; any other name returns nil. The missing-icon glyph is
// drawn by widgets through theme.Theme.ResolveIcon, never returned by Get.
package material
