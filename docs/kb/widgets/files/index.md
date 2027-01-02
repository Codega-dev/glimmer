# Files

The `files` package provides file-system UI widgets: a tree-style `FileExplorer`
and a modal `OpenFileDialog`. Both browse and mutate a directory tree through a
single async interface — `files.FS` — so the same widget works against local
disk, an in-memory map, or any backend a consumer supplies.

[Widget reference](index.md) · [../index.md](../index.md)

## The FS interface

`FS` is glimmer's backend-agnostic file-system contract. Every operation is
asynchronous — `ReadDir`, `ReadFile`, `WriteFile`, `Mkdir`, `Remove`, `Rename` —
each returns immediately and invokes a `done` callback later, and `Changes()`
broadcasts mutations so bound widgets refresh. Paths are always slash-separated
and rooted at `/`, regardless of host OS, so a tree addresses identically across
backends.

A single `FS` handle always reads and writes one consistent view; selecting a
different view (e.g. a draft or branch) means binding a different `FS`. Backends
that *can* enumerate versions implement the optional `Refser` interface, and
widgets carry a `Ref` (the empty string means "current/default").

Entries may carry a display `Label` and be `Dimmed`, and two more optional
interfaces exist: `Ordered` (the listing is already in display order) and
`Batcher` (all-or-nothing writes, removes and renames; `ApplyBatch` falls back
to single calls). See
[Entry labels and dimmed rows](../../glimmer-files-and-catalog.md#entry-labels-and-dimmed-rows).

glimmer ships exactly one implementation:

- **`MemFS`** — an in-memory FS (`NewMemFS()`; `Seed(map)` bulk-loads). It serves
  every operation synchronously and is the reference backend for tests, scratch
  buffers, and designer previews that must run without a server or disk.

There is **no built-in network file server** in glimmer. Anything beyond `MemFS`
— local disk, HTTP, object storage, git overlays — is supplied by the consumer
(a host server provides those). See [Files & catalog](../../glimmer-files-and-catalog.md)
for the full interface details.

## FileExplorer

A tree-based directory browser with a toolbar, inline rename, create/delete with
confirmation, drag-and-drop move, context menus, and keyboard navigation.

Bind it to a backend with `SetFS(fsys)` (call before `SetRoot`); pass `nil` to
fall back to an `os.ReadDir`-backed local path. Key surface:

- `SetRoot(path)` — set the root directory to display.
- `SetFS(fsys)` / `SetRef(ref)` — bind a backend and select a version.
- `IconFor func(e FileEntry, expanded bool) *ebiten.Image` — host hook for
  per-entry icons.
- `SubscribeOpenFile(func(FileEntry))` — fires when a file row is activated.
- `SubscribeError(func(error))` — surfaces async FS operation failures.
- `DeleteQuestion func(sel []FileEntry) string` — the line the delete confirmation
  asks with. Unset, or for an empty answer, it says that a delete cannot be undone;
  a host whose store can take one back says so here. `DeleteExtras` and
  `DeleteWarnings` add lines beneath the names.
- `SelectedEntries()` — current selection.
- `Close()` — releases the watcher; call when removing the explorer.

**Use when:** you need a persistent file-tree pane (a sidebar, a project
browser).

## OpenFileDialog

A modal "Open File…" picker built on `dialogs.Dialog`, composing a toolbar,
a places sidebar, a file list, filename + filter rows, and action buttons. The
embedded `Dialog` supplies modal behavior (ESC, backdrop click, mouse capture).

Configure before showing:

- `Mode` — `DialogFilesOnly`, `DialogDirsOnly`, or `DialogFilesOrDirs`.
- `Selection` — single or multi-select.
- `InitialDir`, `DefaultName`, `Places` (sidebar shortcuts), `Filters`
  (`FileFilter{Label, Patterns}`, `filepath.Match` syntax), `ShowHidden`.
- `OnAccept(func([]FileEntry))`, `OnCancel`, `OnCreateDir` (nil hides the
  New Folder button, per the no-dead-controls rule).
- `ReadDir` — directory loader; defaults to `DefaultReadDir` (the OS disk).
- `SetFS(fsys)` — browse an `FS` (e.g. a `MemFS`) instead of disk; the FS must
  complete `ReadDir` synchronously, and no disk watcher runs. `nil` restores
  the disk default.

`Close()` hides the dialog, as on `Dialog`. Call `Dispose()` when removing it so
the fsnotify watcher and the embedded explorer's watcher are released.

**Use when:** the user needs to pick a file or folder in a one-shot modal. A web page
has no disk for it to read: to ask for a file of the person's there, use
[`browser.ChooseFiles`](../../events-and-dispatch.md#asking-for-files).

## Not yet written up

These widgets have a page seeded from the catalog summary; the prose
is still to be written.

- **[FileExplorer](file-explorer/index.md)** — Tree-based file system browser.
- **[OpenFileDialog](open-file-dialog/index.md)** — Native-style file / directory picker.
