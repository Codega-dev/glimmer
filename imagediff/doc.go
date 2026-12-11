// Package imagediff compares two rendered images pixel-for-pixel and reports
// what changed — a change *detector*, deliberately not a verdict. It is the
// deterministic first layer of the visual conformance sweep: a golden is a
// tripwire, so Compare answers "did this region move, and by how much", and a
// later layer (requirements + AI judgment) decides whether a change is a
// regression, an improvement, or noise.
//
// The package is pure std-image (no ebiten, no cgo, no testing), so it runs in
// the same headless CPU-render path the shot tools use. testutil's
// AssertGoldenPNG delegates here so the pixel-compare has one implementation.
//
// **invariant:** Compare never panics on mismatched sizes — a dimension change
// sets Report.SizeMismatch and returns without a pixel walk (there is no
// meaningful per-pixel diff between differently-sized images).
package imagediff
