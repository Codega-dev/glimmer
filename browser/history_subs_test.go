package browser

import "testing"

// TestHistorySubscribersBounded: cancelling frees a slot for reuse instead
// of the subscriber list growing, a double cancel is a no-op, and a stale
// handle never removes a subscriber that took the slot over.
func TestHistorySubscribersBounded(t *testing.T) {
	var s subs[string]

	// Churn: subscribe and cancel many times; the list never grows.
	var calls []string
	for i := 0; i < 100; i++ {
		unsub := s.add(func(string) { calls = append(calls, "churn") })
		unsub()
	}
	if n := len(s.slots); n != 0 {
		t.Fatalf("slots after churn = %d, want 0", n)
	}

	// A double cancel is a no-op and keeps firing the other subscribers.
	first := s.add(func(u string) { calls = append(calls, "first:"+u) })
	second := s.add(func(u string) { calls = append(calls, "second:"+u) })
	s.fire("a")
	first()
	first() // double cancel
	s.fire("b")
	if len(calls) != 3 || calls[0] != "first:a" || calls[1] != "second:a" || calls[2] != "second:b" {
		t.Errorf("calls = %v, want [first:a second:a second:b]", calls)
	}

	// The freed slot is reused, and the stale handle of its previous owner
	// cannot remove the new subscriber.
	second()
	calls = nil
	third := s.add(func(u string) { calls = append(calls, "third:"+u) })
	if n := len(s.slots); n != 1 {
		t.Fatalf("slots after reuse = %d, want 1 (reused, not grown)", n)
	}
	first() // stale: must not cancel third
	s.fire("c")
	if len(calls) != 1 || calls[0] != "third:c" {
		t.Errorf("calls after stale cancel = %v, want [third:c]", calls)
	}

	// Cancelling the tail shrinks the list back.
	third()
	if n := len(s.slots); n != 0 {
		t.Errorf("slots after cancelling all = %d, want 0", n)
	}
}
