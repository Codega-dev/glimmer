# Gantt charts in the Mermaid codec

`diagram/mermaid` reads and writes `gantt`. The reader follows Mermaid 12.4.1: `gantt.jison` for
the grammar and `ganttDb.ts` for what a parse means and how a chart is scheduled. The model is
`diagram/gantt.go`; the scheduling, which Mermaid does when it draws, is a pure function of the
model in `diagram/gantt_schedule.go`, with the date arithmetic in `diagram/gantt_time.go` and the
axis labels in `diagram/gantt_axis.go`. The drawing is [the Gantt view](gantt-view.md), and `view.Summary`
says what a chart holds ("Gantt chart, 6 tasks, 2 sections").

The reader is `gantt_lex.go` (the jison rule table), `gantt_parse.go` (the grammar),
`gantt_read.go` (the database) and `gantt_write.go`.

## What the model holds

The model holds what the text wrote. Dates are not in it: a task's start and end are kept as
written, and [`Gantt.Schedule`](#the-schedule) works out the dates.

```go
type Gantt struct {
	Sections []*GanttSection // the first may be Implicit: the tasks before any `section`
	DateFormat, AxisFormat, TickInterval, TodayMarker string // as the database holds them
	Excludes, Includes []string // lower-cased tokens, merged over every statement
	Weekday, Weekend string
	InclusiveEndDates bool
	Settings GanttSettings // from front matter or a directive; read-only
}
type GanttSection struct { Key string; Name Text; Implicit bool; Tasks []*GanttTask }
type GanttTask struct {
	Key, ID string; EmptyID bool
	Name Text
	Tags GanttTags         // Active, Done, Crit, Milestone, Vert
	Start, End GanttTime   // Kind: None, Date, After, Until, Duration; Text; IDs
	Link *GanttLink        // Href, Callback, Args: from `click`
}
```

A task's data is comma-separated fields after the colon: leading tags, then an end alone, a
start and an end, or an id, a start and an end (`:done, a1, 2014-01-01, 3d`). A start is a date,
`after a b` (when the latest of those tasks ends) or nothing (when the task before it ends); an
end is a date, `until a b` (when the earliest of them starts), a duration, or nothing. Text that
is none of these is a `GanttTimeDate`: the schedule is what finds out whether it is a date.

`DateFormat`, `AxisFormat`, `TickInterval` and `TodayMarker` are the text after the keyword and
its one separating space, **not trimmed**, because the renderer compares them as they are:
`todayMarker off ` (a trailing space) is not `off` in Mermaid and is not here either, and a
`tickInterval 1day ` is no tick interval. `Gantt.TodayMarkerShown`, `TickIntervalResolved` and
`AxisFormatResolved` say what a renderer makes of them.

A task with no id is `task1`, `task2`, ... in the order of the tasks that gave none, and `after
task1` finds it (`Gantt.TaskIDs`). Duplicate ids are allowed: the last task with an id is the one
`after`, `until` and `click` find, as in Mermaid. Two sections with one name stay two sections
here (Mermaid draws them as one).

## What the reader keeps

| Mermaid | Model |
| --- | --- |
| `dateFormat`, `axisFormat`, `tickInterval`, `todayMarker` | the field of that name; the last statement is the value, an earlier one is a statement with no facet |
| `excludes`, `includes` | the lists; every statement adds its tokens (split at white space and commas, lower-cased, no repeats) |
| `weekday monday`, `weekend friday` | `Weekday`, `Weekend`; the last wins (`weekend` is the first of the two days `weekends` means) |
| `inclusiveEndDates` | `InclusiveEndDates` |
| `title`, `accTitle`, `accDescr` (a line or a braced block) | `Doc.Title`, `AccTitle`, `AccDescr` |
| `section S` | `GanttSection`; the tasks before the first one are in an `Implicit` section with no name and no statement |
| `Name :tag, id, start, end` | `GanttTask` |
| `click a href "u"`, `click a call f(x)`, both in either order | `GanttTask.Link` of each task the ids name that already exists |

Mermaid's lexer and database have habits the reader keeps (the grammar and the database win over
the documentation, down to their bugs):

- Keywords are case-insensitive, need no word boundary, and the space after one is any one
  space, a line break included: `title` at the end of a line takes the next line as its text.
- A `%%` comment line takes the line break before it; a `%%` after a task's data is part of the
  data (`:a1, 2014-01-01, 2d %% x` ends in `2d %% x`, which is no duration, so the task lasts no
  time). `#` and `;` end a task's data and a setting's value, and what follows is a statement
  Mermaid cannot read.
- `click` works on tasks defined before it, and an id it cannot find does nothing: such a
  statement is a raw statement here, as is `click __proto__ ...` (Mermaid's task table is a
  plain object).
- A task of only tags (`:done`) is an error at parse; a task with more than three fields once
  its tags are gone is an error when Mermaid schedules (it reads the start of a field that is not
  there). Both are raw here: there is no model for them. A comma in a date format
  (`MMM D, YYYY`) makes four fields.
- `topAxis` is an error in 12.4.1: the grammar's action calls `yy.TopAxis`, which the database
  does not have. The statement is raw. The option `topAxis: true` in front matter is what turns
  the second axis on (`Gantt.ShowTopAxis`).
- An empty `accDescr { }` is accepted and does nothing: raw.
- The first task of a chart may not leave its start out; a later task that does starts when the
  task before it, in the text, ends.

**A task whose dates cannot be read** (`banana, 2d`) is an error when Mermaid schedules the
chart, and Mermaid then draws nothing. It is **not raw** here: it is a task, with the text it
had, and the schedule reports it as unplaced with the reason, as it does every task that waits
on it. Raw would have cost the rest of the chart: the tasks that follow it by id would point at
a task that is not there, the editor could not rename it or move its date, and a view could not
draw the chart around it. Raw is for the statements that have no model, above.

## The schedule

```go
sch := doc.Gantt.Schedule(today) // today: a time.Time, used for its calendar date only
sch.Slots[i]                      // in the order of Gantt.Tasks()
```

`Gantt.DayExcluder()` gives the function the schedule asks about each day (`excludes` and `includes`,
`weekend`, dates in the date format), for a view that shades the days; it is nil for a chart with no
`excludes`.

A `GanttSlot` has `ID`, `Resolved` and `Reason`, `Start`, `End`, `RenderEnd` (with
`HasRenderEnd`), `ManualEnd`, `UsedToday` and `Warnings`. `Schedule` does what Mermaid's
`getTasks` does, including its habits:

- The tasks are placed in order. A task that follows one further down is placed on a later pass;
  Mermaid makes at most 11 passes, then stops, leaving a cycle and whatever waits on it with no
  dates. So does `Schedule` (the slots say why).
- `after a b` is the latest end of the tasks it names, except that while one of them has no end
  yet the first one found stands for all, so a forward reference to two ids can give the earlier
  one's end. `until` is the earliest start. An unknown id means today (and `UsedToday`).
- A duration: `d` and `w` add calendar days (a fraction is **rounded**: `1.5d` is 2 days),
  `M` and `y` add calendar months and years (a fraction is **cut off**, a day that does not
  exist in the month moves to its last), `h`, `m`, `s` and `ms` add time (a fraction counts). A
  text that is neither a date nor such a duration gives a task of no length, with a warning.
- An end written as a date takes in that day with `inclusiveEndDates`.
- `excludes` (`weekends`, a weekday name, a date in the date format or as `YYYY-MM-DD`)
  stretches a task by one day for each excluded day it covers, unless `includes` names the day. A
  task whose end is written as a `YYYY-MM-DD` date is not stretched (`ManualEnd`). `RenderEnd` is
  where the bar is drawn to, before the last of the added days; it is unset for a task of less
  than a day. When every day is excluded there is no end: the task is unplaced. Counting excluded
  days stops after two million days (about 5 500 years) and the task is unplaced; Mermaid has no
  such bound and takes minutes there.

**There is no clock.** Where Mermaid reads it, `Schedule` uses the calendar date of the time it
is given and says so: an `after` or `until` of an id that is not there, and a date format with no
year (`HH:mm` takes today's year, month and day). The time of day of that argument is not used.

**Time zones.** Every time in the model is a wall-clock time in UTC, never an instant, and the
schedule never asks the machine for its zone. `2014-01-01` is midnight of that day, a day is 24
hours, there is no daylight saving, and the result is the same on every machine in every season.
Mermaid works in the browser's zone, so a chart that crosses a daylight saving change has days of 23
or 25 hours in Mermaid and only there. The generator that writes the conformance fixtures runs
with `TZ=UTC` and a fixed clock for the same reason.

### Date formats

`DateFormat` is a dayjs format. A text is a date when dayjs's strict parse accepts it: read
loosely with the format's tokens, written back with the same format, and equal to the text. The
tokens the parse reads are `YYYY YY Y M MM MMM MMMM D DD Do H HH h hh m mm s ss S SS SSS A a Q
Z ZZ` and `x X` for a whole format; `[text]`, separators and any other letter are skipped by
their length. `L`, `LT` and the like, `w` and `ww` never parse (dayjs needs data or a plugin
Mermaid does not load), and an empty format reads nothing. The write-back uses the tokens above
plus `d dd ddd dddd W WW GGGG k kk X x`; `w wo gggg z zzz` have no output and make a task
unplaced when `excludes` needs them.

When the strict parse fails, Mermaid falls back to the JavaScript engine's `new Date(text)`. The
reader reads the ISO forms (with their lenient day of month), numbers with `/`, `-` and `.` in
either order, month names, a time of day and a zone name or offset, and what V8 does with a lone
number (`12` is December 2001, `0` is the year 2000). What V8's legacy parser reads beyond that
(odd two-digit years, unusual separators) is not read here, and the task is unplaced where
Mermaid would place it. A year beyond 10 000 is an error, as in Mermaid.

### Axis format

`axisFormat` is a d3 time format: `Gantt.AxisFormatResolved` is the statement's, else `%d` for
the date format `D`, else the option, else `%Y-%m-%d`. `diagram.FormatAxisTime(t, spec)` writes a
time with it: every specifier of d3-time-format 4 in the en-US locale (`%a %A %b %B %c %d %e %f %g
%G %H %I %j %L %m %M %p %q %Q %s %S %u %U %V %w %W %x %X %y %Y %Z %%`) and the `-`, `_` and `0`
padding modifiers, an unknown letter copied without its `%`.

## Settings

Front matter (`config:` and the top-level `displayMode:`, which Mermaid moves into the gantt
section) and an init directive may carry options. They are read into `Gantt.Settings` for a
view and are never written: front matter and directives are copied as they are.

| Kept | Left out |
| --- | --- |
| `displayMode` (`compact` packs tasks that do not overlap onto one row), `topAxis`, `numberSectionStyles`, `axisFormat`, `tickInterval` | `barHeight`, `barGap`, the paddings, `fontSize`, `sectionFontSize`, `useWidth`, `useMaxWidth`: sizes the page and the theme decide; `weekday`, which the database's own default always shadows |

`axisFormat` and `tickInterval` here are the defaults for a chart that has no statement.

## Statements and edits

Statement kinds of the source map: `header`, `dateFormat`, `axisFormat`, `tickInterval`,
`todayMarker`, `includes`, `excludes`, `weekday`, `weekend`, `inclusiveEndDates`, `title`,
`accTitle`, `accDescr`, `section`, `task` and `click`, beside the framing kinds (`frontmatter`,
`directive`, `comment`, `blank`, `raw`). The refs are `doc` with the setting's name; `section:sN`
with `name`; `task:tN` with `name`, `id`, `tags`, `start` and `end` on the task's statement, and
`id`, `href` and `call` on a `click`.

An edit touches only what it names. A re-emitted `task` is read again to find the spans of its
fields, and only the changed ones are replaced:

| Edit | Result |
| --- | --- |
| a task's name, start, end or id | that field, in place; the spacing round it, and the other fields, stay |
| a tag added or removed | `tag, ` in front of the first field, or the tag and its comma |
| an id or a start added or removed | the field and a comma; the form goes from `end` to `start, end` to `id, start, end` and back |
| a task added | a line after the previous task of its section (after the header when it is the first), indented as its neighbours; with a link, a `click` line below it |
| a task removed | its line and its `click` lines; a `click` for several ids that no longer agree is not spliced |
| a section's name; a section added or removed | the header; a section added is written at the end of the previous one, with its tasks |
| `dateFormat` and the other settings | the value, in place; an empty value removes the statement; a setting with no statement is added after the last setting |
| `excludes`, `includes` | each statement loses the tokens the model no longer has; new tokens go on the last statement or a new one |
| a link | the url or the callback and its arguments in place; a link that has no `click` gets one under its task; the last `click` to set a part owns it |
| a task's id | the task's field, and the id in the `click` that names it |
| title, `accTitle`, `accDescr` | as for the other kinds |

A change of order, a task moved to another section and the like are not edits the splice can
make: the text is checked against the model and written canonically (the raw statements are kept
at the end). The canonical forms are `Name :tag, id, start, end`, `section Name`, `title T`,
`dateFormat F`, `excludes a b` and `click id call f(args) href "url"`. A task name has no colon
or line break (the first colon ends a name), and a task with a link has an id for the `click` to
name it by, so `Doc.Validate` rejects both.

## Testing

- **Corpus:** `testdata/corpus/mermaid-12.4.1/gantt` (79 files: the 11 `mermaid-example` and
  `mermaid` fences of `gantt.md`, the strings `gantt.spec.js` parses, and the calls the scheduling
  tests of `ganttDb.spec.ts` make, written out as the text that makes them) and
  `testdata/corpus/gantt-schedule` (122 files written for this codec: every duration unit and
  fraction, forward references, cycles, `excludes` in every form, a long list of date formats and
  fallbacks, tags, clicks and the lines Mermaid rejects). Every file survives `Write(Parse(s)) ==
  s` as it is, with CRLF, with lone CRs, with no final line break and with a blank line in front.
- **Conformance:** `testdata/conformance/gantt`, written by `gen.mjs` with the time zone at UTC and
  the clock at 2030-06-15, from Mermaid's own database: the settings, the sections, the tasks, and
  every task's start, end, render end and manual end as `getTasks()` gives them. A chart Mermaid
  cannot schedule has its error in the fixture and the test requires an unplaced task or a raw
  statement. `gen.mjs` reads each gantt file in a process of its own: `ganttDb` never empties its
  table of task ids, so an id an earlier diagram defined would answer to `after` in a later one.
- **Units:** `testdata/gantt_dayjs.json` and `gantt_axis_d3.json`, written by `units.mjs` from
  dayjs, the engine's `Date` and d3: strict parses, formats, `Date` parses, duration additions
  and axis labels, compared one by one.
- **Edits:** golden files under `testdata/edits/gantt`, and a mutation test that applies random
  model edits to every corpus file that reads cleanly.
