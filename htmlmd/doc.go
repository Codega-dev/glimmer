// Package htmlmd writes the raw HTML of a markdown document as GLFM.
//
// glimmer draws no HTML: a tag in a document shows as its source. A document written for a
// web page often holds some, for a line break, a table, a picture's width or a video.
// [Rewrite] turns every element with a counterpart in GLFM into it (a <br> into a backslash
// break, a <table> into a pipe table, an <iframe> into an image address, which is a card),
// takes a tag that has none away and keeps what is inside, and says what was given up.
// docs/kb/html-to-glfm.md has the whole table.
//
// It works on text alone, needs no window, and knows no application: an application with
// elements of its own, such as an icon font's <span>, reads those in [Options.Element].
//
// **invariant:** nothing outside of HTML changes: the front matter, code, and every line
// without a tag come back byte for byte, and a document without HTML is returned as it is.
// **invariant:** a result has nothing left to rewrite: Rewrite(Rewrite(x)) is Rewrite(x),
// except where a tag that went stood between backticks or before an indented line, so that
// what was code is code no longer, or the other way round.
// **invariant:** no text a reader of the web page saw is lost. What is dropped (a comment, a
// script, a colour) is in the result's Changes.
package htmlmd
