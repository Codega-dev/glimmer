# Files and the widget catalog

Two of glimmer's seams matter most to tools built *on top of* it: the **widget
catalog**, which lets a program enumerate and instantiate every glimmer widget
by name, and the **`files.FS`** abstraction, which lets a file-browsing widget
read and write a directory tree without knowing where the bytes live. They are
unrelated mechanisms that share a goal — keeping glimmer free of any particular
consumer's concepts while still giving consumers a typed handle on what glimmer
offers.

## The widget catalog

glimmer ships a curated set of widgets. The `catalog` package is the registry
that makes that set *describable*: a tool like garnish can ask "what widgets
exist, what category is each in, what fields can I edit, how do I build one?"
and get answers without importing every widget package or reflecting on
concrete types.

### Self-registration

Each widget registers its entry from an `init()` function, by convention in
a per-widget file named `<name>_catalog.go` (e.g.
`inputs/numberinput_catalog.go`) so the descriptor lives next to
the widget it describes. Shared enum option lists live once in
`catalog_enum_options.go`. Registration is a plain call
to `catalog.Register` with a `catalog.Widget` descriptor:

```go
func init() {
    catalog.Register(catalog.Widget{
        Name:        "Badge",
        Summary:     "Small indicator dot or numeric count overlay.",
        Category:    "display",
        Constructor: "NewBadge",
        Qualifier:   "inputs",
        New:         func(id string) core.Widget { return NewBadge(id) },
        Fields: []catalog.FieldSpec{ /* ... */ },
    })
}
```

Because registration runs from `init()`, importing a widget package
populates the registry as a side effect. A consumer that imports the widgets it
cares about gets exactly those entries; the catalog never reaches out to load
anything itself.

Optional editor flavors are leaf packages — import them to register them.
The base `editors` package stays free of the heavy document backends;
each leaf registers its own catalog entries from its `init()`:

- `editors/golang` — the Go flavor (`FlavorKindGo`), the `GoEditor`
  widget, and the Editor "Go File" variant. Pulls `golang.org/x/tools` in.
- `editors/docx` — the Word flavor (`FlavorKindDocx`) and the Editor
  "Word Document" variant. Pulls `archive/zip` in.
- `editors/lsp` — the LSP-backed flavor (wired via `SetFlavor`, no
  catalog entry). Keeps the language-server client out of the base package.

Two more leaves keep heavy platform deps out of every consumer:

- `files/watch` — the fsnotify-backed directory watcher for
  FileExplorer and OpenFileDialog. Pulls `github.com/fsnotify/fsnotify` in.
  Without it the base `files` package degrades to its no-op watcher
  (loads and manual refresh keep working; only live refresh is inert).
- `icons/svg` — the SVG rasterizer for the icon registry. Pulls
  `encoding/xml` in via a trimmed internal copy of oksvg (no legacy text
  encodings). Without it built-in icons
  still resolve through their pre-rasterized fallbacks; only custom
  `Register(name, svg)` art needs the leaf to resolve.

A host that wants the full editor catalog imports the leaves explicitly
(blank import); a minimal consumer (wasm, TinyGo, small CLI) imports only
`editors` and the Go/Docx kinds degrade to plain text.

`Register` panics on a programming error — an empty `Name`, a nil `New`, or a
duplicate `Name`. That's
deliberate: a duplicate registration is a build-time mistake, not a runtime
condition to recover from.

### Reading the registry

Once populated, the registry is read through a small set of functions:

- `All()` — every entry, sorted by `Name`.
- `Get(name)` — fetch one entry by name.
- `Categories()` — the distinct set of category strings in use.
- `ByCategory(c)` — every entry in one category.

These are intended for `main()` or test bodies, not for another package's
`init()`: call them too early and you may observe a partially-populated
registry, since the entries you want might not have been imported yet.

### What an entry carries

A `catalog.Widget` is framework-neutral metadata — it describes the widget's
own surface, never any consumer's UI. The fields you'll reach for first:

- **`Name`**, **`Summary`** — identity and a one-line
  description.
- **Variants may change structure through `FieldOverrides`; constructors
  build initial shapes** — a `catalog.Variant` may change structure through
  its `FieldOverrides`, which drive the widget's own setters (for example
  `SetVariant`). The `Tree` variants are the exemplar: they reconfigure
  hierarchy, header and columns. A variant itself does not add children.
  Constructors such as `NewTable`, `NewList` and `NewDialogActionsGroup`
  build a widget's initial shape in code (`NewTable` / `NewList` put a
  `Tree` in its table / list shape; `NewDialogActionsGroup` builds a
  `ButtonGroup` footer with its children). The catalog registers the base
  widget once. See [Variants & styles](variants-and-styles.md) for the
  variant mechanism.
- **`Category`** — a grouping string that matches the widget's glimmer package
  directory (`"inputs"`, `"display"`, `"containers"`, …). Categories are
  free-form, so a consumer can invent its own (the shipped suggestion for
  consumer-registered widgets is `catalog.CategoryCustom`).
- **`New func(id string) core.Widget`** — the factory. This is what makes the
  catalog *instantiable*: a tool calls `entry.New(id)` to get a fresh widget
  with default state, without knowing the concrete type.
- **`Fields []FieldSpec`** — the designer-editable fields. Each `FieldSpec`
  carries a semantic `Type` hint (`FieldString`, `FieldBool`, `FieldEnum`, …)
  plus typed `Get`/`Set` closures supplied at registration time.
- **`DataShape`** — the kind of data the widget binds to, so a designer can
  route it to the right binding flow declaratively (rows, options, a value,
  a series, a diagram, a schema). `DataShapeNotifications`
  (`"notifications"`) is a paged table of notices addressed to the caller
  with a fixed row vocabulary mapped by field — the NotificationList's
  appetite, which the binding dialog keys its target on.
- **`Starter`** — the content every host gives a freshly created instance
  and records as part of its document: field values set through the
  widget's own `FieldSpec.Set`, and children built through the catalog and
  added with `AddChild` (a Stepper's first steps, a Checkbox's first
  options). A document host applies it with `catalog.ApplyStarter` after
  `New`; it is part of the document, so hosts record it.
- **`Example`** — a function supplying content for a documentation
  picture only, for what a document host must not record (a Timeline's
  events, a Kanban's cards, a Menu's items). Only picture tools call it,
  via `catalog.ApplyExample`, after `Starter` and after the variant; it is
  idempotent, starts no goroutine and reads no file or network. A document
  host applies `Starter` and never `Example`.

The `Get`/`Set` closures are the key to a reflection-free design. Instead of a
tool reading a field by string name through `reflect`, the registration code
writes the type assertion once:

```go
{
    Name: "Count", Label: "Count", Type: catalog.FieldInt, Default: 0,
    Get: func(w core.Widget) any { return w.(*Badge).Count },
    Set: func(w core.Widget, v any) { w.(*Badge).Count = v.(int) },
}
```

This keeps the catalog usable under TinyGo and small wasm builds, where
reflection is stripped — the same web-target constraint that shapes the rest of
the framework (see [Philosophy](philosophy.md)).

Beyond fields, an entry can describe a widget's observable surface for tools
that wire widgets together: `Signals` (events it publishes), `Methods`
(callable targets), and the data-binding operands `Outputs`/`Inputs`. These
exist so a consumer can connect one widget's event to another's method, or bind
a query result into a widget, again without reflection. They're optional —
empty means "this widget exposes none."

### How a catalog field is saved

A page saved as Go source writes each property the designer set as one
statement on the widget, and the catalog is the only list of those
properties. One rule ties a catalog field to that statement: **the field's
`Name` is the Go name it is saved under.** On the widget's own type (the type
`New` returns), the save access is:

- an exported method `Set<Name>` with exactly one parameter, not variadic,
  that `Default`'s Go type is assignable to: a `FieldSpec{Name: "PredicateText",
  Default: ""}` on `*inputs.RuleEditor` saves as `w.SetPredicateText(v)`; or, when there is
  no such method,
- an exported field `<Name>`, possibly promoted from an embedded struct or
  embedded pointer, that `Default`'s Go type is assignable to: a
  `FieldSpec{Name: "IndentMult", Default: 0.0}` on `*inputs.RuleEditor` saves
  as `w.IndentMult = v`.

The save access must also agree with the spec's `Set`: writing the same value
through `Set` on one fresh widget and through the save access on another
must leave `Get` reading the same on both. `Set` may do more than the save
access (repaint, relay to a child, clear a cache) as long as `Get` reads the
same afterwards. A `Default` with no type (untyped nil) breaks the rule, since
there is no Go type to save.

So a field's `Name` is never a display name. A property whose natural label
differs from its Go name keeps the Go name in `Name` and puts the label in
`Label` (Button's `Name: "IconName", Label: "Start icon"`).

Shared lists fit the rule unchanged. A field list built by a helper and
registered by several widgets (`inputs.FieldSpecs(frame, sync)`, the
datetime range pickers' rewritten lists, one package reusing another's) is
fine, because the rule is checked per widget against the live registry: each
widget that registers the list must carry the setter or field itself, by its
own method set or by embedding.

A Go type no `FieldType` carries (a list, a struct, a `time.Time`) is
declared `FieldString` with a typed `Default` (`Default: []string(nil)`).
`DecodeFieldValue` already refuses to write such a field from text, so a host
must look at `Default`'s type before offering a text editor for it.

The `BaseWidget` entry's fields are the base properties every widget
saves: they live on `core.BaseWidget`, whose promoted fields and methods
carry the save access on every widget — `Focusable` saves as
`w.Focusable = v`, `Shape` as `w.SetShape(v)`. A host reads the entry's
lists as the base properties of every widget. `CommonFields` stays the
short list every widget's own property list shows (`Visible`, which saves
as `w.SetVisible(v)`).

The gate is `catalog-save-access` (see
[testing-and-conformance.md](testing-and-conformance.md#catalog-save-access-gate));
fields that break the rule today are listed in its shrink-only backlog.

### Why it exists

The catalog is the contract a designer needs: enumerate the available widgets,
group them into a palette, build an instance when the user drops one onto a
canvas, and offer an editor for each field. glimmer provides the *vocabulary*;
garnish (or any other tool) provides the UI. Because the metadata is neutral —
no consumer types leak into a `catalog.Widget` — the same registry serves the
designer and any hand-written tool equally.

> The catalog is an in-memory registry; it does not define a serialized
> file format for *saved designs*. The `Constructor`/`Qualifier`/`ImportPath`/`GoType`
> fields (`ImportPath` defaults to the glimmer module path plus `/` plus
> `Qualifier`; GoEditor sets `editors/golang`) exist to support round-tripping a widget tree to and from Go
> *source* in a downstream tool (referenced as `sourcetrip`/`ApplyProps`),
> which lives in the consumer, not in glimmer.
>
> A **`.glimmer.go` file** is a same-package declaration of a composite
> widget's static child tree: `func (w *T) Build()` constructs children with
> fixed ids, behavior attaches in `wire()` (resolved via `core.FindByID`),
> and data sources attach in `bindData()`. See [Widget grammar](widget-grammar.md)
> and `TestCompositionConformance` in `composition_conformance_test.go`,
> which requires a `Build()` for every composite widget (no `Draw` of its own,
> constructs children). `Build()` declares each child as a local with its
> fixed id and adds it to the tree; no assignment in it is rooted at the
> receiver (`w.f = ...`, `w.f.g = ...`), which
> `TestGlimmerBuildReceiverAssignments` enforces. `wire()` resolves the
> children by id and may cache them in fields. A child that exists only some
> of the time is declared in `Build()` hidden and shown by behaviour, never
> mounted later. Exemplars: `files/open_file_dialog.glimmer.go`,
> `inputs/color_field.glimmer.go`.

### Designed files: Build + Wires + Data

A designed `.glimmer.go` has three sections, in order. `Build()` declares the
static tree only — constructors, variant applications, property sets — and
never baked-in rows. `// Wires` subscribes signals in document order.
`// Data` calls `bindData()`, which the sibling `.go` file implements: it
attaches query-backed sources to the widgets' `SetSource` seams from the
`models.Dataset` vars a designer's data wizard authors. A designer rewrites
`Build()` in place and preserves everything else in the file. Whether a data
wizard offers a widget is decided by the widget's catalog declaration (its
inputs and outputs), never by a type-name list.

### Behaviour in a designed file

A designed file carries behaviour by four rules. This page is normative; the
exemplar is `tests/orderlines/order_lines.glimmer.go` (with the hand file
`order_lines.go` beside it and the CPU-rendered tests in
`order_lines_test.go`).

1. **A fact about one widget is a typed field or literal on that widget in
   `Build()`**: a column's `Editor` (options, limits, read-only by having
   none), a field's `Required`, `ValidationMessage` and `ValidateOn`. The
   compiler checks it, and garnish reads and writes it like any other
   property.
2. **A fact that spans widgets is a field condition** on the dependent
   widget's field, reading other widgets' catalog Outputs ("show the code when
   the box is ticked" is `apply-discount.checked` on the code field's
   `Visible`; see [field-conditions](field-conditions.md)). A glimmer file has
   no rules engine, no event vocabulary and no expression language.
3. **A computed value belongs to the data source or the query that feeds the
   widget** (`SliceSource.Row`, a query's computed column), never to the file:
   a line total or a subtotal is computed where the rows are made.
4. **What stays hand-written** is the data source and its generated codec in
   `bindData()`, the save action (`inputs.ValidateAll`, then persist) and any
   method a Wire calls.
5. **Deferred, not built:** a small "Reactions" list for "when X changes, set
   Y" (clearing the discount code when the box is unticked, copying a
   product's price into the line). It is a possible follow-up; until then such
   a step is a method called from a Wire.

### Which children a glimmer file may declare

A glimmer file may declare any widget its own package can construct: a bare
call to a function declared in a non-test `.go` file of the same package,
exported or not, with any arguments. Catalog entries exist only for palette
widgets and inspector fields — never to make a file parse. A child the catalog
does not know is carried as an opaque node: the designer keeps its place in
the tree, its call text, and the setter and method calls made on it, and writes
them back unchanged, without registering anything first. Until a preview
builder exists for it the designer draws it as a labelled placeholder. A
package-qualified call the catalog does not know, or a bare call no file in the
package declares, is still an error: both are typos the designer cannot vouch
for.

### Layouts and layout hints in a file

A container's layout engine is one `SetLayout(layout.New…(...))` statement in
`Build()`, with Space-multiple arguments for every geometry value (the gap gate
rejects bare literals). The auto-fit grid is

```go
SetLayout(layout.NewAutoGridLayout(tk.Space(55), tk.Space(4), tk.Space(4)))
```

See [Layout](layout.md) for the full layout catalogue.

A child's placement hints are setter statements on the child widget:

- `SetStretch(h, v)` — stretch weights for stretch-aware layouts
- `SetFixedSize(w, h)` — lock the widget to a fixed size
- `SetGridSpan(n)` — take *n* columns in an auto-fit grid
- `SetGridSpan(core.SpanFull)` — take the whole row

A file holds no breakpoints; responsive behaviour comes from the layout engine
itself, not from conditional tree branches.

### Data-driven containers

Collections never own their rows. Tree/Table/List, Chat, Timeline, stamped
Containers and Chart expose a `SetSource` seam over `data.PagedSource[T]`
(frames for Chart), ship a synchronous in-memory slice source for tests and
local feeds (`ChatSliceSource` is the exemplar: `Page` runs synchronously and
every mutator publishes exactly one `Change`), and have an `Update()` that
drains a `data.Poller` for background sources so callbacks land on the UI
goroutine. Add all three when adding a collection widget; a widget without
the seam cannot be driven from a designed file. IDs are stable across pages;
removal arrives as a reload, never as silent mutation.

The collection-widget rule is four verbs: `SetSource` binds (and `nil`
detaches), `Source()` reads the binding back, `Update()` drains the source
with `data.PollIfPoller(src)` — never a hand-rolled `src.(data.Poller)`
assertion — and the widget's variant is reached through
`SetVariant`/`Variant()`. Whole-list catalog fields go through a setter
(`SelectableList.SetOptions`), never raw slice assignment. A widget keeps
its variant in an unexported field behind the pair (or derives `Variant()`
from the one field its layout already branches on, as Stepper's
`Orientation` and SelectableList's `Indicator` do), and keeps its source
unexported behind `Source()`. `TestCollectionWidgetsShareTheSeam` in
`inputs` holds every collection widget — Tree, Chat, Timeline,
Kanban, Stepper, TabView, SelectableList, NotificationList, ComboBox,
Container — to the four verbs at compile time.

**Writing back.** A cell commit goes by the column's `Field` when it has one:
the active mutator's optional `inputs.FieldUpdater.UpdateField(node, field,
text)` receives the field name, so moving a column never sends an edit to
the wrong field. A mutator that does not implement it, and a column with no
`Field`, keep the index call `UpdateCell(node, col, text)`; old mutators keep
working by index and should add `UpdateField`. `ChainedSource` and the
static tree's built-in mutator (it writes `node.Record[field]`) implement
both. A `SliceSource[T]` writes its own items when it has `Key` and a
`SetField func(*T, field, text string) error` — generated, never reflected,
by `cmd/genfieldcodec` from a `//go:generate go run
github.com/ricochet2200/glimmer/cmd/genfieldcodec -type line -out
line_fields_gen.go` line. An edit is one `ChangeUpdate` with the `Row`
rebuilt; a codec error leaves the item unchanged and the cell shows the
stored value; delete removes, insert is refused (set `Tree.Mutator` to
insert). A host `Tree.Mutator` always wins, and a slice source without
`SetField` stays read-only.

## glimmer files: the `files.FS` interface

A file-browsing widget needs to list directories, read and write files, and
react when they change — but it should not care whether those bytes live on
local disk, in memory, behind an HTTP API, or in object storage. `files.FS` is
the interface that draws that line.

### The interface

`files.FS` is a backend-agnostic, **asynchronous** file-system contract. Every
operation returns immediately and delivers its result to a `done` callback,
possibly from a background goroutine:

```go
type FS interface {
    ReadDir(path string, ref Ref, done func([]FileEntry, error))
    ReadFile(path string, ref Ref, done func([]byte, error))
    WriteFile(path string, data []byte, done func(error))
    Mkdir(path string, done func(error))
    Remove(path string, done func(error))
    Rename(oldPath, newPath string, done func(error))
    Changes() *core.Publisher[FSChange]
}
```

A few properties hold across every implementation:

- **Paths are slash-separated and rooted at `/`**, regardless of host OS,
  following the `io/fs` convention. The FS owns all path interpretation;
  callers never assemble backend-specific paths.
- **`done` is invoked exactly once per call**, even on error.
- **A handle reads and writes one consistent view.** The namespace an FS
  targets — a local directory, a bucket prefix, a server-side draft overlay —
  is baked into the handle at construction, never passed per call. Switching
  views means binding to a *different* FS instance.
- **`Changes()` broadcasts mutations** through a `core.Publisher[FSChange]`, so
  a bound widget can refresh the affected subtree when a file is written,
  removed, or the tree needs a coarse reload.

### Refs: drafts and versions

`ReadDir` and `ReadFile` take a `Ref` — an opaque, backend-specific string
identifying a snapshot (a git worktree, a content-addressed version, a named
branch). The empty string `""` always means "the current or default view" and
is the right value for single-snapshot backends and for any caller that hasn't
selected a draft. Backends that don't support versioning simply ignore the
`ref` argument.

A backend that *can* enumerate refs implements the optional `Refser` interface;
callers type-assert to it before listing available refs. Code that doesn't need
versions passes `""` and works against every implementation unchanged.

### Entry labels and dimmed rows

A `FileEntry` may carry a `Label`, the text shown for it (empty shows `Name`),
and `Dimmed`, which draws its row in the theme's muted text colour
(`OnSurfaceVariant`) while leaving it usable. `Path` and `Name` stay the
entry's identity: inline rename starts from `Name`, type-filter patterns match
`Name`, and every callback receives both unchanged. Explorer rows,
`FSTreeSource` rows, the dialog's file list, its search box and name sort, and
the delete confirmation all use the shown text.

### Display order

`FileExplorer` and `FSTreeSource` show entries in the order `ReadDir` returns
them. `OpenFileDialog` sorts its file list (folders first, then by the chosen
column). A backend whose order is meaningful implements the optional `Ordered`
interface, `Ordered(path) bool`, answered per directory so each root of a
multi-root explorer can differ. For an ordered directory the dialog shows the
listing as served until a column sort is picked, and the explorer moves its
rows when a re-read returns a different order, keeping selection and open
folders.

### Batch changes

The optional `Batcher` interface, `WriteBatch(ops []BatchOp, done
func(BatchResult))`, applies writes, removes and renames as one change. Ops
take effect in order. When `BatchResult.Err` is non-nil nothing was applied;
`PathErrs` names the refused paths when the backend can tell. `done` is called
exactly once, on the UI goroutine, and `Changes` fires after success.
`MemFS` implements it and is the reference.

`files.ApplyBatch(fsys, ops, done)` uses `Batcher` when present. Otherwise it
makes the single calls one by one, which is **not atomic**: it stops at the
first failure, earlier ops stay applied, and `PathErrs` holds that error plus
`ErrBatchNotAttempted` for the paths it never reached.

### Implementations

`files.FS` is an interface with implementations — glimmer is accurate to call
it a contract, not a concrete service. **glimmer ships exactly one
implementation: `MemFS`**, an in-memory file system backed by a flat map of
paths to byte contents. It serves every operation synchronously (`done` fires
before the call returns) and is the reference backend for tests, scratch
buffers, and designer previews that must run without a server or disk:

```go
fs := files.NewMemFS()
fs.Seed(map[string]string{
    "/main.go":     "package main",
    "/docs/readme": "hello",
})
```

Any other backend — a local-disk FS, an HTTP-backed FS, object storage — is
provided by the **consumer**, by implementing the seven-method interface.
glimmer's doc comments mention a `LocalFS` as an *example* of a single-snapshot
backend, but no such type ships in glimmer; a consumer supplies it. (There is
no glimmer-provided network or server file API — `files.FS` is purely the
client-side interface a widget binds to.)

### Binding an FS to a widget

The all-in-one `FileExplorer` widget (a VS Code-style file tree with a toolbar,
inline rename, context menu, and drag-and-drop) binds to an FS through
`SetFS`:

```go
explorer.SetFS(fs)   // route ReadDir/Write/Mkdir/Remove/Rename through fs
explorer.SetRoot("/")
```

Calling `SetFS` wires up the mutation hooks, which makes the corresponding
toolbar controls appear — per glimmer's "no dead controls" rule, an FS is
assumed writable, and a consumer that wants a read-only browser clears the
hooks afterward. Passing `nil` returns the explorer to its direct `os.ReadDir`
path. For consumers that want to compose their own explorer instead of using
the packaged one, `files.NewFSTreeSource(fs)` adapts any `files.FS` to a plain
`inputs.Tree` data source.

## Preview builders for opaque children

A glimmer file may declare a child whose constructor the catalog does not
know (a private constructor, or an exported one with no catalog entry). The
designer reads that child as an opaque node keyed by its **call key**: the
constructor call formatted with `go/format.Node`. Go cannot call a function
from its name without reflection, so each package that has glimmer files gets
a generated table that makes those calls from compiled code:

```go
// glimmerfile_builders_generated.go
func GlimmerFileBuilders() map[string]func(recvID string) core.Widget
```

- **What is generated.** `cmd/genglimmerbuilders` type-checks every package
  with `.glimmer.go` files and collects each bare, same-package call in a
  `Build()` whose callee has no `Constructor: "<name>"` registration in that
  package and whose result implements `core.Widget`. Each call key maps to a
  closure running that call, so private constructors and literal
  arguments compile. The closure takes the receiver id as a parameter:
  literal-only calls ignore it, while a call whose only non-literal operand
  is the receiver's `ID()` — literals and `+` concatenation around
  `<recv>.ID()`, as in `newX(r.ID() + ".a")` — substitutes the parameter for
  every `<recv>.ID()`. The function returns a fresh map per call. The package
  is type-checked with the generated file replaced by a stub that declares
  `GlimmerFileBuilders`, so a consumer's own generated registry may name it
  before the first run. A package with no such calls gets no file, unless
  another file of the package calls `GlimmerFileBuilders`, in which case it
  gets an empty table. Calls whose result is not a widget, whose
  arguments name locals of `Build` other than the receiver's `ID()`, or that
  otherwise use the receiver (a field, a method value, the receiver itself),
  are skipped and listed on stderr. An unsupported call previews as a
  placeholder (below). The generator type-checks all glimmer-file packages in
  a single `packages.Load`, so their dependency closure is checked once, and
  `TestGenerateLoadsOnce` holds that.
- **When to regenerate.** After adding, removing or editing an opaque call in
  a glimmer file, or registering/unregistering its constructor in the
  catalog: run `go generate ./...` (or `go run ./cmd/genglimmerbuilders
  -root .`) and commit the generated files. They are never gitignored; a
  merge would silently overwrite ignored files. `TestCommittedTablesCurrent`
  in `cmd/genglimmerbuilders` fails with a "run go generate" message when a
  committed file is stale.
- **A stale table only degrades the preview.** A key missing from the table
  (out-of-date table or unsupported call) makes the designer keep the
  placeholder box for that child; nothing else breaks.
- **Dependency direction.** The generator and tables live in glimmer and
  import nothing from garnish. Garnish consumes the tables by importing the
  owning package's `GlimmerFileBuilders`.

## See also

- [Core widget model](core-widget-model.md) — the widget interface that
  `catalog.Widget.New` produces and that `files.FS` widgets bind to.
- [Architecture](architecture.md) — where these packages sit in the package
  graph.
- [Philosophy](philosophy.md) — the no-leaky-abstractions and no-runtime-
  reflection bets behind both the catalog and the FS interface.
