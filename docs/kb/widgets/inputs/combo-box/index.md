# ComboBox

Part of `inputs` — package overview: [../index.md](../index.md).

A select drop-down (MUI Select). The trigger is TextInput's frame; the
expanded list is a Menu paper of dense rows that scrolls when tall.
`NewComboBox(id, options)`.

**Variants:** `ComboSelect` (read-only trigger, default), `ComboAutocomplete`
(editable, type-to-filter, commit only a listed option), `ComboFreeSolo`
(also commits arbitrary typed text) — set via `SetComboVariant`. Plus `Multiple`
(multi-select), an optional `GroupBy` (clusters options under headers), and a
`RenderValue` summariser. `SetOptionPairs` separates stored value from display
label. A click on the trigger of an open `ComboSelect` closes its list; where the
trigger is typed in, the click places the caret and the list stays. The field
variants are the shared set — Outlined (the default), Filled,
Bare — forwarded to the trigger.

**Use when:** choosing from a known set of options, optionally searchable.

**When typed text counts.** `Value()` and `Changed` follow commits, not keys. In
`ComboFreeSolo` typed text commits when the user is done with it: Enter with no
row highlighted, a click outside the open list, Tab, or leaving the field.
`ComboAutocomplete` takes a listed option only: dismissing its open list (a
click outside, Tab) adopts an exact match and otherwise puts the committed value
back. Escape on an open list abandons the typing in both; in `ComboFreeSolo` it
does so without a list too, and goes on to close the dialog. A host that must
follow every key, such as a dialog whose button waits for text, reads
`Trigger().Text()` and subscribes to `Trigger().SubscribeChanged`; one that
commits from a button calls `CommitPendingText` first.

**Validation.** ComboBox implements the shared `Validator` — a required field
rejects an empty selection — on the `ValidateAll` / `ValidateOn` /
`ValidationMessage` rules in
[Field validation](../../../field-validation.md).

**One frame, one state API.** The trigger is a `TextInput`, and the field API
forwards to it: `SetLabel` / `Label()`, `SetHelperText` / `HelperText()`,
`SetError` / `Error()`, `SetErrorText` / `ErrorText()`, `SetRequired` /
`Required()`, `SetEnabled` / `Enabled()`, `SetReadOnly` / `ReadOnly()`,
`SetVariant` / `Variant()`, `SetSize` / `Size()`. The catalog registers
`inputs.FieldSpecs` against the trigger, so the names, labels and defaults are
TextInput's. The `Fill`, `TextColor`, `BorderColor` and `BorderWidth` style
fields read and write through the `Fill()` / `SetFill()`, `TextColor()` /
`SetTextColor()`, `BorderColor()` / `SetBorderColor()` and `BorderWidth()` /
`SetBorderWidth()` pairs, which forward to the trigger's fields of the same
names, so an authored value draws.

**Read state.** At `core.AccessRead` (own or inherited) the selected option's text shows at full strength behind the faint `OutlineVariant` ring, no chevron paints, and no popup opens on a click anywhere on the trigger or on Space, Enter or the arrow keys; a caller-set `ReadOnly` is untouched and still applies when the widget returns to write.

**Inert combos hide their controls.** A disabled or read-only ComboBox never
opens — not from a click, a key (Down, Enter, Alt+Down, Space) or
`SetExpanded(true)` / `Open()` — and hides the trailing chevron, the clear ✕
and every chip's ✕: none of them can act, so none shows (the slot stays
reserved, so the value does not move). A read-only trigger keeps the frame's
read-only behaviour: its text can be selected and copied.

**Trigger:** `Size` (Small / Medium / Large) seats a dense combo in a toolbar,
and the resting trigger inherits the text-input ellipsis: an overflowing value
ellipsizes and hovers the whole string. Its natural width is the shown value
(or, when empty, the prompt) plus the trigger's `chromeWidth`, so a
content-sized host such as a filter popover grows to fit instead of
ellipsizing. With `ChipDisplay` the chips clip at the content box as before;
the hover names the full selection joined with ", " only while some chip is
actually hidden.

**Sizes.** The box is 40 at Medium and 48 at Large (the Medium and Large Button
heights); Select and Autocomplete are 24 at Small. A Multiple ComboBox whose
chips carry the selection is **32 at Small**: its value area holds 24px Small
chips, so it reserves one Small chip row plus `Space(1)` above and below (the
frame's content rule), with or without a chip, and does not jump when the first
value is added. A 24 box cannot hold a 24px chip clear of the 2px focus ring.

**Catalog fields.** Every property a page saves is a catalog field under its Go name ([how a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Besides the shared TextInput fields above: Fields `Value`, `Options`,
`OptionValues`, `Placeholder`, `Selected` (the single-select index) and
`Values` (the multi-select set); Features `ComboVariant`, `Multiple`,
`Clearable`, `SortOptions`, `ChipDisplay`, `CreateNew`, `OpenAbove`; Style
`Fill`, `TextColor`, `BorderColor`, `BorderWidth`, `MinWidth`, `RowHeight`.
`MinWidth`'s default is `Space(45)` of the active theme, 180 on the default
4px grid.

## Footer action

`SetFooterAction(label)` adds an optional action row pinned at the bottom of
the open list; `FooterAction()` reads the current label, and an empty label
removes the row (the default is none). `SubscribeFooterAction(fn)` runs `fn`
each time the row is activated and returns a cancel function.

The row stays in view below the scrolling options and below the create-new row
when both show. It is shown whatever is typed in the filter, including when no
option matches. A click, or Enter with the keyboard cursor on it (the arrow
keys reach it as they reach the create-new row), closes the list and publishes
once — without changing the value or the typed text, and without firing
`Changed` or `Select`. It is never an option: it does not appear in `Options`,
`Selection` or `Value`, and commit-on-blur ignores it. It uses the same tokens
and state layers as the create-new row, with a divider above it.

## Footer content

`SetFooterContent(w)` pins a widget at the bottom of the open list, below
the scrolling options and above the footer action row when both are set.
`FooterContent()` reads the current widget; nil removes it. The widget
shows regardless of the filter, including when no option matches. It is
not an option: it never changes the value or the typed text, never fires
`Changed` or `Select`, and a click inside it does not close the list.
The model picker's effort row is built on it.

The open list widens to show pinned content whole, past the width cap its rows
keep, so measure matters: content held in a `Container` needs a layout, or it
measures 0 and is squeezed to the trigger's width.

## Option list changes

`SetOptions` / `SetOptionPairs` keep the selection by value: when the list is
replaced, an option whose value still exists is reselected at its new index and
nothing publishes; a value that is gone clears the selection (`Selected = -1`
for single-select) and publishes one change event (and one `MultiChanged` for
multi-select). Multi-select keeps the values that survive and publishes once only
when the set shrinks. When nothing was selected before, `Selected` is only
clamped into range, so building with no options and filling them later keeps
working.

## Options as chips

A `ComboOption` is `{Value, Label, Detail, Icon, Tone, Chip}`. `Icon` is a
leading icon name: a plain option shows it ahead of its label in the dropdown
row. `Chip` draws the option as a status chip, `NewStatusChip(Label, Icon,
Tone)`; `Tone` is read only then (the zero value is neutral).

- **Chip rows.** When any option has `Chip`, the dropdown list takes a cell
  function that returns the chip for a chip option's row and the default cell
  for every other row (group headers, plain options, the create-new footer).
  Rows keep the list's height; the chip is left-aligned after the checkbox or
  check slot and vertically centred. The cursor, highlight, filtering,
  typeahead and sort still read the option's `Label`; commits are still the
  `Value`. A chip list is not sorted by the combo's own default: call sites that
  show a status column keep the order they were given.
- **Chip trigger.** A single-select ComboBox whose selected option has `Chip`
  shows it as one static chip in the trigger, with no text beside it; with
  nothing selected it shows its placeholder. A multi-select's picked chips take
  the option's tone and icon and stay deletable.
- **`RenderRow` wins.** When `RenderRow` is also set, it draws the rows and no
  chip row is installed: a host's own drawing is never overridden.

The Tree fills these fields from a column's `ValueIcons`; see
[value icons](../tree/value-icons.md).

## Data states

While the first answer from a bound source is outstanding, the closed
ComboBox shows an indeterminate progress ring and a skeleton bar in the
trigger, and the open list shows a single "Loading" row. A failed fetch
shows a compact error icon in the trigger — its hover text is the error
— and clicking it asks the source again. A failure never shows the
empty option list.
