# TextInput

Part of `inputs` — package overview: [../index.md](../index.md).

The single-line editable text field — and the shared editing engine `NumberInput`
and `ComboBox` embed (selection, drag, double-click, key-repeat, clipboard, word
nav all live here once). `NewTextInput(id)`. Every field-like widget draws
through this frame; `fld-composites` moves NumberInput, ComboBox, ColorField,
SpaceField and ChipInput onto it and `fld-datetime` the segmented date fields.

**Variants:** `TextInputOutlined` (the default — what a new field is), `TextInputFilled`
(a stated choice), `TextInputBare` (no idle chrome — for in-table cells).
(MUI's underline-only "standard" variant was deprecated and dropped; the enum
order is unchanged even though Outlined is the default.)

**Sizes:** one height per size — Medium 40 and Large 48 equal the button heights
of the same size (by construction, from the button's unit constants); Small is
the 24px dense box (`Space(fieldSmallHeightUnits)`), deliberately shorter than
the 32px Small button so a Small field sits inside a 32px table row and stacked
forms stay compact. Bare keeps its cell geometry (no floor): it is the
table-cell face, not a form field.

The label lives in the outline notch (Outlined, floated, centred on the top
border — the field reserves only the label's upper half above the border, so a
labelled field lines up with unlabelled neighbours) or inside the fill
(Filled). A labelled Small Filled field cannot hold two rows in its 24px box,
so its label is a fixed Caption row **above** the box (never floating, never
inside): label row 16 + box 24 = 40 overall. An unlabelled Filled field of any
size centres its value like Outlined. A field hosting a 24px chip row makes a
Small box 32 (24 + 2 × `Space(1)` — the general content rule, no chip special
case); 40 / 48 at Medium / Large where the floor already holds it.

**State table** (tokens per state; the body stays transparent in every Outlined
state, the page behind the field is the fill):

| state | Outlined ring | Filled fill | Filled underline | text / label |
|---|---|---|---|---|
| rest | 1px `Outline` | `SurfaceHigh` | 1px `OnSurfaceVariant` | value `OnSurface`, label `OnSurfaceVariant` |
| hover | 1px `OnSurface` | `SurfaceHigh` + `render.HoverColor` layer | 1px `OnSurface` | as rest |
| focused | 2px `Primary` | `SurfaceHigh` | 2px `Primary` | label `Primary` |
| error | 2px `Error` | `SurfaceHigh` | 2px `Error` | label `Error`, helper `Error` |
| read-only | 1px `OutlineVariant` (2px while focused) | `SurfaceHigh`, no hover layer | 1px `OutlineVariant` (2px while focused) | value full strength, label `OnSurfaceVariant` |
| disabled | 1px `OnSurface` at `DisabledContainerOpacity` | `SurfaceHigh` at `DisabledContentOpacity` (lighter than the ground) | 1px `OnSurface` at `DisabledContentOpacity` | label, value, placeholder, helper, counter and adornment icons at `DisabledContentOpacity` |

Read-only means no hover, no caret or editing — but the value stays selectable
and copyable at full strength behind a faint outline. Disabled means the
Material 3 dimming: a fill lighter than the page with content at the
disabled-content opacity. One is "look but don't touch", the other is "not
available".

**Use when:** any free-text entry. Rich props: floating `label`, helper/error
text, `Required`, `Multiline` with `MinRows`/`MaxRows`, a character counter
(`MaxLength` + `ShowCounter`), start/end adornments, and `ReadOnly` (user-facing
read-only) versus the unexported `typingOff` seam (a composer-owned trigger
that keeps the normal look and hover — used by ComboBox and ColorField). A
required field's label ends in an asterisk in the Error tone (the disabled tone
when disabled). `SetReadOnly` / `SetRequired` repaint.

**Layout and composer props** (catalog fields too): `Columns` (natural width in
characters), `SubmitOnEnter` (multiline Enter submits, Shift+Enter breaks), and
the Style flags composers set: `ContentInsetX`, `FloatLabel`, `SquareCorners`,
`StartAdornmentFlush`, `EndAdornmentFlush`.

**Adornment slots:** `StartAdornment` and `EndAdornment` are exported and stay assignable. The frame owns their parent link: the frame's own methods (`SetLeadingIcon` / `SetTrailingIcon`, and composites in the `inputs` package) link the widget at once, and a widget assigned straight to the field is linked at the frame's next Layout; a widget that leaves a slot is unlinked. The link is what keeps focus on the field after a click: a press on an adornment bubbles to the frame, and a focused part inside an adornment survives the dispatcher's stale-focus sweep. Icon and unit labels are hit-transparent (`Inert`), so a click on one puts the caret in the text.

**Password:** the built-in `Password` variant ([password.md](password.md)) pins `Type=Password` + `RevealToggle` for a masked field with an eye toggle; masked text cannot be copied or cut. The eye is a Small Icon Button in a Small field (16 square) and the Medium one otherwise, so a Small password field with its eye showing stays 24.

**One frame for every field:** `SetContent(w)` / `Content()` hosts a composer's
value area inside the frame — laid out between the adornments inside the
horizontal padding and centred vertically in the box (at least the size floor,
and content height + 2 × `Space(1)` so it never touches the ring),
drawn after the chrome, routed in `Children`, floating the label — while the
frame paints no text, placeholder or caret and sets `typingOff`. Focus stays
the host's: the host drives the focused ring with `SetFocused` from its own
focus handler. `SetContent` makes the frame the content's parent (and cuts the
link when the content is replaced or removed), so a focusable widget inside the
content keeps focus: the dispatcher drops focus from any widget whose parent
chain does not reach the root.

`FieldSpecs(frame, sync)` is the shared Label / HelperText / ErrorText fields
and Variant / Size / Required / Error / Enabled / ReadOnly features — one
source of names, labels, docs and defaults every field registers, with
`FieldVariantPairs()` the identical Outlined / Filled / Bare set for the
Variants tab.

**Overflow:** a single-line, unfocused field whose text (or placeholder) is
wider than its content box draws ellipsized and shows the whole string on
hover, through the shared overflow seam (`inputs/overflow.go`). The
ellipsis is a resting presentation only — focusing the field restores the raw
text with today's caret geometry, and typing never routes through the seam.
The ellipsis only appears when a parent grants less than the natural width:
`Measure` sizes as text (and placeholder) plus `chromeWidth`, which is read off
the same content box the draw path fits into, so a field laid out at its own
natural width always shows everything. Widgets that compose a trigger (ComboBox)
size through `chromeWidth` too; never re-add padding and adornment widths by
hand.

An Outlined field's body is transparent (`theme.OutlinedField`): it shows the
surface it sits on, and only the outline marks the field, in every state
(disabled too — the 38% border and text carry "disabled"). ComboBox, RichText
and Editor share the same chrome.

An Outlined field's floated label sits centred on the top border, so the field
reserves only the label's upper half above the border, not a full text row: a
labelled field lines up with unlabelled neighbours instead of sitting a row
low. The notch behind the label is a gap cleared out of the border in the
field's own layer, not a painted patch, so the parent shows through it (the
segmented date fields do the same).

A Filled field is the same height with or without a label at Medium and Large
(the label strip lives inside the fill: 4 / 14 / 16 / 6 = 40 at Medium, 8 /
14 / 16 / 10 = 48 at Large — top pad + Caption line + Body line + bottom pad,
at the default theme; the floated label's ink starts about 4px under the
fill's top edge at Medium and the value's line box ends 6px above the
underline); without a label the value is centred in that box. Adornments
centre on the value row, not the outer box; a start adornment taller than the
Body line (a 24px chip) moves the value row down just enough to clear the
floated label, growing the box by that much.

## Validation

A `Required` field may not be empty when checked: `Validate()` shows
"{Label} is required" (or "Required", or the field's `ValidationMessage`) as
the error, and `ValidateAll` checks every field of a page. See
[field validation](../../../field-validation.md).
