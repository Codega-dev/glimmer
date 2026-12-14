package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

func TestTabViewHiddenEntryTakesNoSpace(t *testing.T) {
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.NavRail = true
	tv.AddTab("A", testutil.NewFakeLeaf("a", 10, 10))
	tv.AddTab("B", testutil.NewFakeLeaf("b", 10, 10))
	tv.AddSpacer()
	vIdx := tv.AddActionTab("V", func() {})
	mIdx := tv.AddMenuAction("M", nil)

	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	vBefore := tv.EntryBounds(vIdx)
	mBefore := tv.EntryBounds(mIdx)

	tv.SetTabHidden(vIdx, true)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	mAfter := tv.EntryBounds(mIdx)
	if mAfter != vBefore {
		t.Errorf("hiding V should move M to V's slot: got %v, want %v", mAfter, vBefore)
	}

	tv.SetTabHidden(vIdx, false)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	vAfter := tv.EntryBounds(vIdx)
	mAfter2 := tv.EntryBounds(mIdx)
	if vAfter != vBefore {
		t.Errorf("showing V should restore its slot: got %v, want %v", vAfter, vBefore)
	}
	if mAfter2 != mBefore {
		t.Errorf("showing V should restore M's slot: got %v, want %v", mAfter2, mBefore)
	}
}

func TestTabViewHiddenEntryGetsNoInput(t *testing.T) {
	clicks := 0
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.NavRail = true
	tv.AddTab("A", testutil.NewFakeLeaf("a", 10, 10))
	vIdx := tv.AddActionTab("V", func() { clicks++ })

	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	bounds := tv.EntryBounds(vIdx)
	pt := render.Point{X: bounds.X + 2, Y: bounds.Y + 2}

	// Former bounds click while hidden must not fire onClick.
	tv.SetTabHidden(vIdx, true)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	if btn := tv.HeaderButton(vIdx); btn != nil {
		btn.TriggerClick()
	}
	if clicks != 0 {
		t.Errorf("hidden entry onClick fired: got %d, want 0", clicks)
	}

	// Showing restores input.
	tv.SetTabHidden(vIdx, false)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	if btn := tv.HeaderButton(vIdx); btn != nil {
		btn.TriggerClick()
	}
	if clicks != 1 {
		t.Errorf("shown entry onClick did not fire: got %d, want 1", clicks)
	}
	_ = pt
}

func TestTabViewHiddenEntryKeepsSettings(t *testing.T) {
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.NavRail = true
	vIdx := tv.AddActionTab("V", func() {})

	tv.SetTabIcon(vIdx, theme.IconCheck)
	tv.SetTabTooltip(vIdx, "hover tip")
	badge := NewBadge("b")
	tv.SetTabBadge(vIdx, badge)

	iconBefore := ""
	if vIdx < len(tv.icons) {
		iconBefore = tv.icons[vIdx]
	}
	tipBefore := tv.TabTooltip(vIdx)
	badgeBefore := tv.TabBadge(vIdx)

	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	tv.SetTabHidden(vIdx, true)
	tv.SetTabHidden(vIdx, false)

	if vIdx < len(tv.icons) && tv.icons[vIdx] != iconBefore {
		t.Errorf("icon changed: got %q, want %q", tv.icons[vIdx], iconBefore)
	}
	if tv.TabTooltip(vIdx) != tipBefore {
		t.Errorf("tooltip changed: got %q, want %q", tv.TabTooltip(vIdx), tipBefore)
	}
	if tv.TabBadge(vIdx) != badgeBefore {
		t.Errorf("badge changed")
	}
}

func TestTabViewHideActiveSelectsNeighbour(t *testing.T) {
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.NavRail = true
	tv.AddTab("A", testutil.NewFakeLeaf("a", 10, 10))
	tv.AddTab("B", testutil.NewFakeLeaf("b", 10, 10))
	tv.AddTab("C", testutil.NewFakeLeaf("c", 10, 10))
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	tv.Select(1)
	if tv.Active() != 1 {
		t.Fatalf("setup active: got %d, want 1", tv.Active())
	}
	tv.SetTabHidden(1, true)
	if tv.Active() != 2 {
		t.Errorf("hiding active should select nearest visible destination: got %d, want 2", tv.Active())
	}

	// Hiding an action entry leaves Active() unchanged.
	tv2 := NewTabView("rail2")
	tv2.Vertical = true
	tv2.NavRail = true
	tv2.AddTab("A", testutil.NewFakeLeaf("a", 10, 10))
	actionIdx := tv2.AddActionTab("V", func() {})
	tv2.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	tv2.Select(0)
	before := tv2.Active()
	tv2.SetTabHidden(actionIdx, true)
	if tv2.Active() != before {
		t.Errorf("hiding action changed Active: got %d, want %d", tv2.Active(), before)
	}
}

func TestTabViewActionOnDrawsSelected(t *testing.T) {
	applyDefaultTheme(t)
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.NavRail = true
	tv.AddTab("Home", testutil.NewFakeLeaf("p0", 10, 10))
	destIdx := 0
	tv.SetTabIcon(destIdx, theme.IconCheck)
	actionIdx := tv.AddActionTab("Home", func() {})
	tv.SetTabIcon(actionIdx, theme.IconCheck)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})

	// active destination vs action on
	tv.Select(destIdx)
	tv.SetActionOn(actionIdx, true)

	s := canvas.NewCPUSurface(400, 600)
	tv.Draw(s)
	db := tv.EntryBounds(destIdx)
	ab := tv.EntryBounds(actionIdx)

	mismatch := 0
	for y := 0; y < db.H && y < ab.H; y++ {
		for x := 0; x < db.W && x < ab.W; x++ {
			if s.Image().RGBAAt(db.X+x, db.Y+y) != s.Image().RGBAAt(ab.X+x, ab.Y+y) {
				mismatch++
			}
		}
	}
	if mismatch != 0 {
		t.Errorf("action-on should match active destination pixels; mismatches=%d", mismatch)
	}

	// off should match inactive
	tv2 := NewTabView("rail2")
	tv2.Vertical = true
	tv2.NavRail = true
	tv2.AddTab("Home", testutil.NewFakeLeaf("p0", 10, 10))
	inactiveIdx := 0
	tv2.SetTabIcon(inactiveIdx, theme.IconCheck)
	actionIdx2 := tv2.AddActionTab("Home", func() {})
	tv2.SetTabIcon(actionIdx2, theme.IconCheck)
	tv2.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	tv2.Select(-1)
	tv2.SetActionOn(actionIdx2, false)
	s2 := canvas.NewCPUSurface(400, 600)
	tv2.Draw(s2)
	ib := tv2.EntryBounds(inactiveIdx)
	ab2 := tv2.EntryBounds(actionIdx2)
	mm := 0
	for y := 0; y < ib.H && y < ab2.H; y++ {
		for x := 0; x < ib.W && x < ab2.W; x++ {
			if s2.Image().RGBAAt(ib.X+x, ib.Y+y) != s2.Image().RGBAAt(ab2.X+x, ab2.Y+y) {
				mm++
			}
		}
	}
	if mm != 0 {
		t.Errorf("action-off should match inactive destination pixels; mismatches=%d", mm)
	}
}

func TestTabViewActionOnIgnoresDestinations(t *testing.T) {
	applyDefaultTheme(t)
	tv := NewTabView("rail")
	tv.Vertical = true
	tv.NavRail = true
	tv.AddTab("Home", testutil.NewFakeLeaf("p0", 10, 10))
	destIdx := 0
	tv.SetTabIcon(destIdx, theme.IconCheck)
	tv.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 600})
	tv.Select(destIdx)
	beforeActive := tv.Active()

	sBefore := canvas.NewCPUSurface(400, 600)
	tv.Draw(sBefore)
	tv.SetActionOn(destIdx, true)
	if tv.ActionOn(destIdx) {
		t.Error("ActionOn should be false for a destination index")
	}
	if tv.Active() != beforeActive {
		t.Errorf("Active changed: got %d, want %d", tv.Active(), beforeActive)
	}
	sAfter := canvas.NewCPUSurface(400, 600)
	tv.Draw(sAfter)
	for y := 0; y < 600; y++ {
		for x := 0; x < 400; x++ {
			if sBefore.Image().RGBAAt(x, y) != sAfter.Image().RGBAAt(x, y) {
				t.Fatalf("pixels changed at %d,%d", x, y)
			}
		}
	}
}

func TestTabViewHiddenActionOnOutOfRange(t *testing.T) {
	tv := NewTabView("rail")
	if tv.TabHidden(10) {
		t.Error("TabHidden out of range should be false")
	}
	if tv.ActionOn(10) {
		t.Error("ActionOn out of range should be false")
	}
	tv.SetTabHidden(10, true)
	tv.SetTabHidden(-1, true)
	tv.SetActionOn(10, true)
	tv.SetActionOn(-1, true)
}
