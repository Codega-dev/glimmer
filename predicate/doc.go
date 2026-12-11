// Package predicate is the shared predicate model: one node type,
// one operator vocabulary, one typed evaluator, one plain-words
// renderer, one JSON codec — used by glimmer's filter/format/validate
// UI and omni's guard enforcement alike.
//
// **invariant:** evaluation is pure: the same node over the same
// resolver values yields the same verdict, with no I/O, no clock, and
// no global state. Anything time- or store-dependent arrives already
// resolved through the Resolver.
package predicate
