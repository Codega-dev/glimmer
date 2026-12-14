# DateTimeField

Part of `datetime` — package overview: [../index.md](../index.md).

Combined date + time segments. `NewDateTimeField(id)`. The default format is
DateField's short date and TimeField's 12-hour time joined ("5/28/2026
2:30 PM"); `SetFormat` changes it.

A field drawn through TextInput's frame, like every segmented field: the
frame draws the ring, label, helper and error row and every state; the date
and time segments are its value area. Variants, sizes, API and behaviour are
shared with the other segmented fields — see
[DateField](../date-field/index.md):

- **Variants:** `Outlined` (the default), `Filled`, `Bare` (the cell face,
  replacing the retired `Compact`) — `inputs.FieldVariantPairs()`.
- **Sizes:** the box is 40 / 24 / 48 at Medium / Small / Large, as tall as a
  DateField.
- **API:** `Label`, `HelperText`, `ErrorText`, `Error`, `Required`, `Enabled`,
  `ReadOnly`, `Variant`, `Size`, read from the frame; the catalog registers
  `inputs.FieldSpecs`.
- **Read-only** allows focus and moving between segments but no typing,
  cycling or clearing; **disabled** takes no focus and dims the label, value
  and helper.

**Catalog fields:** `Value`, `Constraints`, plus the shared field specs `Label`, `HelperText`, `ErrorText`, `Variant`, `Size`, `Required`, `ValidationMessage`, `ValidateOn`, `Error`, `Enabled`, `ReadOnly`.

**Use when:** inline entry of a full moment in time.

Bindable output: `value` (`time.Time`) — read via `Value()`, subscribed via `SubscribeChanged`; a condition refs it as `<id>.value`.
