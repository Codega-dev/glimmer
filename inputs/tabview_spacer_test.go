package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/testutil"
)

func TestTabView_SpacerKeepsRailIndicesSparseAndPageIndicesDense(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("Files", testutil.NewFakeLeaf("p0", 10, 10))    // rail 0, page 0
	tv.AddSpacer()                                            // rail 1, no page
	tv.AddTab("Settings", testutil.NewFakeLeaf("p1", 10, 10)) // rail 2, page 1

	if got := tv.Stack().Count(); got != 2 {
		t.Errorf("Stack pages: got %d, want 2", got)
	}
	if !tv.IsSpacer(1) {
		t.Errorf("IsSpacer(1) should be true after AddSpacer")
	}
	if tv.HeaderButton(2) == nil {
		t.Errorf("HeaderButton(2) should be the second real tab")
	}

	// Selecting the rail entry at index 2 must show the second stack page.
	tv.Select(2)
	if tv.Active() != 2 {
		t.Errorf("Active after Select(2): got %d, want 2 (rail idx)", tv.Active())
	}
	if tv.Stack().Active != 1 {
		t.Errorf("Stack.Active after Select(2): got %d, want 1 (page idx)", tv.Stack().Active)
	}

	// Selecting a spacer is a no-op.
	tv.Select(1)
	if tv.Active() != 2 {
		t.Errorf("Select(spacer) should not move active; got %d, want 2", tv.Active())
	}
}

func TestTabView_RemoveSpacerLeavesTabsIntact(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", testutil.NewFakeLeaf("a", 10, 10)) // rail 0
	tv.AddSpacer()                                    // rail 1
	tv.AddTab("B", testutil.NewFakeLeaf("b", 10, 10)) // rail 2

	tv.RemoveTab(1) // remove the spacer

	if tv.Stack().Count() != 2 {
		t.Errorf("Stack page count should be unchanged after removing a spacer; got %d, want 2",
			tv.Stack().Count())
	}
	if tv.HeaderButton(0) == nil || tv.HeaderButton(1) == nil {
		t.Errorf("Both real tabs should remain after removing the spacer")
	}
	if tv.IsSpacer(0) || tv.IsSpacer(1) {
		t.Errorf("No remaining entry should be a spacer")
	}
}
