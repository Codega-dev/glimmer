# FileExplorer

Part of `files` — package overview: [../index.md](../index.md).

Tree-based file system browser.

**Variants:**

- [`Tree`](tree.md) â€” VS Code-style file tree: undivided rows with indent guides
  (the resting look). The default, so the inspector shows every field.
- [`List`](list.md) â€” divided rows without indent guides, for a listing read top
  to bottom; folders still expand. Both variants keep the hierarchy, because a
  flat explorer would strip the carets and leave folders unreachable.

`MinimalChrome` and `IndentGuides` are the two style slots the variants pin; the
shots are of an empty explorer, since the shot tool binds no file system.

## Toolbar

The icon-button strip (New File / New Folder) exists only while a creation
handler is wired (`OnNewFile` / `OnNewFolder`); with neither set no strip is
reserved and the rows start at the frame top. When present the strip sits
inside the frame: the Tree paints the whole rounded frame and paper, the rows
start below the strip via `RowOffset`, and the Tree's own scrollbars keep the
strip pinned while the rows scroll beneath it.

<!-- seeded from the catalog summary; not yet written up -->
