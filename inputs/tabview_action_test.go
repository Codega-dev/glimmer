package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/testutil"
)

func TestTabView_ActionTabFiresCallbackWithoutSwitchingStack(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("Files", testutil.NewFakeLeaf("p0", 10, 10)) // rail 0, stack 0
	tv.AddSpacer()                                         // rail 1
	clicks := 0
	tv.AddActionTab("Settings", func() { clicks++ }) // rail 2, no stack

	if tv.Stack().Count() != 1 {
		t.Errorf("ActionTab must not add a stack page; got Count=%d, want 1", tv.Stack().Count())
	}
	if !tv.IsAction(2) {
		t.Errorf("IsAction(2) should be true")
	}
	if tv.IsSpacer(2) {
		t.Errorf("IsSpacer(2) should be false (entry 2 is an action, not a spacer)")
	}

	// Firing the action's click should not move Active and should call onClick.
	btn := tv.HeaderButton(2)
	if btn == nil {
		t.Fatalf("HeaderButton(2) should be the action's underlying *Button")
	}
	btn.TriggerClick()
	if clicks != 1 {
		t.Errorf("onClick should have fired once, got %d", clicks)
	}
	if tv.Active() != 0 {
		t.Errorf("Active should stay on the destination after action click; got %d, want 0", tv.Active())
	}
	if tv.Stack().Active != 0 {
		t.Errorf("Stack.Active must not change after action click; got %d, want 0", tv.Stack().Active)
	}
}

func TestTabView_SelectSkipsActionTabs(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", testutil.NewFakeLeaf("a", 10, 10)) // rail 0, stack 0
	tv.AddActionTab("Settings", func() {})            // rail 1
	tv.AddTab("B", testutil.NewFakeLeaf("b", 10, 10)) // rail 2, stack 1

	tv.Select(1) // action — no-op
	if tv.Active() != 0 {
		t.Errorf("Select(actionIdx) should be a no-op; Active = %d, want 0", tv.Active())
	}

	// A real destination still selects correctly across an action.
	tv.Select(2)
	if tv.Active() != 2 {
		t.Errorf("Active after Select(2): got %d, want 2", tv.Active())
	}
	if tv.Stack().Active != 1 {
		t.Errorf("Stack.Active should map rail 2 → stack 1, got %d", tv.Stack().Active)
	}
}
