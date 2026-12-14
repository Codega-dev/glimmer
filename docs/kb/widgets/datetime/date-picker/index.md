# DatePicker

Part of `datetime` — package overview: [../index.md](../index.md).

Field + `Calendar` popup. `NewDatePickerStatic` / `NewDatePickerDesktop` /
`NewDatePickerMobile`, or `NewDatePicker(id)` for the responsive auto-flavor.

**Variants:** [`Picker`](picker.md) — the date field with a calendar popup on
desktop and a modal dialog on narrow widths (the resting look). The catalog
registers the responsive `NewDatePicker`, which returns a wrapper, so the variant
pins nothing and names the form. `Static`, `Desktop` and `Mobile` are distinct
flavor types you construct in code, not catalog variants.

**Catalog fields:** `Value`.

**Use when:** picking a single date with a visual month grid.
