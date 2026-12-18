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
Undo) grey out when unavailable. `PrefixCommands` lets the host fold app-level
actions into the same strip instead of stacking a second toolbar.

The **gutter** is the line-number strip on the left, shown only when the active
flavor returns `HasGutter() == true` (code flavors). Its width sizes to the
highest line number plus room for a diagnostic marker dot.

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[Editor](editor/index.md)** — Flavor-driven text editor. Defaults to a plain-text flavor.
- **[GoEditor](go-editor/index.md)** — Editor preconfigured with the Go flavor — analyzers, indent, and formatting.
