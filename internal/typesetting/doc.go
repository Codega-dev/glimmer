// Package typesetting is the one version probe for tests whose exact values
// depend on the go-text/typesetting release linked into the binary.
//
// glimmer measures and paints text with go-text/typesetting, and the release
// that is linked is not glimmer's choice alone: an Ebiten version requires its
// own, and Go's module selection takes the higher. Ebiten 2.9.9 (and the
// owner's fork built on it) brings v0.3.0; Ebiten 2.11.0-alpha and the fork's
// December 2026 build bring v0.3.5, which shapes the same fonts to different
// advances (the Body "Hamburgefonstiv" is 94 px at v0.3.0 and 97 px at
// v0.3.5). A test that pins a width, a rune offset, a picture hash or a size
// computed from them therefore has one exact expected value per release, and
// asks this package which release it is running on:
//
//	want := typesetting.Pick(map[string]int{"v0.3.0": 94, "v0.3.5": 97})
//
// Use Pick, not a tolerance: a tolerance would pass a wrong value on both
// releases. A release Pick has no value for fails the test with a message that
// names the release, so a new Ebiten shows up as one decision to make, not as
// a silent pass.
//
// The release is read from what it produces, not from a module list: a test
// binary carries no module list, and the advance of the Body "Hamburgefonstiv"
// is the quantity the pinned tests depend on. The package imports canvas, so
// a test in package canvas itself cannot use it.
//
// **invariant:** Version names a release only when the probe's advance is one
// that release is known to produce; Pick returns the value registered for
// exactly that release and panics for any other, never a nearest or a default
// one.
package typesetting
