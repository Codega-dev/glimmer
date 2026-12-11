// Package testutil supplies shared test helpers for glimmer packages: minimal
// widget fakes (FakeLeaf, FakeContainer) and invariant assertions
// (AssertBoundsContainment, AssertHitTestProperty) used by package-level
// invariant tests across the framework.
//
// The package deliberately holds no production code. It is imported only from
// _test.go files. Per the convention in CLAUDE.md, packages add invariant
// tests using these helpers when their package-level invariants concern
// widget tree shape or hit-test consistency.
//
// **invariant:** none — see individual exported symbols.
package testutil
