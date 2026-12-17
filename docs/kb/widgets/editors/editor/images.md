# Editor — Images

Images are embed nodes with `kind="image"` whose `url`, `alt` and `title` live in attrs, so they survive serialization and replay.

## Image bytes go to the host

`OnInsertImage` receives the bytes of an image the user supplies and returns the address to embed. It is called for:

- a clipboard image (`OnClipboardImage` supplies its bytes and extension);
- a file picked in the Insert Image picker;
- a pasted base64 image data address, bare (`data:image/png;base64,…`) or as a lone markdown image (`![alt](data:image/png;base64,… "title")`).

The supported formats are the riki wiki's upload set: png, jpg, jpeg, gif, webp, bmp, svg, avif and ico. A data address's media type maps to an extension: `image/png` → png, `image/jpeg` and `image/jpg` → jpg, `image/gif` → gif, `image/webp` → webp, `image/svg+xml` → svg, `image/bmp` → bmp, `image/avif` → avif, and `image/x-icon` and `image/vnd.microsoft.icon` → ico.

A picked or pasted image larger than 64 MiB is refused before `OnInsertImage` sees it; the host applies its own lower limit. When `OnInsertImage` is nil the picker embeds the picked path directly and a pasted data address is pasted as text. Other pasted image markdown — a web address, a non-base64 data address, or an unsupported media type — is pasted as text.

When a host saves an image under a different name than the address it first returned, `ReplaceImageAddress(old, new)` rewrites every image whose `url` is exactly `old` to `new` in one undo group.
