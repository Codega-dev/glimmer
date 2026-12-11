# ColorField

Part of `inputs` — package overview: [../index.md](../index.md).

The framework's colour-property editor: an M3 text field whose leading adornment
is a clickable swatch followed by a fixed "#" prefix. `NewColorField(id)`. Clicking
the swatch opens the `ColorPickerDialog`; the hex digits are editable inline.

**Variants:** the shared field set — Outlined (the default), Filled, Bare (the
tree-cell face `UseCellVariant` picks) — registered from `FieldVariantPairs()`.
`ShowAlpha` toggles the 8-digit RRGGBBAA mode; it can bind to a theme **token**
instead of a literal.

**Use when:** editing a `color.RGBA` property — this is what a host inspector
drops for every colour field.

**One frame, one state API.** ColorField draws through TextInput's frame and
forwards the field API to it: `SetLabel` / `Label()`, `SetHelperText` /
`HelperText()`, `SetError` / `Error()`, `SetErrorText` / `ErrorText()`,
`SetRequired` / `Required()`, `SetEnabled` / `Enabled()`, `SetReadOnly` /
`ReadOnly()`, `SetVariant` / `Variant()`, `SetSize` / `Size()`. The catalog
registers `inputs.FieldSpecs`, so the names, labels and defaults are
TextInput's.

**Read-only and disabled.** Neither can change the value, so the swatch opens no
picker and the hex text is not editable; a read-only field keeps the text
selectable and copyable, a disabled one paints the frame's disabled tones. The
swatch still shows the colour: it is the value, not only a control.

**Sizes.** The 18px swatch fits every box: 24 at Small, 40 at Medium and 48 at
Large (the Medium and Large Button heights).

**Structure:** the hex input is declared in `color_field.glimmer.go`
(`Build()`); the leading swatch-plus-`#` adornment is assembled in `wire()`
because `TextInput.StartAdornment` is a single-widget slot outside the
document model. Behaviour (subscriptions, picker, token binding) is all Go.
