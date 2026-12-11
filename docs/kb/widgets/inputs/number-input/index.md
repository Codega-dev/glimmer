# NumberInput

Part of `inputs` — package overview: [../index.md](../index.md).

A numeric editor wrapping a `TextInput` plus optional increment/decrement
affordances. `NewNumberInput(id)`.

**Variants:** Style — `NumberInputPlain` (default, bare numeric field, no
stepper), `NumberInputSpinner` (square −/+ buttons flanking the field),
`NumberInputAdornment` (+/- stacked inside the field's right edge). The field
variants are the shared set — Outlined (the default), Filled, Bare — and Size
is Small / Medium / Large, both forwarded to the frame.

**Use when:** entering a number. Drives the value through typing, the spinner, the
mouse wheel (when hovered), or arrow keys (when focused); clamps to `[Min, Max]`
and auto-flips the error state on out-of-range input.

**Validation.** NumberInput implements the shared `Validator` — a required field
rejects an empty value and an out-of-range one fails — on the `ValidateAll` /
`ValidateOn` / `ValidationMessage` rules in
[Field validation](../../../field-validation.md).

**One frame, one state API.** NumberInput draws through TextInput's frame and
keeps no copy of the field state: `SetLabel` / `Label()`, `SetHelperText` /
`HelperText()`, `SetError` / `Error()`, `SetErrorText` / `ErrorText()`,
`SetRequired` / `Required()`, `SetEnabled` / `Enabled()`, `SetReadOnly` /
`ReadOnly()`, `SetVariant` / `Variant()` and `SetSize` / `Size()` all read and
write the embedded frame, and the catalog registers `inputs.FieldSpecs`, so the
names, labels and defaults are TextInput's. The out-of-range message ("Must be
between Min and Max") feeds the frame's error text when no text is authored.
The frame paints the helper / error row once, under the box — in the Spinner
style between the two buttons, as MUI does.

**Steppers show, hide or dim.** A read-only or disabled field hides its
steppers: the Spinner buttons go and the field spans the whole width; the
Adornment column leaves the end slot, so the value runs to the padding.
Otherwise each step button is enabled unless the value sits at its own limit:
at Max only + dims, at Min only − (the dimmed glyph is the Icon variant's
disabled colour, lighter than the resting one in both themes).

**Sizes.** The box is the frame's: 40 at Medium and 48 at Large (the Medium and
Large Button heights) and 24 at Small. The Spinner buttons are squares of the
box height (24 / 40 / 48) and take the Icon Button Size matching the field
Size; the Adornment column measures the box, so a Small Adornment NumberInput
is 24 with 10px chevrons. No stepper makes the field taller than its frame.

---
