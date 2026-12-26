# Editing

A table column declares how it edits through `TreeColumn.Editor`
(`inputs.CellEditor`). A **declared** column (the Tree has `TreeColumn`s) is
editable if and only if its `Editor.Kind` is not `EditNone` — whatever
`Tree.Editable` says. `Tree.Editable` keeps only the case a column cannot
cover: a **tree with no declared columns** (a list or outline whose only cell
is the row label) edits its labels in place when it is set; on a table with
declared columns it has no effect. `Designer.InDesigner` (the host canvas,
where authors edit static cell text) and `GridEdit` (spreadsheet keys) keep
their own rules unchanged.

## Kinds

- `EditNone` (the zero value) — read-only. Text renders as a selectable
  Label; a bool value renders a disabled Checkbox (state visible, inert).
- `EditText` — free text through an in-cell editable Label.
- `EditNumber` — a decimal number through an in-cell editable Label, checked
  against `Min` / `Max` / `Step` before the commit.
- `EditChoice` — one of `Options`, picked from an in-cell dropdown
  (`ComboBox`). Each option is its own label; the commit carries the picked
  value. A Choice column joins bulk edit with no host hook.
- `EditBool` — a Checkbox committing `"true"` / `"false"`. A bool raw value
  in a column with any `Editor` is enabled; in a column with no `Editor` it
  stays disabled.

`HasMin` / `HasMax` arm the `Min` / `Max` bounds (`0` is a real bound — "Qty
at least 0" — so the flags distinguish "Min 1, no Max" from "no bounds").
`Step > 0` constrains the value to `Min` (or `0`) plus a whole number of
Steps. `Required` refuses the empty value (Text, Number, Choice).

## The check and its messages

`CellEditor.Check` trims the commit text and returns the refusal message
(`""` with `ok == true` when valid). Empty text with `Required` unset is
valid. The default messages are:

- `"Required"` — required and empty.
- `"Must be a number"` — not a number.
- `"Must be at least {Min}"` / `"Must be at most {Max}"` — out of bounds
  (numbers formatted with `strconv.FormatFloat(v, 'f', -1, 64)`).
- `"Must be a multiple of {Step}"` — off-step.
- `"Pick one of the options"` — a non-empty Choice value outside `Options`
  (unreachable from the dropdown, reachable from bulk edit or paste).

A non-empty `Message` replaces every default message for that column. The
check is pure — it never commits — so garnish previews the same message the
commit would show.

## Enter / blur / Escape

A refused Text or Number edit keeps the editor open on Enter with the
message showing; Enter on a valid value commits. Focus loss on a refused
value cancels instead: the value reverts, nothing commits, the message
clears. Escape cancels as before, discarding the value and the message.
Every successful commit or cancel clears the message.

## Message placement

The refusal shows in one composed `Label` the Tree owns (Caption role,
`OnErrorContainer` text on an `ErrorContainer` fill, `Space(1)` by
`Space(0.5)` padding, the `Soft` shape role): left-aligned under the editing
cell's box — above it when the cell is in the last visible row and there is
no room below — clipped to the body viewport. It routes through `Children()`
after the cells (hit-testable, on top) and draws after them. The editing
cell's ring is one 2px outline whose colour carries the state: `Primary`
while editing, `Error` while a message shows.

The draft row (Insertable) checks each column with an `Editor` on commit: a
refused cell keeps the draft open and shows the message under that draft
cell through the same box; nothing inserts.

## One commit gate

Every cell commit — Label, Checkbox, dropdown, bulk edit, draft — runs
through `commitCell`: the `Editor.Check` first (a refusal commits nothing),
then the active mutator: `UpdateField` by the column's `Field` when the
mutator implements it, `UpdateCell` by index otherwise (see "Writing back" in
[files and the catalog](../../../glimmer-files-and-catalog.md#data-driven-containers)). Bulk edit skips a refused row and
leaves it unchanged. Gantt bars keep their own path.

## Row and field access

A row carries access of its own, below the Tree's. `data.Row`
has `Access core.Access` for the whole row and
`FieldAccess map[string]core.Access` for single fields, keyed
by the field name a column binds (`TreeColumn.Field`, the key
of `Record`); `inputs.TreeNode` mirrors both, copied from the
row by a source-mode Tree. A field's access is the most
restrictive of the row's `Access` and its `FieldAccess` entry;
a missing entry is write. `AccessHidden` on a whole row
behaves as read.

A cell edits only when the Tree's effective access, the row's
access and the field's access are all write. Otherwise a text,
choice or bool cell renders as it does for a column with no
editor, and a dropdown cell as it does with
`CellDropdown.Disabled`. A cell whose field access is hidden
shows the lock icon (`theme.IconLock`) in the muted text colour
and nothing else: no value, no editor, nothing copied for that
cell. A row whose access is read has no delete affordance and
cannot be dragged to reorder or reparent. Sorting, filtering
and selecting are unaffected. A bulk change of a column is
offered only when that cell is writable in every selected row,
the same way a transitions column offers only the moves common
to all of them.

## Cells that show text their own way

A `CellFor` widget that is not a `*Label` but shows text implements
`TreeTextCell`, so that its row is padded like a row of Labels. When such a
cell changes size by itself, for example while it is edited, the host calls
`Tree.CellsResized`.

## Grid copy and paste

In `GridEdit` mode Ctrl+C copies the single cursor cell's value (the raw edit
value when one is set, the display text otherwise). A value holding a newline,
tab or quote is written quoted with its inner quotes doubled; any other value
is written as-is. Ctrl+V pastes tab-separated rows and columns starting at the
cursor cell, reading that quoting so a quoted field lands in one cell, and an
empty line advances to the next row (the Excel and Google Sheets convention).

## Cells that are not a Label

`GridEdit` edits a cell through the `GridCellEditor` seam. A cell that
implements `inputs.GridCellEditor` — a `CellFor` widget that defines the seven
methods — edits itself: the grid calls `BeginEdit`, offers keys through
`GridKey` and typed runes through `GridTextInput` only while `IsEditing` is
true, commits or cancels through `CommitEdit` / `CancelEdit`, and reads
`GridValue` for Ctrl+C. A default `*Label` cell is adapted to the seam
internally (`labelGridCell`), so Label cells keep today's behaviour.

Widgets that only embed a `*Label` — `Button`, `Link`, `Chat` — are not
grid-editable: promotion would make their cells edit like text, and a control
cell is not one. Their cursor cell stays nil, as before: no edit starts,
Ctrl+C copies nothing, and Backspace still empties the node value (the cell
widget itself is left cached).

The grid keeps its own keys when a cell declines them: Enter, Tab, Escape,
ArrowUp, ArrowDown, Ctrl+C and Ctrl+V stay with the grid even while a cell is
editing — the cell consumes them only by taking them in `GridKey`. A key the
editing cell declines never moves the cursor or clears the cell mid-edit.
`Tree.BeginCellEdit` starts an edit on the cursor cell without forwarding a
rune, as a double-click does; with the cursor unset or on a cell that takes no
grid edit it does nothing.

A row with a non-Label cell measures as a control cell — see "Row heights" in
[index.md](index.md).

## Precedence

`defaultCellFor` resolves in order: the column's `CellTemplate`, value
icons or status chips (`ValueStyleChip`; an editable chip column keeps the
editor's cell), the `CellType` factory (`Designer.CellFromType`), the `Editor`
(Choice dropdown, then the EditBool checkbox), `Designer.CellDropdownFor`,
the bool derivation, the label. A static option list in the column
outranks host code; `CellDropdownFor` remains for options that come from a
host at run time (a related table's rows, a state's legal transitions).

## Upgrading

A table that set `Editable = true` gives each column it edited
`Editor: inputs.CellEditor{Kind: inputs.EditText}` (`EditBool` for a bool
column, `EditChoice` with `Options` where a `CellDropdownFor` hook answered
a static list, `EditNumber` with `Min` / `Max` / `Step` where the mutator
refused out-of-range values). Garnish migrates designed files on load.

## A Choice column in chip style

`CellEditor.Options` stays a list of values. When the column is in chip style
(`ValueStyleChip`), the Choice cell decorates every option, in `Options` order,
from the column's `ValueIcons` (label, icon, tone) through one helper, so the
closed cell reads as the chip the display cell draws and the open dropdown lists
chips. A value the cell holds that is not among the options shows as a neutral
chip in the trigger (and joins the list as a neutral chip option). Options a host
returns from `CellDropdownFor` are decorated the same way, a host's own label is
kept, and bulk edit offers the same options. A commit is always the option's raw
`Value`.

## Dropdown cells and sorting

A cell built from `Designer.CellDropdownFor` sorts by the text it shows, not by
`Texts` or `Record`: the option label matching the value, else `Display`, else
the raw value. A committed pick in the sort column re-places the row at once,
with no reload. When the sort is pushed to a `SortingSource`, the source owns
the order and the host's reload re-places the row. The host's `CellDropdownFor`
must reflect the committed value by the time `UpdateCell` returns, and is called
once per row per in-memory sort pass, so it must be cheap. A dropdown that is
`Disabled` or carries no `Options` renders a read-only `Label` showing its
current text rather than an inert dropdown, rebuilt by the host's rerun of
`CellDropdownFor` once options land.

## Read access

At `AccessRead` (own or inherited) the Tree shows its rows but does not
edit them: cells do not enter edit, commits are refused, and rows are not
inserted, deleted or reordered through drag or keys. Looking around is not
editing data, so sorting a column, filtering, expanding and collapsing,
scrolling and selecting a row stay — the selection and activation outputs
still publish. This is the access cascade's read state, not
`Tree.SetReadOnly`: `SetReadOnly` is the widget's own figure/read-only
switch and is independent, so a Tree that is read-only by `SetReadOnly`
stays read-only at `AccessWrite`, and a Tree at `AccessRead` is read-only
even when `SetReadOnly(false)`.

In a `GridEdit` tree the arrows, Home, End and Ctrl+C keep working at read
access. Tab leaves the grid.
