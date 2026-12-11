package inputs

import "github.com/ricochet2200/glimmer/core"

// RevealChild scrolls a clipping container just far enough that child's
// bounds fall inside the viewport — the scroll-into-view leg of
// navigation. A child that fits scrolls by the nearest edge; an oversized
// one aligns its top-left so the start stays visible. A non-clipping
// container shows every child by construction and returns true without scrolling. Scrolling publishes no signal; the
// offset is the state. It reports false for widgets outside the container,
// and true (without scrolling) before the first layout, when neither the
// viewport nor the child has bounds yet.
func (c *Container) RevealChild(child core.Widget) bool {
	if child == nil {
		return false
	}
	self := core.Widget(c)
	found := false
	for cur := child; cur != nil; cur = cur.Parent() {
		if sameWidget(cur, self) {
			found = true
			break
		}
	}
	if !found {
		return false
	}
	if !c.absorbsAny() {
		return true
	}
	cb := child.Bounds()
	if cb.IsEmpty() {
		return true
	}
	vp := c.scroll.viewport
	if vp.IsEmpty() {
		vp = c.Bounds()
		if vp.IsEmpty() {
			return true
		}
	}
	dx, dy := 0, 0
	if cb.W <= vp.W {
		// The child fits: shift the nearest edge in, leaving the rest alone.
		if cb.X < vp.X {
			dx = cb.X - vp.X
		} else if cb.Right() > vp.Right() {
			dx = cb.Right() - vp.Right()
		}
	} else if cb.X != vp.X {
		// Oversized children never fit; align the start edge so the top-left
		// stays visible rather than chasing the far edge off-screen.
		dx = cb.X - vp.X
	}
	if cb.H <= vp.H {
		if cb.Y < vp.Y {
			dy = cb.Y - vp.Y
		} else if cb.Bottom() > vp.Bottom() {
			dy = cb.Bottom() - vp.Bottom()
		}
	} else if cb.Y != vp.Y {
		dy = cb.Y - vp.Y
	}
	if dx != 0 || dy != 0 {
		// ScrollTo clamps to the scrollable range and re-arranges, so an
		// oversized child aligns its top-left rather than overshooting.
		c.ScrollTo(c.scroll.OffsetX+dx, c.scroll.OffsetY+dy)
	}
	return true
}

var _ core.Revealer = (*Container)(nil)
