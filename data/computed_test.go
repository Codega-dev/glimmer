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

func TestComputedCacheRetryWindowDoublesToTheCeiling(t *testing.T) {
	want := []time.Duration{5 * time.Second, 10 * time.Second, 20 * time.Second, 40 * time.Second, time.Minute, time.Minute}
	for i, w := range want {
		if got := retryWindow(i + 1); got != w {
			t.Errorf("retryWindow(%d) = %v, want %v", i+1, got, w)
		}
	}
	if got := retryWindow(1000); got != retryCeiling {
		t.Errorf("retryWindow(1000) = %v, want the ceiling %v", got, retryCeiling)
	}
}

// A failure waits out the retry floor, not the TTL: with an hour-long TTL a
// transient outage must still recover within seconds.
func TestComputedCacheFailureRetriesAfterTheFloorNotTheTTL(t *testing.T) {
	var down sync.Mutex
	failing := true
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		down.Lock()
		defer down.Unlock()
		if failing {
			return nil, errors.New("down")
		}
		return map[string]string{keys[0]: "v"}, nil
	}}
	c := NewComputedCache[string, string](f.fetch, time.Hour)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	down.Lock()
	failing = false
	down.Unlock()
	// Age the failure past the floor without sleeping five seconds.
	c.mu.Lock()
	e := c.values["a"]
	e.at = time.Now().Add(-retryFloor - time.Millisecond)
	c.values["a"] = e
	c.mu.Unlock()
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	if v, ok := c.Get("a"); !ok || v != "v" {
		t.Fatalf("Get after retry = %q, %v; want the recovered value", v, ok)
	}
	if n := f.numCalls(); n != 2 {
		t.Fatalf("fetches = %d, want 2 (one failure, one retry)", n)
	}
}

// A failed refresh keeps the last good value for GetStale, so an outage
// does not blank what the caller already showed.
func TestComputedCacheGetStaleSurvivesAFailedRefresh(t *testing.T) {
	var down sync.Mutex
	failing := false
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		down.Lock()
		defer down.Unlock()
		if failing {
			return nil, errors.New("down")
		}
		return map[string]string{keys[0]: "v"}, nil
	}}
	c := NewComputedCache[string, string](f.fetch, 20*time.Millisecond)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	down.Lock()
	failing = true
	down.Unlock()
	time.Sleep(30 * time.Millisecond)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	if _, ok := c.Get("a"); ok {
		t.Fatal("Get after a failed refresh must miss")
	}
	if v, ok := c.GetStale("a"); !ok || v != "v" {
		t.Fatalf("GetStale after a failed refresh = %q, %v; want the last good value", v, ok)
	}
}

// Per-row asks fold into one fetch: a table paints each cell with its own
// key, and the batch has to form anyway.
func TestComputedCacheFoldsPerRowAsksIntoOneFetch(t *testing.T) {
	var mu sync.Mutex
	var batches [][]string
	f := &countingFetcher{fn: func(keys []string) (map[string]string, error) {
		mu.Lock()
		batches = append(batches, append([]string(nil), keys...))
		mu.Unlock()
		out := map[string]string{}
		for _, k := range keys {
			out[k] = "v-" + k
		}
		return out, nil
	}}
	c := NewComputedCache[string, string](f.fetch, time.Minute)
	for _, k := range []string{"a", "b", "a", "c"} {
		c.Ensure([]string{k})
	}
	waitDrain(t, c)
	if n := f.numCalls(); n != 1 {
		t.Fatalf("fetches = %d, want one for every per-row ask: %v", n, batches)
	}
	mu.Lock()
	defer mu.Unlock()
	if got := batches[0]; len(got) != 3 {
		t.Fatalf("batch = %v, want a, b, c once each", got)
	}
	for _, k := range []string{"a", "b", "c"} {
		if v, ok := c.Get(k); !ok || v != "v-"+k {
			t.Errorf("Get(%q) = %q, %v", k, v, ok)
		}
	}
}
