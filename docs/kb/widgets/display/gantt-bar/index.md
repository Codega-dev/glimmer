# GanttBar

Part of `inputs` (catalog category `display`) — category overview: [../index.md](../index.md).

Timeline cell: a dated bar, milestone diamond, or summary bracket positioned against a shared timescale.

**Use when:** a Tree row needs its schedule drawn against a shared timeline column.

## Variants

- [Task](task.md) - dated bar with progress.
- [Milestone](milestone.md) - single-date diamond.
- [Summary](summary.md) - bracket across child dates.

## Position, labels and clicks

A bar is the whole timeline column of its row: it sits at its scale position
from the cell's left edge. `Critical` paints the task in the error tone, and
`LabelOutside` keeps the label beside the bar. A label is written on the bar when
all of it lies over one fill, in the ink that reads there, else beside it.
`SetTip` gives the cell a tooltip. A bar narrower than a pixel draws a short
mark at its time, `HitRect` is never narrower than `Space(3)`, and
`SubscribeClicked` fires on a press and release on it. Sub-day times, excluded
days, markers and a fixed tick interval belong to the timeline: see the Gantt
section of [Tree](../../inputs/tree/index.md#gantt).

## Looks and rows with no dates

`Look` dresses a task bar or milestone beyond its dates: `GanttLookActive` outlines the bar (a
milestone is a hollow diamond) and `GanttLookDone` fills it in a quiet grey with a check mark at its
start (a milestone is a grey diamond). Both differ from the plain bar in shape, not only in colour;
`Critical` still turns either red. A bar of kind `GanttBarUnplaced` is the cell of a row whose task has
no dates: a warning mark and "not placed", with the reason as its tooltip, and nothing to grab or drag.
