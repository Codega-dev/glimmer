# Date & time

The `datetime` package is glimmer's date/time/duration editing family, modeled
on the MUI X date pickers. It speaks native Go types everywhere — you hand it and
read back `time.Time` and `time.Duration`, never a bespoke date struct.

The package groups into **fields** (typed segmented inputs), **pickers** (a field
plus a calendar/clock popup), **clocks**, and the **calendar**. The composite
pickers are four types — `DatePicker`, `TimePicker`, `DateTimePicker` and
`DateRangePicker` — each one type with a `Mode` field: **Static** (rendered in
place), **Desktop** (field + anchored popup), **Mobile** (field + modal dialog)
or **Auto** (Mobile below 600dp, Desktop above), each mirroring its MUI
counterpart. `NewDatePicker(id)` builds the Auto picker; `.WithMode(mode)` pins
a presentation. The per-mode constructors (`NewDatePickerDesktop(id)` and the
rest) are the long form of `NewDatePicker(id).WithMode(Desktop)` and paint
pixel-identically. All four share one generic `pickerShell[V]`.

[Widget reference](index.md) · [../index.md](../index.md)

## How values are interpreted

Each family documents how it reads a `time.Time`:

- **Date** widgets ignore the clock part; comparisons normalize to Y/M/D in the
  caller's location.
- **Time-only** widgets ignore the date part; commit emits a year-2 UTC sentinel.
  Use `IsSet` (not `IsZero`) to tell "selected" from the zero `time.Time` — a
  00:00 time would otherwise look unset.
- **DateTime** widgets keep the full moment, preserving the caller's location.
- **Duration** widgets use `time.Duration` directly.

Validation is shared: every widget embeds a `Constraints` struct (`Min`, `Max`,
plus `DisablePast` / `DisableFuture` / `ShouldDisable*` predicates) and runs
inputs through `DateOnly` / `TimeOnly` / `IsSet` before comparing. Locale is
global — `SetActiveLocale` / `ActiveLocale` control weekday/month names and
formats; `dates.go`, `format.go` and `validation.go` hold the shared
machinery. The locale itself (`Locale`, `LocaleEnglishUS`, the active-locale
pair, `Render` and the month/weekday localisers) lives in the leaf package
`timefmt`, which imports nothing from glimmer — the Tree's adaptive
time cells and the predicate's timestamp comparisons share it, so a date
parses and renders the same way everywhere.

> **TinyGo/WASM caveat:** TinyGo's WASM build strips the tz database, so
> `LoadLocation` silently returns UTC. Date-only and time-only widgets are
> immune; the DST-sensitive path is a `DateTimePicker` with a non-UTC location.
> Pre-resolve any timezone needs on the platform before passing values in.

## Fields

Typed segmented inputs: each part (year, month, day, hour, …) is an independently
editable segment with arrow-key increment, like the MUI field inputs.

- **[DateField](date-field/index.md)** — Keyboard-first segmented date input (DD/MM/YYYY sections). MUI X DateField.
- **[TimeField](time-field/index.md)** — Keyboard-first segmented time input. MUI X TimeField.
- **[DateTimeField](date-time-field/index.md)** — Keyboard-first segmented date+time input. MUI X DateTimeField.
- **[DurationField](duration-field/index.md)** — Segmented duration input over time.Duration (h/m/s sections). No direct MUI X counterpart.

## Pickers

A field paired with a calendar or clock surface. Each comes in Static / Desktop /
Mobile flavors plus a responsive auto-picker.

- **[DatePicker](date-picker/index.md)** — Date field with a calendar popup; responsive Desktop/Mobile flavor. MUI X DatePicker.
- **[TimePicker](time-picker/index.md)** — Time field with a clock popup; responsive Desktop/Mobile flavor. MUI X TimePicker.
- **[DateTimePicker](date-time-picker/index.md)** — Combined date+time field and popup; responsive Desktop/Mobile flavor. MUI X DateTimePicker.
- **[DurationPicker](duration-picker/index.md)** — Duration field with a stepper popup over time.Duration. No direct MUI X counterpart.

### Range pickers

Two-value pickers emitting a `Range` (`Start`, `End`) — or a `DurationRange` —
as their payload:

- **DateRangePicker** — `NewDateRangePickerStatic` (and `...StaticN(id, n)` for
  *n* visible months) / `Desktop` / `Mobile`, plus responsive
  `NewDateRangePicker(id)`. The underlying `Calendar` supports `RangeMode`.
- **TimeRangePicker** — `NewTimeRangePicker(id)`.
- **DateTimeRangePicker** — `NewDateTimeRangePicker(id)`.

**Use when:** capturing a start/end span (reporting windows, bookings).

## Clocks

- **[AnalogClock](analog-clock/index.md)** — Clock-face time selection — drag the hands to pick hours and minutes. MUI X TimeClock.
- **[DigitalClock](digital-clock/index.md)** — Single scrollable list of times at a fixed step. MUI X DigitalClock.
- **[MultiSectionDigitalClock](multi-section-digital-clock/index.md)** — Hour / minute / meridiem columns scrolled independently. MUI X MultiSectionDigitalClock.

## Calendar

- **[Calendar](calendar/index.md)** — Month grid with year/month navigation — the date-selection surface the pickers embed. MUI X DateCalendar.

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[DateRangePicker](date-range-picker/index.md)** — Start/end date pair with a two-month calendar; responsive flavor. MUI X DateRangePicker.
- **[DateTimeRangePicker](date-time-range-picker/index.md)** — Start/end moment pair for spans that cross days. MUI X DateTimeRangePicker.
- **[TimeRangePicker](time-range-picker/index.md)** — Start/end time pair sharing one popup. MUI X TimeRangePicker.
