# Tree — Query value

A Tree's filter and sort as one persistable value (`TreeQuery`).

Widget overview: [index.md](index.md).

## Query value

`TreeQuery` is a Tree's filter and sort as one value: `Where`
(`predicate.Node`, zero means no filter, an `and`/`or` root carries the
`FilterLogic`) plus `Sort` (`QuerySort{Field, Dir}`, zero means natural
order). The Tree sorts by one column, so the value holds one sort, not a
list. Columns are named by their rule ref (`Field`, else `Title`), never
by index, so a query survives a column reorder; `state.*` rules are
included as written.

`EncodeTreeQuery` produces versioned JSON text that is canonical — equal
queries encode to equal text, with `and`/`or` children and set members
sorted and operators in `predicate` canonical form — and `DecodeTreeQuery`
reads it back; `TreeQuery.Equal` compares the encodings. Hosts persist the
encoding, not operator ordinals.

`Query()` builds the value from `ColumnRule` (flat funnel filters and
nested rules alike), joining columns under the current `FilterLogic`; one
column's rule stays bare. `SetQuery` is atomic: a bare leaf, a `not`, or
an `and`/`or` whose children each touch one column splits into one rule
per column (two children on the same column join under the root operator),
with the root operator setting the logic; an empty query clears every
rule and returns to natural order. A child touching two columns errors and
names the child; a ref (or the sort field) naming no current column errors
listing every unplaced ref, so a renamed column surfaces instead of a
silently dropped filter — and nothing is applied on error. Applying
replaces the rule set and the sort in one step: one filter publication,
one sort publication (only when each actually changed) and one source
re-query. `SubscribeQueryChanged` fires once per change from any
front-end, and not for a no-op.

The totals row follows the query: its values reduce the rows the current
rules list, delegated to an `AggregatingSource` with the rules the source
accepted or reduced in memory over the complete root level, and they are
asked for again when the delegated rules change. See [totals.md](totals.md).

## Saved filters

A saved filter names a query so people come back to it (`SavedFilter`:
`Name` plus a `TreeQuery`). `SetSavedFilters` installs the host's
`SavedFilterStore` (nil removes it); the Tree owns the list cache, the
active filter, the edited flag and the UI, while the store owns storage.
`NewMemorySavedFilterStore` is the synchronous in-memory store for tests,
the showcase and the shots: it serves one viewer, `SetAudiences` sets what
it offers, and `Seed` stores a filter exactly as given — another author's,
read-only included. It refuses an audience it was not offered and refuses
to replace or delete a filter seeded read-only.

### What the host supplies

Each filter the store lists carries, besides its name and query:

- `Audience` — the host's opaque id for who the filter is shared with; ""
  means private to whoever saved it. glimmer never interprets the id.
- `AudienceLabel` — the host's display name for that audience ("Sales");
  "" when private.
- `Author` — the display name of whoever saved it; "" when that is the
  viewer.
- `ReadOnly` — the viewer may apply and copy the filter but may not change,
  rename, re-share or delete it.
- `Default` — this is the viewer's default for this Tree. The default
  belongs to the viewer, not to the filter: anyone may make someone else's
  shared filter their default. At most one filter in a listing carries it.

`List` answers with a `SavedFilterListing`: the `Filters` the viewer can
see and the `Audiences` (`SavedFilterAudience{ID, Label}`) the viewer may
share with, in offer order. "Only me" is never in that list — it is the
picker's own first choice and means `Audience == ""`. `Save` creates or
replaces the name, query and audience and ignores `Default`,
`AudienceLabel`, `Author` and `ReadOnly`; `SetDefault(id)` makes a filter
the viewer's default and `SetDefault("")` clears it, publishing `Changes`
like a save.

Who may see a filter, who may change it, and what an audience is are the
host's decisions. glimmer holds no such concept: it shows the audience
label and the author it is given, hides what `ReadOnly` forbids, and leaves
enforcement of the rules themselves to the store.

### Store contract and the Tree's calls

The store contract is async: `List`/`Save`/`SetDefault`/`Delete` take
`done` callbacks that may fire on any goroutine, and `Changes` broadcasts
every committed save, default change and delete. Both may arrive on the
store's own goroutine, so they only enqueue: the Tree applies every result
on the UI goroutine on the next frame — `Tree.Update` drains the queue each
frame, the way it polls a `Poller` source, and every public saved-filter
method drains first — so a background store needs no extra marshalling. A
`Changes` broadcast queues a re-list; the `List` it leads to is issued from
the UI goroutine during the drain. With nothing queued, `Update` costs one
locked check: no publish, no repaint. A synchronous store (the memory
store) settles inside the call that issued the request.

`SaveNewFilter(name, audience, makeDefault)` stores the live query, private
or shared with an offered audience. `EditSavedFilter(id, name, audience,
makeDefault)` renames, re-shares, or both, keeping the stored query.
`makeDefault` is applied after the save succeeds through the store's
`SetDefault`; an edit that unticks it on the current default clears the
default. `SetDefaultSavedFilter(id)` sets or (with "") clears the default
directly and works on a read-only filter. Read-only is enforced in the
Tree, not only hidden in the picker: `SaveActiveFilterChanges`,
`EditSavedFilter` and `DeleteSavedFilter` on a read-only filter return an
error and call no store. Names must be unique among the viewer's own
filters only (`Author == ""`): two authors may each share a filter with the
same name. `SavedFilterAudiences()` reads the last listing's audiences.

`SavedFilterState.Busy` (and `SavedFilterBusy()`) is true while a write is
in flight: from the `Save`, `SetDefault` or `Delete` handed to the store
until its result — and, after a success, the `SetDefault` a save leads to
and the re-list that ends the sequence — has been applied. It is part of
the published snapshot, is never observed true after a call to a
synchronous store returns, and clears when the store is replaced or
removed. The snapshot also carries `Audiences`.

`ActiveSavedFilter` is the applied filter; `SavedFilterEdited` is true
when the live query no longer equals it. `SubscribeSavedFilterChanged`
fires on any change to the list, the audiences, the active filter, the
edited flag or `Busy`.
`ApplySavedFilter` restores through `SetQuery` — if that errors (a column
was renamed) the active filter does not change and the error is kept for
the picker, with nothing applied half-way. `ClearSavedFilter` clears the
query and the active filter ("All rows"). If the active filter leaves a
later listing — deleted or unshared elsewhere — the Tree keeps its query
and clears the active filter. On the first successful `List` after install
the viewer's `Default` applies, whoever authored it, but only onto a
pristine (empty) query — it never replaces a query the person already set.

### The picker

A saved filter holds the filter and the sort, and nothing else: not
expansion, not column layout or widths. What the rows show and in what
order restores; how the table is dressed does not. The FilterBar shows the
picker first (before the add button and the chips) while a store is
installed: the active name with its dropdown arrow while one is active (a
bookmark icon button, tooltip "Saved filters", while none is), a dot plus
inline Edited/Save/Revert while edited — Save only when the filter is not
read-only.

The menu lists the viewer's private filters by name, then one section per
audience — sections ordered by `AudienceLabel`, filters by name inside —
with a divider after each section, then "All rows (no filter)", a divider
and the actions. A filter the viewer shared sits in its audience's
section. A row's second line joins with " · " whichever apply, in order:
the audience label, the author (when not the viewer), "default", "edited";
a private, non-default, unedited filter has none. The actions show only
when they can act, never disabled: Save changes (edited, not read-only),
Save as new… (always; starts on "Only me", so copying a read-only filter
makes a private copy), Edit… (active, not read-only; the save popover
titled "Edit filter", preseeded with the name, audience and default flag),
Make my default / Stop using as my default (any active filter), Revert
changes (edited) and Delete (active, not read-only) — delete confirms.

The save popover validates a unique name, offers a "Visible to" select —
"Only me" then the listing's audiences in order, built only when the
listing has audiences, so a host without sharing sees no such field — a
"Make my default" checkbox, and summarises the query ("Saves: 2 filters,
sort Created ↓"). Every store or apply error shows as a supporting line
with nothing applied half-way. In the picker menu that line is the
`Menu`'s error line (`SetErrorText`): a red error icon and a wrapped red
caption beneath the rows so the full message reads — never a disabled row
(scene `tree-saved-menu-error`).

The save popover and the delete confirmation wait for the store — the
save popover through the whole save-then-`SetDefault` sequence. A blank
or taken name errors inline at once; otherwise, while the Tree is `Busy`,
the popover stays open with its buttons hidden (never disabled) and an
indeterminate circular progress indicator in their row, the name keeping
its text. When the write settles without an error the popover closes;
with one, the buttons come back and the store's error shows in place — as
the name field's supporting line, or as a line in the delete confirmation
— so the person can retry or cancel. Dismissing a popover mid-write is
safe: the write still completes and the picker updates from the snapshot.
The inline Save beside "Edited" and the menu's Save changes have no place
for an error, so the menu opens with its error line once a failed write
has settled — not when the call returns.
