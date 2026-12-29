# Editor — Images

Images are embed nodes with `kind="image"` whose `url`, `alt` and `title` live in attrs, so they survive serialization and replay.

## Size

One pixel of the file is one pixel of the page, at UI scale 1. An image size title (`"width=300"`, `"height=80"`, or both; see [glfm.md](../../../glfm.md)) gives the image a size of its own. No image is wider than the text it stands in, in a list or a quote too: a wider one is scaled down with its proportions kept, and grows again with the window.

## What cannot be drawn is a card

An image with no picture to show (`OnLoadImage` is unset or answered nil, also while the host still fetches it) is a card in its place: the alt text, the host and path of its address, and an icon that tells a picture from a page. The address on a card is always the one the card opens: that of a linked picture is the link's, and one without a host is shown whole (`https:name.example`). A control or direction character shows percent-encoded in an address and not at all in a title. An HTML block that is nothing but frames (`<iframe>`, with or without `<div>`s and comments around them) is a card for each, titled by its `title` or `name`. Beside other text a card is one line high. Any other HTML shows as its source, wrapped to the text.

A card whose address is `http` or `https`, or that stands in for a linked picture, opens it like a link: a reader clicks it, or reaches it with Tab and presses Enter or Space; a writer's click selects it and Ctrl/Cmd+click opens it. What is opened, and what `OnLoadImage` is asked for, is the address with its escapes and character references read (`&amp;` is `&`). The document text is not changed by any of this.

## Image bytes go to the host

`OnInsertImage` receives the bytes of an image the user supplies and returns the address to embed. It is called for:

- a clipboard image (`OnClipboardImage` supplies its bytes and extension);
- a file [chosen](#choosing-a-file) with the Image button, or with Replace… in the image dialog;
- a pasted base64 image data address, bare (`data:image/png;base64,…`) or as a lone markdown image (`![alt](data:image/png;base64,… "title")`).

The supported formats are the riki wiki's upload set: png, jpg, jpeg, gif, webp, bmp, svg, avif and ico. A data address's media type maps to an extension: `image/png` → png, `image/jpeg` and `image/jpg` → jpg, `image/gif` → gif, `image/webp` → webp, `image/svg+xml` → svg, `image/bmp` → bmp, `image/avif` → avif, and `image/x-icon` and `image/vnd.microsoft.icon` → ico.

A picked or pasted image larger than 64 MiB is refused before `OnInsertImage` sees it; the host applies its own lower limit. When `OnInsertImage` is nil glimmer's own picker embeds the picked path directly and a pasted data address is pasted as text. Other pasted image markdown — a web address, a non-base64 data address, or an unsupported media type — is pasted as text.

When a host saves an image under a different name than the address it first returned, `ReplaceImageAddress(old, new)` rewrites every image whose `url` is exactly `old` to `new` in one undo group.

## Choosing a file

The Image button and Replace… ask with the platform's file chooser where one is installed ([Asking for files](../../../events-and-dispatch.md#asking-for-files)): in a browser its own, which offers the formats above, or those the host stores ([`ImageFormatHost`](image-dialog.md#imagedialoghost)). The chosen file goes to `OnInsertImage` in the editor's next `Update`, and the image it answers stands after the block the caret is in. Focus stays in the document. A file larger than 64 MiB is not read. Cancelling changes nothing.

A chooser gives bytes and never a path, so where one is installed and `OnInsertImage` is nil, the Image button is off unless an image is selected, which it edits.

Without a chooser, as on the desktop, they show [`files.OpenFileDialog`](../../files/open-file-dialog/index.md).

## Dropping files

A drop of image files onto the editor inserts each as its own image block after the block under the pointer, in the order the files arrived, as one undo step. A file that is not an image, is of a format the host does not store ([`ImageFormatHost`](image-dialog.md#imagedialoghost)), carries an error, or is refused by the host is skipped. A drop with no usable image file is left unhandled so it can bubble up to an ancestor. Requires `OnInsertImage` to be wired and an editable editor.

## Auto-open after one image lands

When a paste or a drop leaves exactly one new image in the document — a clipboard image paste, a file picked in the Insert Image picker, or a drop that inserted exactly one image — the [image dialog](image-dialog.md) opens on it, so the writer can name the file and fill the alt text right away. A paste or drop carrying several images opens nothing. The dialog only opens when the editor is part of a page: a bare editor with no parent opens nothing.

## Images from another site

`ImageImporter` is the host seam for an image whose address lives on another site: glimmer never fetches it, it hands the address to the host and embeds the stored address the host answers with. A pasted markdown image (`![alt](https://… "title")`) whose address starts with `http://` or `https://` (any case) is imported this way when `ImageImporter` is non-nil; the image appears only after the host answers with a non-empty stored address. A failed import, or an empty answer, inserts nothing and leaves the document and selection as they were. With no importer, or for a bare URL pasted as text, the markdown pastes as text. The import runs asynchronously and does not block the UI goroutine.
