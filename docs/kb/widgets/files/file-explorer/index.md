# FileExplorer

Part of `files` — package overview: [../index.md](../index.md).

Tree-based file system browser.

**Variants:**

- [`Tree`](../../inputs/file-explorer/tree.md) â€” VS Code-style file tree: undivided rows with indent guides
  (the resting look). The default, so the inspector shows every field.
- [`List`](../../inputs/file-explorer/list.md) â€” divided rows without indent guides, for a listing read top
  to bottom; folders still expand. Both variants keep the hierarchy, because a
  flat explorer would strip the carets and leave folders unreachable.

`MinimalChrome` and `IndentGuides` are the two style slots the variants pin; the
shots are of an empty explorer, since the shot tool binds no file system.

## Rows

A row shows the entry's `Label`, or its `Name` when that is empty, and a
`Dimmed` entry's text is muted. The leading icon tells folders from files, or
what `IconFor` returns; `HideIcons` drops it and its slot, for a tree whose
entries are all of one kind. Rename starts from `Name`. Rows keep the
`ReadDir` order; see
[Display order](../../../glimmer-files-and-catalog.md#display-order).

## Folders

A click anywhere on a folder's row selects it and folds or unfolds it. With
`CaretFolds` a click on its name selects and opens it and never folds it, and
only its caret folds: for folders that are something to open themselves, such as
the chapters of a manual, where the click that shows the chapter's page must not
hide its sections.

A caret says that there is something to unfold. A file system that knows of a
directory that it lists nothing sets `FileEntry.Empty`, and the row has no caret
until the directory gets its first entry. One that does not know leaves it, and
the row has a caret like any folder's.

A host that opens something on a press asks
`CaretAt(ev.Pos)` first, which is the row whose caret the press is on.

## Toolbar

The icon-button strip (New File / New Folder) exists only while a creation
handler is wired (`OnNewFile` / `OnNewFolder`); with neither set no strip is
reserved and the rows start at the frame top. When present the strip sits
inside the frame: the Tree paints the whole rounded frame and paper, the rows
start below the strip via `RowOffset`, and the Tree's own scrollbars keep the
strip pinned while the rows scroll beneath it.

An explorer under a header of its own, a titled side panel say, has room for the
buttons there. `HideToolbar` leaves the strip out, and the host's buttons call
`PromptNewFile` and `PromptNewFolder`, which do what the strip's do. The context
menu has both either way.

## Saved properties in the catalog

Every property a page saves is a catalog field under its Go name (see
[How a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Besides its own `RootPath`, `NewFileBase`, `DragToMove`, `CaretFolds`, `HideToolbar`, `SpringOpenDelay`,
`Fill`, `MinimalChrome`, `IndentGuides` and `HideIcons`, the explorer lists the embedded
Tree's properties from `inputs.TreeCatalogFields` (every Tree field except
`Variant` and `Shape`), with the Defaults its constructor sets
(`HideRoot`, `SuppressHeader`, `Selection` Multi, `OverflowY` Auto,
`CellTruncate` Ellipsis, `RowPadV`, `Indent`). The Tree's `TreeCell` child
kind has one owner, so `CellBorder`, `CellBorderColor` and `CellGap` sit on
the explorer's Style list, from the same `inputs.TreeCellSpecs` declaration.

<!-- seeded from the catalog summary; not yet written up -->
