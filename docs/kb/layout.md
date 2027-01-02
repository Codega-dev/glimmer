# Layout

A container doesn't position its own children — it delegates that to a **layout**.
A layout measures children and arranges them within an area. This page covers the
algorithms glimmer ships, the padding model, the containment invariant that
keeps hit-testing correct, and where scrolling comes from when content is taller
than its area.

## What a layout is

Every layout implements `core.Layout`:

```go
type Layout interface {
	Measure(children []Widget, c render.Constraints) render.Size
	MinSize(children []Widget) render.Size
	Arrange(children []Widget, area render.Rect)
	Padding() render.Box
}
```

`Measure` reports how much space the children want. `Arrange` assigns each child a
concrete rectangle within the supplied area. A container attaches a layout with
`SetLayout`, and its default `Measure`/`Layout` pass the work through to the
layout's `Measure`/`Arrange`. `Measure` must be pure — it must not mutate the
children list or call `Arrange`.

`MinSize` reports the floor: the smallest area that places the children without
crushing any of them below the `Hints.Min` it owns. It aggregates what children
*declare*, not what they'd prefer — a child with a large natural size and no min
contributes nothing. `inputs.Container.Measure` publishes it as the container's
own `Hints.Min`, and that is the floor a **stretch** container can be squeezed
to: an ancestor's shrink pass takes space only from stretch children, each down
to its `Hints.Min`, so without the published floor a stretch container reported
a min of 0, absorbed the squeeze, and passed the crushed size straight down to
its child. Non-stretch children are never squeezed at all — they keep their
natural size whatever `MinSize` says — so a stretch container whose own
children do not stretch, squeezed below their natural total, overflows inside
itself; that is where a scrolling container belongs (see
[Where scrolling comes from](#where-scrolling-comes-from)). Call it only after
the children have been measured — widgets that derive their own min do so
during `Measure`.

## The algorithms

glimmer's `layout` package ships these:

- **`VerticalLayout`** — stacks children top-to-bottom with `Spacing` between
  them. Stretch children (a positive `StretchV` weight) share leftover vertical
  space by weight; when space is short only stretch children give it up, in
  proportion to their natural heights and each down to its `Hints.Min.H`. Every
  other child keeps its natural height, and the remainder overflows the area —
  the container clips it, or scrolls it with `OverflowY` Auto. This is CSS
  flex's `min-size: auto`: a child that did not ask to stretch is never
  squeezed below what it measured.
- **`HorizontalLayout`** — the same, left-to-right, on widths: stretch children
  (`StretchH`) share leftover width by weight; when width is short only they
  give it up, each down to its `Hints.Min.W`, every other child keeps its
  natural width, and the remainder overflows the area's right edge — clipped,
  or scrolled with `OverflowX` Auto.
  For a bounded width its `Measure` reports the height `Arrange` needs at that
  width: both share one width pass (stretch the stretch children into spare
  width, or shrink only the stretch children when width is short; then
  re-measure each child at the width it is granted), so a wrapping child that ends up narrower
  than the row is measured at that narrower width. A tinted Discussion comment
  row is the example: its 4px stripe narrows the content column, and the
  row's height covers the extra line of body text that costs, so the body
  never gets a scrollbar of its own.
- **`GridLayout`** — a grid with two modes, chosen by `MinColumn`.
  - *Fixed* (`NewGridLayout(cols, gx, gy)`, `MinColumn == 0`): the grid described
    next. It ignores `Span`.
  - *Auto-fit* (`NewAutoGridLayout(minColumn, gx, gy)`, `MinColumn > 0`): the column
    count follows the granted width, with no breakpoints. `columns = max(1,
    floor((innerW + gapX) / (minColumn + gapX)))`, `innerW` being the width after
    the layout's padding and `minColumn` a `Space` multiple. The tracks are equal and
    fill `innerW` exactly (leftover pixels go one each to the first tracks); the
    empty trailing tracks of a short row stay empty. Each child has a span
    (`SetGridSpan(n)`; `core.SpanFull` is the whole row): unset is one column, a span
    above the column count clamps to it. Items flow row-major (grid cells, then
    children; `AddAt` appends); an item that does not fit the rest of the row starts
    the next. An item is measured at its spanned width, a row takes its tallest item,
    and every item in the row is laid out at that height and at its spanned width: the
    track, not the item's width hints, decides, so offer a `Span` instead of a width.
    Rows go through the same stretch-only slot helpers as every other layout.
    `Measure` at a bounded width reports `W = MaxW` and exactly the height `Arrange`
    needs at that width; unbounded it answers one column at `max(minColumn, widest
    natural width)`, so an auto-fit grid wants a bounded width (a vertical stack, or
    a stretch child of a row). `MinSize` is one column wide (`max(minColumn, widest
    Min.W)`) and as tall as the sum of each row's widest `Min.H` at the column count
    of the last pass, never more than `Measure`. `Columns()` reports the count the
    last pass used. In a `.glimmer.go` file:

    ```go
    kpiGrid.SetLayout(layout.NewAutoGridLayout(theme.Active().Tokens.Space(55), theme.Active().Tokens.Space(4), theme.Active().Tokens.Space(4)))
    chartCard.SetGridSpan(core.SpanFull)
    ```

    `SetLayoutKind(LayoutGrid)` installs an auto-fit grid of `Space(55)` minimum
    column and `Space(4)` gaps.

  The fixed grid: column widths are computed once across
  every row (the widest cell in each column position) so column boundaries line up
  regardless of which row holds the widest cell; row heights take the max per row.
  Both axes then distribute leftover space by stretch weight, and when space is
  short take it only from rows or columns that stretch on that axis; the rest
  keep their natural size and overflow, as in `VerticalLayout`. The grid *owns* its
  cells directly (so it can leave gaps via `AddAt`) and exposes them back to the
  container.
- **`WrapLayout`** — arranges children left-to-right and wraps to the next row when
  one would exceed the available width. This is glimmer's flex-wrap analog. Each
  wrapped row uses the same shared alignment band as `HorizontalLayout` (see
  [The alignment box](#the-alignment-box)): a row's height is the tallest
  child's box plus the tallest top and bottom insets, controls fill the band
  and containers and separators fill the whole row. Measure and Arrange share
  the band calculation, so they agree; a row with no child reporting insets
  lays out exactly as it did before, and the wrap points do not change.
- **`Responsive`** — picks one child subtree based on the constraint width. You
  register `Below(maxWidth, child)` cases and a default; at measure time the
  narrowest matching case wins, and only the active child appears in `Children()`,
   so the dispatcher and renderer see just the active subtree for the frame. This
   pairs with the named viewport breakpoints in `core` (`BpXs` … `BpXl`), modeled
   on MUI's xs/sm/md/lg/xl scale. The case is chosen by the width the child is
   granted at `Layout`; a `Measure` before the first `Layout` previews it by its
   constraint width and never changes it afterwards.
- **`StackLayout`** — places every visible, non-nil child in the same inner area
  (the area minus `Padding()`), each placed by its own `StackAlignH`/`StackAlignV`
  alignment. See [Stack layout](#stack-layout) below for its rules.

Hints are honoured identically on every axis of every layout, by one rule:
the stretch weight on the main axis governs both directions. Leftover space goes
only to stretch slots, each clamped to `Hints.Max` on that axis; a shortfall is
taken only from stretch slots, by natural size, each floored at `Hints.Min` on
that axis; a slot with no stretch keeps its natural size, and what the stretch
slots cannot absorb stays overflow. A slot is a single child
(`VerticalLayout`'s `StretchV`/`Hints.Max.H`/`Hints.Min.H`,
`HorizontalLayout`'s `StretchH`/`Hints.Max.W`/`Hints.Min.W`) or a whole row or
column of `GridLayout` cells (an auto-fit grid's rows go through the same
helpers), aggregated across the row's/column's cells: the largest stretch
weight, the narrowest nonzero `Max` and the widest `Min`, since every cell
sharing that row or column gets the exact same size — so a row or column gives
up space only when one of its cells stretches on that axis. All
three layouts distribute and shrink through the same pair of helpers in
`layout/slots.go` (`distributeStretch`, `shrinkProportional`), so a
single-column grid and a vertical layout of the same children produce the same
heights.

### Cross-axis alignment

The stacking layouts (vertical, horizontal) carry a `CrossAlign` — how each child
sits along the *other* axis. The default is `AlignStretch`, which gives every
child the layout's full cross-axis span (up to the child's own `Hints.Max` on that
axis). The others — `AlignStart`, `AlignCenter`, `AlignEnd` — preserve the child's
natural cross size and position it.

There's a trap worth knowing: a `StretchH`/`StretchV` weight on the *cross* axis is
ignored under `AlignStart`/`Center`/`End`. If you want a child to fill the cross
axis, the cross alignment must be `AlignStretch`. (This caught the canvas root
once; it's now a documented package invariant with a regression test.)

### The alignment box

A control can report the room it keeps **outside** its visible box — a floating
label above a text field, a helper or error row below it. The widget implements
`core.AlignBoxer`:

```go
type AlignBoxer interface {
	AlignInsets(width int) (top, bottom int)
}
```

`AlignInsets` is a pure function of the widget's content and the given width:
it never reads the widget's current bounds. `HorizontalLayout` asks each child
at the **width the row grants it** (the width the child will actually be laid
out at, not its natural width), so a wrapping helper or error row is counted at
the width it wraps to. `TextInput`, `ComboBox`, `NumberInput`, `ColorField`,
`SpaceField`, `FontPicker`, `ChipInput` and the datetime fields built on
`segmentedField` report their label and helper/error rows; composites forward
their inner field's answer (`NumberInput`'s Spinner style uses the width left
between its step buttons).

`HorizontalLayout` combines the children's answers into one shared **band**; each wrapped row of `WrapLayout` does the same for its own children:

- `above` is the tallest child top inset, `below` the tallest child bottom
  inset, and the band is as tall as the tallest child alignment box (its
  measured height less its own insets).
- The row's natural height is `above + band + below` — it can exceed the
  tallest child. Measure and Arrange share this one calculation, so they always
  agree, and `MinSize` reserves the same inset combination around the children's
  minimum boxes.
- Under `AlignCenter`, `AlignStart` and `AlignEnd` each child's box is placed in
  the shared band; the child's insets hang above or below its box. Under
  `AlignStretch`, controls without insets (Button, Avatar, Chip, Label,
  Checkbox, and the fields themselves) fill the band, while containers and
  separators keep filling the whole row as they did before — a panel or divider
  stretched beside a labelled field starts at the row's top, not below the label.
- A row where no child reports insets behaves exactly as before. A row given
  less height than its children need falls back to the old cross-axis placement.

A `BaseWidget` or `Container` that holds a `HorizontalLayout` and paints no
background or border of its own passes the row's insets up, adding its own
padding when the row keeps any; it is transparent to the row's alignment. One
that paints a background or border is its own box and reports `0, 0`. The
forwarded answer is remembered in `internal/measured` alongside the container's
measurement, so nesting does not re-measure the subtree per level. The
This forwarding is what lets a field inside an unpainted wrapper line up with a
button in the outer row. The `HorizontalLayout` default, `TextInput`'s
own `verticalOffset` and `NumberInput`'s adornment layout are unchanged: grids
and direct hosts still use them.

## Stack layout

`layout.NewStackLayout()` places every visible, non-nil child in the same inner
area (the area minus `Padding()`). On each axis, the child's `StackAlignH` /
`StackAlignV` controls its extent and position within that shared area.

- **Measure** measures each visible child with the inner constraints
  (`core.DeductPadding`) and returns the per-axis maximum of their sizes plus
  padding. `MinSize` is the per-axis maximum of the children's `Hints.Min` plus
  padding.
- With zero children (or only nil or hidden ones) `Measure` and `MinSize` return
  the padding alone (Left+Right by Top+Bottom) and `Arrange` places nothing.
- A hidden child (`SetVisible(false)`) contributes nothing to `Measure` or
  `MinSize` and gets a zero-size slot at the inner area's origin.
- On each axis:
  - `StackAlignStretch` (the zero value) gives the child the inner area's extent,
    capped at `Hints.Max` on that axis when it is above zero, placed at the start.
  - `StackAlignStart` gives the child its measured extent, placed at the start.
  - `StackAlignCenter` gives it its measured extent, positioned at the centre
    (slack rounded down).
  - `StackAlignEnd` gives it its measured extent, placed at the end.
- A child bigger than the area (by measure, `Hints.Min` or `Hints.Max`) is
  clamped to the area's extent on that axis: **containment wins over
  `Hints.Min`**.
- Draw order and hit order are child order: the last child is on top and takes a
  hit at any point it covers, unless it is `Inert`, in which case the hit goes to
  what lies below. Hit-testing code is not changed.
- A stretched upper layer takes every hit in its area, so a decoration layer — a
  fade, a scrim — is made `Inert` so clicks reach what lies below; only the
  `Inert` layer is hit-transparent, while its own children stay live.
- **invariant:** every child's bounds lie inside the area passed to `Arrange`.
  Overlap is between siblings, never outside the area, so the containment
  invariant above holds unchanged for a stack.

A typical use case is a hero band: a photo stretched to fill the area, a scrim
over it made `Inert` so pointer events reach the content below, a centred
heading, and a widget aligned to an edge.

The **edge-fade** recipe is an `Inert`, stretched Plain Container last in the
stack, so it paints over the content it fades and lets pointer events fall
through to that content. Its `FillGradient` runs from the band's token at
`Opacity` 1 to the same token at `Opacity` `theme.OpacityTransparent` (0.001;
`Opacity` 0 means opaque), with the gradient's angle pointing its opaque end
toward the edge to soften so it covers and fades that content (a right-edge
fade runs to the left, Angle 270). A horizontal gradient bound to `Surface` under a
paragraph fades the text's trailing edge into the surface; a vertical one over
a photo fades it into the band.

A Container picks the stack with `LayoutKind` Stack (`SetLayoutKind(LayoutStack)`).

## The padding model

Padding comes from two independent places, and the area a layout works in has
both removed before it places a child:

- A **container's** `Style.Padding` — the inset between the container's bounds and
  the area its children get. `BaseWidget.Measure` deducts it from the constraint
  and `BaseWidget.Layout` from the area before handing the inner area to the
  layout.
- A **layout's** own `InnerPadding` (via `Padding()`) — padding the layout itself
  applies inside that area. **The layouts deduct this themselves**: every built-in
  layout takes `Padding()` off the constraint or area it is handed in `Measure`
  and `Arrange` (`core.DeductPadding` in `GridLayout.Measure`, the same subtraction
  in its `Arrange`, and in `VerticalLayout`, `HorizontalLayout`, `WrapLayout`,
  `StackLayout`). There is no machinery above the layout that does it for them, so
  a custom layout that carries `InnerPadding` must deduct it too.

The net effect: by the time a layout positions a child, the area it's working
within has already had both insets removed.

## Spacing and hidden slots

Every layout adds spacing for every slot it has, and `Measure`, `MinSize` and
`Arrange` add the same amount: `VerticalLayout` counts `SpacingY` between every
pair of rows, `HorizontalLayout` `SpacingX` between every pair of children. A
grid is the case worth stating, because a grid's slots outlive its children:
`GridLayout` reserves `SpacingX` for **every** column slot (`Cols - 1` gutters)
and `SpacingY` for **every** row (`rows - 1` gaps), whether or not the cell at
that position is populated — `AddAt` may leave a gap, a row may be sparse, and
`Arrange` keeps the gutter there so the populated cells stay aligned to the same
x positions in every row. `Measure` and `MinSize` count the same slots, so the
width `Measure` reports is the width `Arrange` can place every cell at, and
`MinSize` never exceeds it.

A child that is not visible (`SetVisible(false)`) follows the same rule from the
other side: it contributes no size to `Measure` or `MinSize` and is collapsed to
a zero-size rect by `BaseWidget.Layout`, but the column and row slot it held
keeps its gutter and its gap. In auto-fit mode a hidden cell takes no track at
all — the flow re-packs around it — so an auto-fit grid's `Measure` and
`Arrange` see the same item list.

An out-of-flow child (one implementing `core.OutOfFlow` with `OutOfFlow()`
returning true, such as a runtime dialog) is dropped by `core.VisibleChildren`
/ `LayoutInputs` like a hidden child, but unlike a hidden child it is visible
and owns its bounds: the parent's layout does not measure it, does not give it
a slot or a gap, does not call `Layout` on it, and does not park it at a zero
rect. An in-tree dialog therefore takes no room and is not moved by its
parent's layout; the dialog itself positions its frame in screen space.

## The containment invariant

This is the load-bearing rule of the whole package:

> After a layout's `Arrange` returns, every child's bounds starts inside the area
> that was passed to `Arrange` (after the layout's own `InnerPadding` is
> deducted) and is contained in it on the cross axis. On the main axis a child
> may run past the area's end only when the non-stretch children's natural sizes
> plus the stretch children's `Hints.Min` floors (and the spacing) exceed the
> area.

That overflow is not a layout bug: only stretch children give up space, so
when they cannot absorb the shortfall the remainder runs past the area's end,
and the host owns it — a non-scrolling Container clips it at its edge, a
Container with `OverflowY` (or `OverflowX`) Auto scrolls it. Any other
placement outside the area is broken. The framework's test helpers enforce
this — `testutil.AssertBoundsContainment` walks a laid-out tree and asserts
every child's bounds sit inside its parent's; it is applied to trees laid out
at or above their content's size, never to a tree that overflows or scrolls.

### Why hit-testing depends on it

Containment isn't a tidiness rule — input correctness rests on it. The dispatcher
hit-tests by checking a widget's own bounds *before* recursing into its children.
That guard only works if a child can't escape its parent's bounds: if a child
could stick out past its parent, the parent's bounds check would wrongly reject a
cursor that's actually over the (out-of-bounds) child, and conversely scrolled-out
content could steal clicks meant for widgets elsewhere. The containment guarantee
is what lets the cheap parent-bounds check stand in for testing every descendant.

The sanctioned exceptions are a widget that *deliberately* translates its
children outside its own bounds — a scrolling container — and main-axis
overflow, where non-stretch children run past a short area. Both rest on the
same contract, and it lives with the host, not the layout: the host clips its
draws to its own bounds (a Container and a bare `BaseWidget` both draw their
children through `core.DrawChildrenClipped`), and the dispatcher's hit-test consults a parent's
bounds before descending, so a point outside a clipping parent is rejected
before it can reach the overflowing child. Hit-testing therefore stays
correct: what is not drawn is not clickable either.

## Where scrolling comes from

A short area never squeezes a child that did not ask to stretch, so the space
has to come from somewhere else. In order:

1. **A stretch child absorbs it.** A child with a stretch weight on the main
   axis gives up space down to its `Hints.Min` — a transcript, a list, a tab
   body, a Spacer.
2. **Otherwise the nearest Container with `OverflowY` Auto scrolls it.** A
   height-bounded Tree scrolls its own rows instead (its `OverflowY` default
   follows its height — see [Tree scrolling](widgets/inputs/tree/index.md#scrolling)).
   Put a column that can outgrow its area in a Container with
   `OverflowY = Auto` (`OverflowX` for a row): every child keeps its natural
   size and a scrollbar appears when the content is taller than the viewport. A
   Container whose size is fixed (`SetFixedSize`) and whose Overflow is left
   at Default is one too — see [Fixed size and overflow](#fixed-size-and-overflow).
   Without one, the nearest non-scrolling Container clips the overflow at
   its edge. A Container that scrolls also answers a swipe: the dispatcher
   classifies a touch per axis and pans the nearest `core.Scroller` ancestor,
   which every scrolling Container implements — and so does any type that
   embeds `*inputs.Container`, since the methods are promoted — without turning
   the swipe into wheel events.
3. **Dialog bodies scroll on their own.** A Dialog is `Scrollable` by
   default: it caps its height to the screen and scrolls its content when the
   content is taller, so content in a dialog needs no scrolling Container of
   its own.

A Label meant to ellipsize in a row is a stretch child: give it
`SetStretch(1, 0)` so it is the one that gives up width and truncates, as the
kanban lane title does (`inputs/kanban_lane.glimmer.go`: `Truncate =
TruncateEllipsis` plus `SetStretch(1, 0)`). A Label that does not
stretch keeps its natural width and pushes its siblings out instead.

`TestNoSceneClipsContent` (see
[testing-and-conformance](testing-and-conformance.md#the-clipped-content-gate))
checks that no registered scene loses content to these rules.

## Fixed size and overflow

`SetFixedSize(w, h)` sets `Min == Max` on each axis it is given, and a fixed
Container keeps exactly that size. `Container.Measure` clamps its natural
size to its hints and then puts the natural size back on every axis that does
not absorb overflow, so a descendant's floor can climb to an ancestor that can
grow; that put-back never passes a positive `Hints.Max`. Whatever its
Overflow, a Container never measures larger than an authored `Max` on either
axis.

Each axis has an Overflow field, and `NewContainer` starts both at
`OverflowDefault`, which follows the size:

- **Default on a fixed axis** runs as Auto: the content is clipped to the
  viewport, and a scrollbar shows when the content is larger than the box.
  `EffectiveOverflowX` / `EffectiveOverflowY` report it as `OverflowAuto`.
  "Fixed" means the author's own `Min` equals a positive `Max` on that axis;
  the content floor a Container publishes into its own `Min`, capped at
  `Max`, never makes an axis fixed, so a max-only Container keeps its mode.
- **Default on any other axis** runs as Visible.
- **Fit before scroll.** A derived Auto measures its content bounded at the
  box, so a wrapping Label wraps to the box width; only content whose floor
  is wider than the box overflows a fixed width. Its gutter is reserved only
  while the content is larger than the viewport on that axis: the content is
  measured once without the gutter and, when it overflows, the viewport is
  narrowed by the gutter and measured again (Y first, then X). A fixed box
  whose content fits takes no gutter, and its content wraps at the same
  width as before.
- **An explicit value wins.** `OverflowVisible` on a fixed axis keeps the
  size, lays the children out in place from the top (non-stretch children
  keep their natural size and run past the edge) and clips them at its
  bounds, with no scrollbar. `OverflowHidden` clips through the scrolled path
  with no bar and no wheel scrolling. `OverflowAuto` and `OverflowScroll`
  behave as they always have: the gutter is reserved whether or not the bar
  shows, and the content is laid out unbounded on the axis. `Measure` offers the
  content the container's own limit, so a child that takes whatever height it is
  offered fills the viewport instead of vanishing.

The row case is why the clamp matters. A fixed 240 x 140 box holding content
taller than 140 used to measure its content's height. In a row,
`ApplyAlignCross` capped the box itself at its `Max.H` of 140, but the row
took its own height from the content, so the box's sibling stretched to that
height and the next row moved down by the difference. Now the box measures
140, the row is 140 tall, the sibling stretches to 140, and the box scrolls
its content. The `layout-fixed-size-row` and `layout-fixed-size-column`
shots show both cases.

`ExpandForPrint` expands every axis whose effective mode absorbs, a derived
Auto included, and restores the raw fields afterwards.

## Spacing rhythm

Gaps step to a grid, not to taste. The unit is `Tokens.SpacingBase` (4dp by
default); every gap resolves through `tk.Space(mult)`, and the
[spacing scale](theme-and-tokens.md#spacing-scale) names the job —
`GapUnitTight` / `GapUnitDefault` / `GapUnitLoose` for gaps, `InsetUnitSm` /
`InsetUnitMd` / `InsetUnitLg` / `InsetUnitXL` for insets,
`ScreenMarginUnits` for the screen edge — so the same gap reads the same way
in every widget. The enforcement is the rules that name the scale:
`custom-spacing` (Blocking) rejects bare literals in layout constructors,
`Box` padding and spacing-named constants (glimmer's
`TestSpacingConstantsAreThemed` is its in-repo mirror), `named-spacing`
(Advisory, ratcheted per-file) flags a `Space(<literal>)` gap or inset that
should carry its role name (glimmer's `TestNamedSpacingRoles` holds the
shrink-only per-file backlog), and `magic-geometry` does the same for radii
and strokes. The `off-grid-spacing` pagecheck enforces the result: any
sibling gap up to `unit*8` (beyond that a gap is distribution, not spacing)
must be a whole multiple of the unit. Insets stay symmetric — left
equals right, top equals bottom — unless an affordance owns the asymmetry
(a chevron, a delete-x, a marker). Adjacent labels and values share one
left margin per surface, so edges read as a single line rather than a
ragged step.

## See also

- [The core widget model](core-widget-model.md) — sizing, hints, and the measure/arrange pass.
- [Events and dispatch](events-and-dispatch.md) — how hit-testing uses containment.
- [Architecture](architecture.md) — where layout sits in the stack.
- [Cross-widget consistency](consistency.md) — the rhythm contract gaps are
  judged against.
