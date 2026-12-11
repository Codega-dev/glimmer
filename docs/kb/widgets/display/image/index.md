# Image

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

Static or path-loaded image with object-fit scaling. Loads local, http(s)://,
and omni:// paths through a bound `files.FS`.

**Variants:** `Fit` — `FitContain` (default) / `FitCover` / `FitFill` /
`FitNone` / `FitScaleDown`; `Align` positions the image within slack/overflow
(`ImageAlignCenter` plus the eight edge/corner positions).

**Key props:** `Path` (via `SetPath`), `Fit`, `Align`, `AspectRatio`.
Constructor `NewImage(id, img)`.

**Use when:** photos, logos, or any raster content.

## Variants

- [Contain](contain.md) - whole image visible, letterboxed.
- [Cover](cover.md) - fills the box, crops overflow.
