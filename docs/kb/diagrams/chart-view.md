# The pie and XY chart views

A `diagram.Doc` of kind pie or xychart is drawn by `view.Build` as a `charts.Chart`: the
pie on the chart's `Pie` variant, the XY chart on its bar and line layers. The models it
reads are on [pie, XY and sankey charts in the Mermaid codec](charts.md). The figure takes
the width it is given, at most a natural width, and a height that follows it, draws on a CPU
surface, and is rebuilt when the theme or the width changes, so a Word export snapshots it
unchanged. A sankey diagram is not drawn yet.

![A pie of four slices with percents on the slices and a legend](../../shots/pie-basic.png)

## Size

A chart has no natural width, so the figure picks one near what Mermaid draws, and keeps text
at its size: only the plot gives way when the room is narrow, never the type.

| Chart | Width | Height |
|---|---|---|
| pie | 640 at most (Mermaid: about 640 with short names) | the ring at 320, and its legend's rows when the legend goes below the ring (`Chart.HeightForWidth`) |
| XY chart | 700 at most (Mermaid: 700) | the aspect 7:5, never under 260 or over 500; a horizontal chart is also tall enough for a row of text per category |

A pie narrower than 420 puts a legend at the side below the ring, because beside it the ring
would shrink to a coin; a legend at the top, bottom or centre stays where it is.

## Pie

| Text | Drawn |
|---|---|
| slices | sectors clockwise from the top, in the order of the text, each in the colour of its place in the text from the categorical palette (slices 11 to 20 take the theme's soft tone of the same slots; beyond 20 the colours repeat, and each repeating slice carries its name as well as its percent where the name fits the slice) |
| the percent | on each slice, at `textPosition` of the radius (default 0.75), rounded one slice at a time as Mermaid rounds them (three equal slices read 33%, 33%, 33%) |
| a slice under 1% | not drawn, as Mermaid does not draw it; its legend row stays and the other slices share the turn |
| a zero slice | no sector, a legend row; with every value zero the outline and the legend are drawn |
| `showData` | the value in a column beside each legend name; without it the names alone |
| `donutHole` | a hole of that fraction of the radius (above 0 and up to 0.9; anything else is no hole), with no total written in it |
| `legendPosition` | `right` (default), `left`, `top`, `bottom` or `center` (over the middle of the ring, on a panel) |
| `highlightSlice` | the named slice stands out by a twentieth of the radius; `hover` pulls out nothing |
| title | the diagram's title, drawn above by the shared title handling |

A label whose slice is narrower than the text at that radius is left out, and so is one that
would sit on a label already placed, the smaller slice's first. A legend wider than its room is
cut with an ellipsis. Colours set in theme variables (`pie1` and the rest) are not read.

![Slices under one percent are not drawn but stay in the legend; a zero keeps its row](../../shots/pie-tiny.png)

![A donut with the legend below, its labels near the rim and one slice pulled out](../../shots/pie-donut.png)

## XY chart

| Text | Drawn |
|---|---|
| `bar` and `line` | a bar or a line layer; bars are painted in text order among themselves and lines among themselves, and every line is over every bar, with a thin ring of the panel colour round it where bars are, so it stays visible across a bar. Colours and the legend follow the text order |
| several `bar` series | side by side in their category, in text order; a horizontal chart grows taller for them. Past a least bar width the bars keep it and spread over the slot, overlapping one another inside their own category and nothing outside it |
| `x-axis [a, b]` | a band axis; each series takes the categories in order, stops when it is shorter and is cut when it is longer |
| `x-axis 1 --> 10`, or none written | a linear axis, the points of a series spread over the range as Mermaid spreads them; when a bar series is there too, a band axis named for the values |
| `y-axis lo --> hi` | exactly that range |
| a y range left out | the chart's own fit: round bounds, and bars from zero |
| axis titles | the y (value) title on its own line above the left axis and the x (position) title under the bottom one; on a horizontal chart the position title is above its axis and the value title under the bottom one |
| `horizontal`, or `chartOrientation` | the plot turned a quarter: categories down the left, first at the top, bars growing right |
| `showDataLabel` | each bar's value inside its end when it fits, beyond it when it does not |
| `showDataLabelOutsideBar` | with `showDataLabel`, beyond the end of the bar |
| `line [3 "peak"]` | the label over the point (right of it on a horizontal chart), in the series colour |
| `showLegend` | a key of the named series, above the plot (default on); a series with no name has no entry |
| `showTitle` | the title above the chart, unless it is false |
| negative values | bars grow from zero toward the value; a line crosses zero |
| one point | a marker |
| no series | the axes on their own |

Series take the categorical palette in order. Tick labels are written in full (`11000`, not
`11k`).

![Vertical bars and a line over twelve categories with axis titles and a written y range](../../shots/xychart-vertical.png)

![Bars side by side, lines over them with a ring](../../shots/xychart-mixed.png)

![A horizontal chart with two bar series side by side](../../shots/xychart-horizontal.png)

## Where it differs from Mermaid

- Several bar series stand side by side. Mermaid 12.4.1 draws each over the same slot, so a
  shorter earlier series is hidden by a longer later one. A chart should not hide its own data.
- Lines are drawn over bars whatever the statement order, ringed in the panel colour. Mermaid
  paints in statement order, so a line before a bar can vanish behind it.
- A pie with more than ten slices uses soft tones for the second cycle, so two slices never
  share a colour until the twentieth; Mermaid repeats its twelve colours.
- A y range the text did not write is fitted by the chart, with round bounds and bars from
  zero. Mermaid takes the extremes of the data, which draws its smallest bar with no height.
- The legend is a row above the plot, not a column at the right; the value axis of a horizontal
  chart is under the plot, not over it.
- Data labels are written for each bar's own series, where Mermaid reads every series' label
  from the first. A bar label that does not fit its bar goes beyond it.
- Colours, fonts, line widths and the page background are the theme's. Settings for a size, a
  font or a padding are not read ([the settings the codec keeps](charts.md#settings)).
- A category name that two categories share is one slot.
- No chart answers the pointer: hover, crosshair, zoom and legend toggles are off, because the
  figure is read-only.

Raw statements are not drawn, and a muted line under the chart counts them.
