# EmptyState

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

What a body shows when it has nothing to show: an empty table, list or
panel. A centred block of an icon, a Strong title ("No issues yet"), a muted
hint and one call-to-action button. A composite with no `Draw`: its parts
are a [Label](../label/index.md) for the icon, two Labels for the text and a
Filled [Button](../../inputs/button/index.md), declared in
`empty_state.glimmer.go`.

**Constructor:** `NewEmptyState(id)` — the inbox icon and the title
"Nothing here yet", no hint and no action (both hidden until set).

## Fields

Content is data (catalog Fields), written through the setters or directly:

| Field | Default | Setter | Meaning |
|---|---|---|---|
| `Icon` | `inbox` | `SetIcon` | icon name shown above the title; empty hides it |
| `Title` | "Nothing here yet" | `SetTitle` | the headline: Strong role, `OnSurface`, centred |
| `Hint` | empty | `SetHint` | the supporting sentence: Body role, `OnSurfaceVariant`, centred, wraps; empty hides it |
| `ActionText` | empty | `SetAction(text, icon)` | the button's label; empty hides the button |
| `ActionIcon` | `add` (`theme.IconAdd`) | `SetAction(text, icon)` | the button's start icon; empty shows none |

The catalog entry declares `title` and `hint` as bindable string inputs
(setters `SetTitle`, `SetHint`), so a record can name what is missing.
Measure and Layout reconcile the parts with the fields, so a direct write
(as generated `Build()` code makes) converges on the same tree.

## Geometry

All geometry is a `Space` multiple. Two are style fields a variant or an
instance can retune; the gaps are the widget's own rhythm:

| Multiple | Default | Where |
|---|---|---|
| `PadUnits` (style) | 6 (24dp) | the inset on **all four sides** |
| `IconUnits` (style) | 8 (32dp) | the icon's size |
| icon → title gap | 3 (12dp) | above the title |
| title → hint gap | 1 (4dp) | above the hint |
| hint → action gap | 4 (16dp) | above the button |

The padding is the same on every side, so the space above the icon equals
the space below the button by construction. Laid out taller than its
measure, the block centres vertically: the extra height splits equally
above and below (±1px for an odd leftover). Each part is centred
horizontally at its natural width; the hint wraps when the width runs out.

The widget measures as the pad plus its visible parts and their gaps. Its
intrinsic minimum (`Hints.Min`) is that height by the widest non-wrapping
part (icon, title or button) plus the side pads; the hint wraps inside it.

**Variant:** the builtin `Standard` (pins nothing; its inspector shows
`IconUnits` and `PadUnits`).

## Hidden parts

No dead controls: the icon is hidden while `Icon` is empty, the hint while
`Hint` is empty and the button while `ActionText` is empty. A hidden part
takes no space **and no gap**: each part carries the gap above it, and only
when something visible sits above it. Without a hint the button sits 16dp
under the title; without an icon the title is first and carries no gap.
The title always shows.

## The action

The button is a Filled button: the empty state's action is the screen's
call to action ("Create issue"). Use one only where the page has no other
Filled button (the `single-primary` advisory rule; see
[Choosing a variant](../../inputs/button/index.md#choosing-a-variant)); for a
quieter empty view leave `ActionText` empty. Clicking it publishes
`ActionClicked` (`SubscribeActionClicked(func()) func()`, the catalog signal
`ActionClicked`).

## In a Tree or Table

A Tree owns one EmptyState and shows it in place of an empty body. Set the
Tree's Fields `EmptyIcon` (default `inbox`), `EmptyTitle`, `EmptyHint` and
`EmptyAction`; they map onto `Icon`, `Title`, `Hint` and `ActionText` (the
button's icon stays `add`). Clicking the button publishes the Tree's
`EmptyAction` signal (`SubscribeEmptyAction`). It shows only while
`EmptyTitle` is set, the Tree lists zero rows, loading is finished, no
column rule is active and no insert draft is open; see
[Empty state](../../inputs/tree/index.md#empty-state) on the Tree page.

```go
tt := inputs.NewTable("issues")
tt.EmptyTitle = "No issues yet"
tt.EmptyHint = "Issues you create will show up here"
tt.EmptyAction = "Create issue"
tt.SubscribeEmptyAction(func() { openCreateIssue() })
```

The `emptystate-standard`, `emptystate-no-action` and `tree-empty-state`
scenes show the block alone, without a hint or action, and in a Table.

**Use when:** a collection or panel is empty because there is no data yet,
and the user can do something about it. Not for a filter that matches
nothing (that is not empty data), nor for loading (use a
[Skeleton](../skeleton/index.md) or a progress indicator).

**Not yet:** illustrations or images in place of the icon, and a second
(secondary) action.
