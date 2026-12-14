# AnalogClock

Part of `datetime` — package overview: [../index.md](../index.md).

A clock face you drag to set hours/minutes(/seconds). `NewAnalogClock(id)`;
`Views` selects which of `ClockHours` / `ClockMinutes` / `ClockSeconds` are
reachable (default hours + minutes).

**Variants:** one per component the hand edits — [`Hours`](hours.md) (the resting
look), [`Minutes`](minutes.md) and [`Seconds`](seconds.md). Each pins `Variant`
(the component selector); `AMPM`, the AM/PM toggle under the face, stays an
instance setting. A composite `TimePicker` cycles the component itself after each
commit, so the variant names where the clock starts, not where it stays.

**AM/PM toggle:** a horizontal [Segmented ButtonGroup](../../inputs/button-group/index.md)
at `Small` (32px rows) centred `Space(1.5)` below the face, so the clock
measures `ClockFaceSize + 2×Space(1.5) + Space(8)` (300px at the default
theme), and at least as wide as the group. A grant smaller than that keeps
the toggle inside the clock (capped at the grant, the segments squeeze). It is a real widget — it owns hover, focus and the Button text
style — and drives the value through `toggleMeridiem`, re-synced silently
with `SetActive` whenever the value changes. Hidden with `AMPM = false`,
when the clock measures exactly `ClockFaceSize`.

**Catalog fields:** `Value`; features `Variant`, `AMPM`, `Views`, `MinutesStep`, `SecondsStep`, `Min`, `Max`, `DisablePast`, `DisableFuture`.

**Use when:** touch-friendly time selection, or the body of a TimePicker.
