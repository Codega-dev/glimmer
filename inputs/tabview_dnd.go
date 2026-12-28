package inputs

import (
	"github.com/ricochet2200/glimmer/clock"
	"time"

	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
)

// tabDragHoverDwell is how long a drag must rest on an inactive tab's
// header before the strip switches to it — long enough that sweeping
// across headers never flickers tabs, short enough that a deliberate
// hold feels responsive. tabDragHoverGap is the longest silence between
// two hover reports that still counts as one continuous dwell; a wider
// gap (a finished drag, a frame hitch) restarts the clock instead of
// switching on stale state.
const (
	tabDragHoverDwell = 400 * time.Millisecond
	tabDragHoverGap   = 200 * time.Millisecond
)

// Compile-time proof the TabView observes drag hovers without becoming
// a DropTarget — the resolved target keeps owning the eventual drop.
var _ dnd.DragHoverObserver = (*TabView)(nil)

// OnDragHover implements dnd.DragHoverObserver. A drag dwelling on an
// inactive destination tab's header switches the strip to that tab, so
// the user can drag content across tabs in one gesture: hold over the
// header, the tab opens, then move into the content to drop. Spacers,
// action tabs, and the already-active tab never arm the dwell, and
// leaving the strip clears it.
func (tv *TabView) OnDragHover(at render.Point, _ string, when time.Time) {
	if when.IsZero() {
		when = clock.Now()
	}
	idx := tv.dragHoverTabAt(at)
	if idx < 0 || idx == tv.group.Active() {
		tv.dragHoverIdx = -1
		return
	}
	if idx != tv.dragHoverIdx {
		tv.dragHoverIdx = idx
		tv.dragHoverStart = when
		tv.dragHoverLast = when
		return
	}
	if when.Sub(tv.dragHoverLast) > tabDragHoverGap {
		tv.dragHoverStart = when
	}
	tv.dragHoverLast = when
	if when.Sub(tv.dragHoverStart) >= tabDragHoverDwell {
		tv.dragHoverIdx = -1
		tv.Select(idx)
	}
}

// dragHoverTabAt maps a screen-space cursor to the destination tab whose
// header holds it, or -1. Header bounds are screen-space like the cursor
// (see OnContextMenu), so no coordinate conversion applies. The close
// button sits inside its tab's slot, so hovering it counts as hovering
// that tab.
func (tv *TabView) dragHoverTabAt(at render.Point) int {
	for i := 0; i < tv.group.Len(); i++ {
		if tv.tabHiddenAt(i) || tv.group.IsSpacer(i) || tv.group.IsAction(i) {
			continue
		}
		if btn := tv.group.Button(i); btn != nil && btn.Bounds().ContainsPoint(at) {
			return i
		}
		if i < len(tv.closeButtons) && tv.closeButtons[i] != nil &&
			tv.closeButtons[i].Bounds().ContainsPoint(at) {
			return i
		}
	}
	return -1
}
