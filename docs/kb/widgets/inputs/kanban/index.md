# Kanban

Part of `inputs` — package overview: [../index.md](../index.md).

Drag-and-drop board: lanes of selectable card tiles, moves persisted through a move source.

**Use when:** work items move between lanes by drag-and-drop.

![A board of four lanes](../../../../shots/kanban-board.png)

## Anatomy

The board fills the space it is given and stacks two parts, `Space(1)` apart.
Ids derive from the board's id (`kb` below); the fixed parts are declared in
`kanban.glimmer.go` and `kanban_lane.glimmer.go`.

```
kb                        the board
├ kb.band                 band: a leading and a trailing slot
│ ├ kb.band.lead          takes the spare width
│ └ kb.band.trail
│   └ kb.band.settings    gear "Board settings" icon button, only while
│                         Board settings has something to edit
└ kb.lanes                lanes row, Space(GapMult) between lanes
  └ kb.col.<key>          one lane per column, in column order
    ├ kb.col.<key>.colaccent  accent bar in the lane tone's solid colour
    ├ kb.col.<key>.colhead    header row
    │ ├ kb.col.<key>.coltitle the column title
    │ ├ kb.col.<key>.colage   age caption: "last N days" ("last day" for 1),
    │ │                       only while the lane has a cap and the source is
    │ │                       age-scoped
    │ └ kb.col.<key>.colcount count chip: "3", or "3 / 5" under a WIP limit;
    │                         hidden while the lane is a loading lane
    ├ kb.col.<key>.colbody    the tiles
    │ ├ kb.card.<key>.<card>  a tile; kb.stripe.<card> at its leading edge
    │ │                       while it is coloured by a field
    │ ├ kb.col.<key>.colload.<i>  a Skeleton placeholder, only while the lane
    │ │                       is a loading lane (two of them, .0 and .1)
    │ └ kb.col.<key>.colmore  "Show N more", only while cards are held back
    └ kb.col.<key>.colempty   "No cards", only while the column is empty and
                              the lane is not a loading lane
```

- **Band.** The leading slot holds the board's filter bar (see
  [Filtering](#filtering)) while the board has filter fields; the trailing
  slot holds the Board settings gear (see [Board settings](#board-settings)); a
  slot shows only while it holds a visible widget, and the band only while a
  slot shows, so a board with no vocabulary, no fields and nothing in its
  slots has no band.
- **Lane.** A Filled surface in the quiet `SurfaceLow` tone with the Soft
  shape and `Space(2)` of padding. Its first child is the accent bar: a
  Container `Space(1)` high with the Pill shape across the lane's width, in
  the lane [tone](#tones)'s solid colour. The count chip takes the tone's soft
  pair and reads the lane's visible card count (filtered-out cards are in no
  lane and are not counted); over the WIP limit it takes the Error colour role
  instead. The board refuses a
  drop that would take a lane past its limit. A lane with an age cap captions
  its header between the title and the count ("last 14 days", "last day" for
  1; Caption typography in `OnSurfaceVariant`) while the bound source is
  age-scoped, hidden otherwise; the title still truncates first when the
  header is tight.
- **Tile.** An Elevated, selectable `Card` filled with `SurfaceHighest`, so it
  reads lighter than its lane and raised off it, with no outline at rest;
  hover raises it further and selection rings it in Primary. It holds a head
  row with the card's `Icon` (when it has one) and then the `Title`, then the
  body: a body row (`kb.row.<card>`, centre-aligned) of the `Badge` as a
  small chip in the soft pair of the card's `BadgeTone`, the label chips (which
  give way after the caption), the
  field caption (`kb.fields.<card>`, see [Card fields](#card-fields)) or a
  spacer while it has nothing to say, at Compact the progress values, and the
  assignee avatars in their own Plain container (`Space(1.5)` apart); under it,
  at Comfortable, one bar row per shown value with progress
  (`kb.bar.<card>.<field>`). A card with no badge has no badge
  chip, and a card with no badge, labels, assignees or shown text values has
  no body row. The icon draws in the Primary colour; the card's
  `IconLabel` is the icon's hover text and is never printed. A card with no
  icon shows its title alone in the head row; a card with neither has no
  head row. The title wraps, with a wrapped second line starting under the
  first line's text rather than under the icon.
- **Stripe.** While the board is coloured by a declared field
  (`KanbanCardLayout.ColorBy`), a card whose value for that field has text
  carries a stripe (`kb.stripe.<card>`) as the tile's leading widget
  (`Card.SetLeading`): a Container `Space(1)` wide with the Pill shape, inside
  the tile's padding and as tall as its slots. Its fill is the value
  [tone](#tones)'s solid token when the tone is not neutral; otherwise the
  colour an avatar labelled with the value's text takes (one function in
  `avatar.go` answers both), so equal values share a colour. No colour-by
  field, one the vocabulary does not declare, or an empty value: no stripe.
  The stripe is composition only; a theme change re-applies it.
- **Compact.** At the Compact density (`KanbanCardLayout.Compact`) a tile is
  padded `InsetUnitMd` on every side instead of the card's own padding, so it
  is visibly shorter. With no field choice (`KanbanCardLayout.Fields` nil) it
  also shows no field caption (the spacer stays in the body row) and no
  progress; a choice, empty included, shows its fields as at Comfortable, with
  each progress value on the body row instead of in a row under it. Switching
  back restores the padding and the bar rows.
- A tile stays the same `*Card` across every change to the card fields, the
  colour-by field and the density.

## Card fields

A card can show optional facts the host declares. glimmer gives no field a
meaning and reads no clock: the host names the fields, fills each card's
values, and the board shows the values of the fields that are switched on.

```
┌──────────────────────────────────────┐
│ □ Plan 448 — review the lanes        │
│ (In review)  12m · Ticket board  (R) │   badge, the shown text values, avatars
│ ▬▬▬▬▬▬▬▬▬▬▬▬▬▬▬▬▬▬▬           3 of 7 │   one row per shown value with progress
└──────────────────────────────────────┘
```

At Compact the same card keeps its caption and moves the progress value onto
the body row, between the caption and the avatars:

```
┌──────────────────────────────────────┐
│ □ Plan 448 — review the lanes        │
│ (In review) 12m · Tick… ▬▬▬ 3 of 7 (R)│
└──────────────────────────────────────┘
```

- **The vocabulary.** `SetCardFields([]KanbanCardField{{Key, Label, Shown}})`
  declares the fields in the order a tile shows them; a key given twice keeps
  its first entry. `CardFields()` reads a copy back. `Shown` is the default
  for a person who has made no choice.
- **The values.** `KanbanCard.Values` holds a card's `KanbanCardValue`s:
  `Key`, `Text`, `Tone`, and `Progress` (0..1, read only when `HasProgress`).
  A value whose key is not declared is never shown; for a key given twice the
  first wins.
- **What shows.** `ShownCardFields()` answers the keys that show, in
  vocabulary order: the person's choice (`KanbanLayout.Card.Fields`) when
  there is one, else the vocabulary's `Shown` fields; a chosen key the
  vocabulary no longer declares is dropped. `SetShownCardFields(keys)` records
  a choice the way a lane edit applies: the tiles show it at once, it is
  saved once when it changed the arrangement, and it is published on
  `SubscribeLayoutChanged`.
- **The caption.** The shown values without progress put their texts, joined
  with " · " in vocabulary order, into one Caption label in
  `OnSurfaceVariant` in the body row, between the label chips and the
  avatars (and, at Compact, the progress values). It takes the row's spare
  width and truncates with an ellipsis. A value with empty
  text adds nothing; with no text to show the spacer stays (unless a progress
  value is on the row). The caption's
  hover text lists every shown value with text as "Label: text", one per
  line, so a terse "12m" is never ambiguous.
- **Giving way.** When the body row is narrower than its parts, they give way
  in this order, each step only when the one before it was not enough: (a) the
  caption shortens, down to nothing; (b) at Compact the progress bars are left
  out, their texts stay; (c) the label chips shrink, the longest first, so a
  short label keeps its full text while a longer one still has more to give;
  (d) the badge shortens with an ellipsis. The avatars and the progress texts
  never shrink, and every child stays inside the tile at the lane's minimum
  width. With several progress values chosen, those that still do not fit
  after (d) are left out from the last field back. A shortened chip, badge or
  caption ellipsizes with its full text on hover; the caption's (or, with no
  caption, the row's) hover text names every progress value as "Label: text".
- **Progress.** At Comfortable each shown value with `HasProgress` adds a row
  under the body row: a linear `ProgressBar` over an `OutlineVariant` groove
  taking the spare width, its variant from the value's tone (neutral is the
  default variant, `Info`, `Success`, `Warning` and `Error` their namesakes),
  then the value's text as a caption, kept whole. At Compact it joins the body
  row instead, after the caption and before the avatars, keeping its ids
  (`kb.bar.<card>.<field>`, `kb.progress.<card>.<field>`), its tone and its
  text: the bar takes the spare width and is drawn only while it is at least
  `Space(8)` wide, below which it is left out and the text stays. Its text is
  not repeated in the caption.
- **Changes.** A kept tile stays the same `*Card`: a change to a card's
  values, to the vocabulary or to the shown fields rewrites only its body,
  and a shown-fields change makes no source fetch.

## Tones

A lane (`KanbanColumn.Tone`) and a card's badge (`KanbanCard.BadgeTone`) read in a `Tone`; see [Status chips and Tone](../chip/index.md#status-chips-and-tone) for the tones and their colours. The zero value is `ToneNeutral`. The accent bar and the picker swatches take the tone's solid colour and the count chip and badge chip its soft pair, all from `toneColors`; a neutral badge or count chip is the neutral wash of a Soft chip.

## Scrolling

A lane is at least `Space(60)` wide; lanes share any spare width equally. When
the lanes at their minimum width are wider than the board, the lanes row
scrolls sideways. Inside a lane only the body scrolls, vertically, so the
header stays put.

![The same board at 480 wide](../../../../shots/kanban-board-narrow.png)

## Lane limit

`LaneLimit` (Features: "Cards shown per lane", default 20, 0 = no limit) caps
the tiles a lane builds: the lane shows its first `LaneLimit` cards and a
full-width "Show N more" button under them, its label centred under the
tiles. Clicking it shows the rest of that lane until
the cards are next replaced by `SetCards` or a full source fetch.

## Selection, activation and the keyboard

Clicking a tile selects its card (`SelectedChanged`, `SelectedCardKey`) and
rings the tile; a card held back by the lane limit is never clicked, but
selecting it expands its lane. Every click on a tile also publishes the card's
key on `CardClicked` (`SubscribeCardClicked`), including a click on the card
that is already selected, so a host can open a card on one click; a drag and a
selection moved by key do not publish it. A double-click on a tile, or Enter while a card
is selected, publishes the card's key on `CardActivated`
(`SubscribeCardActivated`).

A click on a tile focuses the board. With the board focused:

| Key | Does |
| --- | --- |
| Up / Down | move the selection within its lane |
| Left / Right | move it to the nearest card in the next lane that has cards |
| Enter | activate the selected card |
| Esc | clear the selection |

A selection moved by key scrolls its tile into view.

## Card access

A card carries the row access of the row it was projected
from on `KanbanCard.Access` (mirroring `data.Row.Access`).
The zero value (`AccessWrite`) is draggable; a card whose
row access is not write cannot be dragged — `StartDrag`
refuses it and no move target is offered for it. Selection
and activation stay. At `AccessRead` the whole board refuses
card drags, as before.

## Changes keep what they can

`SetColumns`, `SetCards`, a source fetch and every source change reconcile by
key: a lane whose column is still shown keeps its widget and its body's
scroll offset, and a card whose key is still shown keeps its tile — the same
`*Card` — updated in place and moved to its new lane and position when those
change. Only new keys build widgets and only vanished keys remove them. A kept
tile keeps the id it was built with, so after a move look tiles up by card key.

## Data: the source seam

Columns come from `SetColumns` or the person's stored layout (they are
lanes, not rows).
Cards come either from `SetCards` or from a bound `KanbanSource`
(`SetSource`): the board pages the whole source in and follows its Changes —
inserts, in-place updates (including column moves), removes and reloads.
`KanbanSliceSource` is the in-memory source. `KanbanCardMapping` names the
record fields a data binding projects onto card slots (`TitleField`,
`BadgeField`, `LabelsField`, `AssigneesField`, `ColumnField`, `IconField`,
`IconLabelField`).

Moves persist through a `KanbanMoveSource` (`SetMoveSource`): the board is
fire-and-reconcile — a move shows when the source echoes it back. Without a
move source drops permute the local cards. A source that declines a move
reports `done(false)`, which publishes one `KanbanMoveFailure` on
`MoveFailed` (`SubscribeMoveFailed`); the board itself shows nothing. Cards
are movable from `NewKanban` (`Movable`, catalog Feature "Cards can be
moved"); `SetMovable(false)` makes `StartDrag` refuse and no drop target
accept a card.

A move is one `KanbanMoveTarget` — the caller's `ID` (never read by the
board), the card `Value` the move leads to, and the row's `Label` (empty
shows the dragged card's title):

```go
type KanbanMoveSource interface {
    MoveCard(card data.Key, target KanbanMoveTarget, index int, done func(ok bool))
}

// A KanbanMoveSource that knows which moves are legal for a card.
type KanbanMoveGuide interface {
    KanbanMoveSource
    MoveTargets(card data.Key) []KanbanMoveTarget
}
```

Which targets a drag gets:

| board | targets |
| --- | --- |
| `Movable` is false | none: `StartDrag` returns nil and nothing accepts a card |
| no move source | one per lane, `Value` the lane's first collected value, no label |
| a move source that is not a guide | the same, one per lane |
| a move source that is a guide | what `MoveTargets` returns, in its order |

`MoveTargets` runs on the UI goroutine when a drag starts and must not block;
a guide that does not know yet returns nil, and then nothing accepts the
drag. From any of these, a target whose `Value` no lane collects is dropped,
and so is a target in a lane at its WIP limit unless the dragged card is
already in that lane.

While a card drag is active the board shows one drop target row per target —
at the top of its lane in target order with a guide (tiles move down to make
room), or one per lane without one (at the lane's end, moving to the insertion
index under the cursor with the tiles parting around it) — and removes them
all when the drag ends; the `*Kanban` stays the one `DropTarget`. A point
inside a row resolves to that row's target, a point elsewhere in a lane with
exactly one row to it, anything else is refused. Every row draws the faint
armed ring while a drag is active and the resolved row the solid ring (see
[Drag and drop](../../../drag-and-drop.md#showing-where-a-drag-may-land));
the cursor keeps its ghost — a fresh picture of the pressed tile
(`CardDragGhost`), never a cached image of the board. `StageCardDrag` and
`EndStagedDrag` stage the rows for shots, the way the Tree stages its filter
menu.

## Values and lanes

A card's `Column` is its **value**: whatever the host's records hold, which
glimmer never interprets. A lane collects values: `KanbanColumn.Values` lists
them, and the lane shows every card holding one of them, in card order. A lane
whose `Values` is nil collects exactly its own `Key`, so a board whose lanes
list no values groups cards by lane key, as it always has. A lane whose list is
empty but not nil collects nothing (an added lane, or one emptied in the lane
editor).

- A value is collected by at most one lane: `SetColumns` keeps the first lane
  that lists it and drops it from later lanes.
- A card whose value no lane collects is in no lane and stays in `Cards()`.
- A local move (no move source) into another lane gives the card that lane's
  first collected value; a move source is told the target's `Value` the same way.
- One function answers "which lane shows this value"; `ColumnCards`,
  `WipCount`, the WIP check, drop resolution and the reconcile all use it.

**The vocabulary.** `SetValues([]KanbanValue)` gives every value a card may
hold, in the host's order, each with the `Label` to show; `Values()` reads it
back. The board uses it only for Board settings' Lanes tab, which shows
exactly while it is not empty.

**A source that serves only what is shown.** A `KanbanSource` that also
implements `KanbanValueScopedSource` is told the collected values
(`SetLaneValues`) when it is bound and whenever the lanes change which values
they collect (not on a rename or a reorder). It serves only cards holding one
of them and publishes `ChangeReload` once the served set follows. A source that
does not implement it serves everything.

**A lane can drop stale cards.** `KanbanColumn.MaxAgeDays` is how many days
after a card last changed the lane still shows it (0 = no cap). glimmer never
reads a clock for this and `KanbanCard` has no time field: the lane carries
the number, and a source that can tell a card's age applies it. A
`KanbanSource` that also implements `KanbanAgeScopedSource` is told each
collected value's cap (`SetValueMaxAge`, as a `map[data.Key]time.Duration`)
when it is bound and whenever the caps change — a days edit, a value move
between a capped and an uncapped lane — and never on a rename, a reorder or
a limit edit, the way `SetLaneValues` works. Each value takes the cap of the
lane that collects it; a value absent from the map has no cap, and nil or an
empty map means no caps. `LaneAgeAvailable()` reports whether the bound
source implements the interface. Without one the number has no effect and the
Lanes tab does not offer it.

**The layout and its store.** `KanbanLayout{Lanes, Card}` is one person's
arrangement: the lanes in order, each with its title, limit, age cap, tone
and values, and in `Card.Fields` the card fields they chose to show (nil:
no choice, the vocabulary's `Shown` fields show; a non-nil list, empty
included, is the choice — see [Card fields](#card-fields)), in `Card.ColorBy` the field
whose value colours a card's stripe ("" for none) and in `Card.Compact` the
density.
`EncodeKanbanLayout` / `DecodeKanbanLayout` write and read it as versioned,
canonical JSON (an unknown version errors). The wire carries the cap as
`maxAgeDays`, omitted when 0, at version 1: text written before the cap
existed decodes with 0 everywhere. The tone travels as `tone`, a word
(`info`, `success`, `warning`, `error`), omitted for neutral, still at version
1; a missing or unknown word decodes as neutral. The card-field choice
travels as `card: {fields: [...]}`, omitted while nil and kept as `[]` when
empty, still at version 1; text without it decodes to nil, and a loaded
choice replaces the default. The colour-by field travels as `card.colorBy`
and the density as `card.compact`, each omitted when zero, still at version
1, so text written before them decodes to none and comfortable; the `card`
object is omitted while all three are zero. `SetLayoutStore(store)` installs
the host's `KanbanLayoutStore` and loads at once; `nil` removes it.

- `SetColumns` sets the shown lanes until a stored layout has been loaded
  or a Board settings edit or a `SetShownCardFields`, `SetCardColorBy` or
  `SetCardCompact` choice applied. From then on the arrangement is the
  person's and a later `SetColumns` is ignored.
- Store answers may arrive on any goroutine. They are queued and applied on
  the UI goroutine from `Update` and from the public layout methods; a
  replaced store's late answers are ignored (an install generation).
- `LayoutError()` is the last load or save error, `""` when none.
  `SubscribeLayoutChanged` fires after the shown lanes or the shown card
  fields, the colour-by field or the density change through the store,
  Board settings or the setters.
- `NewMemoryKanbanLayoutStore()` is the synchronous in-memory store for tests
  and shots. Without a store Board settings still works and the arrangement lasts
  for the life of the widget.

## Board settings

The band's gear (`kb.band.settings`, the tooltip "Board settings") opens
Board settings in a `Popover` anchored to it, no wider and no taller than the
board. It holds two tabs, and a tab shows only while it has something to
edit: **Lanes** while the value vocabulary is not empty, **Cards** while card
fields are declared. With both, a `TabView` shows them; with one, the tab
strip is hidden and that tab's content shows alone; with neither the gear is
hidden (`SettingsAvailable()` is false). The tabs follow the vocabularies
while it is open, keeping the tab that was showing.

`OpenSettings` opens it on the first available tab and `OpenSettingsTab(name)`
("Lanes" or "Cards") on that tab; `CloseSettings` closes it, and
`DrawSettingsOverlay` paints it for render paths with no popup layer. They are
exported for tests and shots. Esc, a click outside, or Done closes it.
Opening it edits nothing and saves nothing; every edit applies to the board
at once and, with a store, is saved once. Done only closes.

```
kb.settings                   Board settings (kanban_settings.glimmer.go), a
│                             Surface panel padded Space(2)
├ .head
│ └ .title                    "Board settings", inset Space(1)
├ .tabs                       TabView, only with both tabs: "Lanes", "Cards"
├ .single                     the one tab's content, only with one tab
└ .foot
  ├ .foot.fill                spacer
  └ .done                     "Done", the one Filled button
```

Inside the `TabView` a tab's content is inset `Space(2)` from its content
surface; alone in `.single` it takes no padding, so its help line or captions
share the title's left edge.

### The Lanes tab

![Board settings open on the Lanes tab](../../../../shots/kanban-lane-editor.png)

```
kb.settings.lanes             the lane editor (kanban_lane_editor.glimmer.go)
├ .head
│ └ .help                     one line of help, inset Space(1)
└ .row                        scrolls sideways (and down on a short board)
  ├ .pool                     "Not on the board": every uncollected value
  ├ .lane.<key>               one column per lane, in lane order
  │ ├ .head: .title (Bare TextInput), .left, .right, .remove (icon buttons)
  │ ├ .limit                  "Limit", blank or 0 = no limit
  │ ├ .age                    "Days shown", blank or 0 = no cap; only while the
  │ │                         bound source is age-scoped, never on the pool
  │ ├ .tone                   compact SwatchPicker of the five tones; never on
  │ │                         the pool
  │ └ .values                 the lane's values as chips, wrapping
  └ .add                      "Add lane"
```

- Picking a tone swatch (the swatch's hover text names the tone) is an edit
  like any other. A title, limit or days edit applies as you type without
  rebuilding the tab, so the field keeps focus.
- The help line and the first column's outline share one left edge: the help
  sits in an inset head and the row keeps `Space(1)` of padding all round so
  the drop ring has room. Alone, they share it with the title too.
- Drag a value chip (payload `KanbanValuePayloadType`,
  `application/x-glimmer-kanban-value`, data the value key) onto a lane to
  append it there, or onto the pool to take it off the board. While a value
  drag is active every column that would accept it shows the faint drop ring
  and the one under the cursor the solid ring; the column it came from shows
  none. See [Drag and drop](../../../drag-and-drop.md#showing-where-a-drag-may-land).
- Remove puts a lane's values back in the pool. Add lane appends "New lane"
  with a fresh key and no values. Move left and Move right are hidden on the
  first and last lane.
- The pool lists vocabulary values in vocabulary order; a value a lane lists
  that is not in the vocabulary still shows in that lane, by its key.

### The Cards tab

![Board settings open on the Cards tab over a board coloured by Parent](../../../../shots/kanban-card-settings.png)

```
kb.settings.cards             the card settings (kanban_card_settings.glimmer.go)
└ .groups                     three groups on one top edge, Space(3) apart
  ├ .fieldsgroup
  │ ├ .fieldslabel            "Fields" (Subtitle)
  │ └ .fields                 Checkbox group: one option per declared field,
  │                           in vocabulary order, checked when shown
  ├ .colorgroup
  │ ├ .colorlabel             "Colour by" (Subtitle)
  │ └ .colorby                single-select ComboBox: "None", then each
  │                           declared field's label, in that order
  └ .densitygroup
    ├ .densitylabel           "Density" (Subtitle)
    └ .density                Segmented ButtonGroup: "Comfortable" | "Compact"
```

- **Fields** calls `SetShownCardFields` with the ticked keys; **Colour by**
  calls `SetCardColorBy` with the chosen key ("" for None); **Density** calls
  `SetCardCompact`. See the stripe and Compact under [Anatomy](#anatomy).
- Each control shows the current layout when Board settings opens and
  follows it when it changes underneath (a store load, a setter call, a
  vocabulary change) without firing an edit. A colour-by key the vocabulary
  does not declare shows as None.

![The board at the Compact density](../../../../shots/kanban-board-compact.png)

## Filtering

A board takes a filter like the ones a Tree makes, and that filter decides
which cards show. A board has no columns; the things a person may filter on
are declared by the host as **filter fields** (`KanbanFilterField`: `Ref`,
`Title`, `Kind`, `Options`), which need not appear on a card at all.

- `SetFilterFields` replaces the vocabulary (`FilterFields` reads it back):
  refs are unique (a duplicate keeps the first) and a field's index is the
  "column" index the filter interfaces speak of. Rules follow their field
  by `Ref` across the change: a reordered field keeps its rule at its new
  index, and a rule whose field is gone is dropped. `SetFilterFieldOptions`
  replaces one choice field's value list, for a host whose lists arrive
  later. `Kind` is text, number, choice, date or flag (`FilterKindAuto`
  reads as text).
- One rule (`predicate.Node`) per field index, joined under a `FilterLogic`
  (`FilterLogicOf` / `SetFilterLogic`). The board implements `FilterTarget`
  and `RuleTarget`, so the chip bar ("Add filter", one chip per rule) and
  the rule editor work with no board-specific branch. `FilterEnabled` is
  true exactly while the board has filter fields; `PushdownStatus` is always
  true. `SubscribeFilterChanged` fires once per change of the rules or the
  logic, and not when nothing changed.
- `Query()` joins the rules under AND or OR with no sort; `SetQuery`
  replaces the whole set atomically and errors without changing anything on
  an unknown ref, a child naming two fields, a `state.` ref (a board has no
  row state) or a sort (a board has no sort). A board is a `savedQueryHost`,
  so `SubscribeQueryChanged` fires once per change.
- Who applies the filter: a bound source that implements
  `KanbanFilteringSource` gets `SetWhere(Query().Where)` at bind time and
  on every query change, and applies it over every card it serves — the
  board does no filtering of its own. Otherwise (a source without it, or
  cards set with `SetCards`) the board filters the complete set it holds in
  memory, resolving the refs `title`, `badge`, `iconLabel`, `column`,
  `labels` and `assignees` (the two lists match when any entry matches; any
  other ref is absent). A filtered-out card is in no lane, is not counted in
  a lane's header, and stays in `Cards()`; if the selected card is filtered
  out the selection clears.
- Saved filters work the way they do on a Tree, over the same
  `savedFilterSession`: `SetSavedFilters` installs the host's store, and the
  bar shows the same picker — shared filters, "Visible to" and the
  per-person default — with no board-specific code. `OpenSavedFilterMenu`,
  `OpenSavedFilterSave` and `DrawSavedFilterOverlay` are exported for tests
  and shots.

![A filtered board with an edited saved filter](../../../../shots/kanban-filter.png)

![The saved-filter menu open over that board](../../../../shots/kanban-filter-menu.png)

## Loading

From `SetSource` binding a non-nil source until the first `Page` answer of
that binding arrives — whether it carries cards or an error — the board is
awaiting its first answer. Binding another source starts the wait again;
`SetSource(nil)` and a static write (`SetCards`) end it. A refetch after
the first answer does not re-enter it.

While the board awaits its first answer, every lane holding no card is a
loading lane: it shows two Skeleton placeholders (`kb.col.<key>.colload.0`
and `.1`, Rounded, `HeightUnits` 20) in its body, no "No cards" label, and
its count chip hidden. A lane holding cards set before the source was bound
shows its tiles and count as usual. When the first answer arrives — cards
or error — the placeholders leave, the count chips show again, and lanes
follow their usual rules.

![A board whose source has not answered](../../../../shots/kanban-loading.png)

## Failed fetch

When the first fetch from a bound source fails, the board shows the
shared error line ("Could not load data.") with a "Try again" button in
the body, instead of empty lanes. Clicking the button asks the source
again. A failure never shows the empty state.

## Empty state

An empty board can fill its body with an
[EmptyState](../../display/empty-state/index.md) — icon, bold title, muted
hint and one Filled action — instead of blank lanes. Four data Fields
configure it: `EmptyIcon` (default `inbox`; empty hides the icon),
`EmptyTitle`, `EmptyHint` (empty hides it) and `EmptyAction` (the button's
label, with an add icon; empty hides it). Clicking the button publishes the
catalog signal `EmptyAction` (`SubscribeEmptyAction(func()) func()`).

It shows only while all of these hold:

- `EmptyTitle` is set (nothing shows otherwise);
- no lane holds a card;
- loading is finished: static cards are complete, and a bound source's
  fetch has answered;
- no filter rule is active — a filter that matches nothing is not empty
  data, so that body stays blank.

It is centred in the lanes row: a body taller than the block splits the free
space equally above and below it. The lanes keep their headers while it
shows — so a lane stays a drop target — but their per-lane "No cards"
labels hide. While shown it is one of the board's `Children()`, so its
button is clickable and focusable; otherwise it is not, and `AllChildren()`
always lists it once built.

## Variants

- [Default](default.md) - lanes of selectable cards.
