# Slide decks

The `slides` package draws and presents **SlideScript** decks: slides written in
markdown, in one text file (`.ss`). Any app with documents can show one; the
package knows nothing of where the text comes from.

[Widget reference](../index.md)

| Package | What it does |
|---|---|
| `slidescript` | The format, without drawing: `Parse`, `Check` (mistakes and where they are), `Locate` (the place of each part in the text) and edits that rewrite only their own part |
| `editors/slidetext` | The Editor flavor for a deck's source: coloured, numbered lines and `Check`'s findings as diagnostics (`editors.FlavorKindSlides`, the **Slides Source** variant) |
| `slides` | The widgets below, and `Layout` / `Drawn.Paint` to draw a slide on any surface, a PDF page included |

## Widgets

- **[Deck](deck/index.md)**: the slides one under the other, to read. `Present(i)`
  opens it full screen.
- **`Slide`**: one slide of a `Show`, as large as fits at 16:9.
- **`Filmstrip`**: small numbered pictures of the slides, one selected; arrow
  keys, Home and End move the selection.
- **`Presenter`**: one slide at a time for an audience, with the filmstrip,
  speaker notes, reveal steps and reading aloud (give it a `Speaker`).
- **[DeckEditor](deck-editor/index.md)** (package `slides/slideedit`): edits the
  deck on its slides.

They share a `Show`: the parsed text and the slides laid out so far. Typing in
one slide lays out only that slide.

```go
deck := slides.NewDeck("deck")
deck.SetFlavor(editors.MarkdownFlavor{OnLoadImage: load})
deck.SetSource(text)
deck.SubscribeLinkFollowed(open)
present.SubscribeClicked(func() { deck.Present(0) })
```

Call `deck.Refresh()` when a picture that `OnLoadImage` was still loading has come.

## How a slide is drawn

A slide is laid out on a canvas of 1280 × 720 units and scaled, so it looks the
same in a filmstrip, on a page, on a projector and in print: every line breaks at
the same word. Text that is too tall for the slide shrinks, to
half its size at most, and is cut off after that. The text is markdown through
`editors.MarkdownFlavor` and `editors.NewDrawing`: what the document editor can
show, a slide can.

The look comes from the theme: its accent, faces and icons, and in `Theme.Slides`
(`theme.SlideStyles`) the type scale, the space around and between text, the cap on
pictures and the strength of a spotlight. What a theme leaves at zero is the default.

```go
th := themes.Light()
th.Slides.Padding = 64
th.Slides.TextStyles[theme.EditorTextStyleH1] = theme.TextStyle{FontFamily: "Lora", Rem: 2.5}
theme.SetTheme(th)
```

Slides are dark ink on white, in a dark window too (`slides.GroundPaper`): the author
chose the pictures and background colours to go with dark text, and has to see what
the audience, or a reader of the printed deck, will see. `SetGround(slides.GroundWindow)`
on the `Show`, `Deck` or `DeckEditor` draws them in the window's own surface and ink,
for decks that are only read in the application and whose backgrounds suit both.

## The format

It follows a markdown slide format that was already in use, so that decks written in it
open as they are: the blocks between `---`, the settings, the `||` columns, the `:::`
boxes, and the 1280 × 720 slide with its type scale. It differs where that format leaned
on a browser: there is no HTML, so an icon is a picture and a tag is shown as text; places
are percent or canvas units and no other CSS length; and `Check` reports what is not
understood. The common formats would not do, because they place things on a slide with
HTML and CSS, which glimmer's markdown does not have.

```text
---
title: Harbour tour
description: One line for menus and search
lang: en
crop: top=5%
---

---
title: Welcome
align: left | center | right
valign: top | middle | bottom
background: images/pier.png
crop: bottom=8%
speaker: |
  What is said over this slide.
---

# Harbour tour

Text before the columns, over the full width.

|| ### Pier

The first column.

||

The second column, without a heading.

:::node x=60% y=20% width=25% align=center rotate=5deg step=1
A callout with **markdown**.
:::

:::region x=10% y=10% w=30% h=30% grow=1.2 rotate=0deg
:::

:::spotlight x=40% y=40% w=20% h=20% shape=circle
:::
```

- A line of exactly `---` ends a block. The first block is the deck's settings,
  in YAML. Before each slide's text its own settings may follow, in YAML too;
  every key is optional. A slide with no text is not shown.
- `title` names the slide in lists. It is not drawn: a heading in the text is.
- `background` is a picture's address or a colour (`"#e8f0f7"`: quote it, `#`
  starts a YAML comment). `crop` trims the picture by sides (`top=5% left=2%`);
  a slide's crop replaces the deck's side by side, and `crop: none` drops it.
- `||` alone, or `|| Heading`, starts a column. `#` signs set the heading's level.
- A `:::node` floats over the slide, from the first reveal step on (`step`; 0 is
  always shown). A `:::region` enlarges a part of the background, a `:::spotlight`
  dims the rest of the slide. Places are in percent of the slide; those of regions
  and spotlights are in percent of the uncropped background.
- There is no HTML. Icons are pictures: `![check](icon:check_circle)`.
