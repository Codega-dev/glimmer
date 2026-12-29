// Package htmlmd writes the raw HTML of a markdown document as GLFM.
//
// glimmer draws no HTML: a tag in a document shows as its source. A document written for a
// web page often holds some, for a line break, a table, a picture's width or a video.
// [Rewrite] turns every element with a counterpart in GLFM into it (a <br> into a backslash
// break, a <table> into a pipe table, an <iframe> into an image address, which is a card),
// takes a tag that has none away and keeps what is inside, and says what was given up.
// docs/kb/html-to-glfm.md has the whole table.
//
// It has a reader of HTML of its own, beside the one that [editors.MarkdownFromHTML] pastes a
// page with. That one reads a whole page with a browser's parser, which builds a tree and
// forgets the text it came from. Here the tags stand in markdown: what is around them has to
// come back byte for byte, "<your name>" is no element, and markdown says where a block of
// HTML ends. So this package finds the tags in the text and keeps their places.
//
// The work grows with the length of the document, malformed markup included: elements that
// nothing closes, tables of joined cells and elements nested without end are all followed only
// so far.
//
// It works on text alone, needs no window, and knows no application: an application with
// elements of its own, such as an icon font's <span>, reads those in [Options.Element].
//
// **invariant:** nothing outside of HTML changes: the front matter, code, and every line
// without a tag come back byte for byte, and a document without HTML is returned as it is.
// **invariant:** running it again on its result is safe, and changes nothing where the HTML
// was well formed and the text around it is not read another way without it. It may change
// something where a tag that went stood between backticks or before an indented line, so that
// what was code is code no longer, and in broken markup, such as a stray </a> before a comment
// that never ends: a tag is what markdown takes for one, and that depends on the text next to
// it.
// **invariant:** no text a reader of the web page saw is lost. What is dropped (a comment, a
// script, a colour) is in the result's Changes.
package htmlmd
