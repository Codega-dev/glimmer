package nav_test

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/nav"
)

// TestRouterShowing: a page naming what it shows pushes history without
// navigating, a hidden page only gets remembered, raising a page returns to
// what it shows, and clearing goes back to the bare page.
func TestRouterShowing(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	ran := 0
	r.HandleRoute("tickets", func([]string) error { ran++; return nil })
	alpha, beta := h.pages[0], h.pages[1]

	r.Showing(alpha, "#/tickets/a")
	r.Showing(alpha, "#/tickets/a") // repeated: nothing
	r.Showing(beta, "#/tickets/b")  // hidden: remembered only
	r.Showing(newFakeLeaf("elsewhere"), "#/tickets/c")
	h.Select(1)
	h.Select(0)
	if want := []string{"#/tickets/a", "#/tickets/b", "#/tickets/a"}; !slices.Equal(f.pushed, want) {
		t.Errorf("pushed = %v, want %v", f.pushed, want)
	}

	r.Showing(alpha, "")
	if want := []string{"#/alpha"}; !slices.Equal(f.replaced, want) || r.Current() != "#/alpha" {
		t.Errorf("after clearing: replaced = %v, Current = %q, want %v", f.replaced, r.Current(), want)
	}
	if ran != 0 {
		t.Errorf("the route handler ran %d times, want 0", ran)
	}
}

// TestRouterRouteIsOneNavigation: a handler that raises a page and names what
// it opened still leaves one history entry, and on Restore adds none.
func TestRouterRouteIsOneNavigation(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	r.HandleRoute("tickets", func(rest []string) error {
		h.Select(1)
		r.Showing(h.pages[1], "#/tickets/"+rest[0])
		return nil
	})

	if err := r.Go("#/tickets/a/comments/c"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"#/tickets/a/comments/c"}; !slices.Equal(f.pushed, want) {
		t.Errorf("Go pushed %v, want %v", f.pushed, want)
	}

	f.pushed, f.current = nil, "#/tickets/b"
	r.Restore()
	if len(f.pushed) != 0 || r.Current() != "#/tickets/b" {
		t.Errorf("Restore pushed %v and landed on %q, want no push and #/tickets/b", f.pushed, r.Current())
	}
}
