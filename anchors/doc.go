// Package anchors names the headings of a document, so that `#some-heading`
// means the same place to everything that reads it: the editor that scrolls
// there, the PDF that links there, a server that checks the link and an index
// that makes one.
//
// The rule is GitHub's, which Hugo's default is too.
//
// **invariant:** the package imports only the standard library, so a program
// that draws nothing can use it.
package anchors
