# Printing

Printing is the headless render path with a pagination stage in the middle.
A widget tree that draws on screen can draw on paper through the same
`Measure` / `Layout` / `Draw` contract — the print engine (`print`)
just decides *which* blocks land on *which* page before the draw happens.

This page covers the pipeline, the pagination rules, the override
contract (how a page prints differently without forking its widgets), and
[how to print markdown documents as one branded PDF](#printing-a-document).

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
  ([below](#the-fallback-font)) embed as a cut of their own.

Vector limits, all documented at the call: custom host faces embed under a
content-hashed name; faces the backend cannot read (non-go-text) are skipped,
never approximated; vertical text offsets are ignored (shaping is LTR-only
throughout glimmer). Text copies and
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

## Printing a document

`editors.PrintBlocks` turns a parsed markdown document into blocks;
`print/book` puts a cover, contents and a running header and footer around
them; `Book.Render` returns a vector PDF document, and `print.WriteVectorPDF`
writes it. The parts:

- `editors.PrintBlocks(doc, flavor, editors.PrintOptions{...})` — the
  blocks. `Name` prefixes the places the document declares (the document is
  `Name`, a heading is `Name#slug`). `OutlineLevel` above zero adds a bookmark
  for every top-level heading, nested by heading level. `NewPage` starts the document on a fresh sheet.
  `Link` resolves a link to a web address or to a place; nil keeps web and mail
  addresses and `#` links inside `Name`. `Callouts` holds translated labels
  (see [Callouts](#callouts)).
- `editors.PrintOutline(doc, name)` — the top-level headings, with the places
  `PrintBlocks` gives them under the same name. Each is one `book.Entry` of
  the contents.
- `book.Book` — the cover, the contents and the pages (below).
- `print.RenderSections` — the layer under `Book`, for a document that wants
  other sections: each `print.Section` has its own header and footer, and a
  `Build` that is given the sheet number of any named place. `Book` is one
  way to use it.

### The theme and the sheet

Print with `themes.Paper`, built at `themes.PrintScale`, on sheets laid out at
`themes.PrintDPI`. Nothing sets these for you: set the UI scale first, build
the theme, and scale the sheet yourself. `Paper` builds at the current
`render.UIScale`, so the order matters.

The sheet is white whatever the screen's ground is. Raised fills become light
tints of Primary, colours that text is set in are darkened until they read on
those tints, and everything else is the theme's. A dark screen theme prints
with a light sheet.

### Example

This prints markdown as an A4 book for an invented ferry company. It was built
and run as written.

```go
import (
	"image"
	"image/color"
	"io"

	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/print/book"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// printManual prints the markdown in src as a branded PDF on A4 sheets.
func printManual(w io.Writer, src string, logo, mark image.Image) error {
	// Paper is built at the UI scale it prints at, so set the scale first.
	render.SetUIScale(themes.PrintScale)
	theme.SetTheme(themes.Paper(themes.LightTokens()))

	// A sheet is laid out at PrintDPI: the A4 geometry, times PrintScale.
	a4, k := print.A4(), themes.PrintScale
	spec := print.PageSpec{
		PageW: a4.PageW * k, PageH: a4.PageH * k, DPI: themes.PrintDPI,
		Margin: render.Box{Left: 64 * k, Right: 64 * k, Top: 40 * k, Bottom: 36 * k},
	}

	flavor := editors.MarkdownFlavor{}
	doc := flavor.Parse(src)
	b := book.Book{
		Title:       "Safe operation of passenger ferries",
		Description: "How every crew prepares a vessel.",
		Edition:     "Version 4",
		Note:        "Printed copy",
		Facts:       []book.Fact{{Label: "Version", Value: "4"}, {Label: "Approved", Value: "2031-05-14"}},
		Numbered:    true,
		Brand: book.Brand{
			Name:         "Harbour Ferry",
			LegalName:    "Harbour Ferry Company Ltd",
			Website:      "www.harbourferry.example",
			Confidential: "Confidential. For crew only.",
			Logo:         logo,
			Mark:         mark,
			Cover:        color.RGBA{R: 0x12, G: 0x43, B: 0x5b, A: 0xff},
			Accent:       color.RGBA{R: 0xf2, G: 0xa6, B: 0x5a, A: 0xff},
		},
		Pages: editors.PrintBlocks(doc, flavor, editors.PrintOptions{Name: "manual", OutlineLevel: 1}),
	}
	for _, h := range editors.PrintOutline(doc, "manual") {
		b.Contents = append(b.Contents, book.Entry{Level: h.Level, Title: h.Title, Place: h.Place})
	}

	pdf, err := b.Render(spec)
	if err != nil {
		return err
	}
	return print.WriteVectorPDF(w, pdf)
}
```

Run on a document with two top-level headings, a warning callout, a nested
numbered list and a table, it writes two sheets: the cover, with the contents
on it, and the page. The `Info` field (a `canvas.PDFInfo`) sets the document
properties; see [Document metadata](#document-metadata).

`Render` returns `print.RenderSections`'s error when the margins, header and
footer leave a section no room. A book with nothing but a title is a cover.

### What a book holds

| Field | What it does |
| --- | --- |
| `Title`, `Description` | The title and the line under it on the cover. `Title` is also in the running header. |
| `Facts` | `Fact{Label, Value}` lines on the cover: a version, a date, an owner. |
| `Year` | The year of the legal line (see below). |
| `Edition`, `Note` | `Edition` is the short text at the right of the running header, such as "Version 4". `Note` is at the left of the footer. |
| `Contents` | The contents list, one `Entry{Level, Title, Place}` each. None when empty. |
| `Numbered` | Numbers the sections (see below). |
| `Front`, `Pages` | Blocks. `Front` goes between the cover and the contents, `Pages` after them. Each starts on a fresh sheet. |
| `Words` | The few words the book adds, so they can be in the document's language: `Contents` (the title of the list, "Contents"), `Page` (a format with a `%d` for the page and one for the count, "Page %d of %d") and `Legal` (a format with a `%s` for the year and one for `Brand.LegalName`, "© %s %s"). A language that names the owner first writes `%[2]s, %[1]s`. An empty word is English. |
| `Info` | The PDF's document properties. |

`Book` holds no state between renders. The caller owns the active theme and the
UI scale while it renders.

**Year.** The legal line at the foot of the cover has a year. When `Year` is
empty the book takes it from the first of `Facts` whose whole value is a date
such as `2031-05-14`, and with no such fact the line has no year. That first
dated fact may not be the document's own (a review date, say, in front of the
date it was approved), so set `Year` when it is not.

**Contents on the cover or on sheets.** The contents stand on the cover when
they have at most eight top-level entries and all of them fit there. Otherwise
they get sheets of their own, in two columns when that takes fewer sheets.
Which of the two is settled before any page number is known, so a number never
changes it. The shallowest level in `Entry` counts as the top level, so a
document whose headings start at the second level has top-level sections too.
An entry whose `Place` no block declares prints without a page number and
without a link.

**Numbered.** With `Numbered` set, the top-level entries of `Contents` are
numbered 1, 2, 3 in the list, in a large number above the block that declares
the entry's `Place` (in `Front` and in `Pages`), and at the start of its
bookmark. Every top-level entry takes a number, so an entry with no matching
block leaves a gap in the numbers. Only blocks that declare their places are
numbered; `PrintBlocks` makes those.

### The brand

`book.Brand` is whose document it is. Every field is optional, and what is
empty leaves no trace: no placeholder, no empty line. **A book with an empty
`Brand` prints no name, no legal line, no website, no confidentiality line and
no pictures.** The cover is the theme's Primary, with the title, the facts and the contents on it.

| Field | What it does |
| --- | --- |
| `Name` | Stands at the head of the cover when there is no `Logo`. A `Logo` replaces it, since a logo says the name already. |
| `LegalName` | Who the legal line at the foot of the cover names, in full: "Harbour Ferry Company Ltd". With none, there is no legal line, and no year. |
| `Website` | Printed at the foot of the cover as it is written. |
| `Confidential` | The line that says who may read the document. It is printed whole, on as many lines as it takes, in the footer of every sheet and at the foot of the cover. |
| `Logo` | The picture at the head of the cover. |
| `Mark` | The small picture beside the title in the running header. |
| `Cover` | The ground of the cover. The zero colour takes the theme's Primary. Any colour works: text on it is made light or dark to read. |
| `Accent` | Colours what the book adds to the text: section numbers, and the labels and page numbers on the cover. It is lightened or darkened where it would not read. The zero colour takes the ink on the cover, and the theme's Primary inside. |

What makes a good logo:

- A transparent ground, drawn in colours made for `Cover`: the light form for a
  dark cover. A logo that would not show on the cover (more than a tenth of its
  solid pixels too close to the cover's colour) is set on a plate in the
  colour of the sheet, if it shows better there.
- It is drawn at most 48 logical pixels high and 240 wide, keeps its
  proportions, and is never drawn larger than its own pixels. At
  `themes.PrintScale` give it at least 150 pixels of height, or it prints
  smaller than that.

What makes a good mark:

- It stands on the white sheet, so give the dark form, with a transparent
  ground and at least 50 pixels of height.
- It is drawn as high as the text of the header, in a box up to five times as
  wide as it is high. It is on every sheet but the cover.

### Callouts

A blockquote that starts with one of five kinds prints as a box in a colour of
its meaning, with a bold label at the top. Any other blockquote keeps its bar.
The kinds are note (the theme's info colour), tip (success), important (the
raised surface), warning and caution (error).

A callout starts in either of two forms, in any case:

```markdown
> [!NOTE]
> The ramp is wet in the morning.

> **Warning:** Never cast off with a door open.
```

- **The `[!NOTE]` form**: `[!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]` or
  `[!CAUTION]`, alone on the line or before the text.
- **A bold word**: the kind in bold, with a colon or without. An aside in
  parentheses stays in the label: `**WARNING (Power supply):**` prints
  "Warning (Power supply)".
- **An icon before it**: `> ![Warning](icon:warning) **CAUTION**` keeps the
  icon in front of the label.
- **A warning icon and a bold phrase**: after an icon whose name contains
  `warning`, bold text of up to 60 characters is a warning's label in any
  language, as written: `> ![Warning](icon:warning) **ATTENZIONE**: text`
  prints "ATTENZIONE" with the icon. A longer bold phrase is a sentence, not
  a label, and the quote stays a quote.

The label replaces the word and what follows it stays. A box that is cut over
sheets is a closed box on each, and only the first has the label. A heading is never the start of a callout.

The label is English by default. `PrintOptions.Callouts` is a
`editors.CalloutLabels{Note, Tip, Important, Warning, Caution}`: set all five
to translate a document. An empty field prints the English word. An author
may then write the English word or the caller's label: with
`Callouts: editors.CalloutLabels{Caution: "Achtung"}`, `> **Achtung:** text`
is a caution callout. Without the translated label, or a warning icon in
front, a bold word that is not English is just bold text in a quote.

### The fallback font

Text is set in the theme's faces. A character the face lacks is drawn by a
fallback font, a cut of Inter in four files (medium, semi-bold, bold, and a
medium italic). `canvas.SplitFallback` decides which characters it draws; the
CPU, PDF and GPU backends all use it, so lines measure the same
everywhere. [Rendering](rendering.md#text-and-fonts) says how a line is
split. In a PDF the fallback's characters embed as a cut of their own, and the
text still copies and searches as it was written.

- **It draws** Greek, and common technical signs: arrows (`→ ↔ ⇒ ↑ ↓`), maths
  (`≤ ≥ ≈ ≠ ± × ° µ ∞ ∑ ∏ ∫ ∂ √`), superscripts and subscripts (`⁰ ⁴ ⁺ ₀ ₁ ₂`),
  and a few marks (`✓ ● ■ ▶ ⚠ ℞`).
- **It does not draw**, and the text faces do not either, so these print as
  the missing-glyph box: `✕ ✔ ✘ ⋮ ⏱ ❗ ∇ ∈ ∉ ∩ ∪ ⊂ ∧ ∨ ∀ ∃ ≡ ≪ ≫ ⌀ ☐ ☑ ☒`. Both
  lists are examples; ask `MissingUIGlyphs` about any other character.
- **`canvas.MissingUIGlyphs(text)`** returns the runes, first seen first and
  each once, that neither the bundled sans face nor the fallback can draw:
  exactly the ones that would print as the box. Check the text of a document
  with it before printing, and replace what it names (`✔` with `✓`).
  Spaces, zero-width characters and variation selectors are never reported.
  It asks the sans face. Headings are set in the serif face, a subset of Latin
  and punctuation, so a heading may show a box for a character it does not
  report.

### What splits and what stays whole

`PrintBlocks` makes blocks that cut across sheets where cutting is safe, and
shrinks what cannot be cut. Nothing is clipped and nothing runs off a sheet.

| Block | On a sheet that is too short |
| --- | --- |
| Paragraph | Splits between lines, never leaving fewer than two lines at the foot or the head. A line that holds a picture may stand alone. |
| Heading | Stays with what follows it. A bold line, or a short line before a list, table or code that does not end a sentence, stays with it too. A heading of more than eight lines is text and splits. |
| List | Splits between items and inside an item, and goes on with its numbers. The rest of a split item has no marker. |
| Code | Splits between lines. A line too long for the sheet wraps. |
| Blockquote, callout | Splits like its contents. A callout is a closed box on every sheet it is cut over. |
| Table | Splits between rows, and the header repeats on every sheet. A row moves whole unless it is long (ten lines of cell text or more) and at least four lines of it fit, then it is cut inside. A header taller than half a sheet is shown once, as the first row. |
| Image, diagram | Never cut. One taller than a sheet is drawn smaller to fit. |

A block with no place to cut where a sheet ends draws the first thing that
does not fit smaller, so the result fits the sheet.

**How tables fit their columns.** A cell is a paragraph, so bold, links, code,
icons and images show. The table is as wide as the sheet and its columns share
that width by what they hold:

- A column that holds only pictures is as wide as its widest picture or the
  longest word of its heading, and no wider. If these take more than half the
  table, every column shares as text.
- The other columns share the rest in proportion to the square root of the
  width of their text. None is narrower than its longest word.
- A column is not narrowed below twelve ems of text, unless its own text is
  narrower, as long as that does not make the table more than 2% taller. A
  column of short names beside long texts wraps rather than take their room.
- A table with so many columns that each has less than four ems of text sets
  its cells smaller, down to half their size.

### What is not there

- **Tags for screen readers.** The PDF has text, links and bookmarks, but it is
  not tagged: it has no structure tree, so a screen reader reads the text in
  drawing order and does not know what is a heading, a list or a table.
- **Hyphenation.** A line breaks between words. No hyphen is inserted.
- **Several documents at once in one process.** The theme and the UI scale
  are global (`theme.SetTheme`, `render.SetUIScale`), and `Book.Render` reads
  them while it lays out and draws. Render one document at a time, set both
  before each, and restore your own afterwards if a screen shares the process.

## See also

- [Rendering](rendering.md) — the draw layer print reuses.
- [Variants & styles](variants-and-styles.md) — the mechanism `Print`
  variants ride on (note: that page still describes the retired
  `StyleLayer` model; the live form is `catalog.Variant` field overrides).
- [Layout](layout.md) — `Measure`-purity, the invariant pagination relies on.
