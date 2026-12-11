# Tree — Dates and times

How a Tree cell shows a time value.

Widget overview: [index.md](index.md).

## Dates and times

A read-only default cell whose value detects as a time shows the Auto
form instead of raw ISO — a garnish table binding `{Field: "createdAt"}`
with no `CellType` reads `Nov 12, 3:04 PM`, not
`2026-11-14T15:04:05.123456Z`. Detection (`timefmt.Detect`) accepts
`time.Time` values and whole strings in RFC 3339, the Postgres
`YYYY-MM-DD HH:MM:SS[.fff][±zz[:zz]]` text form, zone-less ISO (read as
local wall time) and date-only `YYYY-MM-DD`; anything else keeps its raw
text. The adaptive form (`timefmt.Auto`) renders in local time:

| value | shown (en-US) |
|---|---|
| a moment today | `3:04 PM` |
| a moment earlier or later this year | `Nov 12, 3:04 PM` |
| a moment in another year | `Nov 12, 2025` |
| a date-only value this year | `Nov 12` |
| a date-only value in another year | `Nov 12, 2025` |

Month names go through the active locale (`timefmt` owns `Locale`,
`ActiveLocale` / `SetActiveLocale`, `Render` and the month/weekday
localisers; `datetime` keeps only its `Layout*` / `Parse*` presets), and
`Clock24` picks `15:04` over `3:04 PM`. An explicit `CellType` keeps its
meaning: `"date"` renders `Jan 2, 2006`, `"datetime"` renders
`Jan 2, 2006 3:04 PM`, both in local time through the same machinery.

Editable and GridEdit cells format too: the cell shows the Auto form
while the label's edit value carries the raw text, so double-click or
Enter starts editing from the raw value and an unchanged commit writes
the raw value back instead of the display form. After a commit the cell
shows the formatted form of the new value. Only designer cells still
show the raw value — authors there edit the real text. Filtering,
sorting and `distinctColumnValues` still compare the raw value. There
is deliberately no relative form like "2h ago" and no repaint timer — the shell must go idle. A today-formatted cell
reads "now" when its row is rebuilt, so it can keep its time-only form
past midnight until the next rebuild.
