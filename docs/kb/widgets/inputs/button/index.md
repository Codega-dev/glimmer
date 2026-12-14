# Button

Part of `inputs` — package overview: [../index.md](../index.md).

The one button type; every M3/MUI button treatment is a **variant**, not a
separate widget. `NewButton(id, text)` returns a Text button, the quietest
treatment; Filled is a stated choice.

**Variants:** `Filled`, `Outlined`, `Elevated`, `Text`, `Tab`, `Icon`,
`Nav`, `Close` (set via `Variant` / `SetVariant`, or by name through `VariantName` for a
project-registered custom variant). **Size:** `Small` / `Medium` / `Large`
— Small 32 / Medium 40 / Large 48 px tall at the default grid.

**Use when:** the user triggers an action. Which variant, and label or icon
only, is decided by [Choosing a variant](#choosing-a-variant) below. Key props: `Checkable` + `Checked` for a
toggleable button, `Loading` (swaps the label for a spinner and blocks clicks),
`FullWidth` (without it a button keeps its label's width and sits at the
leading edge of a stacked layout; set it for a button that spans its region,
which keeps its label centred), `Tooltip` (the hover text; required on an icon-only button),
`SetStartIcon` / `SetEndIcon` — the `IconName` / `EndIconName` fields, with
`IconGap`, `IconSize` and `IconTint` — Label's own fields promoted to the
button (`Align`, `Wrap`, `Truncate`, `Typography`, `Editable`, `IconAbove`),
`Flat` (the icon-button tint-only treatment: no state-layer rect, no focus
ring), `SuppressTabIndicator` (skips a checked Tab variant's underline), and
`Menu` (a slice of `MenuItem`)
to make a click open a dropdown — a button styled as a combo. Subscribe to
clicks with `SubscribeClicked`.

A button centres its label (and start / end icons) as a group when it is
wider than its content, ellipsises when narrower, and a row that wants a
left-aligned label sets `Label.Align = TextAlignLeft`.

A Text button pads its label 12px on each side (the container variants pad
24px, 16px on the icon side). A disabled Filled button is an on-surface 12%
wash with a 38% label, and a checked Filled button an on-surface 16% wash.

## Choosing a variant

**Normative.** A button is two separate decisions: how loud it is (emphasis),
and whether it carries a label or only an icon (content). Decide each on its
own.

### How loud (emphasis)

1. At most one Filled button among the buttons that share a container. It is
   the action the user most likely wants there: a dialog's commit, a form's
   submit, a page's main create.
2. Everything else steps down. Outlined is for the alternative that matters
   beside a primary (Reject beside Approve). Text is for the rest: Cancel,
   Back, Close, secondary navigation, "Add condition" style rows, a labelled
   action repeated per row.
   A primary action with close alternatives is a Split ButtonGroup
   (`NewSplitButton`: one pill, a label segment and a chevron menu), not a
   Filled button beside a second menu button.
3. Elevated is for a button that floats over content, not for emphasis in a
   row.
4. A destructive or irreversible action is not Filled, unless confirming it is
   the sole purpose of the dialog it sits in.
5. Filled is always a deliberate choice — `NewButton` returns a Text button,
   the quietest treatment. A page with no obvious primary has no
   Filled button.

### Label or icon only (content)

| Icon only when | Keep the label when |
|---|---|
| the glyph is universally recognised (close, delete, edit, add, search, refresh, settings, copy, back, more, undo, redo, print, send) | no established glyph exists ("Create exception role") |
| the action repeats per row, card or list item | the action is consequential or irreversible (Approve, Reject, Deny, Withdraw, Unregister, Submit, Sign out) |
| it sits in a toolbar, a header or another dense command row | it is the primary action of its dialog, form or region |
| it is a toggle (pin, favourite, bold) | it is used rarely, so nobody learns the glyph |

6. Every icon-only button sets `Tooltip` to the verb it stands for.
7. Past three actions in one row, keep the most used and move the rest into an
   overflow menu: a Button with `Menu` items and the `more_vert` icon, or an
   IconDropdown.
8. A glyph typed as text ("×", "↑", "▾") is an icon button waiting to happen:
   use the icon.
9. If no obvious icon comes to mind within a few seconds, use a label.

### Who holds the verbs

glimmer defines no verb. The list of labels a host treats as icon-safe, and the
icon each maps to, is the host's data (garnish keeps it in its conformance
package). The table above gives examples, not a registry.

### Worked examples

- A header row "Approve / Reject / Unregister" becomes Approve Filled, Reject
  Outlined, and Unregister Text, or an item in the overflow menu.
- A list page's "Refresh" becomes an icon button with `Tooltip` "Refresh".

Reference points: Material 3 (one high-emphasis button per region; icon
buttons for compact, recognisable actions), MUI (the button default is the text
variant), Apple's interface guidelines (one or two prominent buttons per view),
Fluent and Carbon (one primary per layout; icon-only buttons need a tooltip),
Nielsen Norman Group (few icons are universally understood; label the rest).

## Alignment

An action sits on the edge or the axis of what it belongs to. An add-to-list
action sits at the list's leading edge. An alternative to a spanning primary
sits on the primary's axis — for example a centred "Use offline" under a
full-width "Sign in". Set `FullWidth` only for an action that spans its
region; without it, a button keeps its label's width at the leading edge.
