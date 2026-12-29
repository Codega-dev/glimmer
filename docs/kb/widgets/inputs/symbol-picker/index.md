# SymbolPicker

Part of `editors` (catalog category `inputs`) — package overview: [../../editors/index.md](../../editors/index.md).

A panel to pick an emoji or an icon from: a search field, a tab for each of
Unicode's nine emoji groups and one for each icon set, a scrolling grid of the
open tab, and, on an icon tab, the colours an icon can have.

Variant: [Panel](panel.md).

**Use when:** a writer puts an emoji or an icon into a text. In an editor it is
there already: the markdown toolbar's **Emoji and icons** button opens it, see
[Editor — Emoji and icons](../../editors/editor/emoji-and-icons.md). Use the
widget itself where there is no editor, as for a reaction or the icon of a
folder:

```go
picker := editors.NewSymbolPicker("reaction")
popover := inputs.NewPopover("reaction-popover", button, picker)
picker.SubscribePicked(func(s editors.Symbol) {
	popover.Dismiss()
	react(s.Emoji) // or s.Address, for an icon
})
picker.SubscribeDismissed(popover.Dismiss)
popover.Show()
picker.FocusSearch()
```

## What it gives

`SubscribePicked` delivers a `Symbol`: its `Name`, and either `Emoji`, the text
of an emoji, or `Address`, the image address of an icon with its colour, as in
`icon:notes?color=info`.

## Icon sets

The theme's own icons are the first set. `SetIconSets` adds a host's, each a
name and its icons' names and addresses. `SetImageLoader` gives the pictures of
those addresses, as `MarkdownFlavor.OnLoadImage` does; an address it does not
answer is looked up in the theme's set, where an unknown name shows as the
missing-icon glyph.

## Searching

All of the words typed must be in the name, in any order; names with words that
start so come first. On an emoji tab the search goes through all groups; on an
icon tab through that set, where a space matches an underscore. The first match
is highlighted.

## Colours

The colours are the ones [an icon address can name](../../../glfm.md#icons), as
the theme draws them. The whole grid is drawn in the chosen one. `SetColor`
chooses one in code.

## Keyboard

| Key | In the search field | On the grid |
| --- | --- | --- |
| Arrow down | Goes to the grid | Next row |
| Arrow up | | Row before; from the first, back to the field |
| Arrow left, right | Moves in the text | Next, previous symbol |
| Home, End, Page Up, Page Down | | First, last, four rows up, down |
| Enter | Picks the highlighted match | Picks |
| Typing | Searches | Goes to the field and searches |
| Escape | `SubscribeDismissed` | `SubscribeDismissed` |

The colours are the next stop of Tab after the grid; the arrows choose there.

## Shots

| An emoji group | Icons in a colour |
| --- | --- |
| ![](../../../../shots/symbol-picker-emoji.png) | ![](../../../../shots/symbol-picker-icons.png) |

| A search | On a phone |
| --- | --- |
| ![](../../../../shots/symbol-picker-search.png) | ![](../../../../shots/symbol-picker-phone.png) |
