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

**Use when:** a reviewer should point at something on top of content you
already render, and the annotation is yours to persist. For a plain indicator
the host positions itself, see [Badge](../../display/badge/index.md); for a
selectable region with no drawing, a Container is enough.

## Variants

- **`Overlay`** (default, `DrawOverlayOverlay`) — takes pointer input: draw,
  select and erase strokes.
- **`ReadOnly`** (`DrawOverlayReadOnly`) — paints the same strokes and takes no
  input; clicks fall through to the content.

`SetVariant(v)` switches at runtime and drops any gesture in flight; the
ReadOnly variant installs no pointer handlers at all.

## Fields

| Group | Name | Default | What it does |
|---|---|---|---|
| Features | `Variant` | `DrawOverlayOverlay` | Overlay (takes input) or ReadOnly (paints, takes none). |
| Style | `StrokeColor` | unset (Primary) | Stroke and badge colour. Resolved strokes always paint muted. |
| Style | `FrameColor` | unset (OutlineVariant) | Frame outline colour. |

There are no data Fields: the strokes are set in code with `SetStrokes` (the
catalog offers no editor for a stroke list).

## Signals and methods

Published, not callbacks; each `Subscribe…` returns an unsubscribe handle.

- `SubscribeStrokeCommitted(func(Stroke))` — a drag finished; the stroke
  carries its new mark (max existing + 1), tool and normalised points. The
  overlay has already added it; the owner persists it.
- `SubscribeMarkSelected(func(int))` — the selection changed (0 = cleared),
  from the pointer or `SelectMark`.
- `SubscribeStrokeErased(func(Stroke))` — the Erase tool removed a stroke.

Catalog methods: `SetTool(inputs.OverlayTool)` (Select, Pen, Arrow, Box or
Erase) and `SelectMark(int)` (0 clears).

## API

- `SetContent(core.Widget)` / `Content()` — the hosted child (nil clears).
- `SetStrokes([]Stroke)` / `Strokes()` — owner-supplied strokes (copied in, a
  copy out).
- `Stroke{Mark int, Tool, Points []Point, Resolved bool}` — `Tool` is
  `ToolPen` (polyline), `ToolArrow` (tail then tip) or `ToolBox` (two opposite
  corners).
- `SetTool(t)` / `Tool()` — `ToolSelect` (default: select marks, draw nothing),
  `ToolPen`, `ToolArrow`, `ToolBox`, `ToolErase`.
- `SelectMark(n)` / `SelectedMark()` — 0 means none; an unknown mark clears.
- `ContentRect()` — the normalised rectangle above; valid after `Layout`.
- `MarkRect(n) (render.Rect, bool)` — the badge rectangle of mark `n` exactly
  as painted and hit-tested (clamped inside the content), in `ContentRect()`
  coordinates; false for mark 0 or an unknown mark. A host placing a note next
  to a mark uses this instead of computing from `Strokes()` and `ContentRect()`.

## Keyboard

No keyboard drawing: strokes come from the pointer only. A ReadOnly overlay
never sees a key either, because it installs no handlers.

## The normalised coordinate contract

`Stroke.Points` are `Point{X, Y}` in 0…1 against **`ContentRect()`** — the
largest rectangle of the content child's natural aspect ratio, centred
horizontally and flush with the top of the overlay's bounds. (0,0) is the
content's top-left, (1,1) its bottom-right. Strokes therefore survive a
resize, and a consumer maps a normalised point to a child's bounds with
`ContentRect().X + p.X*ContentRect().W` (likewise Y).

A resolved stroke paints muted (`OnSurfaceVariant` at the disabled-content
opacity); the selected stroke paints last, thicker, with a halo wash. A selected
box keeps that wash only (its outline is suppressed while selected); pen and
arrow strokes keep their wash plus a crisp core. The shape role is Soft, and
stroke widths, badge size and tolerances are multiples of the `Space` grid unit.

## Interaction (Overlay)

- **Pen** records a polyline, simplified and bounded to 64 points.
  **Arrow** is two points. **Box** runs from drag start to end. Points are
  clamped to the content rectangle.
- A drag shorter than two grid units is a **click**: on a stroke or its badge
  it selects the mark; with **Erase** it removes the stroke.
- A press on empty content is not handled by the overlay, so the content child
  keeps its own selection behaviour while no tool is drawing.

## What it does not do

No undo, persistence, text comments or stroke editing (move, resize,
recolour); no per-stroke colour; no zoom or pan of the content; no
multi-select. It does not know what a mark refers to.

## Example

```go
ov := inputs.NewDrawOverlay("review")
ov.SetContent(inputs.NewImage("shot", nil)) // or any widget: a Container, a Label, a live form
ov.SetTool(inputs.ToolArrow)
ov.SubscribeStrokeCommitted(func(s inputs.Stroke) {
	save(s.Mark, s.Tool, s.Points)
})
root.AddChild(ov)
```

## Screenshots

Per-variant shots: [Overlay](overlay.md) and [ReadOnly](read-only.md).
