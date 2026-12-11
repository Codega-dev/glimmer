# Tree — Top band

The controls band above a Tree's header, and the rule under it.

Widget overview: [index.md](index.md).

## Top band

`ShowFilter`, an add-row subscriber and a multi-select selection each put
controls in a band above the header: the chip filter bar on the left, the
trailing action group on the right, on one midline. The filter bar's icon
controls are as tall as its height floor (the height of the group's Small
text buttons), so both sides fill the band to the same height. The band paints no fill
of its own, so something has to mark where the controls end and the table
starts. A filled header band does that by itself. Where there is none
(`SuppressHeader`, or `FlatHeader`) the Tree draws a 1px rule along the
band's lower edge, across the full frame width. The rule is `Outline`, the
boundary tone the frame is drawn in, one step stronger than the
`OutlineVariant` of the row dividers: controls versus data is a stronger
division than row versus row. A Tree with no band draws no rule.
