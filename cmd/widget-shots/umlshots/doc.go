// Package umlshots renders the uml Diagram's Figure variant for visual review:
// a read-only class diagram that fits the text width, with every method shown,
// abstract and static members, every relation end, cardinalities, notes, a
// package and a lollipop interface.
//
// The scenes are named uml-figure-*; a name that began with diagram- would
// join the diagram view's specimen group, whose scenes share one canvas.
//
// **invariant:** every scene builds its diagram fresh and arranges it with the
// Graph's own nested layout, so no scene shares state with another.
package umlshots
