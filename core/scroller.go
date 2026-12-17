package core

import "github.com/ricochet2200/glimmer/render"

// Scroller is the one scrolling seam the dispatcher's touch-pan classifier and
// every later scroll consumer agree on: a widget that can move its content by a
// whole-pixel delta. Offsets in glimmer are whole pixels, so the seam takes
// whole pixels; a fling keeps its fractional part above this interface.
//
// dx and dy are offset changes: positive dy moves the offset down (reveals
// later content), as ScrollState.OffsetY grows. at and p are in the widget's own
// coordinate space (the space of its Bounds and of MouseEvent.Pos).
//
// **invariant:** ScrollBy applies what it can of (dx, dy) and returns exactly
// the part it did not apply
// **invariant:** CanScroll(at, dx, dy) is true only when a touch that started
// at at may scroll this widget and ScrollBy(dx, dy) would move an offset
// **invariant:** ScrollBy(0, 0) returns (0, 0) and changes nothing (no
// relayout, no repaint), and CanScroll(at, 0, 0) is false
type Scroller interface {
	ScrollBy(dx, dy int) (restX, restY int)
	CanScroll(at render.Point, dx, dy int) bool
}

// ScrollbarHit is implemented by widgets that own a scrollbar hit region, so a
// touch that starts in the scrollbar reaches the widget's thumb-drag path at
// once instead of being held as a potential pan.
//
// p is in the widget's own coordinate space.
//
// **invariant:** InScrollbar is a pure query: it never starts a drag and never
// changes scroll state.
type ScrollbarHit interface {
	InScrollbar(p render.Point) bool
}
