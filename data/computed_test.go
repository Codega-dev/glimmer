package data

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type countingFetcher struct {
	mu    sync.Mutex
	calls int
	fn    func(keys []string) (map[string]string, error)
}

func (f *countingFetcher) fetch(_ context.Context, keys []string) (map[string]string, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	return f.fn(keys)
}

func (f *countingFetcher) numCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func waitDrain[K comparable, V any](t *testing.T, c *ComputedCache[K, V]) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !c.Drain() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !c.Drain() && time.Now().After(deadline) {
		t.Fatal("Drain never fired")
	}
	// Second Drain must be false — one completion flips the flag once.
	if c.Drain() {
		t.Fatal("second Drain should be false")
	}
}

func TestComputedCacheBatchFetchesOnce(t *testing.T) {
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		out := map[string]string{}
		for _, k := range keys {
			out[k] = "v-" + k
		}
		return out, nil
	}}
	c := NewComputedCache[string, string](f.fetch, time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Fatal("miss must read false")
	}
	// Fifty rows needing two distinct values cause one fetch, not fifty.
	var batch []string
	for i := 0; i < 25; i++ {
		batch = append(batch, "a", "b")
	}
	c.Ensure(batch)
	waitDrain(t, c)
	if n := f.numCalls(); n != 1 {
		t.Fatalf("fetches = %d, want 1", n)
	}
	if v, ok := c.Get("a"); !ok || v != "v-a" {
		t.Fatalf("Get(a) = %q %v", v, ok)
	}
	// Hit-only Ensure does nothing.
	c.Ensure([]string{"a", "b"})
	time.Sleep(20 * time.Millisecond)
	if n := f.numCalls(); n != 1 {
		t.Fatalf("fetches = %d after hit-only Ensure, want 1", n)
	}
}

func TestComputedCacheExpiryRefetches(t *testing.T) {
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		return map[string]string{keys[0]: "v"}, nil
	}}
	c := NewComputedCache[string, string](f.fetch, 30*time.Millisecond)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	time.Sleep(40 * time.Millisecond)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	if n := f.numCalls(); n != 2 {
		t.Fatalf("fetches = %d, want 2 after TTL expiry", n)
	}
}

func TestComputedCacheFailureBacksOff(t *testing.T) {
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		return nil, errors.New("down")
	}}
	c := NewComputedCache[string, string](f.fetch, 0)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	if _, ok := c.Get("a"); ok {
		t.Fatal("failed fetch must read as missing, never zero-as-value")
	}
	// Immediate re-Ensure must not refetch: the failure backs off to the
	// retry floor instead of hammering every frame.
	c.Ensure([]string{"a"})
	time.Sleep(20 * time.Millisecond)
	if n := f.numCalls(); n != 1 {
		t.Fatalf("fetches = %d, want backoff not a hot loop", n)
	}
}

func TestComputedCachePartialResults(t *testing.T) {
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		return map[string]string{"a": "v-a"}, nil
	}}
	c := NewComputedCache[string, string](f.fetch, time.Minute)
	c.Ensure([]string{"a", "b"})
	waitDrain(t, c)
	if _, ok := c.Get("b"); ok {
		t.Fatal("unresolved key must stay missing, never zero-as-value")
	}
}

func TestComputedCacheGetStaleServesWhileRefreshing(t *testing.T) {
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		return map[string]string{keys[0]: "v"}, nil
	}}
	c := NewComputedCache[string, string](f.fetch, 30*time.Millisecond)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	time.Sleep(40 * time.Millisecond)
	if v, ok := c.GetStale("a"); !ok || v != "v" {
		t.Fatalf("GetStale = %q %v, want the expired value", v, ok)
	}
}

func TestComputedCacheForget(t *testing.T) {
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		return map[string]string{keys[0]: "v"}, nil
	}}
	c := NewComputedCache[string, string](f.fetch, time.Hour)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	c.Forget("a")
	if _, ok := c.Get("a"); ok {
		t.Fatal("forgotten key must miss")
	}
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	if n := f.numCalls(); n != 2 {
		t.Fatalf("fetches = %d, want refetch after Forget", n)
	}
}
