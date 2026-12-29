# LinkDialog

Part of `editors` (catalog category `inputs`) — package overview: [../../editors/index.md](../index.md).

The modal that edits one markdown link: its text, its target (with page
suggestions), and whether it exists at all. It is an overlay entry
(`Overlay: true`), so it paints in the top-most overlay layer only while shown
and palettes hide it. Hosts do not open it directly: `Editor.OpenLinkDialog`
binds it to the editor's selection and fills the fields.

**Use when:** a user edits a link inside an editor. For a standalone form field
of text use [TextInput](../text-input/index.md); for showing a clickable link
outside an editor use [Link](../../display/link/index.md).

## Variants

- **`Default`** (default) — the one look, as opened by `Editor.OpenLinkDialog`:
  title, body fields and the action band. It pins nothing; it names the form
  and anchors descendant styling, and its shot sweeps the Dialog presentation
  slots below.

## Fields

Grouped as the catalog groups them:

| Group | Name | Default | What it does |
|---|---|---|---|
| Fields | `Title` | "Insert link" | The dialog's title. |
| Features | `MaxWidthVariant` | `DialogMaxWidthNone` | The Dialog's MUI maxWidth variant: `DialogMaxWidthXS` … `DialogMaxWidthXL`. |
| Features | `Variant` | `DialogCentered` | The Dialog's presentation: `DialogCentered` / `DialogFullScreen` / `DialogAnchorTop` / `DialogAnchorBottom`. |
| Features | `Scrollable` | false | Scrolls tall body content instead of clipping it. |
| Features | `DismissOnBackdropClick` | false | Whether a backdrop click dismisses. |
| Features | `FullWidth` | false | Spans the available width. |
| Features | `HideBackdrop` | false | No scrim; use for a non-modal dialog floating over a live page. |
| Features | `BackdropBlur` | false | Softens the scrim with a stacked-alpha blur approximation. |
| Features | `MaxWidthPx` | 0 | Explicit max width in pixels (0 = from the variant). |
| Features | `Padding` | 24 | Body padding in pixels. |
| Style | `Fill` | unset | Dialog surface fill. |
| Style | `BackdropColor` | unset | Scrim colour. |

These are the Dialog's shared catalog specs (`dialogs.DialogCatalogFields`),
with the Title default overridden to "Insert link". The dialog's own content —
a notice line, the text and target fields, and Remove / Open / Cancel / Apply
buttons — is built by the widget, not declared as children.

## Signals

None. The catalog leaves Methods and Signals empty because the editor wires the
dialog in code: the buttons act on the editor's selection directly.

## Keyboard

Enter in either field is Apply: it takes the address as typed, whatever the open
list highlights. Down goes to the first suggestion and the arrow keys on from
there; Enter then picks that one and leaves the dialog open. Escape closes an open list and puts back the
address from before the typing; without a list, Escape and the backdrop dismiss
the dialog (the backdrop only when `DismissOnBackdropClick` is set). The target
field is a [ComboBox](../combo-box/index.md).

## Behaviour

- It edits exactly the range it was opened for; the fields' live values are
  read only at Apply / Remove / Open time, so a later caret move cannot
  retarget it.
- A target the host's link checker flags never blocks Apply.
- Open follows the link's destination at open time, not the (possibly edited)
  field.
- When the range held no link, Apply inserts one and is enabled as soon as a
  target is typed.
- The target is the text in the field, without spaces around it, whether or not a
  suggestion was picked.

## Example

```go
ed := editors.NewEditorFromSource("notes", "[glimmer](https://example.com)", editors.MarkdownFlavor{})
// OpenLinkDialog returns false (and opens nothing) when the selection can't
// hold a link or the editor has no laid-out size yet.
if ed.OpenLinkDialog() {
	// the dialog is now shown over the editor
}
```

## Screenshots

The variant generator writes the Default page with one shot per swept setting:
[Default](default.md).
