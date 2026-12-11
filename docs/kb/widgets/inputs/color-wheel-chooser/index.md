# ColorWheelChooser

Part of `inputs` — package overview: [../index.md](../index.md).

The inline HSL editor: a `ColorWheel` above a labelled alpha track, H/S/L
steppers and a `Hex` field, all kept in sync. A thin composite — the wheel is the
single source of truth. `ShowAlpha=false` removes the alpha caption and track
entirely.

**Variants:** none. **Use when:** you want wheel + numeric entry inline (no modal);
it's the Custom tab of `ColorPickerDialog`.

## Variants

- [Default](default.md) - wheel with alpha, H/S/L inputs and hex field.
