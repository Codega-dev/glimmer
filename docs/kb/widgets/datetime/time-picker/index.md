# TimePicker

Part of `datetime` — package overview: [../index.md](../index.md).

Field + clock. `NewTimePickerStatic` / `Desktop` / `Mobile` (each with a
`...Kind(id, ClockKind)` variant to choose 12h/24h), or `NewTimePicker(id)`.

**Variants:** [`Picker`](picker.md) — the time field with a clock popup on desktop
and a modal dialog on narrow widths (the resting look). The catalog registers the
responsive `NewTimePicker`, which returns a wrapper, so the variant pins nothing
and names the form. `Static`, `Desktop` and `Mobile` are distinct flavor types you
construct in code, not catalog variants.

**Card:** every static picker sits in one rounded card — the shell paints the
card, the header takes its top corners, and the clock body sits one inset from
its edges.

**Catalog fields:** `Value`.

**Use when:** picking a single time of day.
