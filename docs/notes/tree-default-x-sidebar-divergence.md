# Default-X Tree vs explicit Visible in garnish sidebars (1274.4)

## Cause

`inputs.Tree.measure` (inputs/tree_layout.go) restored the natural width
only for axes that do **not** absorb: `!tt.EffectiveOverflowX().absorbs()`.
A derived (OverflowDefault) X axis is effective `OverflowAuto`, which
absorbs, so a default-X Tree reported the width it was **offered**
(`ClampToHints` against `c.MaxW`) even when every column floor fit that
width, while an explicit `OverflowVisible` Tree reported its natural
width (the sum of its columns' intrinsic widths plus the Y-gutter).

The divergence is therefore upstream of every suspect from 1274.3:

- `publishMinWidth` / `Hints.Min.W` was correct (the tasklist tree
  published a 72px floor, the mailinbox folders a 40px floor). It was
  the *width restore*, not the floor, that differed.
- The column memo, `verticalBarShowsAt` / `measuredViewportH` /
  `measuredRowsHeight` and `relayoutFromRoot` / `hBarWasShown` were all
  faithful: `derivedXBarShows` predicted no horizontal bar for both
  shapes, and Layout showed no bar. The H-gutter prediction was right;
  the W report was wrong.

## Observed first divergence

Probed by building the real shapes (tasklist-nav: Outlined 248px
sidebar, vertical layout, head row + TextInput, `catalog.ApplyVariant`
Tree, columns Name ColumnStretch / 24px ValueIcons / 40px count,
SuppressHeader, OverflowY Auto, MinimalChrome, SetStretch(1,1),
nested expandable rows; mailinbox-nav: 240px AlignStart container,
FAB, folders Table, subtitle, labels Table) through
`mainwindow.MeasureAndLayout` at the page size:

- Tasklist, default X: `Measure(MaxW:216)` → 216 wide, `ColumnWidths`
  `[136 40 40]` — the Name column shrunk to the offered inner width
  (216−32 padding−40−40 = 104? actually 136−? — the point: it took the
  offered width, not the content width).
  Explicit Visible: `Measure` → 337 wide, `ColumnWidths` `[257 40 40]`.
  Heights: 248 vs 200 (rows wrapped at the narrower width).
  The sidebar therefore laid the Tree out at 216 wide with rows
  wrapped; the Visible one escaped the 248px sidebar at 337 wide.
  In garnish the same effect put the Name cells at 68/52/36px wide —
  the vertical layout's cross-align stretched the (already-wrapped)
  Tree into the remaining inner width and the rows then wrapped
  further; the Tree never recovered the natural width because every
  subsequent Measure kept absorbing the offered width.
- Mailinbox: the folders Table's natural width was 247px at
  `MaxW:240` (default) but was reported as 240; the labels Table
  reported the offered width instead of its natural one, so the
  `AlignStart` vertical layout placed them at the offered widths and
  the following siblings landed lower than on main.

## Fix

In `measure`, a derived X axis restores the natural width exactly as
explicit `OverflowVisible` does when `derivedXBarShows(mw, c.MaxH)` is
false — i.e. when the columns fit the offered width (with the vertical
gutter the Layout pass would reserve). Only when the predicted bar
shows does the derived axis absorb and report the clamped viewport
width, so:

- `Constraints{MaxW:1, MaxH:1}` still reports at least 8: the
  `publishMinWidth` floor (72px for the tasklist shape, 40px for the
  mailinbox folders) clamps the result through `ClampToHints`, and
  the predicted bar at width 1 shows, so no natural restore happens.
- The H-gutter is still added exactly when `derivedXBarShows` says
  Layout at that width shows the bar (unchanged call, same
  prediction, now also driving the width restore).
- Explicit OverflowVisible/Hidden/Auto/Scroll paths are untouched.

No page special-casing: the fix is the width-restore rule for any
derived X axis, keyed only on the existing bar prediction.
