# FileExplorer widget — visual verification

Each section pairs a PNG in `docs/shots/` with the state the variant claims
to demonstrate. Skim every section and flag any whose **Expect** does
not match the rendered image.

## fileexplorer-basic

![fileexplorer-basic](../shots/fileexplorer-basic.png)

**Config:** FileExplorer rooted at /project, root expanded, no IconFor hook wired. Default chrome: sticky toolbar strip on top, single hierarchical column below.

**Expect:** A toolbar strip, then the 'project' root row (caret ▼), then its children: 'src' and 'docs' folders (carets ▶) and the 'README.md' / 'go.mod' files, one indent level in.

## fileexplorer-icons

![fileexplorer-icons](../shots/fileexplorer-icons.png)

**Config:** Same /project tree with the IconFor hook wired to the theme's Material icon set — folders resolve to the folder glyph, files to the description glyph.

**Expect:** Every row carries a 16dp leading icon: 'src'/'docs' show a folder glyph, the files show a document glyph, then the name label.

## fileexplorer-nested

![fileexplorer-nested](../shots/fileexplorer-nested.png)

**Config:** /project with src/ and src/lib/ both expanded, exercising multi-level indentation in the single hierarchical column.

**Expect:** project ▸ src (expanded) ▸ lib (expanded, showing parser.go/lexer.go indented two levels) then src's .go files, then docs/ and the root files.

## fileexplorer-toolbar

![fileexplorer-toolbar](../shots/fileexplorer-toolbar.png)

**Config:** OnNewFile and OnNewFolder hooks wired, so both toolbar IconButtons render (they are hidden entirely when their handler is nil — the no-dead-controls rule).

**Expect:** The toolbar strip shows two icon buttons on its left — an 'add' (+) button and a 'folder' button — each a composed IconButton with an M3 hover target.

## fileexplorer-selection

![fileexplorer-selection](../shots/fileexplorer-selection.png)

**Config:** /project with a single file row selected — the Tree's selection highlight fill spans the row.

**Expect:** The 'README.md' row carries the selection highlight band; every other row is unselected.

## fileexplorer-multi-selection

![fileexplorer-multi-selection](../shots/fileexplorer-multi-selection.png)

**Config:** /project with three rows selected at once — FileExplorer runs SelectionMulti so ctrl/shift clicks accumulate a set.

**Expect:** The 'src', 'README.md', and 'go.mod' rows all carry the selection highlight; 'docs' is unselected between them.

## fileexplorer-scrolled

![fileexplorer-scrolled](../shots/fileexplorer-scrolled.png)

**Config:** A flat /pkg directory of 12 files in a short panel, scrolled down — exercises FileExplorer's own scroll math (the toolbar stays pinned) and the scrollbar track/thumb. Toolbar handlers are wired so the pinned strip is visible.

**Expect:** The toolbar strip with its two buttons stays fixed at the top; the rows below are scrolled (first entries clipped off the top) with a scrollbar thumb on the right edge sitting away from the track top.

## fileexplorer-empty

![fileexplorer-empty](../shots/fileexplorer-empty.png)

**Config:** FileExplorer rooted at an empty directory — the root expands but has no children.

**Expect:** The toolbar strip and a single 'empty' root row; the body below it is blank Surface with no child rows.

## fileexplorer-context-menu

![fileexplorer-context-menu](../shots/fileexplorer-context-menu.png)

**Config:** Right-clicking the README.md row opens the context menu — a composed menus.Menu (FileExplorer no longer hand-rolls a popup). All mutation handlers are wired so the full item set shows.

**Expect:** The README.md row is selected; a menu paper floats at the click point with New File, New Folder, Rename, Delete, Refresh.

## fileexplorer-rename

![fileexplorer-rename](../shots/fileexplorer-rename.png)

**Config:** Pressing F2 on the selected README.md row opens the rename dialog — a Material 3 modal with the name pre-filled and the stem pre-selected.

**Expect:** A backdrop scrim dims the explorer; a centered 'Rename' dialog shows a text field reading 'README.md' with Cancel / Rename action buttons.

