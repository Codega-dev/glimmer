# Calendar

Part of `datetime` — package overview: [../index.md](../index.md).

The month-grid primitive every date picker is built on. `NewCalendar(id)`.
`Views` controls which of `ViewDay` / `ViewMonth` / `ViewYear` the header toggle
cycles (defaults to day-only); `DisplayWeekNumber` adds an ISO-week column;
`Decorations` (a `DayDecorationMap`) supplies per-day badges/dots/tooltips;
`RangeMode` turns it into a start/end range selector. Embeds `Constraints` for
disabled days.

**Variants:**

- [`Standard`](standard.md) — single-date day grid under a month/year header
  (the resting look).
- [`WeekNumbers`](week-numbers.md) — adds the ISO week-number column; pins
  `DisplayWeekNumber` because the column is part of the shape.
- [`Range`](range.md) — picks a start and an end date and tints the days between;
  pins `RangeMode` because it is a selection model, not a look.

`FixedWeekRows` (default 6, so the grid never reflows between months) is an
instance setting on every variant.

**Catalog fields:** `Variant`, `Views`, `OpenTo`, `DisplayWeekNumber`, `FixedWeekRows`, `RangeMode`, `Min`, `Max`, `DisablePast`, `DisableFuture`.

**Use when:** you need a standalone month view, or are composing a custom picker.
