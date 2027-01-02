# Container

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

Theme-styled background host (Filled / Outlined / Plain).

<!-- seeded from the catalog summary; not yet written up -->

## Frost

`Frost` is a backdrop blur in spacing grid units — the blur radius is
`Tokens.Space(Frost)` — and 0 or less is off. When it is on, a Container
frosts the image it sits over: the nearest earlier sibling `Image` whose
displayed rect intersects the Container's bounds, else the nearest ancestor
whose resolved style has a `BackgroundImage` with a fit other than Tile. The
matching region of the image's blurred copy (computed once on the CPU and
cached) is painted clipped to the Container's own shape, before the normal
background lands on top of it:

- A **translucent `Fill`** gives the frost its tint — the fill colour composites
  over the blurred image.
- An **opaque `Fill`** hides the frost completely.
- Parts of the Container that fall outside the image's displayed rect get no
  frost; with no image found, a Tile background, or a zero displayed rect, the
  Container paints exactly as it would with `Frost` 0.

The limit: `Frost` frosts **the photo it sits on**, not arbitrary widgets
behind it. A Label, another Container, or any widget that is not an `Image`
sibling or a style `BackgroundImage` under the frosted Container stays sharp.

The field is a Container style slot (the catalog's Style list, an int,
default 0), and it is promoted to widgets that embed `*Container` — a frosted
`Card` is the main use, set through the embedded field. Only Container's
catalog offers it in the designer; the Filled variant's inspector lists it
beside Elevation and Fill.

## FillGradient

`FillGradient` is a token-bound linear gradient fill (`theme.GradientValue`):
a CSS-convention `Angle` (0 = to top, 90 = to right, 180 = to bottom) and
ordered stops, each a colour at an `Offset` with an optional `Opacity`
(`Opacity` 0 means opaque; `theme.OpacityTransparent` is the smallest stored
value and resolves to alpha 0). With **two or more stops** it paints instead of
`Fill`, resolved against the active theme's tokens on every draw so a
token-bound stop follows a theme switch or live edit. Border, elevation, the
corner shape and `Frost` (which still paints first, under the gradient) all
apply as usual. With **fewer than two stops** the gradient is ignored and the
Container paints exactly as it does today; `EffectiveFill` keeps returning the
solid fill.

The field is a Container style slot (the catalog's Style list, a gradient,
default the zero value), and it is promoted to widgets that embed `*Container`
— a `Card` with a gradient wears it through the embedded field. Only
Container's catalog offers it in the designer; the Filled and Outlined
variants' inspectors list it beside Fill.

## Filling a container at runtime

Three idioms cover every case where what a Container holds is decided while
the app runs. Pick by what is known when `Build` runs:

- **Known alternatives:** declare each one in `Build`, the default visible and
  the rest hidden, and have code toggle visibility. A hidden child takes no
  space and leaves no gap.
- **Rows:** `SetSource(src, tmpl)` stamps one template instance per row and
  keeps them in step with the source. Pass `(nil, nil)` to drop the binding.
  Rows are placed once for all the changes of a frame, before it is drawn. Code
  that needs a row's `Bounds()` right after a change calls `c.Layout(c.Bounds())`.
- **One widget chosen at runtime:** declare the Container in `Build` and call
  `SetContent(w)`. It removes every child (each unmounted, as `RemoveChild`
  does) and adds `w` as the only child through `AddChild`, so layout is
  requested exactly as an `AddChild` requests it. `SetContent(nil)` leaves the
  container empty, and `SetContent(w)` when `w` is already the only child
  changes nothing. It ends source mode: a `SetSource` binding is torn down and
  a `SetTrailing` pin is cleared. A Card routes `SetContent` to its body.

There is no placeholder sample: a Container that stays empty until runtime is
simply empty in the designer and at runtime.

## Follow end

`SetFollowEnd(true)` / `FollowEnd()` give vertical scrolling a follow-end mode,
off by default; the catalog lists it as the `FollowEnd` feature, saved as
`w.SetFollowEnd(v)`. While on and the view is at the end, growth of the content keeps the view at the end
in the same layout pass, never one frame late. Scrolling away from the end
(wheel, thumb drag, a track click, `ScrollTo`) releases it; scrolling back to
the end re-engages it; calling `SetFollowEnd(true)` again engages it and goes
to the end. The state lives in `ScrollState` (`SetFollowEnd`, `FollowEnd`).
Chat's transcript uses it.

## Overflow

`OverflowX` and `OverflowY` each take one of five values. `NewContainer`
starts both at Default, and the catalog lists Default first:

- **Default** (`OverflowDefault`) follows the size. On an axis the author
  fixed (`SetFixedSize`, so `Min == Max`) it runs as Auto: the container keeps
  exactly its fixed size, clips content that is larger and shows a scrollbar
  for it. On any other axis it runs as Visible.
- **Visible** leaves content unclipped and reports its natural size upward,
  up to a positive `Max`. On a fixed axis it keeps the size and clips at its
  bounds with no scrollbar.
- **Hidden** clips to the viewport with no scrollbar and no wheel scrolling.
- **Auto** scrolls, with a bar while the content overflows.
- **Scroll** scrolls and always shows the bar.

`EffectiveOverflowX()` / `EffectiveOverflowY()` report the mode an axis
actually runs in: the field when it is set, else Auto on a fixed axis and
Visible otherwise. They never return Default. The catalog Get returns the raw
field, so a designer shows "Default" and asks the widget for the effective
mode. `ScrollsX()` / `ScrollsY()` read the effective mode too.

Only an explicit Auto or Scroll reserves the axis's scrollbar gutter while
the content fits (whether or not the bar shows) and measures its content
at the width left inside it. A fixed axis left at Default fits before it
scrolls: its content is measured bounded at the box, so a wrapping Label
wraps to the box width, and the gutter is reserved only once the content is
larger than the box. Whatever the mode, `Measure` never reports more than a
positive `Hints.Max`. See [Fixed size and
overflow](../../../layout.md#fixed-size-and-overflow).

## Data states

A source-filled container shows skeleton row bars while the first page
is outstanding, and the shared error line ("Could not load data.")
with a "Try again" button when the first page fails. A reload keeps
the held rows painted until the new first page arrives. A failure
never shows an empty container.
