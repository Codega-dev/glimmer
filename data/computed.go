package data

import (
	"context"
	"sync"
	"time"
)

// BatchFunc resolves derived values for many keys in one call: a
// dropdown of legal moves for fifty states, an SLA standing for fifty
// tickets. Batching is mandatory, not an optimisation — a per-row
// signature would N+1 every table that uses it.
//
// The function is pure transport: it maps keys to values and reports
// errors. Caching, dedup, TTL, and readiness live in ComputedCache;
// domain validation lives with the caller.
//
// **invariant:** implementations never block on UI state and never
// retain the values they return — the cache owns retention.
type BatchFunc[K comparable, V any] func(ctx context.Context, keys []K) (map[K]V, error)

// ComputedCache memoizes batch resolutions behind Get/Ensure/Drain: Get
// serves hits without blocking, Ensure fires exactly one background
// fetch per missing key set, and Drain reports completed fetches so the
// host can repaint. It is PagedSource's sibling for values that are
// computed elsewhere rather than stored: the same generics, the same
// poll-on-the-UI-goroutine discipline as Poller.
//
// A zero ComputedCache is unusable — construct with NewComputedCache.
// It is safe for concurrent use: fetches run off-goroutine while reads
// stay lock-guarded and synchronous.
//
// **invariant:** every key handed to the fetch func was missing or stale
// at Ensure time; every completed fetch flips Drain exactly once; a key
// is never fetched twice concurrently.
type ComputedCache[K comparable, V any] struct {
	fetch BatchFunc[K, V]
	ttl   time.Duration

	mu       sync.Mutex
	values   map[K]cacheEntry[V]
	inflight map[K]bool
	ready    bool
}

type cacheEntry[V any] struct {
	value  V
	at     time.Time
	failed bool
}

// retryFloor bounds refetch of failed keys when the TTL is zero or
// absurdly small: without it a persistently failing backend would be
// re-fetched every frame.
const retryFloor = 5 * time.Second

// NewComputedCache builds a cache over fetch with per-entry TTL. A zero
// TTL disables expiry (entries live until replaced by a fresher fetch);
// callers that need revalidation pass a real duration.
func NewComputedCache[K comparable, V any](fetch BatchFunc[K, V], ttl time.Duration) *ComputedCache[K, V] {
	return &ComputedCache[K, V]{
		fetch:    fetch,
		ttl:      ttl,
		values:   map[K]cacheEntry[V]{},
		inflight: map[K]bool{},
	}
}

// Get serves a cached value, or false when missing, stale, or
// last-fetch-failed. Failures read as missing so the caller repaints
// from fallback content and calls Ensure — the expired entry keeps
// serving nowhere.
func (c *ComputedCache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.values[key]
	if !ok || e.failed {
		var zero V
		return zero, false
	}
	if c.ttl > 0 && time.Since(e.at) >= c.ttl {
		var zero V
		return zero, false
	}
	return e.value, true
}

// GetStale serves the last fetched value regardless of TTL (but never
// a failed outcome): the stale-while-revalidate half of Get. Callers
// that must stay usable during refresh pair it with Ensure — serve the
// stale list now, repaint when Drain fires.
func (c *ComputedCache[K, V]) GetStale(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.values[key]
	if !ok || e.failed {
		var zero V
		return zero, false
	}
	return e.value, true
}

// Ensure fetches every missing-or-stale key in one background call. Keys
// already inflight, or failed within the retry window, are skipped, so
// fifty rows needing the same value cause one fetch, not fifty, and a
// dead backend costs one attempt per window, not one per frame.
// Hit-only sets do nothing. The fetch runs with a background context:
// callers pass cancellation through Drain polling lifetimes, not through
// Ensure.
func (c *ComputedCache[K, V]) Ensure(keys []K) {
	c.mu.Lock()
	var missing []K
	for _, k := range keys {
		if c.inflight[k] {
			continue
		}
		if e, ok := c.values[k]; ok {
			if e.failed {
				window := c.ttl
				if window < retryFloor {
					window = retryFloor
				}
				if time.Since(e.at) < window {
					continue
				}
			} else if c.ttl <= 0 || time.Since(e.at) < c.ttl {
				continue
			}
		}
		c.inflight[k] = true
		missing = append(missing, k)
	}
	c.mu.Unlock()
	if len(missing) == 0 {
		return
	}
	go c.fetchMissing(missing)
}

func (c *ComputedCache[K, V]) fetchMissing(keys []K) {
	values, err := c.fetch(context.Background(), keys)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		for _, k := range keys {
			if v, ok := values[k]; ok {
				c.values[k] = cacheEntry[V]{value: v, at: time.Now()}
			}
		}
	} else {
		// Failed outcomes cache as failures: Get keeps missing (the
		// caller degrades) while Ensure backs off to the retry window
		// instead of hammering a dead backend every frame.
		for _, k := range keys {
			c.values[k] = cacheEntry[V]{at: time.Now(), failed: true}
		}
	}
	for _, k := range keys {
		delete(c.inflight, k)
	}
	c.ready = true
}

// Drain reports whether any background fetch has completed since the
// last call, clearing the flag. The host calls it on the UI goroutine
// each frame and repaints on true — the same contract as TransitionOptions
// consumers already honour, now behind one shared type.
func (c *ComputedCache[K, V]) Drain() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := c.ready
	c.ready = false
	return r
}

// Forget drops one key so the next Ensure refetches it. Targeted
// invalidation for callers that know exactly what changed; everyone
// else waits out the TTL.
func (c *ComputedCache[K, V]) Forget(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.values, key)
}
