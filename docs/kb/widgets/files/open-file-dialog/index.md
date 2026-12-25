# OpenFileDialog

Part of `files` — package overview: [../index.md](../index.md).

Native-style file / directory picker: a modal dialog with a navigation
toolbar, a places sidebar plus directory tree on the left, a sortable file
list on the right, and filename / filter / action rows at the bottom.

**Variants:** one per `FileDialogMode`, each pinning `Mode` because what the dialog
accepts is its shape.

- [`FilesOnly`](../../inputs/open-file-dialog/files-only.md) â€” accepts a file; a directory is navigated into,
  never accepted (the resting look).
- [`DirsOnly`](../../inputs/open-file-dialog/dirs-only.md) â€” accepts a directory, or the current directory when
  nothing is selected; a file is never accepted.
- [`FilesOrDirs`](../../inputs/open-file-dialog/files-or-dirs.md) â€” accepts either.

`Title`, `InitialDir` and `ShowHidden` stay instance settings. The variant pages'
shots are blank: like `Dialog`, the dialog paints only while shown, and the shot
tool never shows it.

## Structure

The chrome is declared in `open_file_dialog.glimmer.go` (`Build()`); all
behaviour lives in `open_file_dialog.go` (`wire()` resolves the declared ids
via `FindByID`, then attaches handlers). Ids are prefixed with the dialog's
own id so stacked modals and tests can each construct their own. The content
root parents to the dialog itself (its body host), never `SetContent`, so the
whole tree stays reachable document nodes.

## Data

Every list is source-driven — there is no manual node mode:

- **Places** (`placesList`) — static shortcuts from the `Places` field,
  published through a `SliceSource` keyed by label plus path (two shortcuts
  may point at the same directory).
- **Directory tree** (`dirTree`, a `FileExplorer`) — loads itself
  hierarchically through the `ReadDir` hook filtered to directories,
  rooted at `InitialDir` on first `Show` and re-rooted whenever it changes.
- **File list** (`fileList`) — `ReadDir` output minus hidden entries, plus
  the type filter, search query, and sort, published through a `SliceSource`
  keyed by path (unique per directory by construction). It is a `Table`
  variant with sortable Name / Size / Modified column headers (the Tree
  paints the sort caret itself; clicks arrive via `OnSortChanged`). Rows
  render through the Tree default label cells (name plus kind icon in
  column 0, size and modified timestamps beside it), so the presentation
  survives source reloads, and selection survives them by key.

The list shows each entry's `Label` (else its `Name`), and the search box and
name sort use that text; type filters and the filename field use `Name`.
Over an `Ordered` FS the list keeps the served order until a column header is
clicked ([Display order](../../../glimmer-files-and-catalog.md#display-order)).

`ReadDir` is the dialog's data function: both live panes read through it
(the default reads the OS filesystem), swapping it takes effect on the next
load, and a read error surfaces as an empty pane with the path field
flagged. `SetFS(fsys)` swaps the loader for an adapter over any synchronous
`FS` (a `MemFS` works) and turns the disk watcher off. The `fsnotify` watcher
(registered by the `files/watch` leaf; without it the watcher is a no-op)
keeps the right pane live; `Dispose()` releases it and is idempotent. Callers
must invoke `Dispose()` when removing the dialog; `Close()` is the
`Dialog` hide and does not release it.

## Saved properties in the catalog

Every property a page saves is a catalog field under its Go name (see
[How a catalog field is saved](../../../glimmer-files-and-catalog.md#how-a-catalog-field-is-saved)).
Besides its own `Title`, `InitialDir`, `DefaultName`, `Mode`, `Selection` and
`ShowHidden`, the picker lists the embedded Dialog's properties from
`dialogs.DialogCatalogFields` (`Variant`, `MaxWidthVariant`, `MaxWidthPx`,
`Scrollable`, `DismissOnBackdropClick`, `FullWidth`, `HideBackdrop`,
`BackdropBlur`, `Padding`, `Fill`, `BackdropColor`), all on its Features
list, with the Defaults its constructor sets (`Scrollable` and
`DismissOnBackdropClick` on, `MaxWidthVariant` SM). `Fill` and
`BackdropColor` are Style on Dialog; here they are Features because every
picker variant lists its `InspectorFields` and a Style spec must appear in
one. The Dialog's `Title` is shadowed by the picker's own.
