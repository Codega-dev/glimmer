# Label

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

Renders a single string, optionally with a leading and/or trailing icon. The
universal read-only display — it can format any scalar as text.

**Variants:** `Variant` selects a UI text-style preset
(`UITextStyleTitle` / `Subtitle` / `Body` / `Strong` / `Label` / `Caption` /
`Button` / `Overline` / `Placeholder`; `Inherit` is the no-override zero
value). `Align`
(`TextAlignLeft` / `Center` / `Right`) and `Truncate` (`TruncateNone` /
`TruncateEllipsis` / `TruncateWrap`) tune layout. A `TextAttr` overrides
`Variant` when set.

**Inherit is Body:** a label left at `Inherit` paints the theme's Body role,
through the default UI face — `theme.SetTheme` binds that face to Body (and
the small face to the Label role), so it measures and paints exactly as a
`Body` label and moves with `BaseFontSize`. A `TextAttr` that sets no
`FontSize` (an italic marker, a family override) resolves to Body's size too.
See [text units](../../../text-units.md#text-with-no-style).

**Key props:** `Text`, `Variant`, `Align`, `Wrap`, `Truncate`, `Editable`,
`IconName` / `EndIconName`, `IconSize`, `IconGap`, `IconTint`, `IconAbove`.

**Runs:** `Runs []LabelRun` carries mixed styles and colours in one paragraph
(code-only: no GLFM markup, no catalog field, no icons, no editing). Each run
has `Text`, `Strong`, `Italic`, `Underline`, an optional `Color` (a zero value
uses the label's text colour, or the link colour when `Link` is set; a token
colour resolves against the active theme at draw time) and an optional `Link`.
A label with runs always wraps, breaking only at newlines unless `Wrap` or
`TruncateWrap` is set, ignores `Text`, `Editable` and `SplitPrint`, draws no
icons, and supports selection/copy in rune offsets of the concatenated run
text. Link runs store their target here and activate per the label-link-runs
task. An empty slice leaves every other behaviour unchanged.
Constructor `NewLabel(id, text)`.

**Overflow:** with `TruncateEllipsis` the label fills the space it is given,
then ellipsizes — and hovering a dropped label shows the whole text in a
plain tooltip, through the shared overflow seam (`inputs/overflow.go`).
No caller wiring is needed. `Wrap` / `TruncateWrap` and `TruncateNone` never
offer the tooltip. `Align` and `Truncate` apply whatever the label's
`Variant` / `TextAttr`: a styled label measures, fits and aligns in the face
it paints in. With `TextAlignCenter` the leading icon, the text and the
trailing icon centre as one group in the padded bounds (the trailing icon
follows the text instead of pinning to the right edge); when the group does
not fit, the shift is 0 and the trailing icon owns the right edge as before.

**Use when:** any text — headings, captions, formatted field values.

**Edit value:** `SetEditValue(s)` installs an optional raw value the next
`BeginEdit` seeds its buffer from (`EditValue` / `HasEditValue` read it
back, `ClearEditValue` removes it). A label that never sets one edits
`Text`, as before. It is the seam that lets a host show a formatted value
but edit the underlying one — a tree cell displays `Oct 27, 2025` while
the edit box starts from the raw `2026-10-27T11:18:03.987023-04:00`, and
an unchanged commit writes the raw string back instead of the display
form. Setting it never repaints: it is a value seam, not styling.
