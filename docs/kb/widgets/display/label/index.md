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
text. An empty slice leaves every other behaviour unchanged.
Constructor `NewLabel(id, text)`.

**Link runs:** a run with both non-empty `Text` and non-empty `Link` is an
activatable link stop; a run with empty `Text` is not a stop, and a run with an
empty `Link` is plain text. `SubscribeLinkActivated(fn func(core.LinkTarget))
func()` receives the classified target (`core.ClassifyLink` of the run's
`Link`) once on each activation, and the href is then routed the way `Link`
routes its href (app URLs through `nav.Open`, web schemes to the browser,
anchors and internal slugs left to subscribers). A left-button press and
release on pieces of the same link run activates it; a press on one link run
released on another, on plain text, or a right/middle click activates nothing.
On a Selectable label a drag that leaves a non-empty selection selects text
and activates nothing; a click that leaves the selection empty activates. A
link run broken across lines is one stop — every piece draws the focused
outline and any piece activates it.

A label with at least one link run is `Focusable` with `SkipTabStop` false, so
it joins the Tab order; when link runs are added the label records the
`Focusable` and `SkipTabStop` values it had just before and restores exactly
those when the link runs go away. A label already focusable and in the Tab
order (such as a `Link`) is left untouched whatever its `Runs`. Gaining focus
focuses the first link run — also when entered with Shift+Tab, because
`core.FocusEvent` carries no direction. Tab moves to the next link run and
marks the key handled; Tab on the last link run is left unhandled so the
dispatcher moves focus on, and Shift+Tab mirrors this toward the first. Enter
and Space activate the focused link run. Losing focus clears the focused run,
and assigning a new `Runs` slice resets it to the first link run. While the
label has focus, each piece of the focused link run draws a 1 px outline in
`Tokens.Primary` (outline only, no fill). On a Selectable label the link keys
are checked before the selection's own key handling. A non-Selectable label
with link runs installs its own mouse, key and focus handlers.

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
