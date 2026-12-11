// Package core defines glimmer's widget contract: the Widget interface,
// BaseWidget skeleton, Layout interface, SizeHints, alignment enums, and
// event types. Every widget subpackage depends on it; core itself depends
// only on render and theme.
//
// **invariant:** Widget.Bounds() is meaningful only after Layout has been
// called on the widget. Before Layout, Bounds() returns the zero rect.
//
// **invariant:** Children() returns child widgets in render order — earlier
// entries are drawn first (back), later entries last (front). Hit-testers
// walk in reverse to honour visual stacking.
//
// **invariant:** A widget that translates its children outside its own
// bounds (notably inputs.ScrollArea) is responsible for clipping draws
// and any hit-tester that descends into it MUST consult the widget's own
// bounds before recursing into children. core does not enforce this — it
// is the dispatcher's contract.
//
// **invariant:** any change to what a widget paints moves FrameGeneration,
// through Repaint / RepaintSelf / SetBounds / SetVisible /
// SetEnabled / the child-list methods, or MarkFrameDirty. Hosts skip drawing
// and laying out frames in which it did not move (see frame.go).
package core
