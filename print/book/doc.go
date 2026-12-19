// Package book composes a printed document around its pages: a cover, a
// contents list with page numbers that are links, and a running header and
// footer. It only arranges blocks; print paginates and draws them, and the
// pages themselves come from the caller, usually editors.PrintBlocks.
//
// Every colour, face and space comes from the active theme, normally one
// built by themes.Paper, so another theme is another look with no code.
//
// **invariant:** a Book holds no state between renders; the caller owns the
// active theme and the UI scale while it renders.
package book
