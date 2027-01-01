# Menu

Part of `inputs` — package overview: [../index.md](../index.md).

Pop-up context / dropdown menu.

In a dark theme the menu's paper — like every dropdown, popover and picker
paper `DrawDropdownChrome` draws — carries a faint 1px `OutlineVariant` border,
because a black shadow does not read on a near-black page; light themes keep
the shadow alone, and the MenuBar strip has no border in either.

## Leading icons

Items without an icon line up with items that have one: when any item carries an icon, the rest reserve an empty slot of the same width.

## Two-line rows

`menus.MenuItem` carries two optional fields beyond `Label` and `IconName`:

- `Detail` — a quiet second line (caption, muted) under the label.
- `Initials` — a leading `Avatar` with those initials (the catalog Avatar,
  `Space(7)` across). Empty means no avatar; `IconName` wins when both are set.

Both paint in Standard and Complete mode alike, and the Menu grows those
rows to fit; a one-line item is unchanged. A one-line Initials row (no
`Detail`) keeps the single-line row height and centres its label on the
avatar.

Shots (`cmd/widget-shots/menushots`), compared against the design's Completion
board:

| Shot | Shows |
| --- | --- |
| ![Mention, open](../../../../shots/menu-complete-mention.png) | Initials+Detail rows, three matches, top row highlighted |
| ![Mention, single match](../../../../shots/menu-complete-mention-single.png) | one match |
| ![Mention, highlighted row](../../../../shots/menu-complete-mention-highlight.png) | the second row highlighted after Down |
| ![Command rows](../../../../shots/menu-complete-command.png) | command rows, label plus usage, no avatar |
| ![Command, highlighted row](../../../../shots/menu-complete-command-highlight.png) | the second command highlighted |
| ![Standard, one line](../../../../shots/menu-standard-one-line.png) | a plain one-line Standard menu, unchanged |
| ![Standard, Initials one line](../../../../shots/menu-standard-initials-one-line.png) | Initials with no Detail, label centred on the avatar, row the height of a plain row |

The Menu has no "No one matches" state of its own (the Completer closes the
popup when nothing matches), so the design's no-matches cell has no shot.

## Action rows

When the menu has a registry (`SetActions`), opening resolves each `ActionID`
item from the anchor (or the focused widget for a `Show`-at-point open):
resolved rows show the action's label and icon with the bound chord's text as
their detail line, and picking one runs it through the registry. Unresolved
actions and actions needing a required parameter are omitted, stray
separators collapse, and explicit item fields win over the action's. Literal
rows are untouched.

## Completer

`inputs.Completer` (`NewCompleter(input, trigger)`) is the behaviour behind
the "Complete" variant for any `TextInput`; it is not a catalog widget. It
owns a Complete-mode Menu anchored to the input. A trigger rune at the start
of the text or after whitespace opens it; the word after the trigger (letters,
digits, `-`, `_`) filters the rows; no match closes it. `SetItems` takes
`CompletionItem{Name, Usage, Detail, Initials}` rows, `SetSupplier` is the
one-shot loader, `SetCommit` returns the text that replaces the trigger word
(default `trigger+Name+" "`), and the host calls `HandleKey` ahead of its own
key handling (Up/Down step, Enter/Tab commit, Esc closes). Chat's `/` slash
popup and an `@` mention popup are the same completer with different rows.

A pick is an edit like typing, whether it came from a key, a click or a touch: the
caret stands after the inserted text, the input has the keyboard focus, and one undo
brings back the word that was typed. The word is the last one of the text; a trigger
typed in the middle of it offers nothing.

In query mode (`SetQuery`), the host supplies rows live as the trigger word
changes: `check` calls the query function with the current query whenever it
changes, the host delivers matches through `SetItems`, and those rows are
shown unfiltered (the menu filter is set to `""`), with the popup closing when
none are delivered; `SetSupplier` is ignored while a query function is set.
`SetWordFunc` overrides the set of runes that may follow the trigger in the
word (nil keeps letters, digits, `-` and `_`; whitespace never belongs).

## Changing an open menu

`SetItems`, and `SetFilter` in Complete mode, refill an open menu in place: the paper
takes the size of the new rows, the list starts at the top and a submenu closes. What is
on screen is what a click or `PickHighlighted` picks, and `MoveHighlight` scrolls
the highlighted row into view.

## Error line

`SetErrorText(s)` / `ErrorText()` give the menu an error supporting line,
like `TextInput.SetErrorText`: a red error icon and a wrapped caption in the
`Error` role colour beneath the rows, inside the paper. It takes effect on
the next open; on an open menu it is a no-op until then, so a host whose
error changes closes and reopens the menu (the Tree's saved-filter picker
does). While set, the paper is floored at the widest menu width so the
message wraps there rather than ellipsising.

**Invariant:** the error line is never a List row. It is not in `rows`,
`VisibleNodes`, activation or Complete highlighting, so it has no hover
wash, no selection, no disabled dimming and no keyboard highlight. The paper
measures to its rows plus the wrapped line. It is height-capped only when that
exceeds the room below the anchor; then the error keeps its height and the rows
scroll.
The `tree-saved-menu-error` scene (`cmd/widget-shots/treeshots`) shows it:
the saved-filter picker's rows, then a long store error wrapped over several
lines beside its icon. The scene is top-pinned with a short menu so the whole
of it shows.

## Submenus

A `menus.MenuItem` with a non-empty `Items` list is a submenu row: picking it
opens a second menu beside the parent ("Move to ▸ Project A"). Its `OnClick`
and `ActionID` are ignored, a `Disabled` submenu row never opens, and children
resolve recursively from the same start widget — a submenu row whose children
all resolve away is dropped, then separators collapse as usual.

The row carries a trailing chevron in the slot where trailing icons go: a
`chevron_right` glyph at `Space(IconUnitSm)` (the size every menu icon uses,
tinted `OnSurfaceVariant`), `Space(3)` after the label, right-aligned at the
same end padding other rows' text respects, vertically centred. The cell never
changes the row height, and the paper measures wide enough to hold the chevron.

Placement (`Popover.Placement = PopoverEnd`): the submenu paper opens
`Space(1)` right of the parent paper with its top offset by the menu's own top
padding, so the submenu's first row lines up with the parent row; it flips to
the start side with the same gap at the right screen edge and shifts up at the
bottom until it fits (never above 0). Submenu rows use the parent's `Size`, so
row height and padding are identical.

Hovering a submenu row for `MotionDurationMedium` frames opens it; moving the
hot row elsewhere for the same delay closes it (unless the pointer is over the
submenu paper); a click opens at once. At most one submenu per menu level. A
leaf pick runs once and closes the whole chain; click-outside closes the top
paper first and keeps the parent when the click lands in it.

Shots (`cmd/widget-shots/menushots`): `menu-submenu-open` (the nesting board
with "Move to" hot and Project A / Project B beside it) and
`menu-submenu-chevron` (closed, chevron against the leading-icon slot).

## Keyboard

A plain menu focuses its content list on open and restores the previous focus
on hide. The list's own keys give Up / Down / Home / End, and Enter activates
through the existing path. The menu adds, ahead of the list: Right on a
submenu row (or Enter / Space on it) opens the submenu, moves focus into it
and parks the cursor on its first enabled row; Left or Escape inside a submenu
closes it and returns focus and cursor to the parent row; Escape at the root
closes the menu. Any other key falls through to the list. `Menu.HandleKey`
is the exported entry the wrapper calls, so a host that owns focus (a MenuBar
later) can forward keys. Complete mode is unchanged: the host keeps driving
its keys.

## Variants

- [Standard](standard.md) - 28px rows.
- [Dense](dense.md) - 22px rows.
