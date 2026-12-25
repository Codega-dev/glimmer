# Slider

Part of `inputs` — package overview: [../index.md](../index.md).

A draggable value selector mirroring MUI's Slider. `NewSlider(id)`.

**Variants:** continuous (default) or discrete (`Step` > 0); single or dual-handle
range (`Range`); track fill `SliderTrackNormal` / `Inverted` / `False`; optional
tick `Marks` (manual or `MarksAuto`); a value-label bubble (`ValueLabelDisplay`:
off / on / auto; catalog field `ValueLabel`). A `Range` slider's upper handle
is `Value2` (`SetValue2`). Horizontal (default) or vertical orientation.

**Use when:** picking a number within a known range where the magnitude is visible.

Bindable output: `value` (float64) — read via `Value()`, subscribed via `SubscribeChanged`; a condition refs it as `<id>.value`.

**Read state.** At `core.AccessRead` (own or inherited) the filled track and value label show at full strength but the thumb is not drawn, and drags, clicks, keys and hover change nothing and fire no change event; a disabled slider that is also read looks disabled.

---

## Variants

- [Continuous](continuous.md) - free-moving handle, no steps or marks.
- [Discrete](discrete.md) - snaps to steps with auto tick marks.
