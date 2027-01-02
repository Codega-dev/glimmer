# Card

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

M3 card: media, headline, supporting text, and actions on a tonal surface.

## Surfaces

Each variant separates the card from what it sits on in its own way:

- **Filled** at rest takes the tone two surface-ladder steps lighter than its
  parent's (`theme.Tokens.SurfaceTwoStepsFrom`): the ladder is the ground
  (`SurfaceDim`), `SurfaceLow`, `Surface`, `SurfaceHigh`,
  `SurfaceHighest`. On the ground it paints `Surface`, on a `Surface`
  container `SurfaceHighest` (about 1.15:1). When its parent is `SurfaceHigh`
  or `SurfaceHighest`, where fewer than two steps remain above, it steps two
  tones darker instead (`SurfaceLow` / `Surface`, a recessed card). The parent
  is the nearest ancestor container with an opaque fill, or the ground when
  there is none; a custom parent fill steps from its nearest ladder tone. The
  tone is re-read every frame, so a theme change or a re-parent lands at once.
  Two steps, not one: one step (about 1.07:1) is too faint to see.
- **Elevated** rests at `SurfaceHigh` (elevation 1) with a drop shadow.
- **Outlined** is `Surface` with an `Outline` border.

A `Fill` set on the card wins over all of these. Plain layout containers are
Filled too but do not step: only the card does.

## Slots and the leading widget

A card stacks its slots in a fixed order: media, headline, supporting text,
the body, actions. An unset slot adds nothing, and the body hides while it
holds no child, so an empty slot leaves no gap. `AddChild`, `InsertChild` and
`RemoveChild` address the body; the actions row is set only through
`SetActions`.

`SetLeading(w)` puts one widget at the card's leading edge, inside its
padding: it is as tall as the slot stack and the stack sits beside it,
`GapUnits` apart, taking the rest of the width. The slots then live in a Plain
column (`<id>-stack`) in the same order; the leading widget is never a slot
and `AddChild` still reaches the body. It is layout only: the card paints
nothing for it, so a stripe is a Container with a fill and the Pill shape
(the Kanban tile's colour stripe is one). `Leading()` reads it back and
`SetLeading(nil)` clears it. A card with no leading widget lays out and
renders exactly as one that never had one.

## Media band

An `Image` in the media slot bleeds: it spans the card's full width at the
top, eating the padding on every side but the bottom, and clips itself to the
card's top corners — all four when it is the only visible slot, the band then
being the whole card. The border ring is re-asserted over the band, so an
Outlined or selected card keeps its hairline. The band needs no leading
widget, a visible media slot, and no scrollbar — once a scrollbar shows, the
band stops bleeding. Any widget that cannot clip stays padded, the slot like
any other.

## Where tall content scrolls

A Card has no stretch weight, so a column keeps it at its natural height; the host column scrolls when the content outgrows it.

## Data states

A source-filled card shows skeleton row bars while the first page is
outstanding, and the shared error line ("Could not load data.") with
a "Try again" button when the first page fails. A reload keeps the
held rows painted until the new first page arrives.
