# Container

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

Theme-styled background host (Filled / Outlined / Plain).

<!-- seeded from the catalog summary; not yet written up -->

## Filling a container at runtime

Three idioms cover every case where what a Container holds is decided while
the app runs. Pick by what is known when `Build` runs:

- **Known alternatives:** declare each one in `Build`, the default visible and
  the rest hidden, and have code toggle visibility. A hidden child takes no
  space and leaves no gap.
- **Rows:** `SetSource(src, tmpl)` stamps one template instance per row and
  keeps them in step with the source. Pass `(nil, nil)` to drop the binding.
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
