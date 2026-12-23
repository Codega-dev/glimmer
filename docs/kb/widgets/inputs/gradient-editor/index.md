# GradientEditor

Part of `inputs` — package overview: [../index.md](../index.md).

Edits a linear `render.Gradient` as a sorted list of colour stops. Each stop
is a row: a swatch (clicking it opens the modal `ColorPickerDialog` for that
stop), an offset field (0–100%), and a remove button. An **Add stop** button
inserts a midpoint stop between the last two; the remove buttons hide while
only the two-stop shorthand remains. Beside the Vertical/Horizontal shortcuts
sits an angle field (0–359°, wrapping), all above a live preview.

It is exactly as expressive as `render.Gradient` (linear, any number of
stops, any angle) and reads/writes the classic two-stop `Start`/`End` +
`Direction` shorthand whenever the state is one. MUI has no gradient control;
this is glimmer's own.

**Use when:** editing a linear gradient (e.g. a background fill).

**Structure:** the stop rows container, the add button, the direction choices
and the angle field are declared in `gradient_editor.glimmer.go` (`Build()`);
the custom-drawn preview and the per-stop rows join in `wire()`, with clicks,
sorting and sync in Go.

## Variants

- [Default](default.md) - stop rows with add/remove, angle, direction and preview.

---