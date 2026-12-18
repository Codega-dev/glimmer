# The Gantt view

A `diagram.Doc` of kind gantt is drawn by `view.Build` as the read-only Gantt figure of package
`inputs` (`BuildGanttFigure`, the [GanttFigure](../widgets/inputs/tree/gantt-figure.md) variant of
the Tree). The model it reads, and how the dates are worked out, are on
[Gantt charts in the Mermaid codec](gantt.md). The figure takes the width it is given, grows with its
rows, never scrolls inside the page, and draws on the CPU surface, so a Word export snapshots it
unchanged.

![Two sections under a title: a done task, an active one, a milestone and the today line](../../shots/gantt-basic.png)

## Rows

The rows are in the order of the text. A **section** is a row with a bracket over the dates of its
tasks, and its tasks stand under it, indented. Tasks written before the first `section` have no
heading and stand at the top. A section with no task, or none with dates, is its heading and no
bracket. A section that is all one instant, such as one holding a single milestone, draws a bracket
as wide as a diamond, not a diamond.

The task names are in a column at the left, wrapped when the room is narrow, and the bars in the
column beside it. A bar carries no name, only its times when the task has a time of day.

Every date is the one [`Gantt.Schedule`](gantt.md#the-schedule) works out, so `after`, `until`,
durations, `excludes`, `includes`, `weekend` and `inclusiveEndDates` give what Mermaid gives. A bar
ends where Mermaid draws it to when excluded days stretched the task.

## Tags

| Tags | Drawn |
|---|---|
| none | a pale bar in the accent |
| `active` | the same bar with a 2 px outline in the accent |
| `done` | the whole bar filled in a quiet grey, with a check mark at its start (left out of a bar too short to hold it) |
| `crit` | the error tone: a pale red bar (a deep red one on a dark page), a red outline when active, a solid fill in the error tone when done |
| `milestone` | a diamond at the middle of its span: solid, a hollow outline when active, grey when done, red when critical |
| `vert` | a line down the whole chart at the task's start with its name on a chip beside it, in the first row where the chip covers no bar or bracket, and no row |

`active` wins over `done` when a task has both, as in Mermaid. The looks differ in shape (an outline,
a fill and a check, a diamond), not only in colour, so a print in one ink still tells them apart. A
task of no length draws as a diamond, whatever its tags. A `vert` task is red when it is also `crit`.

![Every tag alone and combined, on bars and on milestones](../../shots/gantt-tags.png)

## Time

- **Today.** The today line is a dashed line in the warning tone, drawn only when today falls inside
  the chart; `todayMarker off` (exactly) removes it, and a style list (`stroke-width:3px,stroke:#d9534f`)
  sets its colour and width and makes it solid unless it gives a `stroke-dasharray`. The clock is read
  once, when the figure is built, and only when the chart needs a date: for the today line, or for a
  date the text leaves open (a time format with no day, an `after` of an unknown task). A chart with
  fixed dates and `todayMarker off` never reads it, and any chart is the same picture on every day
  except for the line.
- **Time zones.** Times are wall-clock times (see the schedule), and the clock's reading is taken as the
  wall time it shows, so a chart is the same picture in every zone.
- **Excluded days.** Days `excludes` names (`weekends`, a weekday, a date in the chart's date format)
  are shaded behind the bars, and `includes` puts them back, as the schedule counts them. `weekend
  friday` shades Friday and Saturday.
- **The axis.** With no `axisFormat` or `tickInterval` the header picks its own cells and two tiers
  (months over days, weeks over months, hours over a day for a chart with times of day). `axisFormat`
  writes the lower labels in a [d3 time format](gantt.md#axis-format) and `tickInterval` fixes the cells
  (`1day`, `2week`, `1month`; `second` and `millisecond` are finer than any cell and are left to the
  header). Weeks start on the `weekday` the text names, Sunday if none.
- **`topAxis`** (an option of front matter) repeats the header as a band under the rows.

![Weekends and a holiday shaded, a Saturday put back, axisFormat %a %d](../../shots/gantt-excludes.png)

![A day plan in hours and minutes](../../shots/gantt-sub-day.png)

![Markers, a styled today line, a weekly axis and the axis repeated below](../../shots/gantt-markers.png)

## A task that cannot be placed

A task the schedule cannot place (no start and no task before it, a cycle, a date the format cannot
read) keeps its row. Its bar cell holds a warning mark and "not placed"; hovering gives the reason
("Not placed: ..."), and the figure's text says it too. It is never left out. An unplaced `vert` task
has no line to draw, so it keeps a row as well.

![Two tasks in a cycle and one with an unreadable date keep their rows](../../shots/gantt-unplaced.png)

## Links

A task with `click id href "..."` follows the address when the row is clicked, through
`Host.FollowLink`, with the same handling as every kind (`.#anchor` and `#anchor` mean the page
anchor). The pointer shows over such a row. A task with only a `call` does nothing and shows no
pointer, as does any task of a figure with no host. Nothing else on the figure takes a click, a key
or a wheel turn: a wheel turn scrolls the page.

## Text

`Build` draws the title above the figure. The figure's `TextSummary` begins with the document's
summary (title, `accTitle`, `accDescr`, "Gantt chart, 6 tasks, 2 sections") and lists every section
and task with its dates: `Section One: First, 2026-05-04 to 2026-05-07, done; Gate, milestone on
2026-05-12`. Raw statements are not drawn, and a muted line under the chart counts them.

## Sizes

The figure measures to the width on offer, never wider, and to the height of its rows. The names and
the bars each keep a floor wide enough to read, so a narrow room wraps the names onto more lines and
shortens the timeline; the chart never scrolls sideways.

![The basic chart in a narrow room](../../shots/gantt-narrow.png)

## Where it differs from Mermaid

- Sections are rows with a bracket, not coloured bands; `numberSectionStyles` is read and not drawn.
- Names are in a column at the left, not on or beside each bar, and the date axis is at the top (with
  `topAxis`, also at the bottom). Mermaid draws it at the bottom, and at both ends with `topAxis`.
- `displayMode: compact` is read and not drawn: a row holds one task, because the names stand in a
  column beside the bars. Every task keeps its own row.
- A header of two tiers (month, day) replaces Mermaid's single row of dates when no `axisFormat` is
  written; `axisFormat` replaces the lower tier only.
- Colours are the theme's. A done task is grey and an active one outlined, as in Mermaid, but a `crit`
  task is pale red rather than solid red on a light page, and the looks differ in shape too.
- `after` draws no arrow, as in Mermaid. Today's line is the warning tone, dashed, unless
  `todayMarker` styles it.
- A task of no length, or a milestone, is a diamond; a milestone sits at the middle of its span.
- A task that cannot be placed keeps a row with a mark; Mermaid leaves it out (or places it on today).

![The example of the Mermaid documentation](../../shots/gantt-docs.png)
