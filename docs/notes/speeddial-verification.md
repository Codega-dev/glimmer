# SpeedDial widget — visual verification

Each section pairs a PNG in `shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-speed-dial/.

## speeddial-closed

![speeddial-closed](shots/speeddial-closed.png)

**Config:** Default SpeedDial in its closed state — Primary-filled circular FAB at the default 56dp size with the 'add' Material Symbols glyph. Closed FABs don't reveal their actions (the dial waits for a click) but the configured Actions slice is still present, hence the state assertion can verify it.

**Expect:** A single circular Primary-tone FAB centred in the canvas with a white '+' / 'add' icon and a soft M3 drop shadow. No action mini-FABs visible.

## speeddial-open-up

![speeddial-open-up](shots/speeddial-open-up.png)

**Config:** SpeedDial open with Direction=SpeedDialUp (default). Four mini-FAB actions fan upward from the central FAB at Spacing=16dp intervals. FAB switches to the 'close' glyph while open. Canvas height = FAB at centre + room for 4 actions above.

**Expect:** Central FAB near the bottom-middle of the canvas with a Material 'close' (X) glyph. Four circular mini-FABs (Surface fill, OnSurface icons) stacked vertically above it: Edit (lowest, just above the FAB), Share, Save, Print (topmost). Even gaps between every two.

## speeddial-open-down

![speeddial-open-down](shots/speeddial-open-down.png)

**Config:** Same four actions, Direction=SpeedDialDown — fan-out flipped so the mini-FABs stack below the central FAB.

**Expect:** Central FAB near the top-middle of the canvas with a 'close' glyph. Four mini-FABs stacked below: Edit (just under FAB), Share, Save, Print (bottom). Even gaps.

## speeddial-open-left

![speeddial-open-left](shots/speeddial-open-left.png)

**Config:** Same four actions, Direction=SpeedDialLeft — mini-FABs fan out horizontally to the left of the central FAB.

**Expect:** Central FAB near the right-middle of the canvas. Four mini-FABs lined up horizontally to its left: Edit (closest to FAB), Share, Save, Print (leftmost). Even horizontal gaps.

## speeddial-open-right

![speeddial-open-right](shots/speeddial-open-right.png)

**Config:** Same four actions, Direction=SpeedDialRight — mirror of the left direction, mini-FABs fan out horizontally to the right.

**Expect:** Central FAB near the left-middle of the canvas. Four mini-FABs lined up horizontally to its right: Edit (closest to FAB), Share, Save, Print (rightmost). Even horizontal gaps.

## speeddial-open-with-tooltip

![speeddial-open-with-tooltip](shots/speeddial-open-with-tooltip.png)

**Config:** SpeedDial open with Direction=SpeedDialUp and the second action ('Share') forced into the hot state so its tooltip is painted. The dial's default 'opposite the expansion direction' rule places Up-direction tooltips to the LEFT of the action button.

**Expect:** Central FAB near the bottom of the canvas with mini-FABs stacked upward. The second action up ('Share') has its tooltip 'Share' painted as a dark rounded rectangle to its LEFT. Other actions show no tooltip.

## speeddial-many-actions

![speeddial-many-actions](shots/speeddial-many-actions.png)

**Config:** SpeedDial open with Direction=SpeedDialUp and SIX actions instead of four — stresses the cluster length. The mini-FABs still fan upward at Spacing=16dp; the tallest action sits near the canvas top.

**Expect:** Central FAB near the bottom-middle with six mini-FABs stacked above: Favorite (closest), Edit, Copy, Share, Save, Print (topmost). The whole stack fits inside the canvas; even gaps throughout.

## speeddial-mini-fab

![speeddial-mini-fab](shots/speeddial-mini-fab.png)

**Config:** SpeedDial with smaller geometry — FABSize=40 (M3 'mini FAB'), ActionSize=28, Spacing=10. Three actions, open upward. Same chrome and layout rules as the default-size dial, only scaled.

**Expect:** Smaller circular FAB (about two thirds the size of the default) near the bottom-middle with three smaller mini-FABs above it. Same shapes, same Primary FAB / Surface mini-FABs, just compact.

