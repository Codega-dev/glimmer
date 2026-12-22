# DateField

Part of `datetime` — package overview: [../index.md](../index.md).

Segmented Y/M/D input. `NewDateField(id)`. Type each part of the date; the
calendar popup is opt-in through `DatePicker`.

## A field, drawn through TextInput's frame

`DateField`, `TimeField` and `DateTimeField` are fields. Each holds a
`TextInput` frame (`<id>-frame`) and paints nothing of its own: the frame
draws the ring, the label in the notch (Outlined) or inside the fill (Filled),
the helper and error row, and the hover, focus, error, read-only and disabled
looks of the [TextInput state table](../../inputs/text-input/index.md). The
segments are the frame's `SetContent` value area (`<id>-segments`): one Body
line, measured at the widest text each segment can paint. A segmented field
beside a TextInput with the same label, helper and Size draws the same pixels
outside the value.

**Variants:** the shared field set, `inputs.FieldVariantPairs()`, the same
list TextInput, ComboBox, NumberInput, ColorField and ChipInput ship:

- `Outlined` — the default: outlined box, the label in the notch.
- `Filled` — tinted fill with an underline, the label inside the fill.
- `Bare` — the cell face for a table cell or a chip segment: no border, label
  or supporting row, and the frame's 2px ring only when focused or in error.
  It replaces the retired `Compact`; `UseCellVariant()` selects it.

**Sizes:** the frame's one height per Size — the box is 40 at Medium and 48 at
Large (the Button heights) and 24 at Small, the dense field box, with the
segments' Body line centred in it (4 / 4 at Small). A labelled Outlined field
adds the label's upper half above the box; a labelled Small Filled field keeps
its Caption label row above the 24 box. `TimeField` and `DateTimeField` are
exactly as tall as `DateField`.

## API

The shared field API, every accessor reading and writing the frame:
`SetLabel` / `Label()`, `SetHelperText` / `HelperText()`, `SetErrorText` /
`ErrorText()`, `SetError` / `Error()`, `SetRequired` / `Required()`,
`SetEnabled` / `Enabled()`, `SetReadOnly` / `ReadOnly()`, `SetVariant` /
`Variant()`, `SetSize` / `Size()`. The catalog registers `inputs.FieldSpecs`
(Label, HelperText, ErrorText; Variant, Size, Required, Error, Enabled,
ReadOnly) — there is no `Disabled` feature and no `Bare` style field.
Validation drives `Error`: a value outside the constraints shows the Error
ring on the next edit, an incomplete one does not. `DateField`, `TimeField`
and `DateTimeField` also implement the shared `Validator` — a required field
rejects an empty value, a partially or impossibly filled one fails with the
temporal text — on the `ValidateAll` / `ValidateOn` / `ValidationMessage`
rules in [Field validation](../../../field-validation.md).

Its own: `SetValue` / `Value()`, `Clear()`, `SetFormat`, `SetConstraints` /
`Constraints()`, `SetLocation`, `SubscribeChanged`, `SubscribeError`.

## Behaviour

- The field is the focus stop: it takes the keys and the typed text, and a
  click on a segment (in any variant or Size) focuses that segment.
- **Read-only** refuses typing, Up / Down cycling and Backspace / Delete
  clearing, keeps the value at full strength behind the faint OutlineVariant
  ring, and does not hover. The field has no free-text selection model, so
  read-only allows focus and moving between segments (click, Tab, Left /
  Right) only — the segments are not editable.
- **Disabled** takes no focus and no input; the frame dims the label, the
  value and the helper row, which stays.
- A day that does not exist in its month is an error and clears the value, never rolled over.

**Catalog fields:** `Value`, `Constraints`, plus the shared field specs `Label`, `HelperText`, `ErrorText`, `Variant`, `Size`, `Required`, `ValidationMessage`, `ValidateOn`, `Error`, `Enabled`, `ReadOnly`.

**Use when:** you want inline date entry without a popup calendar.

Bindable output: `value` (`time.Time`) — read via `Value()`, subscribed via `SubscribeChanged`; a condition refs it as `<id>.value`.
