# The line router

`routeDiagram` (`diagram/view/route.go`) places the boxes of a diagram and draws the lines between them. [C4 diagrams](c4-view.md),
[block diagrams](block-view.md), [architecture diagrams](architecture-view.md) and the layered kinds ([flowcharts](flowchart.md),
[state](state-view.md), [class](class-view.md) and [entity relationship](er-view.md) diagrams) use it. The graph's general router works between boxes that stand still, where a label with no room has
nowhere to go. Here the text fixes the order of the boxes but not the gaps between them, so the routes are found first, where there is plenty of
room, and the gaps are sized from them afterwards.

## What it is given

`routeInput` is plain data, and nothing in it says what kind of diagram it is:

- **Boxes** (`routeBox`), a tree under the page: a size, or a heading and members, and where a line may meet each side (`outlinePorts` reads that off
  the shape a box draws).
- **How the members of a group stand**, one of four ways. In **rows** (`routeRow`), the boxes keep their size and the group is as large as they make it; the
  members of lined rows share their columns. On a **grid** (`routeGrid`), they fill the cells of columns and rows, or keep a size of their own in the
  middle of one. On a **lattice** (`routeLattice`), the boxes keep their size and stand on columns and rows of the whole page, and a group goes round what is
  in it. In an **order** (`routeOrder`), the boxes keep their size, and the layers and the places a layout found for them. A page and the groups in it
  use the same way.
- **Lines** (`routeLine`): the two boxes, the room the label takes, a marker at either end and how far it reaches, the labels beside the ends, and the **sides** each end may use (`leave`; none named means
  any). An end may be a group: the line then meets its border. It may be held **beside** a box in the group (`beside`): it then meets the
  border level with the box, where it would have met it. A line may join a group and a box inside it, or a box and itself, and several may join one
  pair.
- **Distances** (`routeSep`): `routeSeps` holds what every kind keeps, and the kind adds its padding and its least gaps.
- **Pinned** boxes, which keep their place. Then no gap is fitted.

The answer is left in the boxes and lines. `route_graph.go` reads the lines of a `graphs.Graph` and gives the routes back to it, as `GraphEdge.Route` and
`LabelAt`.

## How it works

1. **Place** the boxes with gaps wide enough for anything (`route_place.go`, `route_grid.go`).
2. **Join the boxes that face each other** by straight lines (`route_lines.go`). Lines between one pair run side by side, with their labels in one rank, or
   in more along the lines when the sides are too short. A group and a box inside it face each other too: the line runs between the box and the border.
3. **Route the rest** round those lines and their labels on tracks 16 px apart (`route_tracks.go`), least length, bends and crossings together. A line closes
   the stretches it takes, and a label the ones under it, so no two lines share a track. Every line is then routed again with the others in place. When the best
   route has no room for the label, the search is for the best route through a place that has.
4. **Tighten** the picture (`route_tighten.go`, `route_solve.go`): each axis is solved for the closest layout in which every two neighbours keep their order
   and their distance. A gap comes out as wide as what passes through it, and a line in the middle of the room it has.

The rounds repeat from the gaps of the last answer, and the cheapest answer is kept. When a line still came out wrong (along another, with no place for its
label, or bent between boxes that face each other) it goes first in a few more rounds, with more room on both axes or on one. Then the finished picture is
gone over once more, one line at a time, also for routes with fewer bends that lie between two tracks. `routeEffort` says how often: less per line the more there are.

### A grid in the solver

The solver works with differences between two coordinates. Equal columns, spans that cover exactly their columns and nested groups that fill their cell are not
such differences, so it does not decide sizes. It **proposes gaps**, and the grid **makes the sizes**: `measure` and `spread` work out every column, row and box from
the gaps, the same way with lines as without. `solveGrid` goes round between the two:

1. solve for the gaps, with the columns and rows as wide as they are now;
2. let the grid lay itself out with those gaps;
3. hold the boxes there and see whether every line can keep its distances. Repeat from 1 with the new sizes, and keep the smallest page that works.

If none works (two boxes joined by a straight line can slide apart when the columns get narrower), the gaps go back, an eighth at a time, towards the ones the lines were
routed in, where everything fits. So whatever the lines need, only gaps change, each for the whole column or row boundary. The gap under a group's
heading is a row boundary too. The padding of a group is fixed.

### A lattice

A box on a lattice names its column and its row (`on`) and the point of itself that lies on both lines (`mid`), so boxes of any size on one row are joined by a level line.
The kind gives the cells, and sees to it that no two boxes share one and that no stranger stands between the members of a group. Then every column and row is one variable of
the solver, which all the boxes on it are tied to, and so nothing in line ever leaves it. Two siblings that share a row keep the least gap across, all others down the page; `least` is the
least distance between two neighbouring lines.

A group has a variable for each border. Its far one follows its members, as it does in rows. Nothing but the start of the axis holds its near one, since the members stand on
lines they share with boxes outside, so the solver closes it up to what is in the group at the end (`hug`).

Two more things are decided here. A line that meets a box runs through its `mid` when there is room, rather than through the middle of the room it has (`wish`). And a group whose
heading would lie in the way of a line that comes down to a box under it names the box (`past`): the picture is drawn with the heading at the border and with the heading past the
line, and the cheaper one is kept (`tryAside`; with more than 80 lines the heading stays).

A box no larger than the pitch of two lines (a junction) has one place for a line on each side. A line that ends there closes no track past its end, so the side across from it stays free.

### In an order

Here the boxes come with a layout: `AutoArrangeNested` has put the members of each group in layers along the group's flow. Which box is in which layer, and the order in a
layer, stay. Their places are only a wish.

Boxes share variables of the solver, as on a lattice, but only where they belong together (`lineUp`): those of one layer have their middles on one line across the flow, and a box
that one other alone follows shares a line along the flow with it. The lines of boxes are then drawn towards the middle of those they are joined to, each time as near as the
order allows, with a lighter pull to where the layout had them. That makes chains straight and puts a box over the ones that follow it.

The solver pushes every line of boxes from its wish both ways, on and back, as far as the distances need. The mean of the two answers keeps every distance too, so
what is in the way on one side moves as far as what is on the other (`stand`). Borders then close up to what is in their group. Width counts for more than height when the
rounds are compared, for a page makes a wide picture smaller.

Four more things belong to this way. A line leaves a box by the side that faces the other, or one beside it, unless there is no room (`portsToward`). It stays in a group that holds both its
ends. Five lines or more to boxes on one side are drawn at once, as a fan (`fans`): the farthest from the sides of the box, the others from the places that face them in
the order of the boxes, each farther one on a nearer track, so none crosses another. And a label keeps off the rows headings stand in, where it would make the group as wide as both.

With pinned boxes nothing moves, and the lines are routed once between the boxes where they stand.

## What every route keeps

- 16 px between lines side by side, at a shared box as well, which is more than an arrowhead is wide; 24 px to a box, 12 px to a border beside it, 8 px to a
  group's heading.
- A label on the middle of a leg of its own line, with line to be seen on both sides, clear of every arrowhead, box, heading, border, line and other label.
  It is given the room it takes at zoom 0.5, where its text is larger beside the boxes than at zoom 1, so a figure scaled to fit a narrow page is as clean.
- A shape is met where its outline faces the line: a person at the head or the shoulders, a diamond near its tips.

Every distance here is the theme's spacing, so it grows with the UI scale, and so do the extents of a marker (`graphs.MarkerExtent`) and what a route is charged (`prices()`: a bend, a crossing, a border, a label with no place; `bucketAt` widens the search's buckets with it). A diagram laid out at scale 3 is the one at scale 1 enlarged, to the rounding of its text: `TestScale_FollowsTheUIScale` holds each kind to that. The pixel counts in this page are those at scale 1.

A gap grows until what passes through it fits; there is no other limit. A box does not grow here, so one with more line ends than its sides have places 16 px
apart has some ends nearer than that. The layered kinds make such a box larger before they hand it over (`growHubs`), and stand lines further apart when their markers are wider
than an arrowhead.

## How it is tested

`route_rules_test.go` checks a finished picture against the rules, from the boxes, routes and label places the graph holds and nothing the router remembers: facing
boxes are joined straight, no two legs run nearer than an arrowhead's width, every label is clear on its own line, no line runs through a box, a heading or
along a border, and no other route would have fewer bends. An edge that names its sides is held to them, and the other routes it is compared with leave by the same sides. `c4_rules_test.go`,
`block_rules_test.go` and `arch_rules_test.go` run it over their corpora and 200 random diagrams each, and each kind's page has the counts. `layered_rules_test.go` does so for the
layered kinds, 1010 diagrams and 800 random ones in all four directions, and checks three things more: no line steps aside by less than a track and a half, no two markers meet, and
every line ends on the box the graph draws. One corpus diagram is listed there with its reason: a box with twelve lines stands over two of the boxes they go to, and straight lines to
those would cross the fan. In the random ones about 1 line in 180 has a bend another order would have saved; no other rule is broken. `route_test.go` tests the router alone, with no diagram: every pair of named sides on a grid and on a lattice, ends on groups and beside a box in one, loops, boxes as small as a junction, headings that make way, and several lines on one side.
`BenchmarkC4View_Place`, `BenchmarkBlockView_Place`, `BenchmarkArchitectureView_Place` and `BenchmarkLayeredView_Build` (the whole figure, layout included) time it: 2 to 6 ms for 10 lines, 15 to 20 ms for 30, 0.13 s for 200 between mostly neighbouring
boxes and about 0.45 s for 200 between any two of 80 (0.7 s on a lattice, whose page is larger; 0.3 s and 1.1 s in an order, whose groups are nested).
