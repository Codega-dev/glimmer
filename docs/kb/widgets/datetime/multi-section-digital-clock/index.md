# MultiSectionDigitalClock

Part of `datetime` — package overview: [../index.md](../index.md).

Side-by-side hour / minute / (AM-PM) columns. `NewMultiSectionDigitalClock(id)`.
Every column — hours, minutes, seconds and the AM/PM column — is a vertical
[Segmented ButtonGroup](../../inputs/button-group/index.md) at `Medium`
(40px rows); hour / minute / second groups ride inside scrolling
`Container`s while the two-member AM/PM group stays unscrolled, centred
vertically beside them at its own measured height. Each column is
`DigitalClockSectionWidth` (56px) or, when wider, what its group needs: the
widest member plus the scrollbar gutter for a scrolled column (70px at the
default theme), the widest member alone for the AM/PM column (65px). A grant
narrower than the clock's measure shrinks the columns proportionally and the
segments squeeze to them; no column is laid out past the clock. Each column scrolls with
the wheel or scrollbar and opens centred on the selected time; re-clicking
a selected row keeps it selected (`AllowNone` stays false).

**Variants:**

- [`Hour24`](hour24.md) — hour and minute columns on a 24-hour day (the resting
  look); the default, so the inspector shows every field.
- [`Hour12`](hour12.md) — hours 1-12 with an AM/PM column; pins `AMPM` because the
  extra column is part of the shape.
- [`WithSeconds`](with-seconds.md) — adds a seconds column; pins `WithSeconds` for
  the same reason.

**Catalog fields:** `Value`; features `AMPM`, `WithSeconds`, `Steps`, `Min`, `Max`, `DisablePast`, `DisableFuture`.

**Use when:** precise time entry with column-by-column selection.
