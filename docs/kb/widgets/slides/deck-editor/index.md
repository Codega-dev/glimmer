# DeckEditor

Part of `slides/slideedit`: [overview and format](../index.md).

Edits a slide deck on the slides themselves. A filmstrip adds, reorders,
duplicates and deletes slides; the stage moves, resizes and turns callouts, zoom
regions and spotlights and crops the background; the inspector has the settings
of what is selected; the text of the selection, or the slide's speaker notes, is
edited under the stage.

The deck is its SlideScript text, and each edit changes only its own part of it.
The widget owns no document:

- `SetSource` shows a text, and `SubscribeEdited` reports each change as a
  replaced range (`Span`, `Text`). Apply it to the editor or store that owns the
  document, which brings undo, saving and co-editing. A drag is one change.
- `SetFlavor` sets what reads the text and loads pictures; `Refresh` draws them
  when they have come. `TextEditor` is the text field, to configure like any
  other editor.
- `SetGround` draws the slides on the window's surface instead of white: see
  [How a slide is drawn](../index.md#how-a-slide-is-drawn).
- `PicksPictures(true)` shows the buttons for choosing a picture.
  `SubscribePictureRequested` hears them; answer with `SetPicture`.
- `SetDeckFields` adds settings an application keeps with its decks.
- `Deck().Present(i)`, or `Present`, shows the deck full screen.
  `SubscribeLinkFollowed` hears the links clicked there.

**Keys on the stage:** arrows move what is selected, Delete removes it, Esc lets
go of it, Page Up and Page Down change the slide. Shift while turning snaps to
15°. In the filmstrip Alt with an arrow moves the slide and Delete asks before
deleting it.

**Variants:**

- [`Studio`](../../inputs/deck-editor/studio.md): filmstrip, stage and inspector
  beside each other; under one another where it is narrow.
