# Property grid

Part of `inputs` — package overview: [../index.md](../index.md).

`NewPropertyGrid(id)` shows name and value rows, nested like a `Tree` —
the shape of an inspector panel, a variants panel, or a settings page.
Each row carries a `catalog.FieldSpec`, and the value editor comes from
`Field.Type`: the grid never calls `Field.Get` or `Field.Set`. It shows
the row's `Value` and, when the user edits it, publishes `Edited` with
the typed value; what the value means is the host's business.

![A two-column property grid: an overline 'CONTENT' header, then Text with a text field 'Save', Variant with a dropdown 'Filled', Disabled with an empty checkbox, Fill with a colour swatch field and three indented muted rows under it (when / use / otherwise), Icon with an icon picker 'save', Width with '120'; a small + button trails the Text and Icon rows](../../../../shots/propertygrid-inspector.png)

The grid composes a headerless `Tree` (Indent 3, both axes scrolling), so
indent, keyboard navigation, hover and selection washes come from there.
Every cell id derives from the grid id and the row key, so ids are
stable across reloads. The columns are `[toggle] name value [actions]`:
the toggle column exists only with a toggle title, the actions column
only with declared actions.

## The editor per type

One function maps a field type to its editor:

| Field | Editor |
|---|---|
| `FieldBool` | a checkbox |
| `FieldString` | a bare text field |
| `FieldString` with `Secret` on the row | a masked field, never seeded with `Value`, `Note` as the placeholder (read-only: `Note`, else a fixed mask) |
| `FieldString` with a `[]string` default | one text field of comma-separated items, publishing `[]string` (trimmed, empties dropped) |
| `FieldString` with `Options` | a free-text field that suggests the options |
| `FieldInt`, `FieldFloat`, `FieldDim` | a right-aligned text field decoded by `catalog.DecodeFieldValue`, refusing what does not decode |
| `FieldEnum` | a dropdown over `Field.Options`, publishing the picked option's Go value |
| `FieldColor` | a `ColorField` |
| `FieldIcon` | an autocomplete over the theme's icon names (`(none)` first, which clears the name) |
| anything else, and every read-only row | text (a read-only bool shows a disabled checkbox) |

The string forms are tried in order: secret, list, suggestions, plain.
A list field publishes a non-nil `[]string` even when cleared, so a
subscriber's type switch on `[]string` always matches. Numeric text that
does not decode publishes nothing — the edit is refused, not repaired.

Choices come from the field, not the row: `catalog.FieldSpecFor("Button",
"Variant")` gives the inspector its Variant dropdown, options and all.

## Row kinds and row fields

`PropertyRow` is pure data. Its `Kind` classifies the row:

- **Value** (`PropertyValue`, the zero value) — the name and a value
  editor picked from `Field.Type`.
- **Section** (`PropertySection`) — a section header across the row
  (the name in the Overline role, no value).
- **Note** (`PropertyNote`) — the name and read-only muted text
  (`Note`), for a summary such as "2 conditions".
- **Command** (`PropertyCommand`) — the name and a Text button labelled
  `Note`; a click publishes `Activated`.

Fields: `Key` (unique within the source; the key edits and actions
report), `Kind`, `Label` (the name column; empty reads `Field.Label`,
then `Field.Name`), `Field` (the type descriptor; the tooltip comes
from `Field.Doc`), `Value` (of the Go type `Field.Default` has),
`Note` (a Note row's text or a Command row's button label), `ReadOnly`
(show the value as text, build no editor), `Secret` (mask a
`FieldString` row: the editor shows bullets, is never seeded with
`Value`, and shows `Note` as its placeholder; read-only, the row shows
`Note`, else a fixed mask — a secret row's value is never rendered),
`Muted` (paint the name in the muted label role), `Toggle` and
`ToggleLocked` (see below), `Actions` (the grid actions this row
shows), and `HasKids` (see below).

## Nesting

A row with `HasKids` is served children by the source: `Page(parent,
...)` with `parent` the row's key returns them, as the Fill row's
`when` / `use` / `otherwise` conditions nest under the colour field in
the shot above. `ExpandKey(key)` expands the visible row with that key
and reports whether such a row is showing — a host that just gave a row
children (a property panel field gaining its first condition) uses it
to open the row it changed.

## Toggle column and actions

The leading checkbox column is declared once on the grid:
`SetToggleTitle("Show")` titles it (the header shows only then; `""`
removes the column). Each row's `Toggle` is `ToggleNone` (empty cell),
`ToggleOff` or `ToggleOn`; `ToggleLocked` shows the state but prevents
changes — a built-in variant reads dimmed.

Row actions are likewise declared once, with `SetActions`, and a row
lists the ones it shows in `PropertyRow.Actions`; the grid draws them in
its declared order, so a row's own order never matters.

![A grid with a 'Show' checkbox column, names, value editors and a trailing action cluster on one row; the third checkbox is dimmed](../../../../shots/propertygrid-variants.png)

## Events

- `Edited` (`PropertyEdited{Key, Field, Value}`) — a value the user
  changed, in the Go type the field carries.
- `Toggled` (`PropertyToggled{Key, On}`) — a click on a row's toggle
  checkbox.
- `Action` (`PropertyActionEvent{Key, Action, Anchor}`) — a click on a
  row action; `Anchor` is the button clicked, so a host can anchor a
  popover to it.
- `Activated` (`PropertyActivated{Key, Anchor}`) — a click on a
  PropertyCommand row's button; `Anchor` is that button.

Subscribe with `SubscribeEdited`, `SubscribeToggled`,
`SubscribeAction` and `SubscribeActivated`. An edit never reloads the
source, so the editor under the caret keeps focus; only the host's
`ChangeReload` rebuilds rows.

## The data seam

Rows arrive through `SetSource(PropertySource)`, where
`PropertySource` is `data.PagedSource[PropertyRow]`: the top-level rows
serve for parent `""`, a row's children for parent its key, and `Page`
may answer asynchronously — a source that delivers from a background
goroutine implements `data.Poller`, which the grid drains from
`Update`. `ChangeReload` is the only change a grid needs; it re-pages
every expanded level.

`PropertySliceSource` is the in-memory, writable source: seed it with
`NewPropertySliceSource(rows...)`, replace the top level with
`SetRows` or a row's children with `SetKids` (an empty slice deletes
the entry); every mutator publishes exactly one `ChangeReload`.

## Densities

`PropertyGridDensity` — **Compact** (the default: dense rows and small
editors, for inspectors and side panels) and **Standard** (roomy rows
for a settings page) — set with `SetDensity`, or as the catalog's
`Density` enum field. The value and name column widths are style
fields, `ValueWidthMult` and `NameMinMult`, in spacing-grid multiples.

![The same rows with roomier spacing and medium editors](../../../../shots/propertygrid-standard.png)

## Shots

`cmd/widget-shots/propertygridshots` — `propertygrid-inspector`,
`propertygrid-variants` and `propertygrid-standard` above.
