// Package glimmer exists so cross-cutting tests (e.g. the conformance gate)
// can declare `package glimmer_test` and scan the glimmer/ tree. It holds no
// code of its own — every widget, layout, theme, and runtime type lives in a
// subpackage; see docs/kb/architecture.md for how they fit together.
//
// **invariant:** this package declares nothing but its package clause, so no
// consumer can import behaviour from it; tree-wide tests are its only content.
package glimmer
