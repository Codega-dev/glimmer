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
