# Editor — Paste and drop

## Formatted text

A clipboard adapter that implements `clipboard.HTMLReader` gives an editor the HTML form of what another program copied. The markdown flavors paste its headings, lists, quotes, tables, links and emphasis as their own blocks, as one step to undo. Styles, sizes and scripts are left out. With `clipboard.HTMLWriter`, a copy of several blocks puts HTML beside the text, so that other programs paste it formatted. An adapter with neither, and every other flavor, pastes plain text.

Pictures inside pasted HTML go to the host as any pasted image does: one that holds its data to `OnInsertImage`, one at another site to `ImageImporter`. See [images.md](images.md).

## For hosts

- `InsertBlocks` puts blocks of another document in at the caret, as a paste does.
- `ImageAddresses` lists the address of every image in the document, so a host finds those that still hold their data.
- `SettleImageAddress` gives an image the address where the host has stored it. It is no step of its own to undo.
