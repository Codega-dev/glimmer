# UML diagrams

The `uml` package builds UML class diagrams on top of the [node graph](../graphs/index.md).
It's a thin domain layer: data types for UML elements, a builder that turns a
class into a glimmer widget tree, ergonomic constructors for the standard UML
relationship edges, and an editable label primitive.

[Widget reference](index.md) · [../index.md](../index.md)

## Diagram

`Diagram` is the widget. It hosts a `graphs.Graph` (reachable via `Graph()`) and a
floating action button (`FAB()`) for adding nodes. Construct with `NewDiagram(id)`;
it's pre-wired so dragging a class into or out of a package keeps the class's
`TenantID` synchronized with the graph's containment.

Register content and relationships:

- **`AddClass(ClassNode)`** — adds a class box. If its `TenantID` names an existing
  package, the class becomes a child of that package's container.
- **`AddPackage(Package)`** — adds the UML "package" notation; the visible
  rectangle around member classes comes from the graph's containment chrome,
  which auto-expands as classes are parented in.
- **Edge constructors** — one per canonical UML relationship, each picking the
  right marker and line style for you:
  `AddAssociation`, `AddInheritance` (open triangle), `AddRealization` (dashed +
  open triangle), `AddComposition` (filled diamond + multiplicity),
  `AddAggregation` (open diamond + multiplicity), and `AddDependency` (dashed +
  arrow).
- **`RegisterNodeKind(NodeKind)`** — adds a FAB-menu action (and a drag-and-drop
  target) so consumers can spawn their own node types onto the canvas. Clicking
  the menu action drops a fresh node at the visible center.

`ShowGrid` mirrors the inner graph's grid toggle.

**Use when:** rendering or editing class diagrams, ER-style schema diagrams, or
any boxes-with-typed-relationships view.

## Data types

These model the diagram's source of truth; they are **not** widgets — `Diagram`
builds the widget tree from them.

- **`ClassNode`** — one box: `Name`, optional `Stereotype` (e.g. `<<interface>>`),
  `Fields`, `Methods`, and `TenantID` (the owning package, empty = top-level).
- **`Field`** — a row: `Visibility` (+ public, − private, # protected, ~ package),
  `Name`, `Type`, a verbatim `Validators` string, plus schema attributes
  (`Nullable`, `Unique`, `Filter`, `Sort`, `Hidden`, `Default`, `Reference`) that
  the table-card editor surfaces and downstream consumers map onto their schema.
- **`Method`** — `Visibility`, `Name`, `Params` (reusing `Field`), `ReturnType`.
- **`Package`** — a labeled container; membership is derived from class
  `TenantID`s, so there's one source of truth.

`FormatField` and `FormatMethod` render a row to its canonical UML string (e.g.
`+ email: string [required,email]`).

## Card

`Card` is the canonical card chrome a class renders as: a colored header strip
(`CardDefault` or `CardPrimary` accent) followed by ordered `Section`s separated
by rules. It's domain-agnostic — `Section.Rows` are caller-built widgets — so it
serves both the read-only class rendering and editable table/document/file cards
in consumers. The header optionally carries an icon, tooltip, badge chip,
click-to-edit text (on once something calls `SubscribeHeaderCommit`), and a
delete button (`Deletable`, with `SubscribeDeleted`; off by default per the
no-dead-controls rule). Subscribe before `Build()` — it works from a copy. A `Collapsed` section wraps its body in
an accordion. `Build()` is a pure function from card data to widget tree.

## EditableLabel

`EditableLabel` is a click-to-edit text widget: idle it's a `Label`; clicking
swaps in a focused `TextInput` with the text pre-selected. Enter or focus-loss
commits and fires `SubscribeCommitted`; Escape cancels. It composes the existing
Label and TextInput rather than reimplementing either, so selection, clipboard,
caret motion, and focus all come for free. `Variant` and `Size` select the
TextField look while editing (defaults to Standard + Small for in-row use).
Construct with `NewEditableLabel(id, initial)`.

**Use when:** you need inline rename of a card header, table cell, or any label
without a separate edit mode.

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[Diagram](diagram/index.md)** — UML class diagram canvas. No MUI counterpart.
