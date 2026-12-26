# Access

Access is what the host allows a person to do with a widget: change its
value, see it read-only, or not get it at all. The host decides it; a
widget only reads it through `core.EffectiveAccess`. Every widget starts
at `AccessWrite`.

## The three values

- `AccessWrite` — the person may change the widget's value. This is the
  zero value, so a widget that is never given an access is writable.
- `AccessRead` — the person may see the widget but may not change it.
- `AccessHidden` — the person does not get the widget at all.

`Access` has a `String()` returning `write`, `read`, `hidden`.

## The most-restrictive rule

`core.EffectiveAccess(w)` returns the most restrictive of the widget's
own value and the own values of all its ancestors: `AccessHidden` over
`AccessRead` over `AccessWrite`. A nil widget is `AccessWrite`. A hidden
ancestor hides the whole subtree; a read-only ancestor makes everything
under it read-only. It walks only the parent chain, so it is cheap
enough to call from `Draw` and from input handlers on every frame.

## Hidden beside `SetVisible`

A widget whose own access is `AccessHidden` behaves exactly like a
widget with `SetVisible(false)`: no layout space, not painted, not hit,
not in the tab order. `IsVisible()` reports false for it, and a widget
that has keyboard focus or an open popup when it or an ancestor becomes
`AccessHidden` loses the focus and closes the popup.

`SetVisible` and `SetAccess` never overwrite each other: `SetVisible`
does not change the access, and `SetAccess` does not change the flag
`SetVisible` wrote. The widget shows only when both allow it.
`OwnVisible()` returns the flag `SetVisible` wrote, and the `Visible`
entry of `catalog.CommonFields` reads it, so a design surface reads back
what the page set and not the access.

## Read beside `SetEnabled`

`SetEnabled` means the control does not apply now, and it dims. Read
means the value is shown at full strength with no way to change it. A
widget that is both looks disabled. Read changes nothing in `core` or
`dispatch` beyond being readable through `EffectiveAccess`; widgets act
on it themselves. A widget with no value of its own — Button, Link,
Tabs, Accordion, a scroll container — is not affected by read.

Read beside the per-widget read-only setters: either one makes the
widget read-only. A widget that is read-only by its own setter stays
read-only at `AccessWrite`; a widget at `AccessRead` is read-only even
with no read-only setter set. The two are independent; neither clears
the other.

## What each widget shows at read

Read stops changing data; it does not stop a person looking around.
Selecting a row or card, activating it, expanding, scrolling, sorting and
filtering are not changes to data and stay at `AccessRead`.

The rows below cover every widget the access check treats as holding a
value of its own, every fed-rows widget, and every editable widget the
check does not reach (covered by its own sibling-task test).

| Widget | At read |
| ------ | ------- |
| ButtonGroup | Selected segment shows at full strength; member clicks and keys change nothing and fire no change event; no hover or press layer paints. |
| Checkbox | Checked marks show at full strength; clicks and hover change nothing and fire no change event; no state layer paints. |
| ChipInput | Behaves and paints as read-only: no entry, no chip added or removed. |
| ColorField | Read-only: no hex editing and the colour dialog does not open. |
| ColorWheel | Wheel paints at full strength; drags and keys change no colour and fire no change event. |
| ComboBox | Selected text shows at full strength behind the faint ring, no chevron; click, Space, Enter and arrow keys open no popup and change nothing. Caller `ReadOnly` is untouched. |
| DateField | Read-only: no typing, segment cycling or clearing. |
| DateRangePicker | Read-only: no field edits, calendar or range edits, and no toolbar opening in Auto/Desktop/Mobile/Toolbar modes. |
| DateTimeField | Read-only: no typing, segment cycling or clearing. |
| DateTimeRangePicker | Read-only: no field edits. |
| FontPicker | Behaves as its ComboBox: selected family shows, no dropdown, no type-to-filter edit. |
| IconDropdown | Selected icon shows at full strength behind the faint ring; clicks and keys open no menu and change nothing; no hover or press layer. |
| NumberInput | Read-only: no typing, wheel, arrow keys or steppers. |
| RadioButton | Selected ring and dot show at full strength; clicks and hover change nothing and fire no change event; no state layer paints. |
| Slider | Filled track and value label show at full strength, thumb not drawn; drags, clicks, keys and hover change nothing and fire no change event. |
| SpaceField | Read-only: no rung or custom edits. |
| TextInput | Read-only: no typing, caret or selection editing. |
| TimeField | Read-only: no typing, segment cycling or clearing. |
| TimeRangePicker | Read-only: no field edits. |
| Tree (Tree, Table and List variants) | Rows show, cells do not edit, rows are not inserted, deleted or reordered; selection, expansion, sorting, filtering and scrolling stay, and the selection outputs still change. |
| Kanban | Cards show; a drag reaches no move source; cards can still be selected and activated and `selectedCard` still changes. |
| Container | Stamped rows show; the template inputs inside them are own-value widgets and follow the rows above through the read cascade; the Container never writes to its source. |
| Graph | Canvas shows; nodes and edges are not dragged, resized, created or deleted; selection, pan and wheel zoom stay (`graphs/access_test.go`). |
| Diagram | Read-only figure: no drag, resize, edge edit, FAB or drop; selection and link follow stay (`uml/access_test.go`). |
| Condition | Sentence shows; no segment opens an editor (`inputs/access_collections_test.go`). |
| ExpressionBar | Typed text shows; no typing edits it or publishes `Changed`; the chips toggle stays an action. |
| Editor | Read-only exactly as `SetEditable(false)`: no edits, undo/redo or quick fix (`editors/access_test.go`). |
| MetaPanel | Every field is locked (`editors/access_test.go`). |
| Label | Text shows; an editable Label does not enter edit on double click (`inputs/access_fields_test.go`). |
| Chip | Label shows; an editable Chip does not enter edit on double click (`inputs/access_fields_test.go`). |
| Link | Text shows; an editable Link does not enter edit on double click (`inputs/access_fields_test.go`). |
| GanttBar | Bar starts no drag or resize, standalone or inside a Tree (`inputs/access_collections_test.go`). |
| PropertyGrid | Every row behaves as ReadOnly (`inputs/access_collections_test.go`). |
| RuleEditor | Sentence shows; no chip opens an editor and nothing can be added or removed (`inputs/access_collections_test.go`). |
| DrawOverlay | Behaves as the ReadOnly variant: no pointer input (`inputs/access_collections_test.go`). |
| DurationField | Read-only: no typing, wheel, arrow keys or stepper changes (`datetime/access_fields_test.go`). |
| DurationPicker | Read-only: no field edits or column option picks (`datetime/access_fields_test.go`). |
| NotificationList | Selection and activation stay; read is not a data editor's gate, so notice selection and activation outputs still change. |
| Chart | Series paints; range/point selection and zoom stay (looking, not editing data). |
| FileExplorer | Embedded Tree shows rows; selection and opening files stay, while row edit/delete/drag are gated by the Tree's read state. |

## Access in rows

A row can carry access of its own, below the widget's. `data.Row`
has `Access core.Access` for the whole row and
`FieldAccess map[string]core.Access` for single fields, keyed by
the field name a column or an item template binds
(`TreeColumn.Field`, the key of `Record`). A field's access is
the most restrictive of the row's `Access` and its `FieldAccess`
entry; a missing entry is write. `AccessHidden` on a whole row
behaves as read: a source does not serve a row the person may
not see.

`inputs.TreeNode` mirrors both fields, copied from the row by a
source-mode Tree. A cell edits only when the Tree's effective
access, the row's access and the field's access are all write;
otherwise a text, choice or bool cell renders as it does for a
column with no editor, and a dropdown cell as it does with
`CellDropdown.Disabled`. A cell whose field access is hidden
shows the lock icon (`theme.IconLock`) in the muted text colour
and nothing else: no value, no editor, nothing copied for that
cell. A row whose access is read has no delete affordance and
cannot be dragged to reorder or reparent. Sorting, filtering
and selecting are unaffected. A bulk change of a column is
offered only when that cell is writable in every selected row.

Kanban cards carry the same row access on `KanbanCard.Access`:
a card whose row access is not write cannot be dragged
(`StartDrag` refuses it). A stamped `Container` sets each
stamped instance's root widget to the row's `Access` with
`SetAccess` each time a row is applied, so every input inside
follows through the cascade; field-level access inside an item
is the host's apply function's business.
