# NotificationList

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

One widget for every "a message with a title, an icon, a tone and an
optional button" shape: an inline banner, a floating toast, and a
persistent feed are the same item (`Notice`) presented three ways. Pick the
presentation with `ListLayout` (catalog field `Layout`) and the item's look
with `Surface`; the list collects its items from three concatenated
sources — authored children, posted items, and a bound `DataSource` — so a
lone banner, a stack of validation errors, and a per-recipient feed all
come out of the same constructor. Constructor `NewNotificationList(id)`.

**Use when:** the person needs to see one or more messages — a single
inline error, a stack of results, a transient confirmation, or the feed
they open the app to read. For a bare unread count reach for
[Badge](../badge/index.md). `Alert`, `AlertGroup` and `Snackbar` covered this
same ground; they are gone now, folded into this widget — a lone banner is a
Stack, a validation list is a Stack, and a floating confirmation is Toasts.

## The item: `Notice`

`Notice` is the one item widget behind every layout: an icon, a title
Label, a wrapped body Label, an optional meta Label (a relative time or
other trailing text), an unread dot, an optional action Button, and an
optional close Button in the `ButtonIcon` variant. Nothing is hand-painted
— every glyph is a child Label or Button, so each keeps its own ripple,
focus ring and accessibility, and `Notice`'s own `Draw` paints only the
background fill and ring.

Data fields: `Title`, `Body`, `Icon` (overrides the severity's default
glyph), `Severity` (`NoticeInfo` / `NoticeSuccess` / `NoticeWarning` /
`NoticeError`), `ActionLabel`, `ActionURL`, `Meta`, `Unread`, `Dismissible`.
No action button renders when `ActionLabel` is empty; no close button
renders when `Dismissible` is false — never a disabled one. Severity is
per-item data, not a variant, so one feed can mix an error row and an info
row.

`Notice` is registered in the catalog with an empty `Category`, so it never
appears as a top-level palette entry (glimmer has no dedicated
member-only-widget marker; an empty `Category` is the narrowest existing
one, and it is what already excludes a widget from the palette
projection). It only ever lives inside a `NotificationList`, which styles
every `Notice` it builds through its Descendants rules for the `"Notice"`
StyleRole — the same mechanism Tree uses to style `TreeCell`.

### The five surfaces

`Surface` picks the item's colour treatment. Colour always derives from
`Severity`'s role; `Surface` only changes how that role renders. The one
colour rule: **a status hue drawn as an icon, text or a ring on anything
but its own saturated fill is the severity's `On*Container` token**
(`OnErrorContainer`, `OnWarningContainer`, `OnSuccessContainer`,
`OnInfoContainer`). The saturated role (`Warning`, `Error`, …) is only ever
a fill: bare on the page it falls below 3:1 as an icon and 4.5:1 as text
(amber worst of all), while `On*Container` is built to read on its
container and on every surface tone (see
[theme-and-tokens](../../../theme-and-tokens.md#contrast-by-construction)).

- **`NoticeStandard`** (default) — the severity's soft `*Container`
  background, with the icon, title, body, action and close all in its
  `On*Container` ink. Alert's historical look.
- **`NoticeFilled`** — the saturated role as a solid background, text and
  icon flipped to the legible on-colour (`OnError`, `OnWarning`, …).
- **`NoticeOutlined`** — transparent: no fill at all, so the parent surface
  shows through, under a one-pixel `On*Container` ring; icon, title and
  affordances are the same `On*Container` shade. Put it on any surface tone.
- **`NoticeInverse`** — Snackbar's dark bar, and tone-agnostic: it ignores
  `Severity` entirely and always renders the same inverse-surface tones,
  because a floating confirmation reads as neutral chrome, not as a status
  colour. It floats at the Material 3 snackbar's elevation, level 3, casting
  the same drop shadow a menu does; the level is fixed by the surface (no
  field), and every other surface sits in the page at level 0.
- **`NoticeRow`** — flat: no fill, no ring, the icon alone carries the
  status (in `On*Container`) and the title sits in the ambient ink
  (`OnSurface`). What every List row uses.

`NotificationList.Surface` is the list-level field every Stack/Toasts item
inherits; the **List** layout always forces `NoticeRow` regardless of this
field, since a row reads as part of the feed, not as its own card.

## The three layouts

`ListLayout` (catalog field `Layout`) picks the presentation; `Surface`
stays a separate field, so a designer recombines them freely. Six built-in
variants pin common combinations — see [Variants](#variants) below.

- **`NotificationListLayoutList`** (default) — the Tree-backed feed: paged rows, a per-row
  action button and dismiss, `TitleField`/`BodyField`/… reading a bound
  source's records. Unchanged from the feed the previous revision of this
  widget shipped — see [Fields](#fields), [Signals](#signals) and
  [Behaviour](#behaviour) below.
- **`NotificationListLayoutStack`** — a vertical stack of `Notice` widgets in the page's own
  layout (`AlertGroup`'s shape, generalised). `MaxVisible` caps how many
  show while `!Expanded` (0 = all); past the cap a "+N more" button appears
  (plain "More" when the total isn't known — a streaming bound source) and
  expands the stack on click. `GapMult` overrides the inter-item gap as a
  `Space` multiple. **A single posted item reads as a plain banner** — see
  [Single-banner methods](#single-banner-methods).
- **`NotificationListLayoutToasts`** — `Notice`s floating at `Anchor` (the six screen
  corners/centres, mirroring `Snackbar`'s `SnackbarAnchor`), drawn through
  an overlay pushed while any toast is showing and popped when empty.
  `Measure` reports zero: Toasts never occupies inline layout space. Only
  items that arrive *after* the list is mounted ever toast — the initial
  load (whatever was already posted, authored, or loaded from the bound
  source at mount time) never does; later arrivals wait in arrival order
  in a queue until a slot under `MaxVisible` (default effectively 3) frees.
  Each shown toast runs its own `AutoHideDuration`-frame countdown from
  when it appears (0 = never auto-hide); hovering the toast pauses its
  countdown.

### Expiry is not dismissal

A toast timing out **never** writes `ReadField` or `DismissedField` — it is
purely a local, transient presentation state. Only the close button is a
real dismissal: for an authored item it is detached, for a posted item it
is removed, and for a bound source row it writes `DismissedField` through
the source's write seam exactly like the List layout's dismiss column.
Both paths publish `Dismissed` and the nullary `Closed` signal; a timeout
publishes neither.

## Sources and posting

A list's items come from three sources, concatenated in this fixed order
(`data/concat.go`'s `Concat[T]`, a `PagedSource[T]` that walks its
parts in sequence, sums `Total` when every part is sized, and republishes
each part's changes):

1. **Authored children** — static `Notice` widgets a consumer declares in
   code: `list.AddNotice(w)` / `list.RemoveNotice(w)`. `AddChild` /
   `RemoveChild` of a `Notice` are the same as `AddNotice` /
   `RemoveNotice` — the child-method trio routes together (`InsertChild`
   appends, because `HonorsChildIndex` is false).
2. **Posted items** — `list.Post(NoticeData{...})` returns a generated key;
   `list.Remove(key)` detaches one; `list.Clear()` detaches every posted
   item (authored children and the bound source are untouched). `NoticeData`
   is the plain struct of `Notice`'s data fields, so a caller posts a
   message without building a widget.
3. **The bound source** — `SetSource(DataSource)`, read through the same
   `TitleField`/`BodyField`/… mapping the List layout's rows use, so
   authored, posted, and bound items all round-trip through one field
   vocabulary.

The **List** layout feeds its Tree from the concatenated source (so
authored and posted items appear as rows too, not just bound ones); Stack
and Toasts read it directly to build `Notice` widgets, reusing an authored
item's own widget identity and constructing a fresh one for a posted or
bound row.

## Single-banner methods

A lone message — the common case for a Stack used as an inline banner —
reads like one call, not like posting-then-styling an item by hand:

- **`Set(NoticeData)`** replaces every posted item with exactly one.
- **`ShowInfo(msg)` / `ShowSuccess(msg)` / `ShowWarning(msg)` /
  `ShowError(msg)`** are `Set` with that severity and `msg` as the body,
  then `Show()` — the direct replacement for `Alert.ShowError` /
  `ShowWarning`.
- **`SetBody(msg)` / `SetTitle(t)` / `SetSeverity(s)`** edit the single
  posted item in place, creating it when there is none.
- **`BodyText()`** reads it back.
- **`Open`, `Show()` / `Hide()`** control the whole list's visibility:
  `Measure` reports zero and nothing paints while closed, exactly like
  `Alert.Open`. Stack and Toasts also report zero whenever they hold no
  visible item, even while `Open`.

## Fields

List rows (and the field-mapped view of authored/posted items) read a
record through named fields — catalog `Field` entries, so the inspector
and the binding dialog can remap them — defaulting to the notifications
table's column names, so a source keyed by those names needs no setup:

| Field | Default | Use |
|---|---|---|
| `TitleField` | `title` | headline (`TreeNode.Label`) |
| `BodyField` | `body` | supporting line (`TreeNode.Detail`, wrapped) |
| `SeverityField` | `severity` | leading icon + its colour role |
| `IconField` | `icon` | overrides the severity icon when set |
| `TimeField` | `created_at` | trailing relative time ("3m", "yesterday") |
| `ReadField` | `read_at` | unread dot while empty; written on read |
| `DismissedField` | `dismissed_at` | written on dismiss |
| `ActionLabelField` | `action_label` | the button's text; empty = no button on that row |
| `ActionURLField` | `action_url` | what the button opens via `nav.Open` |
| `ScopeField` | `scope` | a small chip ("Server", "Group") when not `user` — List layout only |

A row with an empty action label renders no button, not a disabled one.

## Signals

`ActionTapped`, `Dismissed(RowActivated)`, `MarkedRead(RowActivated)`, and
the nullary `Closed` — publishers, never callback fields. `Closed` fires
alongside `Dismissed` whenever any item (authored, posted, or a bound row)
is closed by the person; it carries no payload, which is what a
single-banner caller subscribes to (a `Dismissed` handler expecting a Tree
row has nothing to read for a Stack/Toasts close). The Tree's own
`RowClicked`, `Activated`, `RowsChanged`, `SelectionChanged` remain
available for the List layout, and `RowAction` (cased by column) still
receives `Row`. Bind outputs `selectedRow`, `activatedRow` and `actionRow`
carry over.

## Behaviour

**List layout** (unchanged): tapping the action button publishes
`ActionTapped`, marks the row read, then opens the row's URL through
`nav.Open` when non-empty; a missing router (`ErrNoRouter`) is swallowed
after the signal fired. On dismiss the list writes `DismissedField`
through the source and publishes `Dismissed` + `Closed`; the row hides
locally until the source reloads. A row click marks it read.
`MarkRead`/`MarkAllRead`/`Reload` work exactly as before — see the
[contributing](../../../contributing.md) write-seam notes. `MarkAllRead()`
touches only the loaded rows.

**Stack/Toasts layout**: closing an item routes the same way regardless of
origin — authored detaches, posted removes, bound writes through (or marks
locally when there is no writer) and hides until reload — then publishes
`Dismissed` + `Closed` and rebuilds the presentation.

## Empty state

Off by default: nothing changes until `EmptyTitle` is set. With no title
the List layout keeps today's look — a single centred muted
"No notifications" label once a page has landed and the feed holds no rows.
With a title the list shows its configured `EmptyState` (`EmptyIcon` the
inbox glyph by default, `EmptyTitle`, the muted `EmptyHint`, and the Filled
`EmptyAction` button) in that same slot, under the same rule, and hides the
muted label. The empty state never shows while loading, while the feed
holds rows, or in the Toasts layout (which takes no inline space). Clicking
its action button publishes the nullary `EmptyAction` signal
(`SubscribeEmptyAction`).

## No count — bind a Badge instead

The widget offers no unread count, by design: it only ever holds the page
of rows it has loaded, and the "never filter a partial set" rule applies to
counting too — a count over a window would pose as a count over the table.
Bind an unread Badge to a value sink on the same table (`read_at is null`)
through the existing aggregate source, which counts the whole table.

## Variants

Density (List layout rows):

- [Default](default.md) — two-line rows: headline plus supporting line.
- [Compact](compact.md) — headline-only rows, denser.

Layout + surface starting points (`Layout`/`Surface` stay plain fields, so
a designer can recombine them beyond these six):

- [List](list.md) — the Tree-backed feed, explicit.
- [Stack](stack.md) — a vertical Notice stack, Standard surface.
- [Stack Filled](stack-filled.md) — a vertical Notice stack, Filled surface.
- [Stack Outlined](stack-outlined.md) — a vertical Notice stack, Outlined surface.
- [Toasts](toasts.md) — floating Notices, Inverse surface.
- [Toasts Light](toasts-light.md) — floating Notices, Standard surface.
