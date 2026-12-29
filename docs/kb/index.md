# glimmer knowledge base

glimmer is a UI framework written entirely in Go: you describe your interface as a
tree of widgets, and glimmer lays it out, draws it, and routes input — on the web (as
a full replacement for HTML/CSS/JS) and as a standalone desktop app, from the same
code.

This knowledge base is organized in three tiers. If you're new, read them in order.

## Orientation — what and why

- **[Introduction](introduction.md)** — what glimmer is, what you can build, where it
  fits relative to Ebiten and its consumers.
- **[Philosophy](philosophy.md)** — the design bets: a small stable core with a Go
  1.0-style compatibility goal, web-and-standalone from one codebase, fewer widgets
  expressed as variants, overridable themes, and first-class custom widgets.
- **[Architecture](architecture.md)** — the widget tree, the layout and paint passes,
  input dispatch, and how the packages fit together.
- **Ecosystem primer** — garnish's own knowledge base gives its overview of
  the ecosystem and where each question is answered (present only when garnish
  is checked out beside glimmer).

## Subsystems — how it works

- **[Core widget model](core-widget-model.md)** — `core.Widget`, `BaseWidget`,
  sizing and size hints, the measure/arrange passes.
- **[Access](access.md)** — `AccessWrite` / `AccessRead` / `AccessHidden`, the
  most-restrictive cascade, and hidden beside `SetVisible`.
- **[Events & dispatch](events-and-dispatch.md)** — input events, hit-testing,
  layers, focus.
- **[Drag & drop](drag-and-drop.md)** — the drag controller, drop resolution, and
  how widgets opt in.
- **[Signals & pub/sub](signals-and-pubsub.md)** — `Publisher`/subscribe events and
  widget lifecycle signals.
- **[Actions](actions.md)** — named actions, scoped handlers, sealing,
  parameters and key bindings.
- **[Undo](undo.md)** — the `Op` contract, the single-author `History`, the
  per-author editor stacks, and how widget-local histories bubble to the page.
- **[Theme & tokens](theme-and-tokens.md)** — the design-token vocabulary and how to
  override it.
- **[Typography](typography.md)** — the UI and editor text roles, the one
  Code look, and the editor's block treatments and inline marks.
- **[Categorical palette](categorical-palette.md)** — the ten slots, their
  Strong / Soft / Ink tones, and the colour-vision checks.
- **[Icons](icons.md)** — where icons come from, the `ResolveIcon` seam, and
  what an unknown name draws.
- **[Text units](text-units.md)** — how font sizes flow from `Rem` to painted
  pixels: `Rem × BaseFontSize`, the intended 16 → 12px mapping, and the UI
  role table.
- **[Number format](number-format.md)** — `numfmt.Format`: the four kinds, the
  grouped `Full` and short `Compact` forms, and the US-separators/USD decision.
- **[Variants & styles](variants-and-styles.md)** — named variants and the
  fields-vs-style split.
- **[Field conditions](field-conditions.md)** — any field chosen by an ordered
  *when → value* list: widget-level (page context) and per-row (table rows,
  also on variants).
- **[Field validation](field-validation.md)** — `Required` is checked, the
  error message and trigger, `Validator` and `ValidateAll`.
- **[Widget grammar](widget-grammar.md)** — the compositional notation:
  primitives, layering, and what should paint vs compose.
- **[Shape & density](shape-and-density.md)** — semantic corner-radius roles and the
  size/density scale.
- **[Cross-widget consistency](consistency.md)** — the one-system contract: same
  state, same treatment, everywhere.
- **[Semi-flat elevation](elevation.md)** — the index-card depth model, discrete
  shadows, and the elevation ladder.
- **[Layout](layout.md)** — the layout algorithms and the bounds-containment
  guarantee.
- **[Breakpoints](breakpoints.md)** — the viewport tiers and the two responsive
  patterns (subtree swap vs. content-driven fit).
- **[Rendering](rendering.md)** — the anti-aliased drawing layer beneath the theme.
- **[Printing](printing.md)** — pagination, PDF output, and how to print markdown
  documents as one branded PDF: the book, its brand, callouts and their labels, the
  fallback font, what splits across sheets, and what PDFs lack.
- **[GPU textures](gpu-textures.md)** — managed vs unmanaged ebiten images,
  the unmanaged-render-target rule, and the texture budget.
- **[Files & catalog](glimmer-files-and-catalog.md)** — the widget catalog/registry
  and the on-disk widget format.
- **[GLFM](glfm.md)** — the document text format every surface reads and writes:
  the canonical writer, ordered list markers by depth, icons and their colour queries,
  fence embeds, and the shape of search results.
- **[From HTML to GLFM](html-to-glfm.md)** — `htmlmd`, which rewrites the HTML in a
  markdown document as GLFM.
- **[Diagrams](diagrams/index.md)** — the format-neutral diagram model, the
  source map that makes writing lossless, and the codec contract.
- **[Navigation](navigation.md)** — every widget's URL: the grammar, the
  router, the `Revealer` walk, and browser history.
- **[Hosting a window](mainwindow.md)** — the `mainwindow` package: creating a
  window, `NewGame`, the per-frame update and layout calls, closing and
  unmounting the root, and the web build.
- **[Prompts](prompts.md)** — the `prompts` package: `Confirm`, its result and
  ids.
- **[Catalog snapshot](catalogsnapshot.md)** — the `catalogsnapshot` package:
  what it is, who reads it, and how it is regenerated.
- **[Testing & conformance](testing-and-conformance.md)** — the test layers and the
  conformance gate; every gate is a named rule in the [rule index](conformance/rules.md),
  and the root conformance tests walk the tree for rules.
- **[Ebiten upgrade](ebiten-upgrade.md)** — glimmer on garnish's Ebiten 2.9.9
  fork, on 2.11.0-alpha and on the fork's December 2026 build: what differs, why,
  which side is right, and whether glimmer and garnish can move.
- **[TinyGo builds](tinygo.md)** — the TinyGo 0.45.0 wasm build of the
  showcase, its size and stack-size flag, which packages stay out of a
  browser build, and how to serve the page.
- **[Context files & requirements](context-files.md)** — how this knowledge base
  and the per-component requirements work.

## Building on glimmer

- **[Widget reference](widgets/index.md)** — the full catalog, grouped by category,
  with each widget's variants and props.
- **[Custom widgets](widgets/custom-widgets/index.md)** — writing your own first-class
  widget.
- **[Contributing](contributing.md)** — the internal bar for changes to glimmer
  itself.
- **[LLM chat](llm-chat.md)** — the `llmchat` package: answering an `inputs.Chat`
  from any OpenAI-compatible server.

## Optional tooling

A resident `mci serve` offers `context_get`, `ticket_search`, `design_validate`
and `go_test` over `POST /mcp`. Search comes from omni: `search_find`,
`search_read` and `search_symbols`. None of it is required: the repository
builds and tests without it.
