// Package svg provides the SVG rasterizer for icons, backed by a trimmed
// internal copy of oksvg (icons/svg/internal/oksvg) that links no legacy
// text encodings:
// crisp rasterization of custom-registered SVGs (and of built-in sets'
// SVG sources when higher fidelity than the pre-rasterized fallbacks is
// wanted).
//
// It is a leaf package: importing it (blank import) registers the rasterizer
// with the base icons package via icons.RegisterRasterizer, so the base
// package itself stays free of encoding/xml (pulled in by oksvg).
// Consumers that want no XML in their binary simply do not import it:
// built-in icons still resolve through their pre-rasterized fallbacks;
// only custom Register(name, svg) art needs the leaf to resolve.
// An SVG declaring an encoding other than UTF-8, US-ASCII or ISO-8859-1
// does not rasterize: its icon resolves nil, as any parse error does.
//
// **invariant:** the rasterizer never mutates its input and returns a fresh
// white-with-alpha mask on every call; caching lives in icons.Set.
package svg
