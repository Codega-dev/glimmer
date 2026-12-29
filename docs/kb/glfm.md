# GLFM — the document text format

Every document surface in this project — wiki pages, context files, chat messages,
ticket bodies, and the text tools hand to models — is **GLFM**: CommonMark plus
GitHub-flavored extensions, as read and written by `editors`.

"Editor-compatible text" means exactly one thing:
**text that survives the editor's round trip**.
Parse it into a document tree, serialize it back, and you get the same text. Anything
that survives that is GLFM; anything that doesn't is a bug in the producer.

That property is what lets the same string be a chat bubble, a wiki page, and a
ticket description without anyone re-rendering it. A producer writes GLFM once;
every surface parses it the same way.

## The dialect

The front end is [goldmark](https://github.com/yuin/goldmark) with `extension.GFM`,
so the base is CommonMark plus GFM tables, strikethrough, task list items, and
autolinks. `MarkdownFlavor` in `editors` owns both directions: `Parse` builds
the tree, `Source()` serializes it back.

Beyond that base, GLFM adds two extension points — **fence embeds** and
**`{{kind:id}}` sentinels** — described below. Both are designed to degrade: a reader
that knows nothing about them still sees sensible text rather than damage.

## The canonical writer

The serializer is not a formatter you can configure. It emits **one canonical form**,
and that form is a fixed point: serializing it again changes nothing. Parsing text
that is *not* canonical produces the canonical equivalent.

Producers therefore should not hand-align markdown and expect it preserved. Write the
canonical form and it stays byte-identical; write something else and the first edit
in an editor rewrites it.

What normalization does:

- A setext heading (`Title` underlined with `=====`) becomes ATX: `# Title`.
- `_italic_` becomes `*italic*`.
- `*` and `+` bullets become `-`.
- A four-space nested list indent becomes the writer's two-space hang indent.
- A soft-wrapped paragraph joins onto one line. An emphasized span may cross the
  wrap; it is rejoined under a single pair of markers.
- Several blank lines between blocks become exactly one.
- Inline HTML is kept byte for byte as opaque source and shown as source in
  the editor, never rendered as HTML. A block that is nothing but `<iframe>`s
  shows as [cards](widgets/editors/editor/images.md) that open them.
- A link is written as one span with its marks, code and inline HTML inside
  the brackets: emphasis around a whole link moves inside it, and adjacent
  links to the same destination and title merge into one.
- A link whose text equals its absolute destination (or `mailto:` plus an
  email text) is written `<…>`. A bare email or URL autolink is written
  `<…>` with the spelling it had (`<https://a.test/?b=1&amp;c=2>`), `www.` autolinks keep their text (`[www.x.test](http://www.x.test)`),
  and relative links keep the bracket form (`[page](page)`).
- Single-quoted and parenthesised titles become double-quoted, and titles
  are otherwise kept as written. A title that is exactly `width=N`,
  `height=M`, or `width=N height=M` (N and M integers from 1 to 10000,
  written without a leading zero, one space between, width first) is an
  image size title: glimmer's image dialog reads and writes it, and any
  other image title is hover text.
- A hard line break is written as a backslash followed by a newline (`\` at the
  end of the line), whatever form the source used: two or more trailing spaces
  become the backslash form. A break with no content after it is dropped, and
  spaces or tabs leading the line after a break are dropped on save.
- A line after a hard break that goldmark would read as a new block (ATX
  heading, bullet or ordered item, blockquote, fence, thematic break, setext
  underline, or an HTML block of types 1-6) gets one backslash inserted to keep
  it text: before the `.` or `)` of a `1.` / `1)` ordered marker, otherwise
  before the line's first character. A line starting with raw inline HTML that
  would start an HTML block becomes a space instead, because raw bytes are
  never escaped.
- A backslash escape (`\-`) and a character reference (`&nbsp;`, `&#8217;`) are
  written back as they were spelled. The editor shows the character itself,
  except that a reference to something invisible (`&shy;`, `&#10;`) shows as its
  spelling. Text that only looks like one is escaped: a typed `\-` becomes
  `\\-`, and a typed `&nbsp;` becomes `\&nbsp;`.
- A picture or inline HTML inside a link or inside bold, italic or struck text
  stays inside it.
- A heading H1 or H2 whose body holds a hard break is written in setext form
  (the body, a newline, then `===` or `---`); H3-H6 cannot hold a break, so a
  break there becomes a space. In a flat list paragraph, continuation lines
  are indented by the marker's width.
- Inside a table cell a line break is `<br>`, never a markdown hard break; see
  [Table cells](#table-cells).

Some normalizations lose information rather than reshaping it, so producers must not
rely on them:

- **Link reference definitions are inlined.** `[text][ref]` plus a `[ref]: url`
  definition becomes `[text](url)`; the definition block disappears. Links and
  pictures in table cells too.
- **Pending suggestions are left out.** A document with suggested edits is
  written as if each were declined: suggested insertions absent, suggested
  deletions present as plain text. The marks have no markdown form; a host saves
  them beside the text (see [Saved review state](widgets/editors/review.md)). A
  document with none is written the same as ever.
- **A fenced block cannot contain a fence.** The writer always emits three backticks,
  so the four-backtick wrapper that would nest one is not preserved. To show fence
  syntax in a document, put the body in a fence and describe the opening line in
  prose, as this page does below.

The tests in `editors/flavor_markdown_serialize_test.go` are the ground truth
for all of this — `assertRoundTrip` pins the canonical form of each construct and
`assertStable` pins idempotency. When this page and those tests disagree, the tests
are right.

## Table cells

A cell's durable value is its source — the exact bytes between the pipes:

- An untouched cell is written back byte for byte, except that a reference
  link or picture gets its address.
- An edited cell keeps its markup: an edit replaces the cell's source with
  the edited text, marks and all.
- A `|` in a cell is written `\|`.
- A line inside a cell is `<br>`, read in any spelling and case and written
  `<br>`.

## Ordered list markers

An ordered list's marker is chosen by depth — how many ordered lists are
around it: `1.` at the first level, `A.` at the second and `i.` at the third,
and then the cycle starts again.

```markdown
1. Prepare the vessel
   1. Check the hull
      1. Look for leaks
2. Cast off
```

The first list shows 1 and 2, the one inside it A, and the one inside that i.
The same markers show on screen and on paper. The source keeps writing plain
numbers: the text above is already canonical, and a round trip changes
nothing.

- A list that starts at another number goes on from it: a list starting at 3
  that sits inside one is marked `C.`, and at the third depth `iii.`.
- Past `Z.` the letters go on as `AA.`, `AB.`. Roman numerals stop at 3999; a
  larger number shows as digits.
- A bullet list in between does not count: an ordered list inside a bullet
  list inside an ordered list is marked `A.`.
- The space left of the items grows when the widest marker needs more than the
  theme's list indent.

## Icons

An image whose address starts with `icon:` draws a glyph of the theme's icon
set, as high as the text: `![Notes](icon:notes)`. It is drawn in the text
colour. A `color` query, as in `icon:notes?color=info`, draws it in a colour of
the theme:

```markdown
![Notes](icon:notes?color=info)
```

The colours are `primary`, `info`, `success`, `warning` and `error`, and the
names of the [categorical palette](categorical-palette.md): Indigo, Teal,
Orange, Pink, Purple, Brown, Lime, Red, Cyan and Green. A name is read in any
case. For a colour that no theme has, such as that of a button in a program the
page is about, the value is six hex digits: `icon:notes?color=b3261e`, without
`#`, which would end the address. The colour is the theme's tone of that name, or
the value, moved toward the text colour only as far as it must be to stay
readable on the page, so it holds up on paper and in a dark theme too. Anything
else draws the text colour.

`inverse` draws the glyph out of a box of the colour, as a button looks that is
pressed: `icon:notes?inverse`, `icon:notes?color=b3261e&inverse`. The address,
query included, is written back as it was written.

The editor has a [picker](widgets/editors/editor/emoji-and-icons.md) that writes
these addresses.

## Fence embeds

A fenced code block whose info string names a **registered** builder renders as a live
widget instead of a code block. The host registers one with
`editors.RegisterFenceEmbed(info, builder)`; glimmer matches only the first word of
the info string and never interprets the body.

The durable state lives in the document tree as attributes (`kind="fence"`, `info`,
`body`), not in the widget. That is what makes the guarantee worth relying on:
**a document containing a fence embed round-trips byte-for-byte even in a process where no builder is registered.**
It renders as a placeholder there, and the text is intact.

Three rules govern fence embeds. First, the host builder runs lazily: parsing a
closed fence does not call it, and it is invoked the first time the embed is
measured, painted, or otherwise used. Second, `Editor.SetSource` reuses a
previous fence embed's renderer when both the `info` and `body` attributes are
unchanged, so a widget inside a streaming transcript keeps its state across
chunks; a changed body rebuilds it. Third, a fence that runs to the end of the
source with no closing fence line is not an embed at all — it stays a plain
code block even when a builder is registered, and only becomes an embed once
the closing fence arrives.

Mint a new fence kind when a block needs to *become a widget* — something
interactive, live, or bound to data. Do not mint one for text that only needs
formatting; a heading and a list are readable everywhere, and every new kind is a
thing each renderer must learn.

Hosts that only need a read-only widget view of a fence body can register one
with `editors.RegisterWidgetFence(info, build)`: `build` receives the body and
returns the widget, and the resulting fence never commits its body.

## Diagram fences

A fence whose info string is `mermaid`, or `graph` (the native name for the same
syntax), draws a diagram:

````text
```mermaid
flowchart TD
    A[Start] --> B{Ready?}
    B -->|yes| C[Go]
```
````

The body is Mermaid source, read by `diagram/mermaid` and drawn by `diagram/view`
(see [Diagrams](diagrams/index.md), [Flowcharts](diagrams/flowchart.md), [State diagrams](diagrams/state-view.md), [Entity relationship diagrams](diagrams/er-view.md), [Class diagrams](diagrams/class-view.md), [C4 diagrams](diagrams/c4-view.md), [Sequence diagrams](diagrams/sequence-view.md), [Pie, XY and sankey charts](diagrams/chart-view.md), [Gantt charts](diagrams/gantt-view.md), [Mindmaps](diagrams/mindmap-view.md), [Block diagrams](diagrams/block-view.md) and [Architecture diagrams](diagrams/architecture-view.md)). The
embed only reads the body; it never writes it. The fence guarantee above holds
for every body, readable or not, byte for byte.

- A **flowchart**, a **state diagram** (see [The state view](diagrams/state-view.md)),
  an **entity relationship diagram** (see [The entity relationship view](diagrams/er-view.md)),
  a **class diagram** (see [The class view](diagrams/class-view.md)),
  a **C4 diagram** (see [The C4 view](diagrams/c4-view.md)),
  a **sequence diagram** (see [The sequence view](diagrams/sequence-view.md)),
  a **pie chart**, an **XY chart** or a **sankey diagram** (see
  [The pie, XY and sankey chart views](diagrams/chart-view.md)), a **Gantt chart** (see
  [The Gantt view](diagrams/gantt-view.md)), a **mindmap** (see
  [The mindmap view](diagrams/mindmap-view.md)), a **block diagram** (see
  [The block view](diagrams/block-view.md)) or an **architecture diagram** (see
  [The architecture view](diagrams/architecture-view.md))
  is drawn: read-only, fitted to the page width, never scaled up, at its full
  height. A click on a node with a link (a sequence diagram's participant) follows the
  link the way a clicked text link is followed. A chart has no natural width: it takes at
  most 640 (a pie), 700 (an XY chart) or 640 to 960 (a sankey diagram, wider the more columns
  it has) and the height that goes with the width it has. A mindmap takes the width its tree needs and,
  when the room is less, shrinks to fit down to half and pans sideways for the rest, as do a block diagram and an architecture diagram. A sankey diagram answers the
  pointer's hover only: a node shows a card with its full name and flow; a click or a scroll
  goes to the page. A Gantt chart takes the whole width it is given; a click on a task with an
  address follows it, a scroll goes to the page.
- A diagram of **any other kind** (timeline, journey, ...) shows its
  source as a code block, under a muted note: "journey diagrams aren't drawn
  yet. The source is kept as written." Every kind the Mermaid codec reads is
  drawn, so these are the kinds it does not read. A kind graduates from this
  list when `diagram/view` registers a drawing for it.
- A drawn diagram with lines the reader could not take draws the rest, and a
  muted line under it counts the lines left out.

## The omni-table block

The one fence kind in use today embeds a live omni query. Open a fence with the info
string `omni-table` and give it a body like:

```text
query: table
table: requirements
columns: [title, origin, coverageState]
hierarchy: parentId
insertDefaults: {"component": "inputs/combobox"}
```

The body is line-oriented `key: value`; `#` starts a comment; unknown keys are
preserved rather than dropped, so a newer document degrades gracefully in an older
renderer. `example.com/omni/omnitable` is the single shared parser — a host wiki and
the MCP server both use it, which is what keeps the two surfaces from drifting.

`query: table` with a `table:` key is the current form. Earlier documents used
`query: requirements` with no `table:` key; renderers accept both.

## Sentinels and front matter

`{{kind:id}}` on its own is a **widget-embed sentinel**, handled by `GlimmerDocFlavor`
(Markdown plus sentinel expansion). An unrecognized kind stays literal text, so
nothing is lost when a document moves between surfaces.

### Front matter

A document may open with a **front matter** block: YAML between two lines that
are exactly `---` (TOML between `+++` lines is held as raw text). It is metadata
for the document, not content. This section is normative.

- **A per-surface switch, off by default.** `MarkdownFlavor.FrontMatter` turns
  reading on. Wiki pages and documents set it; chat message bodies, ticket bodies
  and every other markdown surface leave it off, and there a leading `---` block
  is ordinary markdown (a thematic break, then text, or a setext heading), exactly
  as before. `GlimmerDocFlavor` and `DocxFlavor` inherit the switch from the
  markdown flavor they embed.
- **Where the block ends.** The first line (after an optional BOM) is exactly
  `---`, and the block ends at the next line that is exactly `---`, with or
  without a final newline. The blank lines after it are the **gap**. Without a
  closing line there is no front matter and the text stays markdown.
- **It is not part of the body.** Parse takes the block out before the body is
  parsed, so `---\ntitle: x\n---` never becomes a thematic break plus a heading.
  The block lives on the document root (`editors.MetaOf`), and a copy of the
  document keeps it.
- **Round trip.** Serialize writes the block, then the gap, then the body, and the
  block comes back byte for byte (comments, quoting, key order, unknown keys).
  The body is written in canonical form, like any markdown. A document with no
  front matter writes none.
- **Leading thematic break.** With the switch on and no front matter, a thematic
  break that opens the document is written `***`, so the file is never read back
  as front matter. With the switch off it stays `---`.

## Format rules

`MarkdownFlavor.Validate` carries three rules about the format itself. They run
only where the per-surface `FrontMatter` switch is on (pages and documents), so
chat and ticket bodies, plain-text and code flavors never report them. Each
finding has a `Source` of `FormatRuleSource` and quick fixes that edit through
the OpLog, so one undo reverts a fix.

| Rule | Severity | Message | Fix |
| --- | --- | --- | --- |
| Hidden HTML | warning | `<tag> looks like an HTML tag, so the page does not show it` | Show as text: the tag becomes inline code |
| Paragraph-ending backslash | warning | `the paragraph ends with a backslash, which the page prints` (a paragraph holding only one: `a line holding only a backslash prints a stray \ on the page`) | Remove backslash (a spacer paragraph is removed whole) |
| Unknown icon address | error | `<address> is not an icon any icon set knows` | Use `<address>`, up to three suggestions |

Hidden HTML is a raw-HTML leaf holding a tag whose name is not a real HTML
element, or one that draws nothing (`link`, `meta`, `script`). Real elements
such as `<br>` and `<kbd>`, comments, escaped `\<`, code spans and code blocks
are never reported. The fix is offered when the source is one line. A backslash
before a line break inside a paragraph is a line break and is left alone, as is
an escaped `\\`.

The unknown-icon rule is off until the host sets `MarkdownFlavor.IconLookup`,
because glimmer holds no icon-set registry of its own. The lookup answers, for an
image address, whether it is an icon address, whether a set knows it, and up to
three replacement addresses.

## Mentions

A mention is an ordinary link with the `user:` scheme and the user's id:

```
[@Name](user:<uuid>)
```

Hosts write this form when a `Discussion` submission carries
`Mentions []Mention{ID, Name}` (the composer text holds plain `@Name`).
`GlimmerDocFlavor` renders such a link as a chip in read-only bodies; any
other flavor shows it as a normal link whose target the host resolves.

## Search results and code citations

Search answers are GLFM like everything else. This section is normative: the search
plugin is the **single producer** of these shapes, and consumers — a host chat,
maintainer tools — display what it returns verbatim rather than re-rendering from the
structured JSON. Two formatters drift; one does not.

**A sources section** is an ordered list appended after the answer, under a level-2
heading, separated by a blank line:

```
The elevation ladder has five levels, each one index card above the last.

## Sources

1. [elevation.md § The elevation ladder](https://…/elevation.md#the-elevation-ladder)
2. [theme-and-tokens.md § The token vocabulary](https://…/theme-and-tokens.md#the-token-vocabulary)
```

The list is **ordered**, and its order is rank order. It carries
**no relevance scores**: a score's meaning changes with the search mode — RRF in
hybrid, cosine in semantic, a constant in filename — so a number rendered as if it
were a percentage would be actively misleading. Rank is the only ranking signal a
reader gets.

**A code citation** is a path and line range in inline code:

```
`editors/editor.go#L702-L718`
```

Lines are 1-based and inclusive, matching every editor and `go/token`. A whole-file
citation omits the fragment and cites the bare path. A single line repeats itself
(`#L42-L42`). **Line 0 does not exist** — a chunk whose lines are unknown (prose the
parser could not attribute) omits the fragment rather than citing zero.

**A retrieved declaration** is a fenced code block — info string `go` for Go source —
immediately followed by its citation on the next line:

```go
// Source returns the document serialized back to text.
func (e *Editor) Source() string {
	return e.Flavor.Serialize(e.Doc)
}
```

`editors/editor.go#L702-L718`

## Who consumes this page

- `editors` — `MarkdownFlavor` (the parser) and `serializeGLFM` (the canonical
  writer); the round-trip tests are this page's ground truth.
- `example.com/omni/omnitable` — the shared omni-table fence parser.
- The omni **search plugin** — the only producer of sources sections and code
  citations.
- The omni **wiki plugin** — page serving; it turns the front-matter switch on.
- **mci** tools — pass search output through to models unchanged.
- **A host app** — renders chat messages and wiki pages through the editor, and
  registers the omni-table builder.

## See also

- [Context files & requirements](context-files.md) — what a context file is and how
  requirements attach to components.
- [Files & catalog](glimmer-files-and-catalog.md) — the on-disk widget format, a
  different format with a confusingly similar name.
