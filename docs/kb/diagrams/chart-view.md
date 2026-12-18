# The pie, XY and sankey chart views

A `diagram.Doc` of kind pie, xychart or sankey is drawn by `view.Build` as a `charts.Chart`: the
pie on the chart's `Pie` variant, the XY chart on its bar and line layers, the sankey diagram
on its `FlowGeneral` variant. The models it
reads are on [pie, XY and sankey charts in the Mermaid codec](charts.md). The figure takes
the width it is given, at most a natural width, and a height that follows it, draws on a CPU
surface, and is rebuilt when the theme or the width changes, so a Word export snapshots it
unchanged.

![A pie of four slices with percents on the slices and a legend](../../shots/pie-basic.png)

## Size

A chart has no natural width, so the figure picks one near what Mermaid draws, and keeps text
at its size: only the plot gives way when the room is narrow, never the type.

| Chart | Width | Height |
|---|---|---|
| pie | 640 at most (Mermaid: about 640 with short names) | the ring at 320, and its legend's rows when the legend goes below the ring (`Chart.HeightForWidth`) |
| XY chart | 700 at most (Mermaid: 700) | the aspect 7:5, never under 260 or over 500; a horizontal chart is also tall enough for a row of text per category |
| sankey | 640 at most, up to 960 when it has more than four columns (130 for each; Mermaid: 600) | the aspect 3:2 (Mermaid: 600 by 400), or taller when the fullest column needs it: 38 for each node of it with its value under its name, 22 without, and 40 over all, never over 2400; an empty diagram is 80 |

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

## Sankey

A sankey diagram is drawn on the chart's general flow (see [General
flow](../widgets/charts/chart/index.md#general-flow) for the layout, the captions and the
rules for data), fed one row of the chart's frame for each row of the text, in text order.

| Text | Drawn |
|---|---|
| rows `source,target,value` | one node for each name, in the order the text meets them (a row's source, then its target), and one ribbon for each row; a node is as tall as the larger of what enters and what leaves it, on one scale for the whole diagram |
| `showValues` | the node's value under its name (default on) |
| `prefix`, `suffix` | written round every value, in the captions and on the hover card |
| `linkColor` | `source`, `target`, `gradient` (the default, as Mermaid's) or a colour, which every ribbon then takes as written, at the ribbons' usual strength; a value that is none of these is the default |
| `nodeAlignment` | `justify` (the default), `center`, `left` or `right`; anything else is `justify` |
| `nodeColors` | a named node is filled in the colour written; every other node takes the categorical palette in the order of the text, and a ribbon that follows a node follows its colour |
| `labelStyle` | read, and not told apart: a caption is always cut out of the ribbons by a halo in the panel colour, which is what `outlined` draws, so `legacy` and `outlined` look the same |
| zero, negative | no ribbon; the row still names its nodes, so a node only such rows mention is a hairline with its caption |
| a link that closes a cycle, or from a node to itself | a loop under the nodes, from the right edge of its source to the left edge of its target, in the ribbon's colour; the rest of the diagram still reads left to right |
| the same pair twice | two ribbons side by side, each its own |
| a header with no rows | a short empty panel |

Colours the document sets (`nodeColors`, a colour `linkColor`) are drawn as written in both
themes; everything else comes from the theme and the categorical palette. The chart takes one
colour for each node from the document through a layer option that is off by default
(`charts.Layer.NodeFills`).

A name that does not fit beside its node is shortened with an ellipsis, or left out when
nothing near is free. **Hover** gives it back: the figure forwards the pointer's movement and
leaving to the chart, so the pointer over a node lights its ribbons and the nodes at their far
ends, fades the rest, and shows a card with the node's full name, its flow and what enters and
leaves it; over a ribbon, a card names both ends and the value. The figure forwards nothing
else, so a click, a key press or a wheel turn is the page's, and the chart's pinned selection
and zoom are never reached. The figure's text lists every node and link by full name, so
nothing the picture shortened is missing from it either; a touch screen with no hover has that.

A narrow room keeps the text at its size and gives way in the plot: the columns draw closer,
names shorten and the lowest-priority ones are left out.

![A small budget: gradient ribbons, values under the names](../../shots/sankey-basic.png)

![The energy-flow example of the Mermaid documentation: 6 columns, no values](../../shots/sankey-energy.png)

![prefix, suffix, left alignment, ribbons by target, three node colours written](../../shots/sankey-settings.png)

![One colour for every ribbon, nodes pushed right, no values](../../shots/sankey-link-colour.png)

![A loop, a self-link, a zero and a negative value, a repeated link](../../shots/sankey-cycle.png)

![The budget in a narrow room](../../shots/sankey-narrow.png)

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
- A pie and an XY chart answer no pointer: hover, crosshair, zoom and legend toggles are off,
  because the figure is read-only. A sankey diagram keeps the chart's hover card ([Sankey](#sankey)).

Raw statements are not drawn, and a muted line under the chart counts them.

### Sankey, where it differs

- A cycle or a link from a node to itself is drawn, as a loop under the nodes. Mermaid refuses
  the diagram ("circular link").
- A zero value draws no ribbon; Mermaid draws a one-pixel stroke. A negative value draws no
  ribbon and does not lower its nodes' flow; Mermaid draws it as a stroke and lowers the flow.
- A header with no rows is an empty panel; Mermaid rejects it.
- The size follows the diagram: wider for many columns and taller for a full one, where Mermaid
  draws 600 by 400 whatever it holds. The widths and gaps of nodes are not read
  (`nodeWidth`, `nodePadding`).
- Captions are cut out of the ribbons by a halo for both `labelStyle` values, they are chosen
  with the rules of the chart (a name is shortened, or left out when nothing is free) where
  Mermaid writes every name where it sits, and a node's value is written with thousands
  separators.
- Ribbons that follow a node, and a ribbon in one colour, are translucent, so a crossing shows;
  a gradient is drawn in opaque strips of the same strength. Mermaid's ribbons are translucent
  too, so a colour reads about as light.
- Hover (a lit node and a card) is the chart's, where the figure of a Mermaid sankey has none.
- Colours in theme variables are not read.
