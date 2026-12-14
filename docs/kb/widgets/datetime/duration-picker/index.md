# DurationPicker

Part of `datetime` — package overview: [../index.md](../index.md).

Field + stepper surface. `NewDurationPicker(id, units...)`.

**Variants:** [`Picker`](picker.md) â€” the duration field with a scroll column per
unit beside it (the resting look). The unit columns are fixed at construction
(`units...`), so the variant pins nothing; it names the form and anchors
descendant styling.

**Catalog fields:** `Value`.

**Use when:** picking a duration with affordances beyond raw segment typing.
