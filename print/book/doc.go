// Package book composes a printed document around its pages: a cover with the
// brand it belongs to, a contents list with page numbers that are links, on the
// cover when it is short, numbers for the sections, and a running header and
// footer. It only arranges blocks; print paginates and draws them, and the
// pages themselves come from the caller, usually editors.PrintBlocks.
//
// Every face and space comes from the active theme, normally one built by
// themes.Paper, and so does every colour but the two a Brand may give, so
// another theme is another look with no code. Text keeps the contrast it needs
// on whatever colour the cover has.
//
// **invariant:** a Book holds no state between renders; the caller owns the
// active theme and the UI scale while it renders.
package book
