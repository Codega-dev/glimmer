# Scatter3D

Points in three dimensions that a reader can turn, pan and zoom, read out one by one, and
select by the box.

[Widget reference](../index.md)

![Three groups of points in a ruled box](axes.assets/base.png)

It is a widget of its own rather than a [Chart](../chart/index.md) variant: it has no layers,
scales, crosshair or zoom range in common with one, but a camera, a depth order and a
selection. It takes the same `data.Frame` sources, the same palette and the same `ColorScale`.

## Binding

```go
s := charts.NewScatter3D("samples")
s.ColorBy, s.LabelBy = "region", "name"
s.SetFrames(frame)                          // or SetSource, SetRowSource
s.SubscribeSelectionChanged(func(rows []int) { list.Show(rows) })
```

| Field | Column behind it |
|---|---|
| `X`, `Y`, `Z` | The coordinates; `Z` is up. An empty one takes the next numeric column no other channel names. |
| `ColorBy` | Text: groups, with a legend. Numbers: a one-hue ramp, with its range as the key. Empty with several frames: each frame is a group. |
| `SizeBy` | Numbers that scale a point's area. |
| `LabelBy`, `DetailBy` | The point's name in the read-out, and a text folded to four lines under it. |

A point's index is its row, counted through the frames in order. A row with a missing coordinate
keeps its index and is not drawn. New data clears the selection.

`Axes` fills a ruled box, each axis at its own scale: for three measures read against one
another. `Cloud` hides the walls and sets `EqualScale`, so one unit is as long on every axis: for
a projection or for places, where the distance between points is what counts.

## Gestures

| | Mouse | Touch | Keyboard |
|---|---|---|---|
| Rotate | drag | one finger | arrows |
| Pan | Shift-drag, middle button | two fingers | Shift + arrows |
| Zoom | wheel, about the pointer | pinch | `+`, `-` |
| Read out | hover | tap | |
| Select | click; Shift or Cmd/Ctrl toggles; on nothing clears | tap | Escape clears |
| Select a box | Alt-drag; with Shift adds, with Cmd/Ctrl removes | with `Drag` at `ScatterSelect` | |
| Centre on a point | double-click it | double-tap | |
| Reset the view | double-click beside the points | double-tap | Home |

`Drag` says what a plain drag does, so a toolbar can offer panning and box selection where there
is no Alt key. In a page that scrolls, a finger must rest for a moment before it drags, as
everywhere (see [Events & dispatch](../../../events-and-dispatch.md)).

The vertical axis stays vertical on screen, so the reader never loses which way is up. There is
no inertia: the view stops where the drag does.

## From code

- `Select`, `Selected`, `ClearSelection`, and `RowsWithin(x, y, z, radius)` for the points round
  a place.
- `SetMarkers(SphereMarker{…})` draws translucent spheres at places in the data, with a caption.
- `FocusOn(x, y, z, reach)` flies there; `ResetView` flies back. Both take the theme's long
  motion.
- `GroupColor(name)` is a group's colour, for a list beside the chart; `SetGroupHidden` is its
  legend toggle.

## Performance

The points go to the GPU as one batch (`canvas.DrawDots`, see [Rendering](../../../rendering.md)),
sorted far to near by one counting pass, and are kept as a picture: hovering, the read-out and
the selection box paint over it, and nothing is drawn while nothing moves.

## Data states

While the first query from a bound source is outstanding, the plot frame
shows skeleton bars in the `Skeleton` tone and motion. A failed query
shows the error line ("Could not load data.") in the plot frame instead
of an empty scatter. A reload keeps the held points painted until the
new answer arrives.
