# Tree — Selection

How a multi-select Tree (`Selection = SelectionMulti`) picks rows and acts on
them. Tree, Table and List are one widget, so all three behave the same.

Widget overview: [index.md](index.md).

## Selection actions

A multi-select Tree (`Selection = SelectionMulti`) keeps its bulk actions in
the top band's trailing group, so a host adds no button of its own. While rows
are selected the band shows, right to left from "Add row": a clear icon,
`Delete (N)` when `Deletable`, `Edit (N)` when the selection has something to
edit, and an "N selected" count. The count and clear icon show only alongside
an action, so a multi-select Tree with nothing to do grows no chrome. The count
is the first thing dropped when the band is too narrow. Selecting rows does not
move the header.

`Edit (N)` needs no wiring. It derives from `Designer.CellDropdownFor` and opens
a panel on the popup layer, anchored under the button, with one field per column
where **every** selected row offers a dropdown:

- A field shows the shared value, or "Mixed" when the rows differ.
- Its options are the labels every row offers. Rows may reach the same label
  through different values, which is what lets a workflow verb lead to a
  different target from each state.
- A label naming two different values within one row is left out, because the
  panel could not tell which was meant.
- With no shared option the field reads as text and offers no dropdown.
- `CellDropdown.BulkPrompt` replaces the shared value or "Mixed" for columns
  whose options are moves, and `CellDropdown.BulkNone` words the no-option case.

`Apply to N` shows only after a pick. It writes through the active mutator's
`UpdateCell`, the same path as a row's own dropdown, resolving each row's value
at that moment and skipping rows already on it. The selection then clears and
the Tree reloads, because a write can move rows out of a filtered set. `Edit`
hides when no column has a shared option or no mutator can take the write.

## Selection styles

`SelectionStyle` decides how selection shows; it never changes what a click
or key does.

| Style | What shows | Choose it for |
|---|---|---|
| `SelectionFill` | The selected row's tonal fill and accent bar; no checkbox slot. | Lists where selection is a single highlight. |
| `SelectionCheckbox` | A leading checkbox on every row and the header select-all box, always. | Short option lists where every box should read at a glance, such as the multi-select list a `ComboBox` opens. |
| `SelectionCheckboxOnHover` | The same reserved slot, its box shown only when useful (below). | Data tables where selecting is occasional, such as the garnish Tickets page. |

Both checkbox styles reserve the slot identically, so cell positions, the
header title, carets, indent guides and row heights do not move when a box
appears. Under `SelectionCheckboxOnHover` a row's box shows when the row is
hovered, holds the visible keyboard cursor, is selected, or would be
indeterminate (a parent with some but not all descendants selected). Once two
or more rows are selected, every selectable row shows its box. The header
select-all box shows while the pointer is over the header strip, or once two or
more rows are selected. A box that is not shown is neither drawn nor a child of
the Tree, so it cannot be hovered, clicked or focused, and a press over its
slot is a row-body press. A shown box behaves exactly as under
`SelectionCheckbox`.

The owner chose the on-hover rule on 2026-11-21, after calling the always-on
boxes on the Tickets table visual clutter. One selected row does not reveal
every box: on a data table a plain click selects the row it opens, so a
threshold of one would leave the boxes showing nearly all the time. With two
selected the user is building a selection, and every box shows. On a touch
screen there is no hover, so a row's box is reached only once a row is
selected.

## Multi-select interactions

With `Selection = SelectionMulti`, picking rows follows the standard list
interactions shared by MUI's DataGrid, Gmail, Windows Explorer and macOS
Finder. Tree, Table and List are one widget (`inputs.Tree` and its variants),
so all three behave identically — including the multi-select dropdown list a
`ComboBox` opens (which sets `ClickTogglesRow`).

"Primary" means Ctrl, or Cmd on macOS. The anchor is the row a range grows
from. Ranges and select-all skip rows that cannot be selected: subheaders,
separators, disabled rows and the source's loading sentinels.

Only `SelectionMulti` changes. Single and None keep their behaviour, except
that Primary+click and Space in Single simply select the row.

| Input | Result |
|---|---|
| Click a row body | Select only that row; anchor = row. |
| Primary+click a row body | Toggle that row; anchor = row. |
| Shift+click a row body | Replace the selection with anchor..row. |
| Primary+Shift+click a row body | Add anchor..row to the selection. |
| Click a row checkbox | Toggle that row, keeping the others; anchor = row. |
| Shift+click a row checkbox | Give every selectable row in anchor..row the clicked checkbox's new state, without touching rows outside the range (Gmail); anchor = row. |
| Click on a row with `ClickTogglesRow`, for rows that are choices | Toggle; Shift+click behaves as Shift+click on a checkbox. |
| Shift+click with no usable anchor | Behaves as the same click without Shift. |
| Up / Down / Home / End / PageUp / PageDown | Move the keyboard cursor and select only that row; anchor = cursor. |
| Shift + those keys | Move the cursor and replace the selection with anchor..cursor; the anchor stays. |
| Primary + those keys | Move the cursor without changing the selection. |
| Space | Toggle the cursor row; anchor = cursor. |
| Primary+A | Select all (below). |
| Escape | Clear the selection when there is one; otherwise leave the key unhandled so it bubbles. |
| Header select-all checkbox | Exists for `SelectionCheckbox` or `SelectionCheckboxOnHover` + Multi with the header visible: always shown for `SelectionCheckbox`, and for `SelectionCheckboxOnHover` while the pointer is over the header strip or two or more rows are selected. Unchecked, indeterminate or checked from the current selection. A click selects all unless all are selected, and then clears. |

Select all means every row, not the loaded rows. In source mode, the Tree
loads the complete level first through its existing load-the-level fallback
and then selects, so a select-all never lands as a partial first page; while
the load is in flight nothing changes — no partial selection, and no disabled
checkbox. A filter in force narrows "all" to the rows that match, because
those are the rows the Tree lists. In a hierarchical tree, all means every
row currently listed, with expanded levels loaded.

The selection is always a subset of what the Tree lists. A row that leaves the
visible list leaves the selection — through a column filter, a search, a
collapsed parent or a removal — so `SelectionCount()` always equals
`len(SelectedNodes())`. Sorting keeps the selection. A refetch keeps it by
key, as before.

The keyboard cursor is distinct from the selection. It draws as the focus
ring — the Primary 2dp rounded outline at the shape radius, composed through
`render.DrawRoundedOutline` — and shows only when the Tree has keyboard focus
and the cursor moved by keyboard (focus-visible), so mouse use shows no ring.
A click puts the cursor on the clicked row. A Tree that gets the focus back after a
press of the pointer, as from a context menu, shows no ring until the cursor moves by
keyboard. `hot` stays hover-only.

A disabled row is dimmed to the disabled content emphasis rather than washed.
