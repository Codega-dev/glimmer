package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/testutil"
)

// TestTabView_EmitsBothTabChangedAndButtonClicked verifies the two signals a
// tab rail exposes for wiring: the TabView's TabChanged (which destination was
// activated) AND each header button's own Clicked. Both must fire on a single
// user click so a consumer can subscribe at whichever granularity it needs —
// the rail-level "which tab" or a specific tab button.
func TestTabView_EmitsBothTabChangedAndButtonClicked(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("One", testutil.NewFakeLeaf("p0", 10, 10)) // rail 0 (active)
	tv.AddTab("Two", testutil.NewFakeLeaf("p1", 10, 10)) // rail 1

	var changedTo []int
	tv.SubscribeTabChanged(func(i int) { changedTo = append(changedTo, i) })

	btnClicks := 0
	tv.HeaderButton(1).SubscribeClicked(func() { btnClicks++ })

	tv.HeaderButton(1).TriggerClick()

	if btnClicks != 1 {
		t.Errorf("tab-1 button Clicked fired %d times, want 1 (per-button signal)", btnClicks)
	}
	if len(changedTo) != 1 || changedTo[0] != 1 {
		t.Errorf("TabChanged = %v, want [1] (clicking tab 1 activates it)", changedTo)
	}
}
