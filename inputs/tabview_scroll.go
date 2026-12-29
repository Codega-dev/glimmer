package inputs

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TabView is a touch-scroll target: the dispatcher's pan classifier finds it
// through core.Scroller, and the strip answers only for touches on itself.
var _ core.Scroller = (*TabView)(nil)

// scrollStep is one click/wheel of strip travel: the active tab's extent
// along the scroll axis when measured (width horizontal, height vertical),
// else a 32px fallback.
func (tv *TabView) scrollStep() int {
	if active := tv.group.Active(); active >= 0 && !tv.tabHiddenAt(active) {
		if btn := tv.group.Button(active); btn != nil {
			if tv.Vertical {
				if btn.Bounds().H > 0 {
					return btn.Bounds().H
				}
			} else if btn.Bounds().W > 0 {
				return btn.Bounds().W
			}
		}
	}
	return 32
}

// scrollArrowSlots returns the chevron hit rects for an overflowing strip,
// or ok=false. Horizontal strips return the left/right slots (the right
// slot sits left of the host "+" reservation when the add button is
// shown, so the two never overlap). Vertical rails return the top/bottom
// slots in the same (first, second) positions: the top slot sits at the
// rail's top edge and the bottom slot sits just above the "+" reservation
// (or the rail's bottom edge when the button is off), so the two never
// overlap. Shared by Draw and the click handler so the painted arrows are
// the clickable ones.
//
// Both slots are always returned while the strip overflows; whether either
// is live is a separate question — see scrollArrowFirstActive /
// scrollArrowSecondActive. An edge with nothing left to scroll toward paints
// no arrow, reserves no clip, and lets clicks fall through to the tab
// beneath (MUI scrollButtons="auto"), so a rail at rest never clips its
// first row under a dimmed chevron.
func (tv *TabView) scrollArrowSlots() (first, second render.Rect, ok bool) {
	b := tv.Bounds()
	if tv.Vertical {
		if tv.stripMaxScrollY <= 0 {
			return render.Rect{}, render.Rect{}, false
		}
		railW := tv.effectiveRailWidth()
		top := render.Rect{X: b.X, Y: b.Y, W: railW, H: scrollArrowSlot()}
		_, viewportBottom := tv.railViewport()
		bottom := render.Rect{X: b.X, Y: viewportBottom - scrollArrowSlot(), W: railW, H: scrollArrowSlot()}
		return top, bottom, true
	}
	if tv.stripMaxScroll <= 0 {
		return render.Rect{}, render.Rect{}, false
	}
	add := tv.stripEndReserve()
	return render.Rect{X: b.X, Y: b.Y, W: scrollArrowSlot(), H: tv.StripHeight},
		render.Rect{X: b.Right() - add - scrollArrowSlot(), Y: b.Y, W: scrollArrowSlot(), H: tv.StripHeight},
		true
}

// scrollArrowFirstActive reports whether the first chevron slot (left /
// top) has content to scroll toward and therefore paints, reserves clip,
// and consumes clicks.
func (tv *TabView) scrollArrowFirstActive() bool {
	if tv.Vertical {
		return tv.stripMaxScrollY > 0 && tv.scrollY > 0
	}
	return tv.stripMaxScroll > 0 && tv.scrollX > 0
}

// scrollArrowSecondActive reports whether the second chevron slot (right /
// bottom) has content to scroll toward.
func (tv *TabView) scrollArrowSecondActive() bool {
	if tv.Vertical {
		return tv.stripMaxScrollY > 0 && tv.scrollY < tv.stripMaxScrollY
	}
	return tv.stripMaxScroll > 0 && tv.scrollX < tv.stripMaxScroll
}

// railViewport returns the visible vertical span of the rail content: 4px of
// top padding to availH below it, where availH excludes the 4px bottom
// padding and the host "+" reservation when shown. Shared by
// layoutVertical, scrollArrowSlots, and drawVertical so the laid-out
// viewport, the chevron slots, and the clip rect always agree.
func (tv *TabView) railViewport() (top, bottom int) {
	b := tv.Bounds()
	availH := b.H - 8
	if tv.stripEndReserve() > 0 {
		availH -= tv.stripEndReserve() + tv.group.Gap
		if availH < 0 {
			availH = 0
		}
	}
	return b.Y + 4, b.Y + 4 + availH
}

// scrollArrowClicked advances the strip when pos lands on a live chevron
// slot, clamped to the legal range. Clicks on an inactive edge (nothing
// left to scroll toward) report false so they fall through to the tab
// beneath. Reports whether it consumed the click.
func (tv *TabView) scrollArrowClicked(pos render.Point) bool {
	first, second, ok := tv.scrollArrowSlots()
	if !ok {
		return false
	}
	if tv.Vertical {
		switch {
		case first.ContainsPoint(pos) && tv.scrollArrowFirstActive():
			tv.scrollY -= tv.scrollStep()
		case second.ContainsPoint(pos) && tv.scrollArrowSecondActive():
			tv.scrollY += tv.scrollStep()
		default:
			return false
		}
		if tv.scrollY > tv.stripMaxScrollY {
			tv.scrollY = tv.stripMaxScrollY
		}
		if tv.scrollY < 0 {
			tv.scrollY = 0
		}
		tv.Layout(tv.Bounds())
		tv.Repaint()
		return true
	}
	switch {
	case first.ContainsPoint(pos) && tv.scrollArrowFirstActive():
		tv.scrollX -= tv.scrollStep()
	case second.ContainsPoint(pos) && tv.scrollArrowSecondActive():
		tv.scrollX += tv.scrollStep()
	default:
		return false
	}
	if tv.scrollX > tv.stripMaxScroll {
		tv.scrollX = tv.stripMaxScroll
	}
	if tv.scrollX < 0 {
		tv.scrollX = 0
	}
	tv.Layout(tv.Bounds())
	tv.Repaint()
	return true
}

// StripOverflows reports whether the headers currently overflow their grant
// on either axis — the chevron affordances are showing and wheel panning is
// live. Layout checkers (notably the host's pagecheck) use this to tell
// reachable-by-panning tabs from real containment violations.
func (tv *TabView) StripOverflows() bool {
	return tv.stripMaxScroll > 0 || tv.stripMaxScrollY > 0
}

// addButtonRect returns the strip-end "+" hit rect when the add button is
// live (see showAddButton). Empty rect otherwise. In horizontal mode the rect sits at the right
// edge of the strip; in vertical mode it sits below the group's bounds
// (the SidebarTabs "+" placement convention). Anchoring to the group's
// bounds — rather than the last *button*, which is nil when the trailing
// entry is a spacer — keeps "+" visible regardless of rail composition.
func (tv *TabView) addButtonRect() render.Rect {
	if !tv.showAddButton() {
		return render.Rect{}
	}
	b := tv.Bounds()
	if tv.Vertical {
		y := b.Y + 4
		if gb := tv.group.Bounds(); !gb.IsEmpty() {
			y = gb.Bottom() + tv.group.Gap
		}
		if tv.showStripMenu() {
			// The menu button takes the slot nearer the tabs; the "+"
			// drops one slot to sit below it.
			y += addButtonWidth
		}
		if y+addButtonWidth > b.Bottom() {
			y = b.Bottom() - addButtonWidth
		}
		if y < b.Y {
			y = b.Y
		}
		return render.Rect{X: b.X, Y: y, W: tv.effectiveRailWidth(), H: addButtonWidth}
	}
	return render.Rect{
		X: b.Right() - addButtonWidth,
		Y: b.Y,
		W: addButtonWidth,
		H: tv.StripHeight,
	}
}

// stripMenuRect returns the strip-end menu button's slot when the menu
// button is live (see showStripMenu). Empty rect otherwise. The menu
// button takes the slot next to the "+" on the side nearer the tabs —
// left of it on a horizontal strip, above it on a vertical rail — or the
// "+" slot itself when the "+" is not shown.
func (tv *TabView) stripMenuRect() render.Rect {
	if !tv.showStripMenu() {
		return render.Rect{}
	}
	b := tv.Bounds()
	if tv.Vertical {
		y := b.Y + 4
		if gb := tv.group.Bounds(); !gb.IsEmpty() {
			y = gb.Bottom() + tv.group.Gap
		}
		if y+addButtonWidth > b.Bottom() {
			y = b.Bottom() - addButtonWidth
		}
		if y < b.Y {
			y = b.Y
		}
		return render.Rect{X: b.X, Y: y, W: tv.effectiveRailWidth(), H: addButtonWidth}
	}
	x := b.Right() - addButtonWidth
	if tv.showAddButton() {
		x -= addButtonWidth
	}
	return render.Rect{
		X: x,
		Y: b.Y,
		W: addButtonWidth,
		H: tv.StripHeight,
	}
}

// ScrollsX reports whether the horizontal tab strip overflows its grant and so
// pans by wheel and chevrons: tab headers past the edge are scrolled out of
// view, not cut off. It satisfies the interface testutil.ClippedContent reads.
func (tv *TabView) ScrollsX() bool { return tv.stripMaxScroll > 0 }

// ScrollsY reports whether the vertical rail overflows and pans (see ScrollsX).
func (tv *TabView) ScrollsY() bool { return tv.stripMaxScrollY > 0 }

// inStrip reports whether at lies on the scrollable strip: the top
// StripHeight rows of a horizontal strip, or the rail column of a vertical
// one. It mirrors the region tests OnWheel uses, so the touch pan and the
// wheel agree on what the strip owns.
func (tv *TabView) inStrip(at render.Point) bool {
	b := tv.Bounds()
	if tv.Vertical {
		return at.X >= b.X && at.X < b.X+tv.effectiveRailWidth() &&
			at.Y >= b.Y && at.Y < b.Bottom()
	}
	return at.Y >= b.Y && at.Y < b.Y+tv.StripHeight
}

// ScrollBy implements core.Scroller: a horizontal strip applies dx to
// scrollX and a vertical rail applies dy to scrollY, then relayouts and
// repaints exactly as the wheel handler does. Layout clamps the offset into
// [0, max], so the clamp's remainder is returned for an enclosing scroller to
// take. The strip never moves on its other axis, so that component is always
// returned unapplied. ScrollBy(0, 0) changes nothing.
func (tv *TabView) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	if tv.Vertical {
		if dy == 0 {
			return dx, 0
		}
		before := tv.scrollY
		tv.scrollY += dy
		tv.Layout(tv.Bounds())
		tv.Repaint()
		return dx, dy - (tv.scrollY - before)
	}
	if dx == 0 {
		return 0, dy
	}
	before := tv.scrollX
	tv.scrollX += dx
	tv.Layout(tv.Bounds())
	tv.Repaint()
	return dx - (tv.scrollX - before), dy
}

// CanScroll implements core.Scroller: true only when at is on the strip (the
// rail column for a vertical TabView) and the overflowing strip can still
// move in the requested direction. A touch in the tab body never pans the
// strip, and CanScroll(at, 0, 0) is false.
func (tv *TabView) CanScroll(at render.Point, dx, dy int) bool {
	if dx == 0 && dy == 0 {
		return false
	}
	if !tv.inStrip(at) {
		return false
	}
	if tv.Vertical {
		if tv.stripMaxScrollY <= 0 {
			return false
		}
		switch {
		case dy > 0:
			return tv.scrollY < tv.stripMaxScrollY
		case dy < 0:
			return tv.scrollY > 0
		}
		return false
	}
	if tv.stripMaxScroll <= 0 {
		return false
	}
	switch {
	case dx > 0:
		return tv.scrollX < tv.stripMaxScroll
	case dx < 0:
		return tv.scrollX > 0
	}
	return false
}

// scrollToActive pans an overflowing strip just far enough to show a tab that
// has become the active one, clear of the chevrons, whoever selected it. The
// strip stays where the user pans it until another tab is active, or until it has
// had room for all of them and no longer has. widths are the tabs' slots.
func (tv *TabView) scrollToActive(widths []int, stripW int) {
	at := tv.group.Active()
	if stripW <= 0 || at < 0 || at >= len(widths) {
		return
	}
	if tv.stripMaxScroll == 0 {
		tv.stripShows = -1 // all are in sight, until the strip narrows
		return
	}
	if at == tv.stripShows {
		return
	}
	tv.stripShows = at
	left := 0
	for _, w := range widths[:at] {
		left += w
	}
	// Where the strip is panned to its end there is no chevron on that side.
	last := left + widths[at] + scrollArrowSlot() - stripW
	first := left - scrollArrowSlot()
	tv.scrollX = max(0, min(max(tv.scrollX, last), first, tv.stripMaxScroll))
}
