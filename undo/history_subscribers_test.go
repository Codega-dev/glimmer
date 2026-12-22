package undo

import "testing"

func TestHistorySubscribersDoNotGrow(t *testing.T) {
	h := New(nil)
	var fired []string
	h.SubscribeChanged(func() { fired = append(fired, "a") })
	h.SubscribeChanged(func() { fired = append(fired, "b") })

	for i := 0; i < 10000; i++ {
		unsub := h.SubscribeChanged(func() {})
		unsub()
	}

	fired = fired[:0]
	h.fireChanged()
	if len(fired) != 2 || fired[0] != "a" || fired[1] != "b" {
		t.Fatalf("long-lived subscribers fired %v, want [a b]", fired)
	}
	if got := len(h.subs); got > 3 {
		t.Fatalf("history holds %d subscriber slots, want at most 3", got)
	}
}

func TestHistoryDoubleUnsubscribeAfterReuse(t *testing.T) {
	h := New(nil)
	first := 0
	unsubFirst := h.SubscribeChanged(func() { first++ })
	unsubFirst()

	second := 0
	h.SubscribeChanged(func() { second++ })
	unsubFirst()

	h.fireChanged()
	if first != 0 {
		t.Fatalf("unsubscribed first subscriber fired %d times", first)
	}
	if second != 1 {
		t.Fatalf("newer subscriber fired %d times, want 1", second)
	}
}
