package nav_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/nav"
)

// TestRouteReceivesRest: a route gets the remaining segments decoded, the
// router records the normalized URL, and Changed publishes once.
func TestRouteReceivesRest(t *testing.T) {
	setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)

	var calls [][]string
	r.HandleRoute("tickets", func(rest []string) error {
		calls = append(calls, rest)
		return nil
	})
	var changed []string
	r.SubscribeChanged(func(url string) { changed = append(changed, url) })

	if err := r.Go("#/tickets/t-1/comments/c%202"); err != nil {
		t.Fatalf("Go: %v", err)
	}
	want := []string{"t-1", "comments", "c 2"}
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], want) {
		t.Fatalf("handler calls = %q, want one call with %q", calls, want)
	}
	if got := r.Current(); got != "#/tickets/t-1/comments/c%202" {
		t.Errorf("Current = %q, want #/tickets/t-1/comments/c%%202", got)
	}
	if len(changed) != 1 {
		t.Errorf("Changed published %d×, want 1 (%v)", len(changed), changed)
	}
}

// TestRouteErrorRecordsNothing: a failing handler's error comes back from Go
// and neither Current nor the back stack moves.
func TestRouteErrorRecordsNothing(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	boom := errors.New("no such ticket")
	r.HandleRoute("tickets", func([]string) error { return boom })

	if err := r.Go("#/alpha"); err != nil {
		t.Fatal(err)
	}
	if err := r.Go("#/beta"); err != nil {
		t.Fatal(err)
	}
	pushed := len(f.pushed)
	if err := r.Go("#/tickets/x"); !errors.Is(err, boom) {
		t.Fatalf("Go = %v, want the handler's error", err)
	}
	if got := r.Current(); got != "#/beta" {
		t.Errorf("Current = %q, want #/beta unchanged", got)
	}
	if len(f.pushed) != pushed {
		t.Errorf("history pushed %v after a failed route", f.pushed[pushed:])
	}
	// The back stack still holds only alpha: one Back lands there, a second
	// has nowhere to go.
	if !r.Back() || r.Current() != "#/alpha" {
		t.Errorf("Back → %q, want #/alpha", r.Current())
	}
	if r.Back() {
		t.Errorf("second Back moved to %q, want an empty stack", r.Current())
	}
}

// TestRouteBackCallsAgain: Back to a route URL resolves it through the
// handler again.
func TestRouteBackCallsAgain(t *testing.T) {
	setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	var calls [][]string
	r.HandleRoute("tickets", func(rest []string) error {
		calls = append(calls, rest)
		return nil
	})
	if err := r.Go("#/tickets/a"); err != nil {
		t.Fatal(err)
	}
	if err := r.Go("#/beta"); err != nil {
		t.Fatal(err)
	}
	if !r.Back() {
		t.Fatal("Back did not move")
	}
	if len(calls) != 2 || !reflect.DeepEqual(calls[1], []string{"a"}) {
		t.Fatalf("handler calls = %q, want a second call with [a]", calls)
	}
	if got := r.Current(); got != "#/tickets/a" {
		t.Errorf("Current = %q, want #/tickets/a", got)
	}
}

// TestRouteWinsOverPage: a route named like a page takes the URL; the page
// is not selected.
func TestRouteWinsOverPage(t *testing.T) {
	setup(t)
	h := newFakeHost(newFakeLeaf("alpha"), newFakeLeaf("tickets"))
	r := nav.New(h)
	n := 0
	r.HandleRoute("tickets", func(rest []string) error {
		n++
		if len(rest) != 0 {
			t.Errorf("rest = %q, want none", rest)
		}
		return nil
	})
	if err := r.Go("#/tickets"); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("handler called %d×, want 1", n)
	}
	if h.Active() != 0 {
		t.Errorf("Active = %d, want 0 — the tickets page must not be selected", h.Active())
	}
}

// TestRouteRemoved: after the remover runs, the name falls back to the page
// grammar.
func TestRouteRemoved(t *testing.T) {
	setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	n := 0
	remove := r.HandleRoute("tickets", func([]string) error { n++; return nil })
	remove()
	err := r.Go("#/tickets/x")
	if err == nil || !strings.Contains(err.Error(), "unknown page") {
		t.Fatalf("Go = %v, want the unknown-page error", err)
	}
	if n != 0 {
		t.Errorf("removed handler called %d×", n)
	}
}

// TestRouteReplaced: registering a name again replaces the handler, and the
// first registration's remover leaves the replacement in place.
func TestRouteReplaced(t *testing.T) {
	setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	first, second := 0, 0
	removeFirst := r.HandleRoute("tickets", func([]string) error { first++; return nil })
	r.HandleRoute("tickets", func([]string) error { second++; return nil })
	removeFirst()
	if err := r.Go("#/tickets/x"); err != nil {
		t.Fatal(err)
	}
	if first != 0 || second != 1 {
		t.Errorf("first=%d second=%d, want 0 and 1", first, second)
	}
}

// TestRouteHistoryArrival: a browser arrival on a route URL calls the
// handler without pushing.
func TestRouteHistoryArrival(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	var calls [][]string
	r.HandleRoute("tickets", func(rest []string) error {
		calls = append(calls, rest)
		return nil
	})
	f.arrive("#/tickets/z")
	if len(calls) != 1 || !reflect.DeepEqual(calls[0], []string{"z"}) {
		t.Fatalf("handler calls = %q, want one call with [z]", calls)
	}
	if len(f.pushed) != 0 {
		t.Errorf("arrival pushed %v", f.pushed)
	}
	if r.Current() != "#/tickets/z" {
		t.Errorf("Current = %q", r.Current())
	}
	// An echo of the URL already current (our own Push coming back as a
	// hashchange) does not re-run the handler, like the page grammar.
	f.arrive("#/tickets/z")
	if len(calls) != 1 {
		t.Errorf("handler calls = %q, want still one call", calls)
	}
}

// TestRouteBackErrorRecordsNothing: a handler that fails on the way back
// leaves Current and both stacks untouched, so Back can retry the entry.
func TestRouteBackErrorRecordsNothing(t *testing.T) {
	setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	boom := errors.New("no such ticket")
	fail := false
	var calls [][]string
	r.HandleRoute("tickets", func(rest []string) error {
		calls = append(calls, rest)
		if fail {
			return boom
		}
		return nil
	})
	if err := r.Go("#/tickets/a"); err != nil {
		t.Fatal(err)
	}
	if err := r.Go("#/beta"); err != nil {
		t.Fatal(err)
	}
	fail = true
	if r.Back() {
		t.Errorf("Back moved to %q, want no move on a handler error", r.Current())
	}
	if r.Current() != "#/beta" {
		t.Errorf("Current = %q, want #/beta unchanged", r.Current())
	}
	fail = false
	if !r.Back() || r.Current() != "#/tickets/a" {
		t.Errorf("retry Back → %q, want #/tickets/a", r.Current())
	}
	if len(calls) != 3 {
		t.Errorf("handler calls = %q, want 3 (initial, failed Back, retry)", calls)
	}
}
