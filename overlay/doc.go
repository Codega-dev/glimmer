// Package overlay provides the Overlay and DismissibleOverlay interfaces and
// the package-level PushOverlay / PopOverlay helpers that register surfaces
// drawn above the main widget tree.
//
// Overlays are paint-only by default. An overlay that implements HitTestable
// also participates in input routing, above the main tree.
//
// **invariant:** none — see individual exported symbols.
package overlay
