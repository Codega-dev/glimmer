# EditorToolbar

Part of `editors` (catalog category `inputs`) — package overview: [../../editors/index.md](../../editors/index.md).

The formatting toolbar for an [Editor](../../editors/editor/index.md): the editor's Save /
Undo / Redo plus its flavor's commands, as a row of flat icon (or text) buttons
composed from [Button](../button/index.md) and grouped into [ButtonGroup](../button-group/index.md)
rails inside one [Toolbar](../toolbar/index.md). It is declared on its own and
bound to its editor, because a `.glimmer.go` file declares the toolbar before
the editor exists.

`NewEditorToolbar(ed)` returns a toolbar bound to `ed` (it reads
`ed.Flavor.Commands()` at construction); `NewUnboundEditorToolbar(id)` returns
one with no editor, which shows no commands until `SetEditor` binds it. Call
`Refresh` after swapping flavors.

**Use when:** an editor needs its formatting and history actions visible. It
is not a general action bar: for page-level actions use a ButtonGroup or a
Toolbar directly, and for app commands that belong beside the editor's own,
use `PrefixCommands` rather than a second toolbar.

## Variants

- **`Docked`** (default) — the resting look: a flat bar fused with the surface
  above its editor. It is the Toolbar's docked face, applied through the catalog.

`SetFloating(true)` switches the bar to the Toolbar's floating face (raised
tonal fill plus a discrete shadow) and returns an error for an unknown variant;
`SetFloating(false)` returns it to Docked. Neither is a separate variant of
EditorToolbar itself.

## Fields

No data Fields, Features or Style of its own: the catalog entry carries only
the variant, and everything visual comes from the Toolbar and Button variants it
composes. `PrefixCommands []Command` is the host-side field (not a catalog
field) for app-level commands; `Refresh` reads it.

## Signals

None of its own. Commands are closures (`Command.Apply`) run when their button
is clicked, not published signals. The buttons inside carry Button's own
signals.

## Keyboard

The toolbar binds no keys itself; it *shows* the flavor's shortcuts as tooltips
("Bold (Ctrl+B)") and enables/disables commands as the editor's state changes.
The actual key bindings live in the flavor's keymap, handled by the editor.

## What it shows

- Save (only when the editor has an `OnSave` handler), Undo and Redo always
  ride ahead of the flavor's commands, so every flavor gets the same baseline.
- A separator divides the app/editor group from history and history from the
  flavor's own runs.
- Toggle commands (Bold, H1) reflect their active state each tick with the
  selected fill; action commands (Save, Undo) grey out when unavailable.
- Runs held in one rail fold rightmost-first: runs of toggles only compact behind
  one icon slot, runs with an action among them spill trailing buttons into an
  overflow menu.
- The bar is at least `theme.EditorToolbarStyles.BarHeight` high, its buttons in
  the middle.

## Example

```go
ed := editors.NewEditorFromSource("notes", "# Title", editors.MarkdownFlavor{})
tb := editors.NewEditorToolbar(ed)
tb.PrefixCommands = []editors.Command{{
	Label: "Insert widget",
	Apply: func(e *editors.Editor) { insertWidget(e) },
}}
tb.Refresh()

root.AddChild(tb)
root.AddChild(ed)
```

## Screenshots

The variant generator writes the Docked page with its shot: [Docked](docked.md).
