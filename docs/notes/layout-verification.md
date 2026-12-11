# Layout — visual verification

Each section pairs a PNG in `shots/` with the sizing behaviour the
variant claims to demonstrate. Skim every section and flag any whose
**Expect** does not match the rendered image. The host Container is
painted with the Outlined variant so its bounds are visible against
the children.

## layout-vertical-natural

![layout-vertical-natural](shots/layout-vertical-natural.png)

**Config:** VerticalLayout spacing=8 with three real widgets — TextInput, Button, Chip — at their natural heights. No StretchV set on any child; the unused vertical space accumulates at the bottom.

**Expect:** Three widgets stacked top-down with 8px gaps. The TextInput, Button and Chip take their natural heights (~56, ~40, ~32) — empty space remains BELOW the chip because nothing claims vertical stretch.

## layout-vertical-stretch-one

![layout-vertical-stretch-one](shots/layout-vertical-stretch-one.png)

**Config:** Same three widgets, but the middle Button has StretchV=1. Leftover vertical space goes to the button — it grows tall.

**Expect:** TextInput at top (natural height), Button in the middle stretched to ABSORB ALL leftover vertical space, Chip pinned to the bottom at natural height.

## layout-vertical-stretch-weighted

![layout-vertical-stretch-weighted](shots/layout-vertical-stretch-weighted.png)

**Config:** Three Buttons with StretchV weights 1 : 2 : 1. Leftover vertical space splits proportionally — the middle button claims half, the outer two split the rest.

**Expect:** Three full-width buttons; the MIDDLE button is roughly TWICE the height of the top/bottom buttons, with 8px gaps between them. The three heights together fill the container.

## layout-vertical-stretch-max

![layout-vertical-stretch-max](shots/layout-vertical-stretch-max.png)

**Config:** StretchV=1 child with Hints.Max.H=60 — the stretch weight tries to claim leftover space but the Max clamps growth at 60. The unclaimed remainder stays below.

**Expect:** TextInput at top (natural), Button in middle capped at ~60px tall (Max.H bites BEFORE the layout fills the area), Chip at bottom natural. Empty space SITS BELOW the chip because Max.H prevented the button from absorbing all leftover.

## layout-vertical-shrink

![layout-vertical-shrink](shots/layout-vertical-shrink.png)

**Config:** Four buttons whose natural heights exceed the container — shrinkProportional removes the overflow from every child weighted by natural size.

**Expect:** Four buttons stacked top-down, each SHORTER than its natural ~40px because the container is too small. Heights are uniform-ish (all naturals were ~40 so shrink shares are equal).

## layout-vertical-shrink-min-floor

![layout-vertical-shrink-min-floor](shots/layout-vertical-shrink-min-floor.png)

**Config:** Same overflow as layout-vertical-shrink, but the first button has Hints.Min.H=40. The Min is a HARD floor; overflow is absorbed by the OTHER children before any pixel comes off the floored one.

**Expect:** First button at full ~40px (its Min); the remaining three buttons are visibly shorter than 40px because they had to absorb the overflow alone.

## layout-vertical-cross-start

![layout-vertical-cross-start](shots/layout-vertical-cross-start.png)

**Config:** VerticalLayout with CrossAlign=AlignStart. Narrow widgets (Chip, switch group) sit LEFT-aligned at their natural width instead of stretching to the container's full width.

**Expect:** Three rows, each containing a narrow widget LEFT-aligned at the container's left edge. There is visible empty space to the RIGHT of each child.

## layout-vertical-cross-center

![layout-vertical-cross-center](shots/layout-vertical-cross-center.png)

**Config:** VerticalLayout with CrossAlign=AlignCenter. Same narrow widgets are CENTERED horizontally — equal empty space on both sides.

**Expect:** Three rows; each narrow widget sits at the horizontal CENTER with equal margin on left and right.

## layout-vertical-cross-end

![layout-vertical-cross-end](shots/layout-vertical-cross-end.png)

**Config:** VerticalLayout with CrossAlign=AlignEnd. Narrow widgets are RIGHT-aligned, with empty space to their left.

**Expect:** Three rows; each narrow widget sits flush to the container's RIGHT edge with empty space on the left.

## layout-vertical-padding

![layout-vertical-padding](shots/layout-vertical-padding.png)

**Config:** VerticalLayout with InnerPadding 24px on all sides. Inner area is the container minus 24px on each edge; children render INSIDE that inset.

**Expect:** Three widgets stacked inside a visible padding rim — there's ~24px of empty container surface around the children on every side.

## layout-horizontal-natural

![layout-horizontal-natural](shots/layout-horizontal-natural.png)

**Config:** HorizontalLayout spacing=12 with three real widgets at natural widths — no StretchH set; unused horizontal space pools on the right.

**Expect:** Avatar, Button, Chip in a left-to-right row, each at natural width. Empty space sits to the RIGHT of the chip because nothing claims horizontal stretch.

## layout-horizontal-stretch-middle

![layout-horizontal-stretch-middle](shots/layout-horizontal-stretch-middle.png)

**Config:** Avatar / TextInput / Button row — the TextInput has StretchH=1 and absorbs all leftover horizontal space.

**Expect:** Avatar pinned LEFT at natural width, TextInput stretched to fill the middle and absorb leftover space, Button pinned RIGHT at natural width.

## layout-horizontal-stretch-weighted

![layout-horizontal-stretch-weighted](shots/layout-horizontal-stretch-weighted.png)

**Config:** Three Buttons with StretchH weights 1 : 2 : 1. Leftover horizontal space splits proportionally.

**Expect:** Three buttons across the row; the MIDDLE button is roughly TWICE the width of the left/right buttons.

## layout-horizontal-cross-center

![layout-horizontal-cross-center](shots/layout-horizontal-cross-center.png)

**Config:** HorizontalLayout with CrossAlign=AlignCenter. Mixed-height widgets (Avatar 40, TextInput ~56, switch group ~40) are CENTERED vertically inside the row.

**Expect:** Avatar, TextInput and switch group in a row; each is vertically CENTERED. The switch group and Avatar (shorter than the TextInput) sit visibly mid-band, not at the top.

## layout-horizontal-cross-end

![layout-horizontal-cross-end](shots/layout-horizontal-cross-end.png)

**Config:** HorizontalLayout with CrossAlign=AlignEnd. Same mixed-height widgets are BOTTOM-aligned — their bottom edges line up.

**Expect:** Avatar, TextInput and switch group with their BOTTOM EDGES on the same baseline. The shorter widgets (Avatar, switch group) sit lower than the TextInput's top.

## layout-grid-3col

![layout-grid-3col](shots/layout-grid-3col.png)

**Config:** GridLayout with 3 columns, spacing 12×12. Nine buttons fill three rows uniformly.

**Expect:** A 3×3 grid of buttons. Columns are equal-width (each cell stretches horizontally because HorizontalLayout's CrossAlign defaults to Stretch); rows are equal-height; 12px gaps both ways.

## layout-grid-row-stretch

![layout-grid-row-stretch](shots/layout-grid-row-stretch.png)

**Config:** 3-column grid where the MIDDLE row has buttons with StretchV=1 — the grid hands leftover vertical space to that row.

**Expect:** Three rows of three buttons. The MIDDLE row is visibly TALLER than the top and bottom rows because StretchV claimed the leftover height.

## layout-grid-sparse

![layout-grid-sparse](shots/layout-grid-sparse.png)

**Config:** GridLayout populated via AddAt with gaps — column 0 of row 1 and column 2 of row 2 are empty. The grid leaves those slots blank instead of collapsing.

**Expect:** A 3-column grid with VISIBLE GAPS where nothing was placed. The remaining cells still align to their original column positions — sparse placement does NOT pack-left.

## layout-grid-mixed-widths

![layout-grid-mixed-widths](shots/layout-grid-mixed-widths.png)

**Config:** GridLayout hosting Chips of varying label widths in 3 columns. Because HorizontalLayout's CrossAlign=Stretch, each column gets equal width regardless of the chip's natural width.

**Expect:** A 3×2 grid of chips. Even though chip labels vary in length, the chips align into EQUAL-WIDTH columns — the layout stretches narrow chips and they appear pinned to the cell's full width.

## layout-wrap-multi-row

![layout-wrap-multi-row](shots/layout-wrap-multi-row.png)

**Config:** WrapLayout with spacingX=8, spacingY=8 hosting a stream of chips of varying widths. Chips flow left-to-right and WRAP when the next chip would exceed the container's width.

**Expect:** Chips packed left-to-right; when a chip won't fit, it wraps to the next row. Rows are evenly spaced 8px vertically; chips 8px apart horizontally.

## layout-wrap-narrow

![layout-wrap-narrow](shots/layout-wrap-narrow.png)

**Config:** Same chip stream as layout-wrap-multi-row but in a narrower container — fewer chips fit per row, so the layout wraps into more, shorter rows.

**Expect:** The same chips, but visibly more rows than the wider variant — typical 2 chips per row instead of 4–5. Last row is partially filled (ragged trailing edge).

## layout-widgets-too-narrow

![layout-widgets-too-narrow](shots/layout-widgets-too-narrow.png)

**Config:** A vertical stack of real widgets (TextInput, Button, Chip, switch group) inside a Container narrower than any of them would naturally take. CrossAlign defaults to Stretch so each child reports its natural intrinsic width but is laid out at the container's tight width.

**Expect:** Every widget renders SQUASHED to the container's width — labels truncate or wrap, chip text gets clipped at the pill edge, the TextInput's helper area collapses. The point is to verify nothing crashes when widgets are forced below their natural width.

## layout-widgets-too-short

![layout-widgets-too-short](shots/layout-widgets-too-short.png)

**Config:** A horizontal row of widgets given less HEIGHT than they naturally want (TextInput needs ~56 with label + helper line). shrinkProportional trims the overflow off each child's allocated height.

**Expect:** Avatar, TextInput and Button on one row. The TextInput is visibly SHORTER than usual — label/helper bands collapse; Avatar and Button still render but the row is tight against the container's top and bottom edges.

## layout-stretch-vs-fixed-narrow

![layout-stretch-vs-fixed-narrow](shots/layout-stretch-vs-fixed-narrow.png)

**Config:** Fixed-width Avatar next to a StretchH TextInput in a NARROW (300px-wide) container. The avatar takes its natural square, the TextInput claims the rest.

**Expect:** Avatar on the left at fixed ~40×40; TextInput stretched to consume whatever horizontal space remains after the avatar + 12px gap. Compare side-by-side with layout-stretch-vs-fixed-wide.

## layout-stretch-vs-fixed-wide

![layout-stretch-vs-fixed-wide](shots/layout-stretch-vs-fixed-wide.png)

**Config:** Same content as layout-stretch-vs-fixed-narrow — fixed Avatar + StretchH TextInput — but in a WIDE (580px-wide) container. Confirms the avatar stays at the same fixed size while the TextInput absorbs all the extra width.

**Expect:** Avatar identical to the narrow variant (same fixed ~40×40); TextInput VISIBLY WIDER, soaking up the extra horizontal space. The avatar does NOT grow with the container.

## layout-horizontal-stretch-123

![layout-horizontal-stretch-123](shots/layout-horizontal-stretch-123.png)

**Config:** Three Buttons with StretchH weights 1, 2 and 3. Leftover horizontal space splits 1/6 : 2/6 : 3/6 — the rightmost button is widest, the leftmost narrowest.

**Expect:** Three buttons across the row; widths grow LEFT→RIGHT in roughly 1 : 2 : 3 proportion. The third button is about THREE TIMES the width of the first.

## layout-breakpoint-xs

![layout-breakpoint-xs](shots/layout-breakpoint-xs.png)

**Config:** Responsive widget at viewport width <600 (BpXs). Resolver picks the STACKED vertical subtree appropriate for a narrow screen.

**Expect:** Avatar, TextInput and Button stacked TOP-DOWN. The horizontal-row subtree (used by sm/md) is NOT visible — Responsive only renders its active child.

## layout-breakpoint-md

![layout-breakpoint-md](shots/layout-breakpoint-md.png)

**Config:** Same Responsive widget, but the host container is 760px wide — now in BpMd range so the resolver picks the horizontal row subtree.

**Expect:** Avatar, TextInput and Button laid out HORIZONTALLY in a single row. The TextInput stretches across the middle.

## layout-breakpoint-xl

![layout-breakpoint-xl](shots/layout-breakpoint-xl.png)

**Config:** Responsive at >=1200px (BpXl) — resolver falls through every Below case and uses Default. That subtree includes an extra 'Required' chip alongside the row, signalling the affordance the wider viewport can spare room for.

**Expect:** Same horizontal Avatar/TextInput/Button row PLUS a 'Required' chip between TextInput and Button. Confirms that wider viewports get the more detailed subtree.

