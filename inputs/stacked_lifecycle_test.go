package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestStacked_Select_AppearDisappear verifies a page switch fires OnDisappear
// on the outgoing page and OnAppear on the incoming one — the show/hide signal
// a page uses to stop/start work like a server refresh.
func TestStacked_Select_AppearDisappear(t *testing.T) {
	sw := NewStackedWidget("s")
	a := core.NewBaseWidget("a")
	b := core.NewBaseWidget("b")
	sw.AddPage(a)
	sw.AddPage(b)

	var events []string
	a.OnDisappear = func() { events = append(events, "a-disappear") }
	b.OnAppear = func() { events = append(events, "b-appear") }

	sw.Select(1) // a -> b
	if len(events) != 2 || events[0] != "a-disappear" || events[1] != "b-appear" {
		t.Fatalf("want [a-disappear b-appear], got %v", events)
	}
}

// TestStacked_RemovePage_Unmount verifies removing a page fires OnUnmount on it
// even when it's not the active page — terminal teardown must reach every page,
// not just the visible one (else inactive pages leak their resources).
func TestStacked_RemovePage_Unmount(t *testing.T) {
	sw := NewStackedWidget("s")
	active := core.NewBaseWidget("active")
	inactive := core.NewBaseWidget("inactive")
	sw.AddPage(active)
	sw.AddPage(inactive) // index 1 — not the active page

	unmounted := false
	inactive.OnUnmount = func() { unmounted = true }

	sw.RemovePage(1)
	if !unmounted {
		t.Fatal("removing an inactive page should fire its OnUnmount")
	}
}
