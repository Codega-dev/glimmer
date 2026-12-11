# Tree — Filtering a hierarchy

How a column filter treats rows that nest.

Widget overview: [index.md](index.md).

## Filtering a hierarchy

A filter on a hierarchy keeps every row that matches plus every ancestor
of a match, so a match always lists with its path. Rows kept only as that
path are *context rows*: they render exactly like matches (no distinct
treatment), and selection, the keyboard cursor, row activation and the
match count treat them as any other listed row — except the count itself
(`FilteredCount`), which counts matching rows, not context rows. The
children of a matching row are still filtered: a matching folder does not
bring in its contents. Row-state rules (`state.selected`,
`state.hovered`) follow the same ancestor rule; a flat tree behaves
exactly as before, since no context rows can exist.

While a data rule is active, a collapsed row hiding matches below it draws
expanded (the *reveal*), so the matches show without opening each folder.
The reveal never writes `Expanded`: caret-toggling a revealed row records
a collapse override instead, and the override is discarded whenever the
rule set changes or the last rule clears — the user's own expansion state
comes back untouched.

The verdicts are computed in one post-order pass per refresh (one
predicate evaluation per held node), never once per row, so large trees
stay linear.

A source-backed level the Tree does not hold completely cannot know
whether an unfetched descendant matches, so those levels keep per-level
filtering — a row lists only when it matches itself. A `FilteringSource`
that returns matching rows plus their ancestors gets ancestor context
with no Tree change. See the bound-filter contract in `inputs/tree_query.go`.

## Combining filters

When more than one column holds a filter, each column's funnel popup
leads with a segmented AND/OR choice ("Combine with other filters") that
switches how every active filter combines; with a single active filter
the choice is irrelevant, so the popup shows no such control. With OR,
every chip after the first starts with "or".

The funnel popup's "filtered after loading" note appears only for a rule
a bound source cannot apply (the Tree must fetch every page before it
can filter) — never for an in-memory `SliceSource`, which already holds
every row.

## Where the filter's options come from

`Tree.ColumnFilterOptions(col)` is the one option source of the funnel popup,
the filter bar, the rule editor and the Choice editor's look. Its base list is,
in order: the host's `ColumnFilterOptionsFor` when it answers; else, for an
`EditChoice` column, the Editor's `Options` followed by any loaded distinct value
not among them (unbound or slice-backed tables only); else the loaded distinct
values (same tables). A remotely-paged table with none of these offers none and
the filter falls back to free text.

A column with `ValueIcons` (or chip style) then lists the options whose value
has an entry first, in `ValueIcons` order, the rest in their own order, and
every option takes its Label, Icon, Tone and Chip from the column: a host's own
non-empty label is kept, an unmapped value is a neutral chip. A column with no
`ValueIcons`, Editor or chip style returns its base list unchanged. In a chip
column the "is one of" list and the single-value list show each option as the
same status chip the cells draw. The filter is still by the raw value.
