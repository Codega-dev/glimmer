# Tree scrolling

Part of [Tree](index.md).

## Vertical

`OverflowY` defaults to `OverflowDefault` (NewTree) and resolves at call time
through `EffectiveOverflowY()`: `OverflowAuto` when the author bounded the
Tree's height — a vertical stretch weight above zero, or a max height hint
above zero (a fixed height, where min = max, counts) — and `OverflowVisible`
otherwise. A height-bounded Tree keeps its granted height, scrolls its rows
internally under a pinned header, and reserves the scrollbar gutter while
Auto. A content-sized Tree (no bound) does not scroll: it measures to its full
content and its container must scroll or grow. Set `OverflowY` explicitly to
override the default — an owner that drives `ScrollY` itself (a dropdown list,
a print half) sets `OverflowVisible`. This differs from Container's rule,
which resolves Default only for a fixed size.

## Horizontal

`OverflowX` also defaults to `OverflowDefault` (NewTree) and resolves at
call time through `EffectiveOverflowX()`: `OverflowAuto` for a derived
axis. Columns shrink to their minimums first, and the Tree scrolls
sideways only when they still do not fit — `FrozenCols` pins the leading
columns to the left edge while the rest scroll. Unlike an explicit
`OverflowAuto` or `OverflowScroll`, the default reserves no room for the
horizontal bar until it shows, while an explicit Auto or Scroll always
reserves it; `Measure` adds the gutter exactly when `Layout` at the same
width shows the bar. An owner that drives `ScrollX` itself (a dropdown
list, a print half) sets `OverflowX` to `OverflowVisible`. The two axes
are independent: each scrolls, is driven by hand, or is Visible on its
own, so a caller may drive `ScrollY` under a Visible Y axis while X
scrolls by default.

## The least width

A derived X axis absorbs sideways overflow only down to an intrinsic
floor: the floor of its first or frozen column, plus its lead (caret,
indent, selection slot) and any vertical gutter, bounded by the
natural width and at least 8px. The floor is published as `Hints.Min.W`
by `Measure` (the way `Container` does), so `ClampSize` re-applies it
and a parent layout clamps a stretch child at it instead of collapsing
the Tree under a tight constraint. A Tree whose column floors really do
not fit the width it is given still measures at that width, shows the
horizontal bar, and scrolls its last column into view.
