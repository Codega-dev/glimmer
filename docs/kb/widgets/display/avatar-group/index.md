# AvatarGroup

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

The people on a record — assignees, watchers, reviewers — as an overlapping
stack of [Avatars](../avatar/index.md), with a "+N" circle standing for the
ones that do not fit (MUI AvatarGroup). It is built for a table column: one
row field holding a list of names binds to it through a cell template.

**Constructor:** `NewAvatarGroup(id)` — an empty group (no names, `Max` 4,
the table-row geometry below).

## Names

`Names` is the data: a comma-separated list of display names.
`SetNames(s)` is the writer a binding uses: it splits on `,`, trims each
name, drops empty ones and rebuilds the avatars. Each shown name gets an
Avatar labelled with its initials ("Ada Byron" → "AB", the same initials
Kanban cards use) and coloured by the Avatar's stable hash tone; hovering it
shows the full name as a tooltip. An empty `Names` shows nothing: the group
measures zero wide and one circle tall. Under `core.PreviewTree` a name-less
group draws three sample names.

The catalog entry declares `names` as its bindable input (`string`, setter
`SetNames`, property `Names`), so a data wizard can bind it like any other
string.

## Max and the overflow circle

`Max` (default 4) is the most circles shown, **including** the overflow
circle, as MUI's `max` is:

- with `n <= Max` names every name shows and there is no overflow circle;
- with `n > Max` the first `Max-1` names show, then a "+K" circle for the
  other `K = n - (Max-1)`.

Seven names at `Max` 4 show three avatars and "+4"; four names at `Max` 4
show all four. A `Max` below 2 reads as 2 (one name and the overflow
circle). The overflow circle is neutral — `SurfaceHigh` fill with
`OnSurfaceVariant` text — and its tooltip lists the hidden names, joined
by ", ".

## Geometry and the ring

All geometry is the widget's own, as `Space` multiples (style fields):

| Field | Default | Meaning |
|---|---|---|
| `SizeUnits` | 7 (28dp) | each circle's diameter — a table-row avatar |
| `OverlapUnits` | 2 (8dp) | how far each circle covers the one before it: circle `i` starts at `x + i*(size - overlap)` |
| `RingUnits` | 0.5 (2dp) | the separating ring each circle paints |
| `Ring` | unset = `Surface` | the ring colour |

Circles are vertically centred; later circles paint over earlier ones, so
the overflow circle is on top. The ring is the Avatar's own `Ring` /
`RingUnits` pair, painted **inside** the circle's size, so each circle reads
as cut out of the one below it. Set `Ring` to the colour the group sits on
(a card's `SurfaceDim`, say); the default suits a table row on
`Surface`. At the table-row size a ringed circle's initials read the bold
`Caption` role, so they stay clear of the circle laid over its edge.

The group measures `n*size - (n-1)*overlap` wide by `size` tall for its `n`
circles, and its intrinsic minimum (`Hints.Min`) is that same size, so a
squeezed column never clips the stack.

**Variant:** the builtin `Stack` (pins nothing structural; its inspector
shows `Max`, `SizeUnits`, `OverlapUnits`, `RingUnits`, `Ring`).

## In a table

A Tree / Table column renders a group per row through a
[cell template](../../inputs/tree/index.md#cell-templates):

```go
inputs.TreeColumn{
    Title: "Assignees", Field: "assignees", Sizing: inputs.ColumnContent,
    CellTemplate: &inputs.CellTemplate{
        Widget: "AvatarGroup",
        Props:  map[string]string{"Names": "assignees"},
    },
}
```

The row field may hold one comma-separated string or a list: a `[]string`
or `[]any` value is joined with ", " before it reaches `Names` (each element
stringified the way a cell shows it), so a record such as
`{"assignees": []string{"Ada Byron", "Cy Dee"}}` binds directly. The
`avatargroup-table` scene shows three rows over a `SliceSource`.

**Use when:** a record has several people on it and the row has room for a
few circles, not their names. For a single person use an
[Avatar](../avatar/index.md); for a count on an icon use a
[BadgeOverlay](../badge/index.md#badge-on-an-icon-badgeoverlay).

**Not yet:** photos in the circles, and a click-to-expand list behind the
overflow circle (its tooltip names the hidden people).
