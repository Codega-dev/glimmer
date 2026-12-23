# MenuBar

Part of `inputs` (catalog category `inputs`) — package overview: [../index.md](../index.md).

Top-level menu titles in a horizontal strip: each title is a label, and clicking
one pops up the [Menu](../menu/index.md) registered under it on the popup layer.
`NewMenuBar(id)`. It is an overlay entry (`Overlay: true`) because its menus
paint above the page.

**Use when:** an application has a classic menu bar (File / Edit / View) at the
top of its window. For a single popup button in a toolbar use a
[Button](../button/index.md) with `Menu` items, or an
[IconDropdown](../icon-dropdown/index.md); for a command list that filters as
you type, use a [CommandPalette](../command-palette/index.md).

## Variants

- **`Default`** (default) — the horizontal strip of top-level menu titles; the
  widget has no look to vary (the variant names the form and anchors
  descendant styling).

## Fields

None. The catalog entry has no Fields, Features or Style: the bar's titles and
menus are code-side (`Add`, `Insert`, `Remove`), and it has no variant field to
expose.

## Signals

None of its own: a menu item's `OnClick` runs when it is picked (a callback on
the `menus.MenuItem`, not a published signal of the bar).

## Keyboard

The bar itself binds no key. Once a menu is open, the Menu's own keys (arrows to
move, Enter to pick, Escape to dismiss) apply.

## API

- `Add(title string, menu *Menu)` registers a title and its popup at the end.
- `Insert(idx int, title string, menu *Menu)` does the same at a position,
  shifting the entries after it (idx clamps to the end).
- `Remove(idx int)` drops the entry at idx (no-op out of range).
- `SetActions(reg *action.Registry)` forwards an action registry to every owned
  menu, including ones added later, so entries can name actions.
- `AddChild` / `InsertChild` / `RemoveChild` accept Menu widgets as children,
  in bar order (`HonorsChildIndex` is true).

## Example

```go
mb := inputs.NewMenuBar("menubar")
mb.Add("File", inputs.NewMenu("file-menu", []menus.MenuItem{
	{Label: "Open", OnClick: open},
	{Label: "Quit", OnClick: quit},
}))
mb.Add("Edit", inputs.NewMenu("edit-menu", editItems))
root.AddChild(mb)
```

## Screenshots

The variant generator writes the Default page with its shot: [Default](default.md).
