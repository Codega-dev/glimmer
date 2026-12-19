// Package canvas is glimmer's backend-agnostic 2D drawing seam. A Surface is a
// filled rect, an anti-aliased filled path (rounded rects, pills, circles and
// arcs all reduce to a path), and an image blit — the small set of operations
// glimmer's render primitives actually need. It is deliberately free of ebiten,
// so the same widget drawing code runs two ways:
//
//   - the ebiten backend (render.EbitenSurface) — the live app, on the GPU;
//   - the pure-Go CPU backend (canvas.CPUSurface) — headless, no cgo, no ebiten,
//     for rendering on a Linux server, exporting PNGs, and golden tests.
//
// This package is the foundation of the render-backend split. The CPU backend shapes
// and rasterises text with go-text/typesetting + x/image/vector (see gotext.go)
// — the same engine ebiten's text/v2 wraps — so its metrics match the GPU
// backend and it honours the variable wght axis, cgo-free.
// MissingUIGlyphs reports which runes of a string neither the bundled UI face nor
// the fallback font (see SplitFallback) can draw.
//
// **invariant:** all coordinates are in the target surface's own pixel space
// (top-left origin, y-down), and a Fill composites source-over onto whatever the
// surface already holds.
// **invariant:** every colour crossing this seam carries STRAIGHT (non-
// premultiplied) alpha — a color.RGBA's RGB is its full chroma whatever its A,
// which is what theme.withAlpha produces. Backends convert with Premultiply
// before compositing; see it for why the two readings must not be mixed.
// **invariant:** a Stroke's coverage is the UNION of its round-capped,
// round-joined band, never a sum of overlapping pieces: every pixel is inked
// at most once per Stroke call, so a ring's ink equals its length times its
// width and a closed path has no seam at its start point. The CPU backend
// keeps this by rasterising each subpath as one outline polygon (stroke.go).
package canvas
