# ProgressBar

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

The progress indicator — a linear bar or a circular ring, determinate or
indeterminate. MUI's `LinearProgress` and `CircularProgress` unified into one
widget.

**Variants:** `Shape` — `ProgressLinear` (default) / `ProgressCircular`;
`Variant` (colour role) — `ProgressDefault` / `Error` / `Warning` / `Success` /
`Info`.

**Key props:** `Value` (0..1), `Indeterminate`, `Buffered` + `ValueBuffer`
(linear), `BarHeight` (linear track height, default 4), `Size` / `Thickness` /
`Rounded` (circular), `Color` (a literal `color.RGBA` that overrides the
variant fill when its alpha is non-zero). Constructor
`NewProgressBar(id)`.

**Use when:** determinate task progress or an indeterminate busy spinner.

## Variants

- [Linear](linear.md) - determinate bar, optional buffer segment.
- [Indeterminate](indeterminate.md) - looping bar for unknown duration.
- [Circular](circular.md) - ring spinner or determinate arc.
