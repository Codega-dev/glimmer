// Package diagramshots renders the diagram view's building blocks for visual
// review: every node shape, the label forms (line breaks, bold, italic, sub and
// superscript, links, markdown wrapping) and the theme defaults beside a
// diagram's own raw style colours.
//
// **invariant:** every scene builds its widget fresh from diagram/view's
// specimens, so no scene shares state with another.
package diagramshots
