# Image

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

Static or path-loaded image with object-fit scaling. Loads local, http(s)://,
and omni:// paths through a bound `files.FS`.

**Variants:** `Fit` — `FitContain` (default) / `FitCover` / `FitFill` /
`FitNone` / `FitScaleDown`; `Align` positions the image within slack/overflow
(`ImageAlignCenter` plus the eight edge/corner positions).

**Key props:** `Path` (via `SetPath`), `Fit`, `Align`, `AspectRatio`,
`Loading` (shows the loading placeholder). `Variant()` / `SetVariant` read and
write `Fit`, so the catalog lists that property once, as `Fit`.
Constructor `NewImage(id, img)`.

**Corner radii:** `SetCornerRadii(render.Corners)` / `CornerRadii()` clip the
painted source to a per-corner rounded shape; zero corners mean square, and a
setting that changes nothing is a no-op. A Card's full-bleed media band rides
this to take the card's top corners; the error and empty placeholders follow
the same radii.

**Use when:** photos, logos, or any raster content.

## Variants

- [Contain](contain.md) - whole image visible, letterboxed.
- [Cover](cover.md) - fills the box, crops overflow.
