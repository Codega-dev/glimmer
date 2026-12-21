# Semi-flat elevation

glimmer's surfaces are **semi-flat**. Picture the interface as index cards laid
on a table, then stacked: each card is essentially flat — almost no thickness in
the z direction — but the cards don't lie *in* each other. There's a sliver of
air between a card and whatever it rests on. That sliver is the whole model. It's
"flat" because nothing is a tall Material tower; it's "semi" because the cards
are genuinely stacked, with a little space between them, not fused into one
plane the way pure flat design would have it.

Two consequences follow, and they are the design:

1. **Every card casts a discrete shadow.** Because a card floats slightly above
   what's beneath it, it drops a tight, contained shadow onto that surface. The
   shadow is small and crisp — a card hovering a millimetre up, not a panel
   hovering a foot up. It says "this is a separate piece, resting on the piece
   below," and nothing more.
2. **Higher surfaces are lighter.** Light comes from above, centered on the
   widget. A surface stacked higher is closer to the light, so it reads lighter;
   a surface lower in the stack sits in relative shade. Elevation and tone move
   together — a raised card both lightens *and* casts its shadow — so "elevation"
   means one consistent thing to the eye.

## The elevation ladder

Elevation is an integer level, and levels compose down the widget tree. A child
sitting on a surface is one level above it. Read a scene from its base outward
and the levels stack:

Take a card with a header, a footer, and a scrollable area between them, shown on
a tab, on a base surface:

| Level | What sits there |
|---|---|
| **0** | the base surface the whole thing is shown on |
| **1** | the tab header (the tab strip the card's tab belongs to) |
| **2** | the scrollable content area — **the default** |
| **3** | the card's header and footer (they sit above the scroll area) |
| **4** | anything resting on the header or footer |

The scroll area is **2** because 2 is the resting default for content — a plain
card in the world sits at 2, not 0. The header and footer are **3**: they are
above the scrolling content, so content slides *under* them. Controls placed on
the header or footer are **4**. If that whole card lives on a tab, the tab's own
header is **1**, and the surface the tab system is painted on is **0**.

The ladder is relative, not absolute: "the header is one above the scroll area"
is the invariant, and the concrete numbers fall out of where a surface sits in
its parent chain. You don't hand-assign level 4 to a button; it's level 4 because
it rests on a level-3 footer.

## Shadows

There are two shadow situations, and they look different because they mean
different things.

**A card resting on a surface** casts a drop shadow *around and beneath* itself —
the tight halo that says "separate piece, floating slightly." This is the shadow
`render.DrawElevationShadowRounded` already paints for raised containers,
buttons, and dialogs: a soft ring gradient whose spread grows with the level.

**Content scrolling under a neighbour** casts a shadow the other way — an *inset*
shadow on the scrolling content's edge, right where it disappears beneath the
higher surface. When a scroll area passes under its card's header, the top edge
of the scrolling content shows a small shadow cast *by the header onto the
content below it*. Same physics — the higher surface occludes the lower one — but
here you're seeing the underside of the occlusion, so the shadow lands on the
scroll content, at the boundary, pointing inward.

The scroll-under shadow is **conditional on there being occluded content**: it
appears on an edge only while content actually extends past that edge. A scroll
area pinned at the top shows no shadow at its top edge (nothing is hidden up
there yet) and a shadow at the bottom edge (more rows continue under the footer).
Scroll to the bottom and it flips. This is the [no-dead-controls](philosophy.md)
rule applied to affordance: the shadow is a truthful signal that there is more in
that direction, so it shows only when there is.

## What exists today, and what this page specifies

This page describes the **target** design. The building blocks are in place; the
coherent model on top of them is not fully built.

Already present:

- **Tonal elevation** — `theme.SurfaceAtElevation(level)` maps a level to a
  surface tone up the container ladder (`Surface` → `SurfaceHigh` →
  `SurfaceHighest`), so a raised surface reads lighter. It currently
  distinguishes only three tones (level ≥2 tops out at `SurfaceHighest`).
- **Drop shadows** — `render.DrawElevationShadowRounded` /
  `canvas.DrawElevationShadow` paint the resting-card halo, levels 0–5.
- **A per-widget `Elevation` field** — `inputs.Container` carries one
  (`theme.DimValue`) that drives both its Filled fill tone and its drop shadow
  from a single value; `Button` (the Elevated variant), `FAB`, and modal
  `Dialog` do the same. It's an inspector field, so the designer can set it.
- **The snackbar** — a `Notice` with the Inverse surface casts the Material 3
  snackbar's level-3 drop shadow in the page, fixed by its surface rather than
  a field; the other Notice surfaces sit in the page at level 0. In the
  `NotificationList` Toasts layout every toast floats at level 3 whatever its
  `Surface`, and its footer row casts the same level-3 shadow; in-page Notices
  (Stack and List) keep the surface-driven level.

Not yet built — the follow-ups this page is the spec for:

- **The ladder as a scene-wide default**, rather than a per-widget opt-in that
  resting content leaves at 0. Content surfaces should default to level 2, and a
  child's level should derive from its parent's rather than being set by hand.
- **More distinguishable tones** past level 2, so a 0/1/2/3/4 stack reads as five
  steps of lightness rather than saturating at three.
- **Scroll-under shadows** — the inset boundary shadow described above. The
  scrolling container knows when content overflows a given edge (it already
  reserves gutters and tracks scroll offset for that edge); that same knowledge
  gates the inset shadow. This primitive does not exist in `render` yet and is
  the main new drawing work.

When those land, they belong in `render` (a new inset-shadow primitive
beside the existing drop-shadow one) and in the container/layout layer (deriving
levels down the tree, defaulting content to 2), never as hand-painted shadows in
individual widgets — the [no-hand-drawing](philosophy.md) rule holds here as
everywhere.

## Enforcement

Elevation is a tenet, so it has no requirements rows of its own — the components
that raise surfaces or scroll content carry the requirements that prove they
follow it (a scrolling container's "shall show a boundary shadow while content is
hidden past an edge," a card's "shall cast a resting shadow when raised"), each
backed by a real test. See [Context files & requirements](context-files.md).

## See also

- [Theme & tokens](theme-and-tokens.md) — the surface-container ladder tones and
  the `Shadow` token elevation resolves against.
- [Shape & density](shape-and-density.md) — the corner roles a card's shadow
  follows.
- [Rendering](rendering.md) — where the shadow primitives live.
