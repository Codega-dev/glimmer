# Shape & density

Two small scales control how rounded a widget is and how tightly it's packed: a
**shape role** for corners and a **size** for density.

## Shape roles

You don't give a widget a corner radius in pixels. You give it a *role* — a semantic
choice — and the role names one curve. The roles are `render.ShapeRole`:

- **`ShapeInherit`** — follow the active theme's global default corner shape
  (`theme.Tokens.Shape`). This is the zero value, so a widget that does not pin
  its own family follows the app-wide default.
- **Sharp** — square corners (radius 0).
- **Soft** — gently rounded; a fixed radius (the same pixels on every widget
  large enough to hold it), clamped to half the short dimension on tiny
  widgets so the corner stays a circle and never an ellipse.
- **Pill** — a stadium: the short axis is fully rounded (radius = `min(w,h)/2`); on a square aspect this is a circle.

Splitting the family (a deliberate choice) from the magnitude (one fixed
curve per role) means two widgets sharing a role share the identical corner
pixels regardless of size, without anyone re-tuning a number.

A widget sets its role in its constructor with `SetShape` and reads it back with
`Shape()`. At draw time it resolves a radius with `theme.ShapeRadius(role, w, h)`.
For example a Badge
calls `SetShape(render.Pill)`, an Image calls `SetShape(render.Soft)`, an Avatar
resolves `render.Pill` on its square aspect (a circle).

Scrollbar thumbs follow the theme's global role too, through
`theme.ScrollbarThumbRadius(w, h)` (`ShapeRadius(render.ShapeInherit, w, h)`):
a 4–8 px thumb is fully round under Soft and Pill, and square under Sharp.

The editor's embed card (what stands in for a page or a picture the editor
cannot draw) and its focus ring take their role from the theme,
`EditorStyles.CardShape`. Unset, it is Soft, whatever the global role says.

When a widget uses a shape role, the resolved radius **overrides** the
`BorderRadius` it would otherwise take from its style-table entry — the role is the
source of truth for migrated widgets. Widgets that haven't moved to the role system
keep painting from their style's `BorderRadius`, so the two approaches coexist.

**Per-corner radii are not part of the role system.** A role rounds all four corners
uniformly. The lower `render.Style` does carry per-corner fields
(`BorderRadiusTL`/`TR`/`BL`/`BR`) for the rare widget that needs them, but you author
those directly, not through a role.

## Size / density

Widgets that come in density steps expose a per-widget **size** enum, typically
`Small` / `Medium` / `Large`, with Medium the default. Each widget family has its own
typed enum rather than one shared scale: `ButtonSize` (`ButtonSizeSmall`,
`ButtonSizeMedium`, `ButtonSizeLarge`), `TextInputSize`, `ChipSize`,
`SelectableSize` (for Checkbox, RadioButton and SelectableList), `FABSize`, and so on.

Size drives density, mostly through spacing tokens. A Small Button, for instance,
floors at `Space(8)` (32 dp) and tightens vertical padding to `Space(0.5)`; Medium
uses the M3 default floor `Space(10)` (40 dp); Large floors at `Space(12)` (48 dp)
and adds `Space(3)` of vertical and horizontal padding. The scale mirrors MUI's
`size` prop. Set it on the widget — `b.Size = theme.ButtonSizeSmall`, or
`b.SetSize(...)` where the widget offers a setter. Because every spacing role
resolves through the single `SpacingBase` grid unit (see the
[spacing scale](theme-and-tokens.md#spacing-scale)), density retunes every role
— inset, gap and screen-margin alike — through that one lever.

A note on naming: this "Size" enum chooses a *density step*, which is distinct from a
widget's *dimensions*. In a host designer, fixed-pixel sizing and stretch
weights are separate controls — see [Core widget model](core-widget-model.md) for
how a widget owns its size hints.

## Focus ring

Keyboard focus shows in one of two treatments, and a widget uses one of
the two, never both.

Controls (Button and everything built on it) show keyboard focus with the
outside ring: a rounded outline in `Primary`, sitting in a small gap just
outside the widget's bounds, following the widget's own shape-role radius.
The canonical implementation is `Button.drawFocusRing`
(`inputs/button.go`):

- Gap `Space(0.5)` outside the bounds, stroke `Space(0.5)` — the M3
  focus-indicator weight at the default grid.
- Radius resolved from the *ring's* bounds with the widget's shape role
  (`theme.ShapeRadius(b.Shape(), ring.W, ring.H)`), so the ring echoes the
  corners it surrounds.
- Drawn only when the focus is to be shown (`dispatch.FocusVisible()`, false
  after a mouse or finger press; see
  [Focus and tab order](events-and-dispatch.md#focus-and-tab-order)).
- Drawn only when focused **and** enabled — a disabled control never shows
  focus, and it never answers hover or pressed either.
- Painted outside the fill on top of the chrome, so layout and clipping
  must leave room for it; a ring clipped by its own bounds is a missing ring.

Text fields show focus with their own 2px Primary border instead of a ring:
Outlined fields (TextInput Outlined, ChipInput) thicken the outline to 2px,
Filled fields thicken the underline to 2px, Bare fields draw a 2px ring.
Error replaces Primary in error, and they draw no outside ring.

## See also

- [Theme & tokens](theme-and-tokens.md) — the radius and spacing tokens these scales
  resolve against.
- [Variants & styles](variants-and-styles.md) — the other axis of a widget's look.
- [Semi-flat elevation](elevation.md) — the depth model a card's shadow expresses.
