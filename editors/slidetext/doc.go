// Package slidetext edits SlideScript decks (".ss" files) as text.
//
// [Flavor] shows the source line by line, coloured, with what [slidescript.Check]
// finds as diagnostics. Importing the package makes editors.FlavorKindSlides
// build it, which is otherwise plain text; it is a package of its own so that an
// app without decks does not carry their parser.
//
// To draw a deck rather than its source, see package slides.
//
// **invariant:** the document's text is the source, byte for byte: the flavor
// never writes anything of its own.
package slidetext
