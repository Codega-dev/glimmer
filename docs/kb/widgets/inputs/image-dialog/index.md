# ImageDialog

`ImageDialog` is the modal that edits one image embed in place: its alt text,
file name, location and width, applied as one undo step. The dialog's full
document-model behaviour — opening rules, field validation, the host seam,
the repair notice and the undo grouping — is documented on
[Editor — Image dialog](../editors/editor/image-dialog.md); this page is the
widget's catalog view.

It is an `Overlay`: it paints in the top-most overlay layer only while shown,
so palettes hide it and hosts open it in code with
`Editor.OpenImageDialog`, which binds it to one image embed.

## Fields

The catalog entry lists the `Dialog`'s own `Title` field (and the presentation
the `Features` and `Style` lists declare) plus the four values the dialog edits,
each reading and writing through the widget's exported accessor so a saved page
and a designer's edit agree (catalog-save-access):

| Field | Type | What it is |
|---|---|---|
| `Title` | string | The dialog's title. `NewImageDialog` seeds it `"Image"`. |
| `AltText` | string | The alt text field's value, applied to the image's alt attr on Apply. `OpenImageDialog` seeds it from the image's own alt. |
| `FileName` | string | The file name field's value, joined onto the location to form the image's new address. Hidden when the address carries a scheme. |
| `Location` | string | The address prefix the file name is joined onto — an `ImageFolder`'s `Prefix`. A prefix no offered folder carries reads back empty: `fillFolders` offers only the host's folders plus the image's own. Hidden when the address carries a scheme or the editor has no `ImageDialogHost`. |
| `WidthPx` | int | The width field's value, written to the image's size title on Apply. `0` clears it; a title that is hover text disables the field instead of being overwritten. |

Setters: `SetAltText(string)`, `SetFileName(string)`, `SetLocation(string)`
and `SetWidthPx(int)`; getters `AltText()`, `FileName()`, `Location()` and
`WidthPx()`. The setters write the fields, not the image: nothing reaches the
document until the designer (or `OpenImageDialog`'s Apply) applies them.

## Signals and methods

| Name | Shape | When it fires |
|---|---|---|
| `Dismissed` | `func()` | The dialog is hidden — Cancel, Escape, a scrim click or `Close`. |
| `ImageAddressChanged` | `func(ImageAddressChangedEvent)` | An Apply or a repair moves the image to a new address. The dialog forwards the editor's publisher; a bare `NewImageDialog` with no editor publishes nothing. |

Methods `Open` and `Close` show and dismiss the dialog; `Open` is nullary and
wires from a `Button`'s Clicked like any other dialog.

## Construction

```go
dlg := editors.NewImageDialog("image-dialog")
dlg.SubscribeImageAddressChanged(func(e editors.ImageAddressChangedEvent) {
	log.Printf("image %s moved %s -> %s", e.NodeID, e.Old, e.New)
})
```

A dialog placed by a designer with no editor edits its own field values and
nothing else: `fill`, the editor's address-changed publisher and the repair
seams all live behind `OpenImageDialog(nodeID)`, which returns false and opens
nothing when the editor is read-only or the node is not an image embed.

## Variants

One built-in variant, `Default`: the dialog as `Editor.OpenImageDialog` opens
it — the condition notice, the address / alt text / file name / location /
width fields, and the Cancel and Apply band. The dialog's shape is not a host
choice here, so the variant only names the look the inspector can reach (Fill,
BackdropColor).