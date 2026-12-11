// Package render holds glimmer's low-level rendering primitives: geometry
// types, font faces, style data, and the drawing helpers shared across all
// widget subpackages. It is internal to the module — only code under
// github.com/ricochet2200/glimmer/ may import it — but every glimmer widget subpackage
// (containers, inputs, display, ...) depends on it for chrome rendering and
// text measurement.
//
// The package deliberately holds no Widget-level concepts. Widget, BaseWidget,
// Theme, and the dispatcher live in package glimmer, which imports this
// package for rendering primitives.
//
// **invariant:** render holds no Widget-level concepts and imports no widget
// package, so every widget package may depend on it without a cycle.
// **invariant:** geometry and colour values are plain data; a Style is never
// mutated after a theme hands it out.
package render
