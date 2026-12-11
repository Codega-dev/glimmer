# GradientEditor

Part of `inputs` — package overview: [../index.md](../index.md).

Edits a linear `render.Gradient`: two selectable stops (Start/End), a
Vertical/Horizontal direction toggle, a live preview, and an inline
`ColorWheelChooser` for the selected stop. Self-contained (no modal).

**Variants:** none — it is exactly as expressive as `render.Gradient` (linear, two
stops). MUI has no equivalent; this is glimmer's own.

**Use when:** editing a two-stop linear gradient (e.g. a background fill).

**Structure:** the toggle, rows, and layout are declared in
`gradient_editor.glimmer.go` (`Build()`); the custom-drawn preview and the
per-stop swatches join in `wire()`, with clicks and sync in Go.

## Variants

- [Default](default.md) - start/end swatches with direction and preview.

---
