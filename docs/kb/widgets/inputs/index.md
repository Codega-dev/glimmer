# Inputs

The inputs package (`inputs`) is glimmer's largest widget family: the
interactive form controls a modern UI is built from, plus the tabular/hierarchical
data widgets. Everything here is themeable and, where it makes sense, expressed
through variants rather than separate types.

This page groups the widgets by job. For the whole catalog see the
[Widget reference](index.md); for the framework overview see
[../index.md](../index.md).

A few cross-cutting conventions worth knowing before you read on:

- **Density via a Size variant.** Most controls take a `Small` / `Medium` /
  `Large` size that affects padding and indicator geometry, not the visual style.
- **Color via `WidgetColor`.** Checkbox, Radio, Chip, and ButtonGroup
  (including the Switch variant) share one colour-role enum
  (`WidgetColorPrimary`, `WidgetColorError`, …) that tints the active state.
- **Chips in data cells use the small size.** When you put a Chip inside a Tree
  or Table cell, set `ChipSizeSmall` — the Medium default is too tall for a row.

---

## Buttons & actions

- **[Button](button/index.md)** — M3 button with Filled / Outlined / Elevated / Text / Icon variants.

### Icon-only Button

Not a separate type — an icon-only button **is** a `Button` with the `Icon` variant,
an icon, and no text. Build it with `NewButton(id, "")` then `SetVariant(theme.ButtonIcon)`
and `SetStartIcon(name)`.

**Variants:** inherits Button's; the `Icon` variant is M3's Standard icon button
(circular, transparent state layer). **Size** scales the glyph and the circular
container (Small is a dense tree "+", Large a nav-rail destination).

**Use when:** a compact icon-only action (toolbar, list affordance). `SetFlat(true)`
drops the state-layer rect for a tint-only hover, the right look inside a toolbar.

- **[FAB](fab/index.md)** — Floating action button — circular or Extended (pill) primary-action affordance.
- **[ButtonGroup](button-group/index.md)** — Action bar, segmented selector or multi-state switch.
- **[Toolbar](toolbar/index.md)** — Single-row command bar of sections (groups, embedded widgets, dividers) with group-aware collapse.
- **[IconDropdown](icon-dropdown/index.md)** — One icon button showing the active option, opening a menu of all options (compact toolbar sections, alignment pickers).

### DragHandle

The row-reorder grip from M3 reorderable lists. Press-and-drag publishes a
`ReorderEvent` with source and target row indices (`SubscribeReorder`).
`NewDragHandle(id, index, rowHeight)`.

**Variants:** none.

**Use when:** making list/table rows drag-to-reorder; it owns the hover/press
visuals and the mouse-capture lifecycle so callers don't reassemble it by hand.

---

## Toggles & selection

Checkbox and RadioButton are thin facades over the shared **`SelectableList`**
engine, which draws a row/column of options with a configurable indicator
glyph. They differ only in the indicator + selection mode they fix. A
segmented strip of options is a `ButtonGroup` with the `Segmented` look,
not a `SelectableList`.

- **[Checkbox](checkbox/index.md)** — Multi-option checkbox group.
- **[RadioButton](radio-button/index.md)** — Single-select radio group.
- **[Switch](switch/index.md)** — Multi-state switch: a ButtonGroup variant of
  connected segments, single-select.
- **[Chip](chip/index.md)** — Compact pill label with optional icon and delete affordance. MUI Chip.
- **[Slider](slider/index.md)** — Single or range value slider.
- **[DrawOverlay](draw-overlay/index.md)** — Freehand strokes and numbered marks over any content child; Overlay and ReadOnly variants.
- **[FitWidth](fit-width/index.md)** — Content made for a wider place, laid out at its own width and shown smaller.

## Text & numbers

- **[TextInput](text-input/index.md)** — Single- or multi-line text input with Filled / Outlined variants.
- **[NumberInput](number-input/index.md)** — Numeric input with optional spinner controls.

## Pickers & combos

- **[ChipInput](chip-input/index.md)** — Removable chips with an inline entry; Enter or comma commits, Backspace removes the last chip, an optional validator refuses bad entries.
- **[ComboBox](combo-box/index.md)** — Dropdown selection list (read-only Select, or editable Autocomplete / free-solo via Variant).

### DropdownList

`dropdownList` is the **internal** scrolling row-body shared by the dropdown
family (ComboBox, autocomplete, menu-buttons) — a `List` plus vertical scrolling,
hosted as the content of a `display.Popover`. It is unexported; you reach it
through ComboBox / Menu rather than constructing one. Mentioned here so the shared
machinery is named.

- **[FontPicker](font-picker/index.md)** — Font-family selector with live typeface previews. Self-contained over the three bundled families; SetQuerySource swaps in a catalog-backed QuerySource for full Google-Fonts search.

## Color

A layered set, from a single-property editor up to a full modal. Most apps want
`ColorField`; the rest are the building blocks it composes.

- **[ColorField](color-field/index.md)** — Click-to-pick colour input: a leading swatch + hex value in an M3 text field that opens the colour picker dialog. The framework's color.RGBA property editor.

### ColorPickerDialog

The modal "pick a colour" popup: a shared was/now preview over a two-tab body —
**Custom** (a `ColorWheelChooser`) and **Themes** (a `SwatchPicker` of the
registered palettes, grouped by role) — in a framework `Dialog` with
Cancel/Apply. `NewColorPickerDialog(id)`.

**The active tab is the mode.** Applying from *Themes* returns the selected
swatch's token reference — the `"token:<palette>/<name>"` string
`theme.EncodeColorRef` produces; applying from *Custom* returns a `#RRGGBBAA`
literal. Both are plain strings sharing one storage slot, told apart by the
`token:` prefix.
There is no separate "link to token" switch — the tab you apply from is the
choice. Editing the wheel while on Custom drops any inherited binding, and a ref
that no longer resolves falls back to the literal, so a caller never receives a
ref it cannot resolve.

**Variants:** none. `AllowLink` (default on) offers the Themes tab; setting it
false drops that tab *and the whole strip* rather than showing a dead control.
`ShowAlpha` toggles the alpha row.

**Use when:** you want the full modal colour experience; `ColorField` opens it for you.

- **[ColorWheel](color-wheel/index.md)** — HSL color selection surface: full 360° hue ring around a saturation/lightness triangle. Subscribe to Changed (RGBA) or HSLAChanged (HSLA).
- **[ColorWheelChooser](color-wheel-chooser/index.md)** — HSL color picker surface: a ColorWheel plus a labelled alpha track, H/S/L inputs and a hex field.

### SwatchPicker

A grid of clickable colour swatches that publishes the picked colour. Wraps to as
many rows as the width needs. It is one tab stop: the arrow keys, Home and End
move the pick, and a ring marks the swatch they act on.

Sections come from two places: one per `theme.Palette` when several are shown,
and one per `theme.Swatch.Group` inside a palette. `theme.RolePalette()` groups
its sixteen role tokens as Brand / Status / Surface / Outline, so the picker's
Themes tab reads as labelled runs rather than one undifferentiated grid.
Swatches sharing a group must be adjacent — a new section starts whenever the
value changes.

**Variants:** none. **Use when:** offering the theme's role colours (and any
registered custom palettes) as quick picks; wire `SubscribeChanged` into a sink.

- **[GradientEditor](gradient-editor/index.md)** — Linear gradient editor: Start/End swatches + direction toggle + preview.

## Data widgets

The big three — **Tree**, **Table**, and **List** — are now **one type**, `Tree`,
selected by a `TreeVariant`. They were formerly distinct widgets that differed only
in default configuration; the conveniences (`AppendRow`, `AppendSubheader`,
`SetDense`, `SetCellFor`) are folded onto `Tree`.

- **[Tree](tree/index.md)** — Rows of arbitrary widget cells, in three variants: a hierarchical Tree (expand/collapse carets), a flat multi-column Table, or a flat single-column List. Pick the shape with the Variant field.

### Table

`NewTable(id)` — a `Tree` built in the `TreeTable` variant (flat multi-column,
header kept, hierarchy and root hidden). Add rows with `AppendRow` or
`TableFromSlice`. See Tree above for everything else.

### List

`NewList(id)` — a `Tree` built in the `TreeList` variant (flat single column, no
header, no carets). Use for M3 list-item lists (context menus, dropdowns, places
lists). `SetCellFor` renders row content; `SetDense` switches to 32dp rows.

### SelectableList

The shared option-strip engine behind Checkbox / Radio — a
row/column of selectable options with a configurable indicator glyph.
`NewSelectableList(id, options)`.

**Variants:** Indicator `Box` / `Ring` / `Card`; Mode `Single` / `Multi` /
`None`; Orientation Vertical/Horizontal; Size Medium/Small; Color.

**Use when:** you need a selection strip with a non-standard indicator/mode mix
that the two facades don't cover; otherwise reach for Checkbox/Radio. For a
segmented strip of adjacent options use ButtonGroup with `Segmented`.

### Column filtering — ColumnRule, ColumnFilter & FilterBar

Filtering is a capability **of Tree**, surfaced two ways. A `predicate.Node`
per column is the authoritative unit (`ColumnRule` / `SetColumnRule`); the
flat `ColumnFilter` map (`ColumnFilters()` / `SubscribeFilterChanged`) is
the lowered form single-leaf rules over the column's own field take — it is
emitted-code ABI, so its signatures never change. In-memory evaluation runs
compiled `predicate.Program`s.

**A filter or sort never judges only the loaded rows.** A source-backed
Tree holds just the pages it has fetched, so it evaluates each rule and the
sort in exactly one of two places (the bound-filter contract,
`inputs/tree_query.go`):

1. **The source**, when it can: a `FilteringSource` that accepts every data
    rule (`SupportsRule`) receives them through `SetRules`; a `SortingSource`
    that accepts the column receives `SetSort`. The source applies them to
    every row it serves and reloads. A host GraphQL source can be both:
    translating rules into the table's GraphQL filter, learned by
    introspection, and refusing anything it cannot translate exactly.
2. **In memory over the complete level**, otherwise: the Tree fetches every
   remaining page of each visible level, then filters or sorts. Until it
   holds them all the level shows the matches so far plus one loading row,
   and the column funnel captions the cost "filtered after loading"
   (`PushdownStatus` is false). The chip bar does not caption it.

Rules over client-only row state (`state.selected`, `state.hovered`) always
run in memory — that state exists only on loaded rows. There is no per-column
"server-filtered" marking and no filter-mode switch: where a rule applies
follows from the source, so a bound table can never filter a window.

The same rule binds every widget that searches, filters or sorts its own
items: it reads the complete set with `data.FetchAll`, never a single
`Page` (ComboBox, SelectableList, ButtonGroup, Kanban, Timeline, Chat,
Stepper, TabView, and `data.FilterRows`).

**FilterBar** (`NewFilterBar(id, target)`) is a standalone filter UI: a wrapping
row that opens with a filter-glyph icon button (tooltip "Add filter") that
opens a column-picker popover, and continues with one removable, editable chip
per active filter. The controls lead and the chips trail — saved-filter picker
(when the target hosts a store), the add button, then the chips in column
order — so the button stays put as filters come and go. The two icon controls
(the add button, and the picker while no saved filter is active) are squares
as tall as the bar's height floor — the Medium icon button's `Space(5)` glyph
with `Space(1.5)` of padding — so they fill the band, and they draw in
`Primary`. It edits a bound
`FilterTarget`'s filter set and rebuilds its chips from that target, so bar and
table stay in lockstep.
Nested rules read back as summary chips.

**Variants:** none for either. **Use when:** giving a Tree/Table a filter-builder
UI — compose a `FilterBar` above the table, or use the per-column header funnel
built into Tree.

### Rule editor — RuleEditor

One widget for every predicate surface (funnel, chip bar, guards, routing,
conditional formatting), at four densities — Collapsed / Inline / Panel /
Full — not four widgets. See [Rule editor](rule-editor/index.md) for the
model (ref provider, voices, All/Any/None, `otherwise`), the density
contract, and the guard-vs-routing split.

### Condition

One comparison — field, operator, value — as a chip sentence; the leaf the
rule editor composes, and a standalone input whose value is canonical
predicate text. Outlined / Filled, each with a Small form. See
[Condition](condition/index.md) for the schema-driven segments and the value
contract.

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[Chat](chat/index.md)** — Chat transcript (user bubbles / assistant markdown / tool chips / system notices) with a send composer.
- **[ChatTabs](chat-tabs/index.md)** — Tabbed workspace of chat sessions; each tab is a Chat with a dismissible per-tab error banner and a + affordance for new sessions.
- **[Menu](menu/index.md)** — Pop-up context / dropdown menu.
- **[MenuBar](menu-bar/index.md)** — Top-level horizontal menu bar.
- **[RecordButton](record-button/index.md)** — Press-and-hold voice-command affordance — pure UI + signals; the consumer does the audio capture.
