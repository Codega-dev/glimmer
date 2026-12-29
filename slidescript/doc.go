// Package slidescript reads and edits markdown slide decks (".ss" files).
//
// A deck is split on lines that are exactly "---": one YAML block for the deck,
// then per slide an optional YAML block and a markdown body. Inside a body,
// "||" lines start columns and ":::node", ":::region" and ":::spotlight" fences
// place overlays. A background image can be cropped without touching the file.
//
// The format follows a markdown slide format that was already in use, so that decks
// written in it open as they are. Its blocks, settings, columns, boxes and file
// extension are taken from there, and so are its rules for text that is not quite
// right: a box that is never closed is text, a slide without text is none. It differs
// where that format leaned on a browser. There is no HTML: a tag is text, and an icon
// is a picture with an icon: address. A place or a size is a percentage or a number of
// canvas units, not any CSS length. And [Check] tells an author what was not
// understood.
//
// The common markdown slide formats would not do: they place things on a slide with
// HTML and CSS, which glimmer's markdown does not have.
//
// The package is pure text: [Parse] gives the model to draw from, [Locate] the
// byte ranges of its parts, and the edit functions splice the source. Drawing
// the markdown of a lead, column or node is the caller's job.
//
// **invariant:** the parser and the locator share one block walk and one fence
// scan, so slide, column and element indices always agree.
// **invariant:** an edit changes only its own part of the source; all bytes
// outside it are identical.
// **invariant:** every offset is a byte offset into the source it was located
// on; no offset ends between the "\r" and "\n" of a line end.
package slidescript
