# ChipInput

`inputs.ChipInput` is a list of short values — email addresses, tags — shown
as removable chips followed by an inline text entry. Discussion uses it for
To and Cc.

It is a field: it draws through TextInput's frame, so it has a label in the
notch, helper and error rows, hover, and the frame's 2px focus and error rings.
Variants: the shared field set — Outlined (the default), Filled, Bare. States
(shots `docs/shots/chipinput-*`, light and `-dark`, 380px and 800px): empty,
with chips, focused while typing, invalid entry.

## Behaviour

- **Enter** or **comma** commits the typed text as a chip. Leaving the field
  with text typed commits it too, so a host that reads `Values()` from its own
  button sees what was typed.
- A press anywhere on the frame puts the caret in the entry: the whole field
  is the typing target, not the few pixels an empty entry measures.
- **Backspace** on an empty entry removes the last chip.
- Every chip has a ✕ that removes it.
- `SetValidator(func(string) error)` marks an entry it rejects — the frame's
  2px Error ring, the error text in the error row — and refuses to commit it;
  the text stays so it can be fixed, and the mark clears on the next edit.
- Values are trimmed; blank and repeated entries are dropped.
- **Read-only or disabled** hides the entry and every chip's ✕: nothing can be
  added or removed, so no control for it shows. Disabled also dims the chips.

The frame turns Primary and 2px while the entry is focused, takes its hover
outline while the pointer is anywhere over the field (a chip included), and
turns Error and 2px when an entry was refused. The entry paints no ring of its
own.

## Sizes

The chips are Small (24px). One row fits the 40px Medium and 48px Large box;
at **Small the box is 32**: one Small chip row plus `Space(1)` above and below,
the frame's content rule. The row is never shorter than a Small chip, so an
empty ChipInput is as tall as one with a chip and the field does not jump when
the first value is added; more rows grow the box. A 24px Small box cannot hold
a 24px chip clear of the 2px ring, and a smaller chip has no Material 3 or MUI
precedent.

## API

The shared field API: `SetLabel` / `Label()`, `SetHelperText` /
`HelperText()`, `SetError` / `Error()`, `SetErrorText` / `ErrorText()`,
`SetRequired`, `SetEnabled` / `Enabled()`, `SetReadOnly` / `ReadOnly()`,
`SetVariant` / `Variant()`, `SetSize` / `Size()`; the catalog registers
`inputs.FieldSpecs`. `ErrorText()` reports the authored text, never a refused
entry's message (the frame shows the refusal until the next edit). Its own:
`Values() []string`, `SetValues([]string)` (silent), `SetValidator`,
`SetPlaceholder`, `Invalid()`, `SubscribeChanged(func([]string))` — fires only
for user edits.

ChipInput implements the shared `Validator` — a required field rejects an empty
value — on the `ValidateAll` / `ValidateOn` / `ValidationMessage` rules in
[Field validation](../../../field-validation.md).

Anatomy ids: `<id>-field` (the TextInput frame, declared in
`chipinput.glimmer.go`), `<id>-row` (its content: a wrap row of the chips and
the entry, assembled in `wire()` and installed with `SetContent`), `<id>-text`
(the bare TextInput entry).
