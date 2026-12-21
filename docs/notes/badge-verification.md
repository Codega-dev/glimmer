# Badge widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image. Reference: https://mui.com/material-ui/react-badge/.

## badge-dot

![badge-dot](../shots/badge-dot.png)

**Config:** Default Badge: BadgeDot variant with no explicit color, so it resolves to Tokens.Primary. 6dp diameter — small enough to read as an unobtrusive 'something is here' marker yet big enough that DrawFilledCircle's centre-distance + AA-rim renders a clean round shape.

**Expect:** A tiny round Primary-toned dot centred in the canvas. Hard edge anti-aliased so the silhouette reads as a circle and not a square.

## badge-dot-error

![badge-dot-error](../shots/badge-dot-error.png)

**Config:** BadgeDot with the Color override set to the Error swatch — the typical M3 'unsaved changes' / dirty-file mark, where the same dot widget but with semantic Error tone signals an alert rather than the default Primary 'attention' tone.

**Expect:** A tiny round dot in Error red (deep red, not the Primary purple). Same shape and size as badge-dot — only the colour differs.

## badge-dot-large

![badge-dot-large](../shots/badge-dot-large.png)

**Config:** BadgeDot at a custom size via SetSize(14, 0). Verifies the dot stays round at larger diameters — DrawFilledCircle's distance-based rasterizer doesn't degrade as the radius grows, unlike the rounded-rect path that collapses to a blobby square at small radii.

**Expect:** A larger round Primary dot — noticeably bigger than badge-dot but still a clean circle, not a square or rounded rectangle.

## badge-count-single

![badge-count-single](../shots/badge-count-single.png)

**Config:** BadgeCount with Count=3 — a single digit. Natural size is W==H (16×16), so Draw routes through DrawFilledCircle (true circle) instead of DrawRoundedFilled (pill). The digit uses UIFaceSmall (one point smaller than the default UI face) and is centered via BoundString ink bounds.

**Expect:** A small Error-tone circle with a centered white '3'. The digit sits at the optical centre of the circle in the smaller UI font, with no visible jagged edges on the circle rim.

## badge-count-two

![badge-count-two](../shots/badge-count-two.png)

**Config:** BadgeCount with Count=42 — two digits. Natural width grows past the height, so Draw routes through DrawRoundedFilled (rounded pill with AA corners) instead of the circle path. Still uses UIFaceSmall and ink-bound centering.

**Expect:** A small Error-tone rounded pill (clearly wider than it is tall) with a centered white '42'. Pill corners are smoothly anti-aliased, no stair-stepping.

## badge-count-capped

![badge-count-capped](../shots/badge-count-capped.png)

**Config:** BadgeCount with Max=99 and Count=150. countText() formats this as '99+' so the badge never grows past the cap's natural width — the MUI Badge max behaviour. Pill shape, since '99+' is wider than the height.

**Expect:** A small Error-tone rounded pill with a centered white '99+'. Wider than badge-count-two (three glyphs) but the same rounded-pill silhouette.

## badge-count-zero-hidden

![badge-count-zero-hidden](../shots/badge-count-zero-hidden.png)

**Config:** BadgeCount with Count=0 — the M3/MUI invariant says the badge renders nothing when count is zero. naturalSize() returns {} and Draw early-returns. This shot proves the invariant by rendering an empty canvas.

**Expect:** An empty Surface canvas — no badge visible anywhere. The shot demonstrates that Count==0 + BadgeCount is the hidden state (no pill, no dot).

## badge-count-primary

![badge-count-primary](../shots/badge-count-primary.png)

**Config:** BadgeCount with Count=5 and Color override to a Primary-tone swatch. Inverts the default semantic (Error for counts) to a Primary alert — useful when the count represents 'attention' rather than 'errors' (e.g. unread messages in a Primary-themed inbox).

**Expect:** A small Primary-tone (purple) circle with a centered white '5'. Same shape as badge-count-single but Primary tinted instead of Error red.

## badge-on-icon-dot

![badge-on-icon-dot](../shots/badge-on-icon-dot.png)

**Config:** BadgeOverlay anchoring a default (Primary) Dot badge to the top-right corner of a Material Symbols 'home' icon. OffsetX/OffsetY left at 0 — the badge's centre sits exactly on the host's corner (MUI 'rectangular' half-overlap default), so the dot reads as floating off the icon's upper-right edge.

**Expect:** A 24dp home icon centred in the canvas with a tiny Primary-purple dot floating at its top-right corner — half overlapping the icon edge (badge centre coincides with icon corner).

## badge-on-icon-count

![badge-on-icon-count](../shots/badge-on-icon-count.png)

**Config:** BadgeOverlay anchoring a Count='3' badge to the top-right of a 'notifications' icon. Same half-overlap anchor as the dot shot, but the count circle is larger, so more of it spills outside the icon bounds — typical for the MUI 'notifications + unread count' composition.

**Expect:** A 24dp notifications icon centred in the canvas with an Error-red circle reading '3' anchored at its top-right corner. About half of the count circle overlaps the icon, half spills above-right.

## badge-on-icon-bottom-left

![badge-on-icon-bottom-left](../shots/badge-on-icon-bottom-left.png)

**Config:** Same composition as badge-on-icon-dot but with Anchor=BadgeBottomLeft — proves the BadgeAnchor enum reaches all four corners. Color overridden to an Error swatch so the corner choice is unambiguous (no confusion with the top-right Primary dot).

**Expect:** A 24dp bookmark icon with a small Error-red dot half-overlapping its bottom-left corner. The dot sits opposite the badge-on-icon-dot placement.

## badgeoverlay-bell-count

![badgeoverlay-bell-count](../shots/badgeoverlay-bell-count.png)

**Config:** BadgeOverlay on an icon Button with the notifications glyph and Count=3 at the top-right corner — the catalog entry's own palette-drop composition. Badge centre sits exactly on the host corner (Overlap 0), half-overlapping on both axes.

**Expect:** An icon button with the notifications bell centred in the canvas and an Error-red circle reading '3' anchored at its top-right corner — about half of the count circle overlaps the button, half spills above-right.

## badgeoverlay-avatar-dot

![badgeoverlay-avatar-dot](../shots/badgeoverlay-avatar-dot.png)

**Config:** BadgeOverlay on an 'AB' Avatar with a default (Primary) Dot badge at the bottom-right corner — the presence-dot pairing, mirroring the bell-count shot at the opposite corner with the other badge form. Overlap 0, so the dot centre sits exactly on the host corner.

**Expect:** A circular 'AB' avatar centred in the canvas with a tiny Primary-purple dot floating at its bottom-right corner — half overlapping the avatar edge, half spilling below-right.

## badge-on-label-superscript

![badge-on-label-superscript](../shots/badge-on-label-superscript.png)

**Config:** Dot anchored at the host's top-right corner with Overlap=5 — positive overlap walks the dot up-and-right along the 45° diagonal so it floats CLEARLY above-and-right of the corner instead of half-overlapping it. Reads as a superscript indicator.

**Expect:** The word 'Notice' with a small Primary dot floating clearly UP-AND-RIGHT of the last letter's top-right area at a visible 45° angle. The dot does not overlap the glyph — it hovers diagonally off the corner.

## badge-on-label-subscript

![badge-on-label-subscript](../shots/badge-on-label-subscript.png)

**Config:** Same dot and Overlap as the superscript shot — Anchor flipped to BadgeBottomRight so the diagonal points DOWN-AND-RIGHT instead. Reads as a subscript indicator; direct mirror of badge-on-label-superscript across the baseline.

**Expect:** The word 'Notice' with a small Primary dot floating clearly DOWN-AND-RIGHT of the baseline corner at a visible 45° angle. No overlap with the glyphs.

## badge-on-label-overlap-none

![badge-on-label-overlap-none](../shots/badge-on-label-overlap-none.png)

**Config:** Count '5' anchored at the top-right corner of a padded 'Messages' surface with Overlap=6 — walks the badge OUTWARD along the 45° diagonal. First of three Overlap shots; the trio sweeps from outside → on-corner → inside. All three share the padded host so the diagonal stays visible across the sweep.

**Expect:** The word 'Messages' inside a small padded surface, with an Error-red '5' circle floating UP-AND-RIGHT of the surface's top-right corner along the 45° diagonal — clearly outside the surface bounds with a small diagonal gap. The badge does not overlap the host.

## badge-on-label-overlap-half

![badge-on-label-overlap-half](../shots/badge-on-label-overlap-half.png)

**Config:** Same '5' badge, same padded 'Messages' host — Overlap=0 so the badge centre sits exactly on the surface's top-right corner. Half the badge spills outside, half overlaps the surface interior. Matches the MUI 'rectangular' overlap default.

**Expect:** The word 'Messages' inside the padded surface with an Error-red '5' circle centred ON the surface's top-right corner — about half of the badge sits inside the surface (in the top-right region), the other half floats outside along the 45° diagonal.

## badge-on-label-overlap-inside

![badge-on-label-overlap-inside](../shots/badge-on-label-overlap-inside.png)

**Config:** Same '5' badge and padded 'Messages' host as the other overlap shots — Overlap=-6 pulls the badge centre DOWN-AND-LEFT along the diagonal into the surface. The badge sits fully inside the surface in the top-right region, clear of the text glyphs.

**Expect:** The word 'Messages' inside the padded surface with an Error-red '5' circle nested in the top-right interior of the surface, clearly inset from the corner along the 45° diagonal. No part of the badge crosses the surface bounds; no overlap with the text glyphs.

## badge-on-label-color

![badge-on-label-color](../shots/badge-on-label-color.png)

**Config:** BadgeOverlay on a text label with the Badge's Color field overridden to a Primary-tone swatch. Same Overlap=0 geometry as badge-on-label-overlap-half — only the tint differs. Confirms per-instance Color flows through the overlay composition.

**Expect:** The word 'Updates' with a Primary-purple circle '2' half-overlapping its top-right corner along the 45° diagonal — same geometry as badge-on-label-overlap-half but purple instead of red.

