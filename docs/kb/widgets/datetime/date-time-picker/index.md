# DateTimePicker

Part of `datetime` — package overview: [../index.md](../index.md).

Field + calendar + clock. `NewDateTimePickerStatic` / `Desktop` / `Mobile`
(plus `...Kind` variants), or `NewDateTimePicker(id)`.

**Variants:** [`Picker`](picker.md) — the combined date-and-time field with a
popup on desktop and a modal dialog on narrow widths (the resting look). The
catalog registers the responsive `NewDateTimePicker`, which returns a wrapper, so
the variant pins nothing and names the form. `Static`, `Desktop` and `Mobile` are
distinct flavor types you construct in code, not catalog variants.

**Card:** the Static picker sits in the same rounded card as the other static
pickers — the shell paints it, the header takes its top corners, and the
Calendar+clock row sits flush inside it as a Plain container.

**Catalog fields:** `Value`.

**Use when:** picking a full date-and-time moment.

**Behaviour:** the Static toolbar header reads "Thu, May 28, 2:30 PM" by
default, set per locale through `timefmt.Locale.DateTimeHeaderLayout`, not
the ISO field format.
