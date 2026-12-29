# Editor

The `editors` package provides glimmer's structured document editor: one widget,
`Editor`, that hosts everything from a plain-text scratch buffer to a Markdown
document with embedded tables to a Go source file with live diagnostics and
completion. What it edits is decided by a **flavor** — a pluggable bundle of
language and document behavior — so the editor itself stays language-agnostic.

This page is an orientation, not an exhaustive API dump. The editor is large; the
goal here is to know what's there and how the pieces fit so you can read the
source for the specifics.

[Widget reference](index.md) · [../index.md](../index.md)

## The Editor widget

An `Editor` holds a **document tree** of `Node`s and mutates it only through
atomic **Ops** routed via an `OpLog` — never by poking the tree directly. That
indirection is what buys undo/redo (per-author inverse stacks in
`EditorHistory`) and, for the shared variant, multi-user replay.

You construct one with a flavor:

```go
ed := editors.NewEditor("notes", editors.PlainTextFlavor{})
ed.SetEditable(true) // read it back with ed.Editable()

// or seed from text:
ed := editors.NewEditorFromSource("notes", "# Title\n\nbody", editors.MarkdownFlavor{})
```

Other entry points:

- `NewSharedEditor(id, flavor, doc, opLog, awareness, author)` — collaborative
  editing backed by a networked `OpLog` and an `AwarenessLog`.
- `SetFlavor(flavor)` — swap the flavor on a live editor (re-parses the document).

Read text back with the document's serialization (`Flavor.Serialize`), and
observe edits via `SubscribeChanged(func(string))` and
`SubscribeDirtyChanged(func(bool))`. `Author` tags every Op for per-author undo;
override it with a username before mounting if you want named history.

**Dirty and saving.** `IsDirty` compares `Source()` with a saved baseline, and
the pending suggestions too where `Source()` leaves them out, as markdown does.
A host with an asynchronous save captures `p := SavePoint()`, sends `p.Source`
and `p.Review`, and calls `MarkSavedAt(p)` from the reply, so anything typed
while the request was in flight stays dirty. A host with no review state may
capture `Source()` and call `MarkSavedAs(src)`; a pending suggestion then keeps
the editor dirty, because nothing stored it. `MarkSaved()` takes the document as
it stands, for a save with no gap. `SubscribeDirtyChanged` fires whenever one of
these, an edit or an undo moves `IsDirty`, once per gesture.

**Comments and suggested edits.** With `Suggesting` on, edits are recorded as
pending suggestions, and `Comments` holds threads on the text. `Source()` reads
as if every suggestion were declined; `SavePoint` and `LoadReview` save and
restore the rest. See [Saved review state](review.md).

**Comparing two versions.** `ShowComparison(was, now, ComparisonOptions{})`
shows two sources as one read-only document and returns how many places differ.
What only `now` has is underlined on green; what only `was` has is struck through
on red, ahead of it. Text is compared by word, a list by item, a table by row and
cell, code and metadata by line; a picture or another block without text stands
whole beside a bar with a plus or a minus. `ChangesOnly` leaves out what is far
from any change, for a list of many documents' changes. Give it an editor of its
own: what it shows is neither version, so its `Source()` is not for saving.

### Front-matter metadata

With `MarkdownFlavor.FrontMatter` on, the document root holds the file's
metadata block, and the editor edits it through the same OpLog, so it undoes,
redoes, merges between peers and shows up in `Source()` and dirty tracking:

- `Meta()` returns a copy; `SetMetaValue(key, v)` and `RemoveMetaKey(key)` change
  one key (`OpSetMeta`); `SetMetaText(text)`, `CreateMeta(entries)` and
  `RemoveMeta()` change the whole block (`OpSetMetaBlock`). All are no-ops on a
  read-only editor and report whether the document changed.
- `SubscribeMetaChanged(func())` fires once per change, including remote ops,
  undo and redo, `Reload` and `SetSource`, so a panel can rebind.
- Concurrent edits of one key resolve last-writer-wins; different keys both
  survive. See [Undo](../../undo.md#metadata-ops).
- A host-served `MetaSchema` drives `MetaValidator` and the export policy; see
  [Metadata schema](metadata.md).

### Read-only shows no editing affordances

An editor with `SetEditable(false)` is a display surface (the Discussion comment
body is one). It still holds a `Selection` — offset 0 on a fresh document — but
that position is internal and never painted. **Rule:** anything that marks the
caret's neighbourhood is an editing affordance and paints only under the caret's
own gate, editable *and* focused: the caret itself and bracket matching
(`paintBracketMatch`). A read-only body of `(a)` must show
plain text, not both parens outlined. Text selection and copy stay available,
because reading needs them. A new caret-anchored paint without this gate is a
bug; `editors/bracket_match_paint_test.go` is the pattern for its regression
test.

## Flavors

A `Flavor` is the seam where language behavior lives. It supplies parsing
(`Parse`), serialization (`Serialize`), validation (`Validate`), key bindings
(`Keymap`), toolbar actions (`Commands`), syntax highlighting (`Highlighter`),
and layout preferences — proportional vs. monospace (`Mode`), soft-wrap, whether
there's a line-number gutter. `BaseFlavor` supplies no-op defaults so a concrete
flavor only overrides what it needs.

Flavors that ship with glimmer:

- **`PlainTextFlavor`** — the trivial flavor. Splits on newlines, round-trips
  losslessly, no syntax, no validation, no toolbar.
- **`RichTextFlavor`** — proportional rich text: paragraphs with header/list
  attrs and styled text runs (bold, italic, underline, color, font size). It is
  the only flavor that reports `SupportsFonts() == true`, so the host shows a
  font picker. `Parse` treats input as plain text (rich text has no canonical
  source format — the document tree is the truth).
- **`MarkdownFlavor`** — CommonMark + GitHub-Flavored Markdown, parsed via
  goldmark and mapped into the node tree: headings, paragraphs, nested lists,
  fenced code, blockquotes, thematic breaks, tables, task lists, strikethrough,
  links, and images. Serialization is the inverse. A `Commands` toolbar offers
  the marks, the heading menu, the two list kinds, Checkbox, Quote, Code block,
  Horizontal rule, Image and Table; the three block toggles undo themselves on
  a second click. Typing `#`–`######`, `- `, `* `, `1. `, `> ` or `[ ] ` at
  the start of a paragraph, or ```` ``` ```` (with an optional language) or
  `---` followed by Enter, converts the block, and one undo or Backspace
  returns the literal characters. `OnLoadImage` is the host's
  hook for resolving image URLs — glimmer never reads the filesystem or network
  itself.
- **`GlimmerDocFlavor`** — Markdown plus a widget-embed sentinel `{{kind:id}}`.
  Each `kind` is a factory registered in `EmbedRegistry`; the sentinel parses to
  an `EmbedNode`. Inherits all of Markdown's block handling; unknown kinds
  round-trip as literal text.
- **`GoFlavor`** (`editors/golang`) — Go source. Highlights via
  `go/scanner`, surfaces parser errors via `go/parser`, and can run
  `golang.org/x/tools` analyzers as validators. `OnBuild`, when set, adds a
  Build toolbar command (the host owns what "build" means); left nil, the
  button is hidden. A leaf package: import it to register `FlavorKindGo`,
  the `GoEditor` widget, and the "Go File" variant — without the import the
  kind degrades to plain text.
- **`RegexFlavor`** — a generic, composable flavor that highlights via a table
  of `RegexRule`s. Used to stand up JSON / config / log viewers without writing
  a tokenizer. Construct with `NewRegexFlavor(name, rules, mode, wrap)`;
  `WithGutter()` turns on line numbers.
- **`DocxFlavor`** (`editors/docx`) — Word `.docx`: the markdown node
  model with a binary side channel (`OpenDocx` in, `SaveDocx` out). A leaf
  package: import it to register `FlavorKindDocx` and the "Word Document"
  variant — without the import the kind degrades to plain text.
- **LSP flavor** (`editors/lsp`) — a plaintext document whose
  definitions resolve through a Language Server Protocol client. A leaf
  package with no catalog entry: hosts wire it via `SetFlavor` with their own
  client; importing it keeps the language-server client out of the base
  `editors` package.

## Embeds

An **embed** is a non-text widget living inside the document. An `EmbedNode` is
an atomic leaf occupying exactly one rune slot (it reports U+FFFC for `Text()`),
so the editor's caret and offset math are undisturbed. Durable state lives in the
node's `Attrs`; the `EmbedRenderer` that draws and measures it is a process-local
reconstruction built from those attrs. Renderers that own an interactive child
widget implement `InteractiveEmbed` so the dispatcher routes mouse, focus, and
keys into them.

Built-in embeds:

- **Tables** (`tableEmbedRenderer`) — a block-level grid backed by an
  `inputs.Tree` in grid-edit mode. Rows and columns can be inserted and
  deleted anywhere, and the whole table can be deleted; each is one undo
  step. These structure actions open from a right-click on any cell (the
  header included) or Shift+F10 at the cell cursor, and are not shown in a
  read-only editor. Alignment moves with its column. Deleting the last row or
  column removes the table. Cell edits go through the OpLog, so they undo/redo
  with everything else.
- **Task checkboxes** (`CheckboxEmbedRenderer`) — an inline M3 checkbox whose
  `checked` state lives in an attr; clicking it toggles via an Op.
- **Images** — Markdown `![]()` resolves through the flavor's `OnLoadImage`.
- **Diagrams** (`diagramEmbed`) — a `mermaid` or `graph` fence, drawn by
  `diagram/view` as a read-only figure that fits the content width and shows at
  its full height. A node's click link goes to the editor's link path, so a
  same-page `#anchor` scrolls to its heading. A kind the view cannot draw yet
  shows its source under a muted note. The fence body is never rewritten. See
  [Diagrams](../../diagrams/index.md).

## Editor services

These are optional capabilities the editor wires up when the active flavor (or
the host) provides them:

- **Completion / autocomplete** — a flavor implementing `Completer` produces
  `CompletionItem`s at the caret; the editor shows a popup. Runs on a worker
  goroutine with a cancellable context so fast typing doesn't pile up requests.
- **Diagnostics** — `Validator`s run on a debounced worker goroutine against a
  clone of the document and return `Diagnostic`s (error / warning / info / hint),
  painted as squiggles and gutter markers. Underline geometry follows the
  selection painter — x from the block's `RuneOffsets`, y from the wrap line's
  position and scaled baseline, one segment per wrapped line — so marks sit
  under the glyphs in proportional faces and follow soft wraps. A diagnostic
  can carry quick-`Fix`es, surfaced via Ctrl+. Add validators with
  `AddValidator`. Read-only editors (`SetEditable(false)`) paint no marks and
  open no diagnostic hover popup — a lint mark is an edit affordance — while
  `Diagnostics` stays computed and readable by code.
  `SubscribeDiagnosticsChanged(func([]Diagnostic))` fires once for each result
  that replaces `Diagnostics` (the async worker, once per finished run, and
  `ValidateNow`); a run cancelled by a newer edit reports nothing, and the
  clearing that an edit does is silent. A diagnostic with `WholeFile` or a
  `MetaKey` has a zero `Range` and is never painted, marked in the gutter or
  found at the caret (`InBody` is false); the event still carries it, so a
  problems list can show it. `ActivateDiagnostic(d)` jumps: a body diagnostic
  moves the caret, a `MetaKey` diagnostic opens the bound `MetaPanel` and
  focuses that field, a whole-file one does nothing.
  A host's remote checker (links, images, anything the editor can't know)
  plugs in with `HostValidator`; see [Host validation](host-validation.md).
- **Paste** — text copied from a web page or a word processor keeps its
  structure in the markdown flavors; see [Paste and drop](editor/paste-and-drop.md).
- **Removing links** — `RemoveLinks(match func(href string) bool) int` strips
  the link from every link whose destination `match` accepts, keeping the text
  and its marks, and returns how many it removed (inline, reference and auto
  links, and links inside table cells). The whole call is one undo step. `match`
  sees each link in document order, so a closure can pick one occurrence.
- **Hover** — resting the cursor fires a hover request (LSP-backed flavors) and
  shows a documentation popup.
- **Go to definition** — `LocalDefiner` flavors jump within the document
  (GoFlavor's offline AST resolution); flavors exposing LSP `Definition` hand
  cross-file targets to `OnGoToDefinition` so the host opens the file.
- **Find / replace** — an in-editor find bar (Primary+F: Cmd+F on a Mac,
  Ctrl+F elsewhere) built from real `inputs.TextInput` widgets, so it inherits
  caret motion, selection, and clipboard for free. Command chords use the
  platform primary key — Cmd on macOS, Ctrl elsewhere: find, quick fix
  (Primary+. ), undo, redo (Primary+Y and Primary+Shift+Z), the inline
  marks (Primary+B/I/E and Primary+Shift+X in Markdown; Primary+B/I/U in
  rich text), and Primary+click on a link. Ctrl caret motion
  (Ctrl+Home/End, Ctrl+Left/Right, with and without Shift) is unchanged.

### macOS keys

On macOS only, the editor binds the platform caret keys: Cmd+Left/Right go to
the start/end of the visual line, Cmd+Up/Down to the top/bottom of the
document, Option+Left/Right move by word, Option+Backspace deletes a word
backward, and Cmd+Backspace deletes to the start of the visual line; adding
Shift extends the selection. The standard macOS Ctrl text keys are also bound:
Ctrl+A and Ctrl+E move to the paragraph's start and end, Ctrl+B and Ctrl+F move
back and forward one character, Ctrl+P and Ctrl+N move up and down one line,
Ctrl+D deletes forward, Ctrl+H deletes backward, and Ctrl+K deletes to the
paragraph's end (joining the next block when already at the end). As in macOS,
Cmd+Left/Right act on the visual line while Ctrl+A/Ctrl+E act on the paragraph;
these keys are unbound off macOS.

## Toolbar and gutter

`EditorToolbar` renders the active flavor's `Commands` as a row of flat icon (or
text) buttons composed from `inputs.Button`, so hover state layers, focus rings,
and ripple come from the input primitives rather than custom drawing. Toggle
commands (Bold, H1) reflect their active state each tick; action commands (Save,
Undo) grey out when unavailable. A click gives focus back to the document and then
runs the command, so one that opens a dialog or a field keeps the focus it moves
there. `PrefixCommands` lets the host fold app-level
actions into the same strip instead of stacking a second toolbar.

The **gutter** is the line-number strip on the left, shown only when the active
flavor returns `HasGutter() == true` (code flavors). Its width sizes to the
highest line number plus room for a diagnostic marker dot.

## Front-matter metadata (`Meta`)

`editors.Meta` models the `---` (YAML) or `+++` (TOML) block at the top of a
markdown file. `MarkdownFlavor{FrontMatter: true}` reads it into the document
root (`editors.MetaOf(root)`, or `DocNode.Meta()`) and writes it back byte for
byte; the switch is off by default (see glfm.md). `GlimmerDocFlavor` and
`DocxFlavor` inherit it. There is no panel or undo for it yet.

- `ParseFrontMatter(src)` returns the block and the body. A block starts on the
  first line (after an optional BOM) being exactly `---`, ends at the next line
  that is exactly `---`, and owns the blank lines after it. The rule matches
  omni's wiki, which is pinned to it by `editors/testdata/meta_boundary.json`.
- `Block()` returns the block byte for byte; `Set` and `Remove` rewrite only one
  key's lines, so comments, quoting, key order and unknown keys survive.
- Values are typed (text, number, bool, date, list, map). Strings are written
  double-quoted so `"1.10"` stays text.
- A block that is not a YAML mapping (bad YAML, duplicate keys, a list, TOML) is
  kept as raw text with an error message and refuses key edits.
- YAML is read with `go.yaml.in/yaml/v3` in node mode; no reflection into user types.

## Merging a newer version (`Merge3`, `ApplyIncoming`)

When a save is refused because the file changed since it was opened, the host
holds three texts: the version it loaded (base), the editor's unsaved text
(mine) and what the file holds now (theirs).

- `editors.Merge3(base, mine, theirs)` merges them line by line, as git's diff3
  does, and returns the merged text plus the `Clash`es. A region only one side
  changed takes that side; the same change on both sides is taken once; a
  region changed differently is a clash, and the merged text keeps mine while
  the clash carries theirs. Edits on neighbouring lines count as one region.
  Table rows both sides edited merge cell by cell. Front matter merges per
  top-level key (a key changed on both sides to different values is a clash
  with `Front` set); a block that is not valid YAML is compared as one unit.
  Text is kept byte for byte (CRLF, a last line without a newline).
- `Editor.ApplyIncoming(base, theirs, by)` applies that merge to the live
  editor as one undo step. What did not change keeps its nodes, caret and
  suggestions. A changed block that still has most of its text is edited in place,
  word by word, so what a co-editor types in it at the same time stays; any other is
  replaced. Empty paragraphs, which are not in the text, stay for whoever is about to
  write in them. The suggestions of a
  replaced block are put back on its new text, and any that no longer fit are in
  `IncomingResult.Unplaced` and the next `SavePoint`. Each body clash becomes a
  suggested deletion of mine and a suggested insertion of theirs, credited to
  `by`: accepting gives theirs, rejecting gives mine. The saved baseline does
  not move, so the editor stays dirty. Until the user decides, `Source()` holds
  mine alone and theirs is only a suggestion, so the host should not save while
  `UnresolvedClashes()` is above zero.
- A clash that cannot be marked (inside a code block, a table cell, a fence)
  makes `ApplyIncoming` return `ErrClashNotShown` and change nothing, so the
  host keeps the file stale. A front-matter clash is not text: the editor keeps
  its own value and `IncomingResult.MetaClashes` carries theirs.

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[Editor](editor/index.md)** — Flavor-driven text editor. Defaults to a plain-text flavor.
- **[GoEditor](go-editor/index.md)** — Editor preconfigured with the Go flavor — analyzers, indent, and formatting.
