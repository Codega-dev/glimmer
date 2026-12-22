package data

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestComputedCacheRemembersMissingKeys(t *testing.T) {
	now := time.Now()
	var mu sync.Mutex
	calls := map[string]int{}
	fetch := func(_ context.Context, keys []string) (map[string]string, error) {
		mu.Lock()
		for _, k := range keys {
			calls[k]++
		}
		mu.Unlock()
		return map[string]string{}, nil
	}
	c := NewComputedCache[string, string](fetch, time.Minute)
	c.now = func() time.Time { return now }

	c.Ensure([]string{"a"})
	waitDrain(t, c)

	mu.Lock()
	n := calls["a"]
	mu.Unlock()
	if n != 1 {
		t.Fatalf("fetches = %d, want 1", n)
	}
	if _, ok := c.Get("a"); ok {
		t.Fatal("missing key must report missing")
	}

	// Within the TTL: no refetch.
	c.Ensure([]string{"a"})
	time.Sleep(20 * time.Millisecond)
	mu.Lock()
	n2 := calls["a"]
	mu.Unlock()
	if n2 != 1 {
		t.Fatalf("fetches = %d within TTL, want 1", n2)
	}
	if _, ok := c.Get("a"); ok {
		t.Fatal("missing key must report missing")
	}

	// After the TTL: exactly one more fetch.
	now = now.Add(2 * time.Minute)
	c.Ensure([]string{"a"})
	waitDrain(t, c)
	mu.Lock()
	n3 := calls["a"]
	mu.Unlock()
	if n3 != 2 {
		t.Fatalf("fetches = %d after TTL, want 2", n3)
	}
	if _, ok := c.Get("a"); ok {
		t.Fatal("missing key must report missing")
	}
}

func TestComputedCacheForgetBeatsInflightFetch(t *testing.T) {
	var calls int32
	started := make(chan struct{})
	release := make(chan struct{})
	fetch := func(_ context.Context, keys []string) (map[string]string, error) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			close(started)
			<-release
		}
		return map[string]string{"a": "v-" + strconv.Itoa(int(n))}, nil
	}
	c := NewComputedCache[string, string](fetch, time.Hour)

	c.Ensure([]string{"a"})
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("fetch did not start")
	}

	c.Forget("a")
	close(release)

	waitDrain(t, c)
	if v, ok := c.Get("a"); ok {
		t.Fatalf("Get after forgotten in-flight fetch = %q %v, want miss", v, ok)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Fatalf("calls = %d, want 1 after first fetch", n)
	}

	c.Ensure([]string{"a"})
	waitDrain(t, c)
	if n := atomic.LoadInt32(&calls); n != 2 {
		t.Fatalf("calls = %d, want 2 after refetch", n)
	}
	if v, ok := c.Get("a"); !ok || v != "v-2" {
		t.Fatalf("Get after refetch = %q %v, want v-2", v, ok)
	}
}
