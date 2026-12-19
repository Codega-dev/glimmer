# Printing

Printing is the headless render path with a pagination stage in the middle.
A widget tree that draws on screen can draw on paper through the same
`Measure` / `Layout` / `Draw` contract — the print engine (`print`)
just decides *which* blocks land on *which* page before the draw happens.

This page covers the pipeline, the pagination rules, and the override
contract: how a page prints differently without forking its widgets.

## The pipeline

Screen and paper share everything up to the surface:

1. **ForPrint** — the tree to paginate. A page implementing
   `print.Builder.BuildPrint` substitutes its paper composition; every
   other page prints its screen tree.
2. **ApplyPrintVariants** — the restyle pass. Wherever a widget's catalog
   base registers a variant named `"Print"`, it is applied. Widgets
   without one print as-is.
3. **ExpandForPrint** — the scroll pass. Every `core.PrintExpander`
   (`inputs.Container`, `inputs.Tree`) switches to its full-content form —
   unclipped, unscrolled to the top, viewport sizing lifted — and is
   restored afterwards, so a scrolled region prints all of its rows
   instead of just its viewport.
4. **Paginate** — the flow pass. The root's top-level children are measured
   once at the content width (unbounded height — `Measure` is pure, so the
   screen is untouched) and flowed across content rects in document order.
   Blocks that implement `print.Splitter` (wrapping `Label` prose splitting
   at word boundaries, flat `Tree` row lists splitting at row boundaries
   with the header repeated) may divide across sheets; everything else is
   atomic.
5. **Chrome + Draw** — `RenderDocument` reserves header/footer heights
   first (measured with a placeholder context), paginates the remainder,
   then rebuilds the chrome per sheet with the true page numbers and draws
   content followed by chrome to a page-sized `canvas.CPUSurface`.
    `print.WritePDF` embeds one sheet JPEG per page into a stdlib-only PDF.
    No ebiten, no cgo, no window.

Plugins and other headless producers should call
`print.RenderDocument` (or `RenderPages` for bare content) instead — the
same pipeline in one call, returning one image per sheet plus overflow
notes.

## Programmatic reports

A report built in code follows the same pipeline with a constructed
tree instead of a designer document: pull data, build widgets with the
ordinary constructors (`inputs.NewContainer` + a vertical layout for
sections, `inputs.NewLabel` with `Wrap` for prose, `inputs.TableFromSlice`
over the fetched rows for tables), then render headless:

```go
theme.SetTheme(themes.Light())
res := print.RenderPages(buildReport(rows), print.A4(), nil)
for _, img := range res.Images {
    png.Encode(w, img) // or embed one-per-page into a PDF
}
```

No designer, no `.glimmer.go`, no window — and because the tree is
ordinary widgets, `Print` variants, break hints, and `BuildPrint` apply
to it exactly as they do to designed pages. A data-driven widget fed by
an in-memory `SliceSource` paginates like any other block; only the data
fetch is the plugin's own business.

## Pagination rules

Blocks are atomic by default. The paginator honours, in order per block:

- **BreakBefore** opens a fresh page (unless the page is already empty).
- **KeepWithNext** opens a fresh page when the next block cannot start on this
  one below it, so a heading never ends a sheet. A run of such blocks moves as
  one, and stays when it is all the page holds.
- **SpaceBefore** is the gap above a block, dropped at the top of a sheet.
- An **oversize** block — taller than the full content height — splits where it
  stands if it can, else shrinks if it implements `print.Fitter`, else takes its
  own page with `Placed.Overflow` set. It is never clipped to fit;
  overflow is reported so the caller can shrink, scale, or warn. A block under
  nothing but its headings is asked to shrink to the rest of their sheet, when
  that is half a sheet or more.
- A block that fits the remaining space is placed; otherwise it moves to
  a fresh page — or splits, when it implements `print.Splitter` and its
  hint clears `KeepTogether`. The head stays, the tail re-queues and may
  split again.
- **BreakAfter** opens a fresh page after the block, except on the final
  block: a trailing break never emits an empty page.

A `Splitter` that returns its input as the tail makes no progress; the
paginator declines the split (pointer check plus a round cap) rather than
looping. Splitting is opt-in per widget because only the widget knows
where a cut is semantically safe. Shipped adopters: wrapping `Label`
prose (word boundaries, verified by re-measure) and row lists — flat
tables split at any row, hierarchical trees only between top-level
subtrees (a parent never loses its children to another sheet), both with
the header repeated. Rows carrying un-cloneable cell widgets and
single-row trees stay atomic.

`KeepTogether` defaults to true. Clearing it on a widget without a
`Splitter` changes nothing today — it declares the block *eligible* for a
splitter adopted later, so the annotation outlives the implementation.

## The override contract

Three levels, in precedence order. Authors should reach for the lowest
one that covers their case:

1. **BuildPrint — different composition.** The page needs different
   *content* on paper (navigation hidden, letterhead added, sections
   reordered). Implement `BuildPrint() core.Widget`. It must not mutate
   the screen tree — the screen stays interactive while the print tree
   measures and draws.
2. **Print variant — different presentation.** The content is right but
   the look isn't (action columns hidden, denser type, high-contrast
   ink). Register `catalog.Variant{Base, Name: "Print", FieldOverrides,
   InspectorFields}` like any other variant. Style is field overrides,
   not a parallel widget set — the same mechanism as every other variant.
3. **Hints — different breaks.** `BreakBefore` / `BreakAfter` place page
   boundaries; a widget declares its own via `print.Provider`, per-instance
   flags live on `BaseWidget` (`PrintBreakBefore` / `PrintBreakAfter`,
   set in the inspector's Print section and persisted like any Tier-1
   bool), or the caller supplies a `print.HintFunc` with `DefaultHint` as
   fallback.

What the pipeline never does is screenshot interactivity: hover, focus,
pressed states, and overlay portals have no meaning on paper. Scrolled
regions are expanded to their full content automatically (see above); a
`Print` variant that reintroduces a state-dependent look is working
against the pass.

## Backends: raster and vector

Two emitters share the pipeline above:

- **Raster** (`RenderDocument` + `WritePDF`): each sheet rasterises to a
  `CPUSurface` and embeds as one sheet JPEG per page. Pixel-perfect with
  the screen; larger files, unselectable text.
- **Vector** (`RenderVectorDocument` + `WriteVectorPDF`): widgets draw
  onto a recording `canvas.PDFSurface`, and the document embeds real text
  (Identity-H fonts with ToUnicode maps, each weight a real static cut of the
  typeface holding only the glyphs shown), vector paths, and images stored
  once each: without loss unless a JPEG is much smaller, and a JPEG file as it
  is (`canvas.EncodedImage`). Text extracts and selects;
  shapes stay sharp at any zoom. Shaping runs through the same go-text
  engine the raster backends draw with, so glyphs sit where pixels would
  (kerning preserved via TJ adjustments). Characters of the fallback font
  ([rendering.md](rendering.md#text-and-fonts)) embed as a cut of their own.

Vector limits, all documented at the call: custom host faces embed under a
content-hashed name; faces the backend cannot read (non-go-text) are skipped,
never approximated; vertical text offsets are ignored (shaping is LTR-only
throughout glimmer); files are not tagged for screen readers. Text copies and
searches as it was written, whatever glyphs draw it. A picture that does not
decode, or holds more than 128 million pixels, is left out. The same draws give
the same bytes.

Each sheet is finished (`PDFDocument.FinishPages`) before the next is drawn, so
memory follows one sheet's pictures, not the document's.

### Links, places and the outline

`canvas.Annotator` is an optional extension of `Surface` that only the PDF
surface implements: `LinkURL`, `LinkDest`, `Dest` and `Bookmark`. A widget asks
for it with a type assertion while it draws, and draws the same everywhere
else. Annotations move and scale with the layer they are recorded on. A web
address is written in ASCII, percent-encoded where it has to be; which schemes
to allow is the caller's choice.

### Documents: pages, sections and books

`editors.PrintBlocks` turns a parsed document into blocks that split across
sheets: no line of a paragraph stands alone, a list goes on with its numbers, a
table repeats its header, and a row too long for a sheet is cut. What has no
place to cut is drawn smaller, so nothing runs off a sheet. Every block is drawn
by the node `Paint` the read-only page view uses; only tables differ, because
the screen's table is an editing grid that shows a cell's plain text (see
`editors/print_table.go`). `print.RenderSections` draws runs of blocks, each
with its own header and footer; a `Section.Build` is given the sheet number of
any named place, which is how a contents list gets its page numbers.
`print/book` composes the cover, contents and running header and footer around
them.

Print with `themes.Paper`, built at `themes.PrintScale` on sheets of
`themes.PrintDPI`: the sheet is white whatever the screen's ground is, raised
fills become light tints of Primary, colours that text is set in are darkened
until they read on those tints, and everything else is the theme's.

### Document metadata

Both writers record the same document properties. Set `print.Options.Info`
(a `canvas.PDFInfo`: Title, Author, Subject, Keywords) and the vector path
passes it to `PDFDocument.SetInfo`; the raster path carries it on
`Rendered.Info`, which `RenderDocument` copies from the options. Each writer
then adds an `/Info` dictionary (trailer `/Info`) and an uncompressed XMP
stream (catalog `/Metadata`) holding `dc:title`, `dc:creator` (authors as an
ordered list), `dc:description` and `pdf:Keywords`. Non-ASCII text is
UTF-16BE with a byte-order mark; `(`, `)` and `\` are escaped. The zero
`PDFInfo` adds nothing, so output without metadata is byte for byte what it
was. `editors.PDFInfoFor(meta, schema)` builds the value from a page's front
matter through the export policy: title, authors, description and tags only,
never a field flagged internal, and text keeps its source spelling.

Authoring (variants, hints, `BuildPrint`) is identical under both — the
override contract sits above the backend split.

Geometry is authored at 96dpi (`print.A4`, `print.Letter`); the PDF writer
scales by 72/96 into points.

## See also

- [Rendering](rendering.md) — the draw layer print reuses.
- [Variants & styles](variants-and-styles.md) — the mechanism `Print`
  variants ride on (note: that page still describes the retired
  `StyleLayer` model; the live form is `catalog.Variant` field overrides).
- [Layout](layout.md) — `Measure`-purity, the invariant pagination relies on.
