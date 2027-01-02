# Editor — Emoji and icons

The markdown toolbar's **Emoji and icons** button, the last of the insert group,
opens a [SymbolPicker](../../inputs/symbol-picker/index.md) under the button.
What is picked goes in at the caret, or in the place of the selection, as one
undo step. The picker then closes and typing goes on after what went in. Escape
and a click outside close it and insert nothing.

![](../../../../shots/symbol-picker-icons.png)

- **An emoji is text.** It takes the marks around it, and while suggesting it is
  a suggestion, as typing is.
- **An icon is an image inside the line**, written `![notes](icon:notes?color=info)`,
  also in the middle of a word, a bold run or a link. The address holds a colour
  only when one was chosen; see [Icons](../../../glfm.md#icons) for the colours.
  An image carries no suggestion, so an icon goes in directly while suggesting.

The button is disabled in a code block and in a read-only editor.

## Without the button

A toolbar shows what its editor's flavor answers in `Commands()`. A host with its own
idea of the buttons embeds the flavor and answers others, for this button as for any:

```go
type noteFlavor struct{ editors.MarkdownFlavor }

func (f noteFlavor) Commands() []editors.Command {
	return slices.DeleteFunc(f.MarkdownFlavor.Commands(), func(c editors.Command) bool {
		return c.Label == "Emoji and icons"
	})
}
```

## In code

`OpenSymbolPicker(anchor)` opens the picker under a widget, or beneath the caret
with a nil anchor, as from a key binding. `InsertSymbol` puts a `Symbol` in
without the picker, and `CanInsertSymbol` tells where that is refused.
`CloseSymbolPicker` closes it.

A flavor's own command that opens a popup under its button sets
`Command.ApplyAt`, which gets the button that was clicked.

## A host's icons

`MarkdownFlavor.IconSets` gives sets to show after the theme's own:

```go
flavor := editors.MarkdownFlavor{
	IconSets: func() []editors.IconSet {
		return []editors.IconSet{{Name: "Brand", Icons: []editors.Icon{
			{Name: "logo", Address: "icon:brand/logo"},
		}}}
	},
	OnLoadImage: loadImage, // answers icon:brand/logo with its picture
}
```

The function is asked each time the picker opens. An address goes into the
document as it is given, with the chosen colour added when it starts with
`icon:` and has no query of its own. It is drawn as any image is: `OnLoadImage`
has its picture, or the theme its glyph. A host that also sets
`MarkdownFlavor.IconLookup` should have it know the same addresses, or the
unknown-icon rule flags what the picker put in.
