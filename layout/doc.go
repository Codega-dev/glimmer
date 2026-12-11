// Package layout provides composable layouts (vertical, horizontal, grid,
// flex, responsive) for glimmer widgets. Layouts implement core.Layout —
// they measure children and arrange them within an area; they do not own
// children except where explicitly noted (GridLayout exposes
// LayoutChildren).
//
// **invariant:** after a layout's Arrange returns, every child's Bounds starts
// inside the area passed to Arrange (after the layout's own InnerPadding is
// deducted) and is contained in it on the cross axis. On the main axis a
// child may run past the area's end only when the non-stretch children's
// natural sizes plus the stretch children's Hints.Min floors (and the
// spacing) exceed the area: only stretch children give up space, so the
// remainder overflows, and the host clips it (a non-scrolling Container) or
// scrolls it (OverflowY / OverflowX Auto). Containers and the dispatcher
// assume this; a layout that wants to translate children outside the area
// any other way must document the deviation on its type.
//
// **invariant:** under AlignStretch a child fills the available cross span up
// to its own Hints.Max on that axis (0 == unbounded); a child with a fixed
// cross size therefore keeps that size instead of being inflated to fill.
// AlignStart, AlignCenter, AlignEnd preserve the child's natural cross-axis
// size — stretch hints (StretchH/StretchV) on the cross axis are ignored
// under those alignments. Callers that want stretch on both axes must use
// AlignStretch.
//
// **invariant:** stretch weights (Hints.StretchH/StretchV) only apply to a
// layout's main axis, and they govern both directions there: distributeStretch
// hands leftover space to stretch slots only, and shrinkProportional takes a
// shortfall from stretch slots only (by natural size, floored at Hints.Min),
// so a non-stretch child never goes below its natural main-axis size.
// distributeStretch rounds remainder pixels to the heaviest remaining slot so
// leftover pixels are never silently lost.
//
// **invariant:** MinSize aggregates only the children's declared Hints.Min
// (never their natural size), so it never exceeds what Measure reports under
// the same children. It is the floor a stretch container may be squeezed to;
// below it, or whenever non-stretch children alone exceed the area, the
// layout overflows its area rather than shrinking a child past the minimum
// the child owns or a non-stretch child below its natural size.
package layout
