# TimeField

Part of `datetime` — package overview: [../index.md](../index.md).

Segmented H/M(/S, AM/PM) input. `NewTimeField(id)`.

A field drawn through TextInput's frame, like every segmented field: the
frame draws the ring, label, helper and error row and every state; the
segments are its value area. Variants, sizes, API and behaviour are shared
with the other segmented fields — see [DateField](../date-field/index.md):

- **Variants:** `Outlined` (the default), `Filled`, `Bare` (the cell face,
  replacing the retired `Compact`) — `inputs.FieldVariantPairs()`.
- **Sizes:** the box is 40 / 24 / 48 at Medium / Small / Large. A TimeField is
  as tall as a DateField; it no longer adds a unit below the box.
- **API:** `Label`, `HelperText`, `ErrorText`, `Error`, `Required`, `Enabled`,
  `ReadOnly`, `Variant`, `Size`, read from the frame; the catalog registers
  `inputs.FieldSpecs`.
- **Read-only** allows focus and moving between segments but no typing,
  cycling or clearing; **disabled** takes no focus and dims the label, value
  and helper.

**Catalog fields:** `Value`, `Constraints`, plus the shared field specs `Label`, `HelperText`, `ErrorText`, `Variant`, `Size`, `Required`, `ValidationMessage`, `ValidateOn`, `Error`, `Enabled`, `ReadOnly`.

**Use when:** inline time entry without a clock popup.

Bindable output: `value` (`time.Time`) — read via `Value()`, subscribed via `SubscribeChanged`; a condition refs it as `<id>.value`.
