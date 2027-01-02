# Editor — Paste and drop

## Formatted text

A clipboard adapter that implements `clipboard.HTMLReader` gives an editor the HTML form of what another program copied. The markdown flavors paste its headings, lists, quotes, tables, links and emphasis as their own blocks, as one step to undo. The host is told of the change once, when all of it is in. Styles, sizes and scripts are left out. With `clipboard.HTMLWriter`, a copy of several blocks puts HTML beside the text, so that other programs paste it formatted. An adapter with neither, and every other flavor, pastes plain text.

HTML can ask for far more than its length: a few characters make a hundred table cells. What would come out larger than an editor can hold (tens of thousands of cells or runs of text) is pasted as plain text, so that a paste is never lost and never stops the window.

**Ctrl+Shift+V** pastes the clipboard's text alone, without formatting, pictures or markup of any kind. On a Mac it is Cmd+Shift+V, as in browsers, or Cmd+Option+Shift+V, as in the system's own programs.

Pictures inside pasted HTML go to the host as any pasted image does: one that holds its data to `OnInsertImage`, one at another site to `ImageImporter`. See [images.md](images.md).

## For hosts

- `InsertBlocks` puts blocks of another document in at the caret, as a paste does.
- `ImageAddresses` lists the address of every image in the document, so a host finds those that still hold their data.
- `SettleImageAddress` gives an image the address where the host has stored it. It is no step of its own to undo.

## Dropping what is dragged in the window

`Editor.Drop` names the drag payloads a host takes and what each becomes in the text, in the editor's flavor. Its zero value takes none. A caret shows where the text would go, a drop is one step to undo, and a read-only editor takes nothing.

```go
ed.Drop = editors.DropSource{
    Types: []string{files.DragPayloadType},
    Source: func(payload any) string { return linksTo(payload) }, // "" refuses it
}
```

`Source` is asked while the payload is over the text, so it must not wait. Files from outside the window go to `OnInsertImage`; see [images.md](images.md). The drag itself is explained in [Drag and drop](../../../drag-and-drop.md).
