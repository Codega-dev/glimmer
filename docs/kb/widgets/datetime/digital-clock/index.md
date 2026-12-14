# DigitalClock

Part of `datetime` — package overview: [../index.md](../index.md).

A scrollable column of selectable times. `NewDigitalClock(id)`. The column
is a vertical [Segmented ButtonGroup](../../inputs/button-group/index.md)
at `Medium` (40px rows) inside a scroller; it opens centred on the selected
time and re-clicking the selected time keeps it selected (`AllowNone` stays
false). The clock owns its width hint: `DigitalClockMinWidth` (88px) or, when
wider, the group's widest member plus the scrollbar gutter (106px at the
default theme for "12:00 AM"), so no time label sits under the scrollbar.

**Variants:**

- [`Hour12`](hour12.md) — one list of times with an AM/PM suffix (the resting
  look).
- [`Hour24`](hour24.md) — the same list on a 24-hour day.

Each pins `AMPM`, because the clock format rewrites every entry's label. The step
(`StepMinutes`, default 30) and `SkipDisabled` stay instance settings; both
rebuild the list when changed.

**Catalog fields:** `Value`; features `AMPM`, `StepMinutes`, `SkipDisabled`, `Min`, `Max`, `DisablePast`, `DisableFuture`.

**Use when:** picking from discrete time slots (e.g. appointment times).
