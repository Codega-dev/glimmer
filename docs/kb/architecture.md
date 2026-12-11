# Architecture

This is the 10,000-foot view of how glimmer fits together. It's a map, not a
manual — each subsystem below has its own page that goes deeper. Read this first
to know where to look.

## The retained widget tree

A glimmer UI is a tree of widgets that **persists** between frames. You build the
tree once, hand it to glimmer, and glimmer keeps it around — measuring, laying
out, drawing, and routing input to the same widget objects every frame. This is a
*retained-mode* model: widgets are long-lived values that hold their own state,
not throwaway descriptions rebuilt each tick.

Every node in the tree implements one interface, `core.Widget`. A widget knows its
parent, its children, its bounds, and how to measure, lay out, and draw itself.
Containers hold children; leaves don't. The root of the tree is what you pass to
the main window.

See [The core widget model](core-widget-model.md) for what a widget actually is.

## Two phases: measure/layout, then draw

Each frame, glimmer runs the tree through two passes.

- **Measure and layout.** Glimmer asks widgets how big they want to be
  (`Measure`, given size constraints) and then assigns each one a concrete
  rectangle (`Layout`). A container delegates the arithmetic to a *layout*
  algorithm — vertical, horizontal, grid, and so on — that positions its children
  within the area it was given.
- **Draw.** With every widget's bounds settled, glimmer walks the tree and asks
  each widget to paint itself onto the screen, children clipped to their parent's
  bounds.

Keeping sizing separate from painting is what lets the same tree adapt to a
resized window or a different screen without you recomputing anything by hand.

See [Layout](layout.md) for the algorithms and the rule that keeps them honest.

## Input dispatch sits on top

Drawing pushes pixels out; **dispatch** pulls input in. Once a frame, the
dispatcher reads the mouse, keyboard, and wheel state, finds the widget under the
cursor by *hit-testing* the tree, and fires the matching event callback. Mouse and
key events then **bubble** up the parent chain until a handler marks them handled.
The dispatcher also owns keyboard focus, mouse capture, and hover tracking.

See [Events and dispatch](events-and-dispatch.md).

## Theme above render

Widgets never name a raw color or a bare pixel dimension. They paint through a
**theme** layer — a vocabulary of named design tokens (colors, spacing, radii,
typography, motion) — which sits above a low-level **render** layer that does the
actual anti-aliased drawing onto Ebiten images. Change a token and every widget
that reads it updates; the render layer below never sees a token, only resolved
values.

See [Theme and tokens](theme-and-tokens.md) and [Variants and styles](variants-and-styles.md).

## The host

A host embeds `mainwindow.Game` (an `ebiten.Game`: `Update` → `UpdateRoot`,
`Layout` → `LayoutIfChanged`, `Draw` → `DrawRootIfChanged`, plus `Run`) or calls
those four methods itself. Either way an idle window skips layout and drawing
until something invalidates the frame; only a host that needs raw frames every
tick, like the GPU parity harness, keeps its own loop.

## Signals between widgets

Widgets talk to each other through typed **publishers** rather than stored
callback fields, and they react to being shown, hidden, and removed through
**lifecycle signals**. This keeps wiring one-directional and easy to follow.

See [Signals and pub/sub](signals-and-pubsub.md).

## The package graph

The dependency arrows point one way — lower layers never import higher ones, and
nothing in the framework imports a downstream consumer.

```
        render          (anti-aliased drawing onto Ebiten images)
          ▲
        theme           (design tokens; resolves to render values)
          ▲
        core            (Widget, BaseWidget, Layout, SizeHints, events)
          ▲
   ┌──────┼───────────────┐
 layout   │            widget packages
   │      │     (inputs, editors, menus, dock, …)
   │      ▼
   └──▶ dispatch         (hit-test, focus, capture, event routing)
          │
       catalog           (widget registry the designer reads)
```

`core` is the hub: every widget package depends on it, and it depends only on
`render` and `theme`. `layout` and `dispatch` build on `core`. The `catalog`
package is a registry of available widgets that the garnish designer consults — it
sits to the side, not in the paint or input path. The `action` package is the
scoped action registry (declare once, bind handlers at widget scopes,
resolve up the parent chain, bind chords to ids) — mechanism only, never a
verb; see [Actions](actions.md).

Widget packages are deliberately few. `containers` and `display` were folded into
`inputs`. Do not split peer widget packages, and do not contort code to dodge an
import cycle between them: merge them instead.

Optional editor flavors are leaf packages hanging off `editors`: `editors/golang`
(Go source, pulls `golang.org/x/tools`), `editors/docx` (Word `.docx`, pulls
`archive/zip`), and `editors/lsp` (LSP-backed definitions). Two more leaves
hang off `files` and `icons`: `files/watch` (fsnotify directory watching,
pulls `github.com/fsnotify/fsnotify`) and `icons/svg` (SVG rasterization,
pulls `encoding/xml` via a trimmed internal copy of oksvg (no legacy text encodings)). Importing a leaf
registers its flavor kind and catalog entries (or its watcher/rasterizer);
without the import the base
`editors` package degrades those kinds to plain text, `files` degrades to its
no-op watcher, and `icons` resolves built-ins from pre-rasterized fallbacks —
so minimal consumers
never link the heavy backends through `themes`.

## Where the rules live

glimmer holds itself to a set of invariants — properties that must stay true for
the framework to work. Each package states its own in its `doc.go`, and exported
stateful types carry an `**invariant:**` line in their doc comment. A
**conformance test** enforces this convention in CI: a new stateful type in a
covered package can't merge without its invariant block.

You don't need to memorize these as a *user* of glimmer — but they explain why
some pages say "glimmer guarantees X." A representative example: after a layout
arranges its children, every child's bounds lie within the area the layout was
given. Hit-testing depends on that guarantee. See [Layout](layout.md) for why.

## What to read next

- [The core widget model](core-widget-model.md) — `core.Widget`, `BaseWidget`,
  and sizing.
- [Layout](layout.md) — the layout algorithms and the containment invariant.
- [Events and dispatch](events-and-dispatch.md) — hit-testing, bubbling, focus.
- [Signals and pub/sub](signals-and-pubsub.md) — publishers and lifecycle.
- [Introduction](introduction.md) and [Philosophy](philosophy.md) — the why.
