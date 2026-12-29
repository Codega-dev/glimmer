// Package slideedit edits a slide deck on the slides themselves: a stage where
// callouts, zoom regions and spotlights are dragged, resized and turned and the
// background picture is cropped, a filmstrip to add, reorder and delete slides,
// and an inspector for what is selected.
//
// The deck is its SlideScript text. Every edit changes only its own part of it,
// so what an author wrote by hand stays as it was, and DeckEditor reports each
// change as a replaced range: a host applies it to the text editor that owns the
// document, with its undo, saving and co-editing.
//
// **invariant:** the deck changes only through slidescript's edits of the text,
// and every one of them is reported.
//
// It is a package of its own so an app that only shows decks does not link it.
package slideedit
