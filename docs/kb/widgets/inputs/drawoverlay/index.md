# DrawOverlay

Part of `inputs` — package overview: [../index.md](../index.md).

Strokes and numbered marks over a content child. `NewDrawOverlay(id)` hosts
**any** content child — an `Image`, or a live widget tree — laid out
Fit-contain inside its bounds, and paints its frame, the stroke layer and one
mark badge per stroke above it, and nothing else. It knows strokes, marks and
a content child; what a mark means (a comment, a ticket) is the owner's
business.

![Overlay over an image](index.assets/drawoverlay_overlay_image.png)
![ReadOnly over a widget tree](index.assets/drawoverlay_readonly_tree.png)

## Variants

- `DrawOverlayOverlay` ("Overlay", default) — takes pointer input: draw,
  select and erase.
- `DrawOverlayReadOnly` ("ReadOnly") — paints the same strokes and installs no
  pointer handlers at all, so every click falls through to the content.

`SetVariant(v)` switches at runtime. Style slots: `StrokeColor` (default
Primary) and `FrameColor` (default OutlineVariant). The shape role is Soft;
stroke widths, badge size and tolerances are multiples of the `Space` grid
unit; curves are anti-aliased. A resolved stroke paints muted
(`OnSurfaceVariant` at the disabled-content opacity); the selected stroke
paints last, thicker, with a halo wash at `render.StateSelectedOpacity`. A
selected box keeps that wash only — its outline is suppressed while selected
(single active signal); an unselected box keeps its outline. Pen and arrow
strokes keep their wash plus crisp core, which never co-locates an outline
call.

## The normalised coordinate contract

`Stroke.Points` are `Point{X, Y}` in 0…1 against **`ContentRect()`** — the
largest rectangle of the content child's natural aspect ratio, centred
horizontally and flush with the top of the overlay's bounds — not against the overlay itself. (0,0) is the content's
top-left, (1,1) its bottom-right. Strokes therefore survive a resize, and a
consumer maps a normalised point to a child's bounds with
`ContentRect().X + p.X*ContentRect().W` (likewise Y). `ContentRect()` is valid
after `Layout`, in the same coordinate space as `Bounds()`.

The overlay's height follows the width it is given: when the available width
(the constraint's `MaxW`, capped by `Hints.Max.W` when tighter) is narrower than
the content, `Measure` reports that width and the content's height at that
width, so a narrow column gets no blank band. With no limit, or a wider one, it
reports the natural size. The content always sits at the top: when a host
grants more height than the content needs (a stretched pane), the spare height
is below the content, never above it.

## API

- `SetContent(core.Widget)` / `Content()` — the hosted child (nil clears).
- `SetStrokes([]Stroke)` — owner-supplied strokes (copied); `Strokes()` returns
  a copy.
- `Stroke{Mark int, Tool, Points []Point, Resolved bool}` — `Tool` is
  `ToolPen` (polyline), `ToolArrow` (tail then tip) or `ToolBox` (two opposite
  corners).
- `SetTool(t)` / `Tool()` — `ToolSelect` (default: select marks, draw nothing),
  `ToolPen`, `ToolArrow`, `ToolBox`, `ToolErase`.
- `SelectMark(n)` / `SelectedMark()` — 0 means none; an unknown mark clears.
- `ContentRect()` — see above.
- `MarkRect(n) (render.Rect, bool)` — the badge rectangle of mark `n` exactly as
  painted and hit-tested (clamped inside the content), in `ContentRect()`
  coordinates; false for mark 0 or an unknown mark. A host placing a note next
  to a mark uses this instead of computing from `Strokes()` and `ContentRect()`.

## Events

Published, not callbacks; each `Subscribe…` returns an unsubscribe handle.

- `SubscribeStrokeCommitted(func(Stroke))` — a drag finished; the stroke
  carries its new `Mark` (max existing + 1), tool and normalised points. The
  overlay has already added it; the owner persists it.
- `SubscribeMarkSelected(func(int))` — the selection changed (0 = cleared),
  from the pointer or `SelectMark`.
- `SubscribeStrokeErased(func(Stroke))` — the Erase tool removed a stroke.

## Interaction (Overlay)

- **Pen** records a polyline, simplified (Ramer–Douglas–Peucker) and bounded to
  64 points. **Arrow** is two points. **Box** runs from drag start to end.
  Points are clamped to the content rectangle.
- A drag shorter than two grid units is a **click**. A click on a stroke or its
  badge selects its mark; with **Erase** it removes the stroke.
- A press on empty content is not handled by the overlay: the content child
  receives it, so a consumer's own selection still works when the tool is not
  drawing. Presses reach the overlay by bubbling, so a content child that
  handles a press itself keeps it.
- Badges sit at each stroke's first point, clamped inside the content rectangle.

## What it does not do

No undo, persistence, text comments or stroke editing (move, resize,
recolour); no per-stroke colour; no zoom or pan of the content; no multi-select;
no keyboard drawing. It does not know what a mark refers to.
