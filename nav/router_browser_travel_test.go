package nav_test

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/nav"
)

// TestRouterStacksFollowBrowserTravel: the router's own Back/Forward stacks
// follow a browser arrival (Back/Forward buttons, a typed hash), so the
// in-app Back never re-visits the page already showing and never loses the
// entries the browser travelled over.
func TestRouterStacksFollowBrowserTravel(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	h.pages = append(h.pages, newFakeLeaf("gamma"))
	r := nav.New(h)

	for _, url := range []string{"#/alpha", "#/beta", "#/gamma"} {
		if err := r.Go(url); err != nil {
			t.Fatalf("Go(%s): %v", url, err)
		}
	}

	// The browser's Back to beta: the router follows, so its own Back goes to
	// alpha instead of popping beta, the page already showing.
	f.arrive("#/beta")
	if got := r.Current(); got != "#/beta" {
		t.Fatalf("after browser back Current = %q, want #/beta", got)
	}
	if !r.Back() || r.Current() != "#/alpha" {
		t.Errorf("Back after browser back landed on %q, want #/alpha", r.Current())
	}
	// Forward retraces what the browser travelled: beta, then gamma.
	if !r.Forward() || r.Current() != "#/beta" {
		t.Errorf("Forward landed on %q, want #/beta", r.Current())
	}
	if !r.Forward() || r.Current() != "#/gamma" {
		t.Errorf("second Forward landed on %q, want #/gamma", r.Current())
	}

	// A typed hash (a fresh navigation, not a stack step) clears forward:
	// d is a page host page added for this leg.
	h.pages = append(h.pages, newFakeLeaf("delta"))
	f.arrive("#/delta")
	if got := r.Current(); got != "#/delta" {
		t.Fatalf("after typed arrival Current = %q, want #/delta", got)
	}
	if r.Forward() {
		t.Errorf("Forward after a typed arrival moved to %q, want an empty forward stack", r.Current())
	}
	if !r.Back() || r.Current() != "#/gamma" {
		t.Errorf("Back after typed arrival landed on %q, want the page left, #/gamma", r.Current())
	}

	// A failing route handler records nothing and leaves both stacks
	// untouched.
	boom := errors.New("no such ticket")
	r.HandleRoute("tickets", func([]string) error { return boom })
	before := r.Current()
	f.arrive("#/tickets/x")
	if got := r.Current(); got != before {
		t.Fatalf("failed route arrival moved Current to %q, want %q", got, before)
	}
	if !r.Back() || r.Current() != "#/beta" {
		t.Errorf("Back after a failed route landed on %q, want #/beta", r.Current())
	}
	if !r.Forward() || r.Current() != "#/gamma" {
		t.Errorf("Forward after a failed route landed on %q, want #/gamma", r.Current())
	}
}

// TestRouterForwardArrivalFollows: a browser Forward onto the top of the
// router's forward stack is a forward step, not a fresh leg.
func TestRouterForwardArrivalFollows(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	h.pages = append(h.pages, newFakeLeaf("gamma"))
	r := nav.New(h)

	for _, url := range []string{"#/alpha", "#/beta", "#/gamma"} {
		if err := r.Go(url); err != nil {
			t.Fatalf("Go(%s): %v", url, err)
		}
	}
	// Browser back to beta, then forward to gamma again.
	f.arrive("#/beta")
	f.arrive("#/gamma")
	if got := r.Current(); got != "#/gamma" {
		t.Fatalf("Current = %q, want #/gamma", got)
	}
	// The forward arrival returned gamma's entry to forward's top, so a Back
	// goes to beta and a Forward returns to gamma.
	if !r.Back() || r.Current() != "#/beta" {
		t.Errorf("Back landed on %q, want #/beta", r.Current())
	}
	if !r.Forward() || r.Current() != "#/gamma" {
		t.Errorf("Forward landed on %q, want #/gamma", r.Current())
	}
}

// TestRouterArrivalWritesNoHistory: following an arrival never pushes or
// replaces browser history beyond today's single Replace.
func TestRouterArrivalWritesNoHistory(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)

	for _, url := range []string{"#/alpha", "#/beta"} {
		if err := r.Go(url); err != nil {
			t.Fatalf("Go(%s): %v", url, err)
		}
	}
	pushed, replaced := len(f.pushed), len(f.replaced)
	browser.SetHistory(f)
	f.arrive("#/alpha")
	if len(f.pushed) != pushed {
		t.Errorf("arrival pushed %v, want no Push", f.pushed[pushed:])
	}
	if len(f.replaced) != replaced+1 {
		t.Errorf("arrival replaces = %v, want exactly one", f.replaced[replaced:])
	}
}
