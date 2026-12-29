package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// The active tab of an overflowing strip is in sight, clear of the chevrons,
// also when code selected it. The strip used to stay where it was, so a page
// opened by a link had no tab to show for it.
func TestTabViewShowsTheActiveTab(t *testing.T) {
	useTabSwipeTheme(t)
	tv := NewTabView("tv")
	const n = 12
	for i := range n {
		tv.AddTab("Section "+strconv.Itoa(i), core.NewBaseWidget("p"+strconv.Itoa(i)))
	}
	area := render.Rect{X: 10, W: 300, H: 200}
	visible := func(i int) bool {
		b := tv.group.Button(i).Bounds()
		left, right := area.X, area.Right()
		if tv.scrollArrowFirstActive() {
			left += scrollArrowSlot()
		}
		if tv.scrollArrowSecondActive() {
			right -= scrollArrowSlot()
		}
		return b.X >= left && b.Right() <= right
	}
	tv.Select(7) // before the first layout
	for _, i := range []int{7, n - 1, 3, 4, 0} {
		tv.Select(i)
		tv.Layout(area)
		if !visible(i) {
			t.Errorf("tab %d is active and at %+v, not in sight", i, tv.group.Button(i).Bounds())
		}
	}
	// Panning away stays panned.
	tv.ScrollBy(200, 0)
	tv.Layout(area)
	if tv.scrollX != 200 {
		t.Errorf("the strip jumped back to %d after it was panned to 200", tv.scrollX)
	}
	// In a window wide enough for all of them, and then narrowed.
	wide := area
	wide.W = 3000
	for _, i := range []int{n - 1, 5} {
		tv.Layout(wide)
		tv.Select(i)
		tv.Layout(wide)
		tv.Layout(area)
		if !visible(i) {
			t.Errorf("tab %d is active and at %+v after the window narrowed, not in sight", i, tv.group.Button(i).Bounds())
		}
	}
}
