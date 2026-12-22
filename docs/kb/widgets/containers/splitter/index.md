# Splitter

Part of `inputs` (catalog category `containers`) — category overview: [../index.md](../index.md).

Draggable divider between two siblings: two panes and a handle that resizes them.
`NewSplitter(id, orientation)`. It takes exactly two children (the panes) and
lays the handle between them.

**Use when:** the user should adjust how much space each half gets. For a fixed
proportional layout use a Stack or Grid layout; for collapsible regions use an
[Accordion](../accordion/index.md).

## Variants

- **`Vertical`** (default) — panes sit left and right of a vertical handle; pins
  `Orientation` to `SplitterVertical`.
- **`Horizontal`** — panes stack above and below a horizontal handle; pins
  `Orientation` to `SplitterHorizontal`.

## Fields

| Group | Name | Default | What it does |
|---|---|---|---|
| Features | `Orientation` | `SplitterVertical` | Vertical (side-by-side panes) or Horizontal (stacked panes). |
| Features | `Ratio` | 0 | Share of the extent given to the first pane; 0 means auto, deriving the split from the children's sizes. |
| Features | `MinPaneMult` | 12 | Smallest a pane may be squeezed, as a multiple of the spacing base unit (12 is the 48dp touch minimum). |
| Style | `HandleMult` | 1.5 | Handle thickness as a spacing multiple (6px at the default grid). |
| Style | `HandleColor` | unset | Handle colour; unset follows the theme. |

## Signals

None in the catalog. Dragging the handle updates the split; read it back from
`Ratio`.

## Keyboard

None: the handle is resized by dragging only.

## Where tall content scrolls

Panes are pinned to their size (Min = Max), so a pane Container whose content is
taller scrolls by the fixed-size rule (see [Layout](../../../layout.md#fixed-size-and-overflow)).

## Example

```go
sp := inputs.NewSplitter("split", inputs.SplitterHorizontal)
sp.AddChild(inputs.NewLabel("top", "Editor"))
sp.AddChild(inputs.NewLabel("bottom", "Preview")) // exactly two panes
root.AddChild(sp)
```

## Screenshots

Per-variant shots: [Vertical](vertical.md) and [Horizontal](horizontal.md).
