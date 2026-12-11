# Introduction to glimmer

glimmer is a UI framework written entirely in Go. You describe your interface as
a tree of widgets in Go code, and glimmer lays it out, draws it, and routes input
to it. There is no separate markup, stylesheet, or template language — the program
*is* the UI.

It is built on top of [Ebiten](https://ebitengine.org/), a 2D rendering and input
library, which glimmer uses as its drawing and event surface. Everything above that
surface — layout, theming, widgets, text, hit-testing, focus — is glimmer's own.

## Two targets, one codebase

glimmer is designed to run in two places from the same source:

- **On the web**, compiled to WebAssembly, as a **full replacement for HTML, CSS,
  and JavaScript.** You don't drop down to the DOM or write CSS — the entire UI,
  including layout and styling, is expressed in Go and rendered by glimmer. The page
  is a canvas that glimmer owns.
- **Standalone**, as a native desktop application on Windows, macOS, and Linux.

The same widget tree drives both. You are not writing a "web app" or a "desktop app";
you are writing a glimmer app, and choosing where it runs at build time. This dual
target shapes the framework's constraints — for example, glimmer avoids runtime
reflection so it stays viable under TinyGo and small wasm builds.

## What you can build with it

glimmer ships a curated library of widgets covering the surface area of a modern
application UI:

- **Structure** — containers, splitters, tab views, drawers, accordions, scroll
  areas, and a dockable panel system.
- **Inputs** — buttons, checkboxes, switches, sliders, chips, text fields, number
  fields, combo boxes, color pickers, and more.
- **Data** — tables, trees, and lists with selection, editing, and column control.
- **Display** — labels, links, avatars, badges, images, progress indicators,
  tooltips, snackbars, and popovers.
- **Rich editing** — a text/code editor with pluggable "flavors" (Go, Markdown,
  plaintext, regex, rich text), embeds, completion, and diagnostics.
- **Specialized** — date/time pickers and calendars, a node-graph view, UML
  diagrams, dialogs, and menus.

Each is themeable, variant-driven, and composes into the same tree.

## Where it fits

glimmer is the foundation layer. It deliberately holds **no knowledge of the
applications built on top of it** — it knows about widgets, layout, and theming, not
about any particular product's concepts.

Its primary consumer is **garnish**, a WYSIWYG designer that lets you assemble
glimmer UIs visually. Other applications consume glimmer directly. Because the
framework stays free of consumer-specific abstractions, the same widgets serve the
designer and hand-written apps equally.

```
your app  ┐
garnish   ┤──▶  glimmer  ──▶  Ebiten  ──▶  screen / canvas
others    ┘
```

## What to read next

- **[Philosophy](philosophy.md)** — the design intent behind glimmer: a small stable
  core, the web-and-standalone goal, fewer widgets expressed through variants,
  overridable themes, and first-class custom widgets.
- **[Architecture](architecture.md)** — how the pieces fit: the widget tree, the
  layout and paint passes, input dispatch, and the package graph.
- **[Widget reference](widgets/index.md)** — the catalog, grouped by category, with
  each widget's variants and props.

## Status

glimmer is pre-1.0. The public API is still settling, and breaking changes can
happen between versions. The *intent* is a small, stable core that honors a Go
1.0-style compatibility promise once it reaches 1.0 — see [Philosophy](philosophy.md)
for what that commitment means and does not yet mean.
