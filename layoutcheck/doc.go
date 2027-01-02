// Package layoutcheck finds rows whose items do not line up vertically.
//
// **invariant:** MisalignedRows reports only pairs of single-line items in a
// horizontal row whose alignment-box centres differ by more than 2px; it
// never reports multi-line text, stacked text, items taller than 64px,
// invisible widgets, or widgets on a diagram or graph canvas.
package layoutcheck
