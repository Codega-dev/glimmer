# DateRangePicker

Part of `datetime` — package overview: [../index.md](../index.md).

Start/end date pair with a two-month calendar; responsive flavor. MUI X DateRangePicker.

**Variants:** [`Picker`](picker.md) — start and end date fields with a two-month
calendar popup on desktop and a modal dialog on narrow widths (the resting look).
The catalog registers the responsive `NewDateRangePicker`, which returns a
wrapper, so the variant pins nothing and names the form. The Static, Desktop and
Mobile flavors are distinct types you construct in code, not catalog variants.

**Fields:** the Desktop flavor holds two `DateField`s ("Start", "End"), the
Mobile flavor one summary `DateField`; each is drawn through TextInput's frame
(see [DateField](../date-field/index.md)). `SetVariant` / `Variant()`,
`SetSize` / `Size()`, `SetEnabled` / `Enabled()` and `SetReadOnly` /
`ReadOnly()` apply to every field the picker holds — both flavors of the
responsive picker — and each field keeps its own label. The catalog carries
the matching `Variant`, `Size`, `Enabled` and `ReadOnly` features, taken from
`inputs.FieldSpecs` (the same names and option lists as every field). A
disabled or read-only Mobile summary field does not open its dialog. A Static
picker holds no field. `TimeRangePicker` and `DateTimeRangePicker` have the
same four setters over their two fields.

**Catalog fields:** `Value`; features `PickerMode`, `Calendars`, and the shared `Variant`, `Size`, `Enabled`, `ReadOnly`.

**Behaviour:** a Static picker opens on the value's month — `SetValue` moves
the calendars to the range's start month, staggered one month per calendar,
while user picks never move the view.

**Responsive row (Desktop):** the two fields share one row with a `Space(2)`
gap, in three arrangements. Wide (room for both natural widths plus the
gap): side by side at their natural widths, as before. Narrower: both fields
split the row equally with the gap kept, down to the width each field needs
to show its longest value (its placeholder pattern plus its own padding and
icons, derived from the field). Narrower still (below two such minimums plus
the gap): End stacks under Start with the same gap, each as wide as the
picker. `Measure` reports the arrangement chosen for the given `MaxW` (the
side-by-side size with no `MaxW`); the picker's minimum width is one field's
minimum. `TimeRangePicker` and `DateTimeRangePicker` use the same row.

## Toolbar

`WithMode(datetime.Toolbar)` (the catalog's `PickerMode` feature, label
`Mode`, and the `Toolbar` builtin variant, which pins it) presents the picker
as one button. The `Picker` builtin pins `PickerMode = Auto`. `Toolbar` is the
range picker's presentation only: `DatePicker`, `TimePicker` and
`DateTimePicker` build Desktop for it. Read the presentation through
`PickerMode()` and rebuild through `SetPickerMode()` (which calls `WithMode`).

**Anatomy.** The face is an Outlined, Small `Button` with a `calendar_today`
start icon, the label, and an `expand_more` chevron in the trailing slot at the
button's normal end padding. Clicking it, or Enter / Space / Down on it, opens a
popover a `Space(1)` below the trigger, aligned to its leading edge. The popover
body is a Plain container with `Space(3)` inner padding and gap: a top row
(a vertical Navigation `ButtonGroup` rail of Text, Small members, a 1px
`OutlineVariant` divider, and the Static two-calendar picker), a full-width
divider, and a footer with the muted summary ("Oct 29 – Nov 27, 2026 · 30
days", inclusive) on the leading side and Cancel (Text) and Apply (the one
Filled button), Small, `Space(2)` apart.

**Label rule.** The trigger shows the label of the first shortcut whose range
(for `Now`) equals the value, else the dates ("Oct 29 – Nov 27, 2026"; both
years when they differ; one date when start equals end), else "Select dates".

**Shortcuts.** `DateRangePicker.Shortcuts` is the rail; nil means
`ToolbarShortcuts()`: Today, Last 7 days, Last 30 days, This quarter, Custom
range…. `ShortcutThisQuarter()` is the calendar quarter containing now;
`ShortcutCustom()` has a nil `Range`: picking it selects nothing and hands focus
to the calendars. `DefaultShortcuts()` lists eleven. Set `Shortcuts` before the
first open; other modes do not read it. `Now` (nil = `time.Now`) is the
reference time of the shortcuts.

**Draft and Apply.** Opening copies the value into the draft. A rail pick or a
calendar pick changes only the draft; the calendars, the summary and the rail
highlight follow it (the shortcut equal to the draft, else Custom range…). Apply
(enabled once the draft is a complete range) commits, updates the trigger,
publishes `Changed` once, closes the popover and returns focus to the trigger.
Cancel, Escape and a click outside close without committing.

**Keyboard.** On open, focus is on the active rail member. Up / Down move to
the previous / next member and apply it to the draft. Tab / Shift+Tab cycle
rail, first calendar, second calendar, Cancel, Apply and back inside the
popover. Escape cancels from anywhere in it; Enter on Apply commits.

**Picker settings.** `SetEnabled(false)` disables the trigger; `SetReadOnly`
stops it opening while it still shows the value. `SetVariant` and `SetSize` do
not apply: the trigger is always the toolbar look. `WithMode` (and
`SetPickerMode`, which calls it) keeps these settings.

```go
p := datetime.NewDateRangePicker("period").WithMode(datetime.Toolbar)
p.SetValue(datetime.ShortcutLast30Days().Range(time.Now()))
p.SubscribeChanged(func(r datetime.Range) { /* Apply committed r */ })
```
