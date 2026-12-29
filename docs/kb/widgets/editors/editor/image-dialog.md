# Editor — Image dialog

The image dialog edits one image embed in place: its alt text, file name,
location and width, applied as one undo step. It is a screen-level modal opened
from the editor, not a child of it.

## Opening it

- **Double-click an image** in an editable editor. A double-click on any other
  content still selects the word.
- **The Image toolbar command** when an image embed is selected: it edits that
  image. With no image selected it inserts one from a
  [chosen file](images.md#choosing-a-file).

`OpenImageDialog(nodeID) bool` is the programmatic entry point. It returns
false and opens nothing when the editor is read-only, `nodeID` does not name an
image embed (`Kind() == "image"`), or the editor has no laid-out size yet to
place the modal against.

The dialog is `Editor.imageDialog` while it is open (nil otherwise), which is
what tests drive.

## The fields

| Field | Id suffix | Rules |
|---|---|---|
| Notice | `.notice` | Hidden unless the image needs fixing; then the first applicable case's severity and body (see [Fixing an image](#fixing-an-image)) |
| Address | `.address` | Hidden unless the address has a scheme. Shows the address; a `data:` address as its first 40 characters plus `…`. |
| Alt text | `.alt` | Free text. |
| File name | `.name` | Hidden when the address has a scheme. Must be non-empty, contain no `/`, `\` or NUL, not be `.` or `..`, and keep the image's current extension (compared lower-cased). Enabled only when the host is set and says the image is renamable. |
| Location | `.folder` | Hidden when the address has a scheme or when there is no host. A single-select `ComboBox` over the host's `ImageFolders()`, selecting the folder whose prefix matches the image's. When none matches, an extra first option labelled with the folder (`./` for "") is added and selected. Same enabled rule as the file name. |
| Width (px) | `.width` | Empty, or `1`–`10000` written without a leading zero. Shows the width of a size title (`image-size-title`'s grammar, `width=N height=M`); an empty title shows nothing; any other title is hover text, so the field is disabled with the helper text `This image's title is hover text, so it has no width.` instead of being overwritten. |

A locked file name or location carries the helper text `Only an image that
hasn't been saved yet can be renamed.`

Validation shows through `SetErrorText` and disables Apply while it fails.

## `ImageDialogHost`

The host answers three questions, all from memory:

```go
type ImageDialogHost interface {
	ImageFolders() []ImageFolder          // Label + Prefix, in display order
	ImageRenamable(url string) bool      // bytes not stored under this name yet
	ImageMissing(url string) bool        // nothing loads from this address
}
```

`ImageFolder` is `{Label, Prefix string}`: `{"This page", "images/"}`,
`{"Shared", "/images/"}`. glimmer knows no folder names of its own.

**invariant:** every method is called on the UI goroutine and answers from
memory without blocking; a host that must read storage decides first and answers
here from what it already knows.

No host means no location field and no renaming; the dialog still edits alt
text and width.

A host that stores only some formats adds `ImageFormats() []string` (the
optional `ImageFormatHost`), such as `[]string{"png", "jpg"}`. The pickers behind
Insert Image and Replace then offer those files and nothing else, and a pasted or
dropped image of another format never reaches `OnInsertImage`. `jpg` and
`jpeg` each stand for both. A host without the method, or one that names none, takes every format
the editor knows, and its pickers keep the "All Files" choice.

## The address-changed event

Applying a new address publishes `ImageAddressChangedEvent{NodeID, Old, New}`
on the editor's `core.Publisher`; subscribe with
`SubscribeImageAddressChanged(fn) func()`.

The dialog writes attrs only. What a rename means for stored bytes (move the
file, re-key the object) is the host's decision, made in reaction to this
event. It is not published for an unchanged address.

## One undo step

Apply writes `alt`, `url` and `title` (in that order, only the ones that
changed) inside one undo group, so a single undo restores the whole edit and a
redo reapplies it. An Apply that changed nothing records no op and no undo
entry. The new title is `formatImageSizeTitle(width, height)` with the height
kept from the old size title; a title that is hover text is left alone.

The image redraws through `OnLoadImage` after Apply, undo and redo alike:
`syncEmbedRenderers` pushes the embed's new `url`/`alt` into the image renderer
and drops its cached picture.

Cancel, Escape and a click on the scrim close it with no change.

## Fixing an image

The notice takes the first case that applies to the image's address, and its
action button is offered only when the seam that performs the repair is wired.
Each repair is one undo step that sets the `url` attr, publishes
`ImageAddressChangedEvent` and refills the dialog's fields from the new
address.

| Address | Severity | Body | Action (`ActionLabel`) |
|---|---|---|---|
| a `data:` address `parseImageDataURI` accepts | `NoticeInfo` | `This image is stored inside the page.` | `Store as a file` when `OnInsertImage` is set — it calls `OnInsertImage(data, ext)`; an error turns the body into `Couldn't store the image: <err>` with `Severity` `NoticeError` |
| an `http://` or `https://` address | `NoticeWarning` | `This image is on another site, so it may not show for other readers.` | `Import a copy` when `ImageImporter` is set — it calls `ImportImage(url, done)`; the import is asynchronous, so the stored address is applied only while the image still exists in the document, and an error turns the body into `Couldn't import the image: <err>` |
| the host's `ImageMissing(url)` true | `NoticeError` | `No image at <url>.` | `Replace…` when `OnInsertImage` is set — it opens the same file picker as the Insert Image command, and the picked file's bytes go to `OnInsertImage`; the answered address replaces the image's |

A failed repair stays visible: the notice body turns into the error and the
action button drops, so the failed repair cannot be repeated from the dialog.
