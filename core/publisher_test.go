package core

import "testing"

func TestPublisher_SingleSubscriber(t *testing.T) {
	var p Publisher[int]
	got := 0
	p.Subscribe(func(v int) { got = v })
	p.Publish(42)
	if got != 42 {
		t.Fatalf("want 42, got %d", got)
	}
}

func TestPublisher_MultiSubscriber(t *testing.T) {
	var p Publisher[string]
	var results []string
	p.Subscribe(func(v string) { results = append(results, "a:"+v) })
	p.Subscribe(func(v string) { results = append(results, "b:"+v) })
	p.Publish("x")
	if len(results) != 2 || results[0] != "a:x" || results[1] != "b:x" {
		t.Fatalf("unexpected results: %v", results)
	}
}

func TestPublisher_Unsubscribe(t *testing.T) {
	var p Publisher[int]
	got := 0
	unsub := p.Subscribe(func(v int) { got = v })
	unsub()
	p.Publish(99)
	if got != 0 {
		t.Fatalf("subscriber fired after unsubscribe, got %d", got)
	}
}

func TestPublisher_UnsubscribeOneOfMany(t *testing.T) {
	var p Publisher[int]
	var calls []int
	p.Subscribe(func(v int) { calls = append(calls, 1) })
	unsub2 := p.Subscribe(func(v int) { calls = append(calls, 2) })
	p.Subscribe(func(v int) { calls = append(calls, 3) })

	unsub2()
	p.Publish(0)

	if len(calls) != 2 || calls[0] != 1 || calls[1] != 3 {
		t.Fatalf("unexpected calls after unsubscribe: %v", calls)
	}
}

func TestPublisher_NoSubscribers(t *testing.T) {
	var p Publisher[bool]
	p.Publish(true) // should not panic
}

func TestPublisherSlotsDoNotGrow(t *testing.T) {
	var p Publisher[int]
	var fired []string
	p.Subscribe(func(int) { fired = append(fired, "a") })
	p.Subscribe(func(int) { fired = append(fired, "b") })

	for i := 0; i < 10000; i++ {
		unsub := p.Subscribe(func(int) {})
		unsub()
	}

	fired = fired[:0]
	p.Publish(1)
	if len(fired) != 2 || fired[0] != "a" || fired[1] != "b" {
		t.Fatalf("long-lived subscribers fired %v, want [a b]", fired)
	}
	if got := len(p.subs); got > 3 {
		t.Fatalf("publisher holds %d subscriber slots, want at most 3", got)
	}
}

func TestPublisherUnsubscribeDuringPublish(t *testing.T) {
	var p Publisher[int]
	var fired []string
	unsubSecond := func() {}
	p.Subscribe(func(int) {
		fired = append(fired, "first")
		unsubSecond()
	})
	unsubSecond = p.Subscribe(func(int) { fired = append(fired, "second") })
	p.Subscribe(func(int) { fired = append(fired, "third") })

	p.Publish(0)
	want := []string{"first", "third"}
	if len(fired) != len(want) || fired[0] != want[0] || fired[1] != want[1] {
		t.Fatalf("Publish fired %v, want %v", fired, want)
	}
}

func TestPublisherSubscribeDuringPublishNotCalled(t *testing.T) {
	var p Publisher[int]
	var fired []string
	p.Subscribe(func(int) {
		fired = append(fired, "first")
		p.Subscribe(func(int) { fired = append(fired, "added") })
	})

	p.Publish(0)
	if len(fired) != 1 || fired[0] != "first" {
		t.Fatalf("Publish fired %v, want [first]", fired)
	}

	p.Publish(0)
	if len(fired) != 3 || fired[1] != "first" || fired[2] != "added" {
		t.Fatalf("second Publish fired %v, want first then added", fired[1:])
	}
}

func TestPublisherDoubleUnsubscribeAfterReuse(t *testing.T) {
	var p Publisher[int]
	first := 0
	unsubFirst := p.Subscribe(func(int) { first++ })
	unsubFirst()

	second := 0
	p.Subscribe(func(int) { second++ })
	unsubFirst()

	p.Publish(1)
	if first != 0 {
		t.Fatalf("unsubscribed first subscriber fired %d times", first)
	}
	if second != 1 {
		t.Fatalf("newer subscriber fired %d times, want 1", second)
	}
}
