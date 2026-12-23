# Tree — Gantt timeline

How a Tree draws a Gantt chart: the timeline column, its date scale, the
overlay that crosses rows, and the read-only figure.

Widget overview: [index.md](index.md).

## The timeline column

A Tree is a Gantt chart when one column is the timeline: `SetupGantt(scale,
rows, padDays, width)` appends that column, freezes the grid columns beside it
and builds a `GanttBar` per row from the row's `Record` (see
[GanttBar](../../display/gantt-bar/index.md)). The variants are
[Gantt](gantt.md), [GanttCompact](gantt-compact.md),
[GanttPortfolio](gantt-portfolio.md) and, for a chart shown in a page rather
than worked in, [GanttFigure](gantt-figure.md). The timeline column is the whole
column: a bar sits at its date's offset from the column's left edge, wherever
the column has scrolled to.

## The scale

`GanttTimescale` maps times to x and draws the header. Position
follows the wall clock of the times the caller gives, never elapsed time, so a
zone that changes its clock inside the range moves no bar and a calendar day is
always one day wide. Every option below is off by default; a chart that uses
none draws as it always did.

- `SubDay` lets the header use minute and hour cells, the finest whose labels
  fit. Tasks position by fractional days regardless. `GanttFitTimescale(start,
  end, width)` builds a sub-day scale for a range of 30 minutes to many years,
  and `scale.Fit(start, end, width)` refits any scale, keeping its options.
- `Tick` fixes the lower header cells (`GanttInterval{Count: 2, Unit:
  GanttUnitDay}`); cells restart at the next larger unit, and weeks start on
  Monday. `TickFormat` is a Go time layout for their labels. A label that does
  not fit its cell is not drawn, so two never overlap. `TickLabel` writes the
  labels itself (for a format a Go layout cannot spell) and wins over
  `TickFormat`; `WeekStartsOn` sets the day week cells begin on (Monday by
  default); `NoHeader` leaves the date header blank for a chart with no date.
- `Exclude` (`GanttExclusion`) shades days: `Weekends` (with `WeekendDays` to
  say which), `Weekdays`, `Dates` and a `Rule func(day time.Time) bool`. Shading
  runs the full height of the timeline, behind the bars.

## The overlay

`GanttOverlayConfig` draws what crosses rows. A dependency arrow
whose plain elbow would run through a label beside a bar leaves from the bottom of
its bar instead. Beside the
dependency `Edges`, `ShowToday` and `ShowBoundary` it has `Today` (the date of
the today line and the "now" lateness is judged against; zero reads the clock),
`Markers` (a vertical line with an optional label, `GanttMarker`, on a chip in the
first row where it covers nothing),
`CriticalTasks` (rows critical whatever their dependencies, beside the computed
`Critical` path; a Record with `GanttRecordCritical` is one too), `HideLate`,
`Labels` (`GanttLabelName`, `GanttLabelTimes`, `GanttLabelNone`) and `Tips`
(a tooltip with the task's name and dates). `TodayColor`, `TodayWidth` and
`TodaySolid` dress the today line (the warning tone, one pixel, dashed, by
default), and `BottomAxis` repeats the date header as a band under the rows of
a read-only figure. Times of day appear in labels,
tooltips and the grid only for a task that has one (`GanttTaskHasTime`).

A bar or milestone narrower than a pixel is drawn as a short mark at its time,
and `GanttBar.HitRect` is never narrower than `Space(3)`; `SubscribeClicked`
fires on a press and release on it.

## A figure

`BuildGanttFigure(id, tasks, options)` returns the Tree for a chart
shown as a document figure:

```go
tasks := []*inputs.GanttTask{
	{ID: "dev", Title: "Development", Start: &from, End: &to, Children: []*inputs.GanttTask{
		{ID: "api", Title: "Service API", Start: &from, End: &mid, Critical: true},
	}},
}
fig := inputs.BuildGanttFigure("fig", tasks, inputs.GanttFigureOptions{
	Exclude: &inputs.GanttExclusion{Weekends: true},
	Markers: []inputs.GanttMarker{{At: demo, Label: "Demo"}},
})
fig.SubscribeRowClicked(func(ev inputs.RowActivated) { open(string(ev.Key)) })
```

A task's `Look` dresses its bar (`GanttLookActive` outlines it, `GanttLookDone`
fills it in a quiet grey with a check mark; a milestone is hollow or grey), and
`Unplaced`, the reason a task has no dates, keeps its row with a "not placed"
mark and the reason as its tooltip. `Cover` lists dates the timeline must reach
beyond the tasks' own, and `TickLabel`, `WeekStartsOn`, `TodayColor`,
`TodayWidth`, `TodaySolid` and `BottomAxis` pass through to the scale and the
overlay. `Tree.RowPointer(key)` shows the pointer cursor over a row it accepts,
for rows that follow a link when clicked. A parent row is a bracket even when
its children all fall on one day. The [diagram view](../../../diagrams/gantt-view.md)
builds on all of it.

It is `ReadOnly` (set with `SetReadOnly`; nothing edits, sorts, filters,
selects, drags or answers the keyboard, and a press on a row still reports
through `SubscribeRowClicked`), every section is expanded, and `TimelineFit`
spans the tasks' own date range across whatever width the Tree is offered, so
it never scrolls sideways or inside. It measures to the width on offer and to
its rows' height. At a narrow width the task names wrap onto more lines and
the timeline shortens, each held to a floor wide enough to read.
