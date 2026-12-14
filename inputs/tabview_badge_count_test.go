package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestTabBadgeCount_ShowsAndClears(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))
	tv.AddTab("B", core.NewBaseWidget("b"))
	tv.AddTab("C", core.NewBaseWidget("c"))

	tv.SetTabBadgeCount(0, 12)
	b := tv.TabBadge(0)
	if b == nil || b.Variant != BadgeCount || b.Count != 12 {
		t.Fatalf("expected count badge 12, got %v", b)
	}
	if got := tv.TabBadgeCount(0); got != 12 {
		t.Errorf("TabBadgeCount(0)=%d, want 12", got)
	}

	tv.SetTabBadgeCount(0, 0)
	if tv.TabBadge(0) != nil {
		t.Errorf("expected nil badge after clear")
	}
	if got := tv.TabBadgeCount(0); got != 0 {
		t.Errorf("TabBadgeCount(0)=%d, want 0", got)
	}

	tv.SetTabBadgeCount(0, -3)
	if tv.TabBadge(0) != nil {
		t.Errorf("expected nil badge after negative count")
	}
	if got := tv.TabBadgeCount(0); got != 0 {
		t.Errorf("TabBadgeCount(0)=%d, want 0", got)
	}
}

func TestTabBadgeCount_UpdatesInPlace(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))

	tv.SetTabBadgeCount(0, 3)
	b1 := tv.TabBadge(0)
	tv.SetTabBadgeCount(0, 5)
	b2 := tv.TabBadge(0)
	if b1 != b2 {
		t.Fatalf("expected same badge pointer, got %p vs %p", b1, b2)
	}
	if b2.Count != 5 {
		t.Errorf("Count=%d, want 5", b2.Count)
	}
}

func TestTabBadgeCount_NonCountBadge(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))

	tv.SetTabBadge(0, NewBadge("dot"))
	if got := tv.TabBadgeCount(0); got != 0 {
		t.Errorf("non-count badge should read 0, got %d", got)
	}

	tv.SetTabBadgeCount(0, 4)
	b := tv.TabBadge(0)
	if b == nil || b.Variant != BadgeCount || b.Count != 4 {
		t.Fatalf("expected count badge 4, got %v", b)
	}
}

func TestTabBadgeCount_OutOfRange(t *testing.T) {
	tv := NewTabView("tv")
	tv.AddTab("A", core.NewBaseWidget("a"))

	tv.SetTabBadgeCount(-1, 4)
	tv.SetTabBadgeCount(1, 4)
	if tv.TabBadge(-1) != nil || tv.TabBadge(1) != nil {
		t.Errorf("out-of-range should not attach")
	}
	if got := tv.TabBadgeCount(-1); got != 0 {
		t.Errorf("TabBadgeCount(-1)=%d, want 0", got)
	}
	if got := tv.TabBadgeCount(1); got != 0 {
		t.Errorf("TabBadgeCount(1)=%d, want 0", got)
	}
}
