// Package catalogsnapshot is a pure-data mirror of the glimmer widget
// catalog's static identity — the Name, Category, and Summary of every
// registered widget — carrying none of the widget packages' imports and so
// none of Ebiten's cgo. Headless, cross-platform consumers that only need to
// enumerate widgets without rendering (documentation generators, invariant
// extractors, the mci server on Linux) import this instead of
// catalog plus the widget packages, which would drag in the GL/X11
// cgo stack.
//
// The data is generated, not hand-maintained: cmd/catalogsnapshot-gen
// imports the real catalog and every widget package, calls catalog.All(),
// and writes snapshot_gen.go. A drift test in that command fails CI whenever
// the committed snapshot no longer matches the live catalog, so the two
// cannot silently diverge — the same "go generate + CI drift check" gate the
// project prefers over hand-maintained aggregation lists.
//
// **invariant:** Entries mirrors catalog.All() for the fields Entry carries,
// in the same (Name-sorted) order; cmd/catalogsnapshot-gen's drift test is
// the enforcement gate.
package catalogsnapshot
