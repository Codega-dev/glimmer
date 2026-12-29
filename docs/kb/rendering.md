# Rendering

Beneath the theme sits the **render layer** — glimmer's drawing foundation. It is the
lowest layer above Ebiten: a set of anti-aliased vector primitives, the text and font
machinery, and a surface cache. Tokens and styles eventually resolve to calls into
this layer, so every pixel a widget paints ultimately goes through `render`.

Most of the time you won't call it directly — you set tokens, pick variants, and the
widgets reach the render layer for you. You meet it head-on when you write a custom
widget that needs to draw something the catalog doesn't already cover.

## Anti-aliased vector primitives

The render layer draws shapes through Ebiten's vector tessellator, so curved edges
come out smooth. The core primitives:

- `DrawRoundedFilled` — a filled rounded rectangle (radius 0 gives a plain rect).
- `DrawRoundedOutline` — a stroked rounded-rectangle border.
- `DrawArc` — a circular arc band with round caps; a full turn renders as
  a seamless closed ring.
- `DrawCircleOutline` — a full circle outline (a convenience wrapper over `DrawArc`).
- `DrawAALine`, `DrawAAPolyline` — anti-aliased line and connected polyline strokes
  with round caps and joins.
- `DrawAAFilledTriangle`, `DrawAAFilledQuad`, `DrawAAStrokePolygon` — AA filled and
  stroked convex shapes for markers, arrowheads, and diamonds.

Strokes cover each pixel once. On the GPU, Ebiten's `StrokePath` fills the stroke
outline with the non-zero rule; on the CPU surface (headless renders, goldens,
raster print pages), `canvas.CPUSurface.Stroke` builds each subpath as ONE outline
polygon (left offsets, round cap, right offsets, round cap; a closed path is its
outer loop minus its inner loop) and fills it once. It never stacks per-segment
pieces in one rasterizer: that rasterizer sums coverage rather than unioning it,
which over-darkened every join, beaded thin rings and left a dark fleck where a
closed path starts. The `canvas/stroke_test.go` ink tests pin a ring's ink to
length times width.

There's also higher-level chrome here: `RenderBackgroundBorder` paints a
`render.Style`'s fill, border, and corners in one call (this is what most widget
backgrounds go through), and `DrawElevationShadow` / `DrawElevationShadowRounded`
approximate an M3 elevation halo by stacking translucent rings.

### Curved edges are always anti-aliased

A hard rule of the render layer: a curved edge — a rounded corner, a pill, a circle,
an arc — is **never** rasterized with a per-pixel binary mask or hand-stepped line
segments. Those produce jagged, stair-stepped corners. Every curve routes through the
AA vector primitives above. If a custom widget needs a curved shape, reach for one of
these primitives (or add one here) rather than rolling a per-pixel loop in widget
code.

### Many dots at once

`canvas.DrawDots` fills a batch of circles in order. On the GPU the batch is one
draw call of textured quads from a sheet of ready anti-aliased discs
(`canvas.DotSurface`, implemented by `gpu.EbitenSurface`); a circle at a time would
take each one through the stencil buffer. The CPU and PDF backends fill one circle
path per dot, so the pictures agree. Use it for a plot of thousands of points, and
`render.DrawFilledCircle` for one.

## Translucent colours

Pass translucent colours straight, as non-premultiplied alpha, to the canvas primitives. `canvas.Premultiply` is the single conversion, used by both backends. Widget code never scales RGB by an opacity; it uses `render.WithOpacity`. Pre-scaling faded colours twice caused the CPU and GPU backends to disagree; `render.ApplyStateLayer` is the exception, because it is an opaque blend.

## Text and fonts

The render layer owns text. It rasterizes glyphs through the GoTextFace engine
(`gotext_face.go`) from bundled variable typefaces — a proportional **Sans** face for
UI chrome, a **Serif** face for editor headings, and a **Mono** face for code — with
support for custom families resolved at paint time. `TextAttr` describes per-run
formatting (bold, italic, underline, strikethrough, size, weight, family) for rich
text and styled labels.

Characters the chosen face lacks are drawn by a **fallback font**, a cut of Inter
with Greek and common technical signs. `canvas.SplitFallback` decides which, for the
CPU, PDF and GPU backends alike, so all three measure the same widths:

- Text the face covers is shaped whole, as if there were no fallback.
- A Greek word goes to the fallback whole when the face lacks any letter of it, and
  a sign keeps the marks and invisible characters after it.
- Beside a fixed-width face each fallback character takes one cell. A wide one is
  narrowed to fit and keeps its height; a narrow one is centred.
- The fallback has a medium, semi-bold and bold weight and a medium italic; a heavier
  italic leans the upright cut. The nearest weight is used.
- The face's own height and ascent set the line, so a fallback character never moves it.

What neither font has is drawn as the missing-glyph box, and `canvas.MissingUIGlyphs`
reports it for UI text.

### Emoji

An emoji is a picture, drawn in its own colours wherever text is: a label, a document,
a PDF. No emoji font is bundled. The pictures come from a `canvas.EmojiSource`, and
package `emoji` has the one that reads the machine's own: a browser draws the emoji on
a small canvas element that is read back, macOS and Linux have a font file
(Apple Color Emoji, Noto Color Emoji). A desktop program on Windows shows the
missing-glyph box, because the pictures there are layered outlines glimmer does not
read.

`mainwindow.NewMainWindow` installs `emoji.System()`, so a program with a window needs
nothing. A program without one calls `canvas.SetEmojiSource(emoji.System())` before it
measures text. `canvas.SetEmojiSource(nil)` turns emoji off, and a source of the host's
own takes their place; a window leaves either choice alone. Tests and shots have no
source unless they set one, so they do not depend on the machine's fonts. Nothing is
loaded before the first emoji is met, and text without one never asks.

`canvas.SplitFallback` gives each emoji a run of its own:

- An emoji is a character shown as one unless told otherwise (😀), a sign followed by
  U+FE0F, a flag, a keycap, and what skin tones and joiners make of them. It is one
  grapheme cluster, so carets, line breaks and ellipses never cut it.
- A sign that a font draws stays text: ✓, ™ and → change only when U+FE0F follows.
- What the source cannot draw is treated like any other character.
- `canvas.EmojiBoxFor` places it by the text size alone: 1.25 em of advance and a
  picture 1.15 em high, centred on the capitals. A line is therefore as wide in a
  browser as on a desktop or on paper, whatever the pictures look like.
- Beside a fixed-width face it takes one cell and is drawn small enough for it, as the
  fallback font's characters are, so columns stay columns.
- It is never slanted or tinted; the text colour gives only its opacity.

A PDF holds each picture once, with its transparency, and the characters behind it, so
they copy and search with the line.

Font metrics are DPI-aware. `render.SetUIScale` re-derives every metric so glyphs
rasterize at native physical resolution on high-DPI displays — crisp, not upscaled —
while logical sizing stays stable. `BaseEm` reports the UI-chrome base em the rest of
the framework measures against.

This is why widgets paint text through `SetLabel` / native text APIs rather than
hand-drawing glyphs: the render layer already handles faces, weights, scaling, and AA.

Single-line text bugs are fixed at the seam: `canvas.SingleLine` maps newlines to spaces rune for rune in every draw and measure path, and `TextInput.chromeWidth` owns the chrome width. When a symptom recurs across widgets, fix the shared primitive whose contract is broken, with a test at that layer, never per widget.

## Gradients

`render.Gradient` paints a linear gradient. The two-stop shorthand uses
`Start`, `End` and `Direction` ("vertical" default, "horizontal") and is
painted strip by strip exactly as before.

Multi-stop angled gradients use `Stops []GradientStop` and `Angle` (degrees,
CSS convention: 0 = to top, 90 = to right, 180 = to bottom). When `Stops` is
set, `Start`, `End`, `Direction` and the style's
`GradientStartToken`/`GradientEndToken` have no effect. Each `GradientStop`
has an `Offset` in [0, 1] and a `Color`.

Edge cases:

- One stop fills the whole area with that stop's colour.
- Offsets are clamped to [0, 1], then the stops are stably sorted by offset
  on a copy; the caller's slice is never changed, so out-of-order stops render
  as if sorted.
- Two stops at the same offset make a hard edge: positions before it take the
  earlier stop's side, positions at or after it the later stop's side.
- Before the first stop the first colour; after the last stop the last colour.
- The angle is normalised into [0, 360) with `math.Mod` (a negative result
  plus 360), so -90 paints as 270 and 450 as 90; NaN or an infinity paints
  as 180.

The rasterised layer is cached on size, the normalised stops and the
normalised angle, keyed per backend as other gradient layers are.

## The surface cache

Painting a widget's background and border every frame would be wasteful, so the render
layer caches them. `RenderBackgroundBorder` output is memoized by a key derived from
the style and size, with an LRU bound on the number of cached surfaces. Offscreen
surfaces are also clamped to `MaxSurfaceDim` per axis so an oversized widget — say a
long document inside a scroll container — can't blow Ebiten's texture allocator.

## Where it sits

The render layer holds the M3 state-layer opacities and the luminance-aware
interaction-state rules (`HoverColor`, `PressedColor`, `DisabledFill`,
`DisabledContent`) so both the theme and the display layer derive states from one
shared source — the theme can reference them without importing display. In the import
graph render is a leaf: theme depends on render, widgets depend on both, and render
depends only on Ebiten.

```
widgets ──▶ theme ──▶ render ──▶ Ebiten
```

## See also

- [Theme & tokens](theme-and-tokens.md) — the values that feed into these draw calls.
- [Variants & styles](variants-and-styles.md) — state layers and the
  `render.Style` that `RenderBackgroundBorder` paints.
- [Custom widgets](widgets/custom-widgets/index.md) — when you'll call these primitives
  yourself.
