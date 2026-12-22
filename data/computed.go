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
// serves hits without blocking, Ensure queues missing keys and one
// background fetch resolves every key queued within batchWindow, and Drain
// reports completed fetches so the host can repaint. It is PagedSource's sibling for values that are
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
// **invariant:** a key the backend answers with no value is remembered as
// a fresh "no value" entry for the TTL, so it is fetched at most once
// per TTL (Get still reports it as missing).
// **invariant:** Forget wins over an in-flight fetch: a result that
// arrives for a key forgotten after that fetch started is not stored as
// fresh, and the key is fetched again on the next Ensure.
type ComputedCache[K comparable, V any] struct {
	fetch BatchFunc[K, V]
	ttl   time.Duration

	mu        sync.Mutex
	values    map[K]cacheEntry[V]
	inflight  map[K]bool
	forgotten map[K]struct{}
	ready     bool
	pending   []K  // keys queued by Ensure for the next fetch
	queued    bool // a fetch of pending is scheduled

	now func() time.Time
}

// batchWindow is how long Ensure holds queued keys before fetching them.
// Callers ask per row — a table paints fifty cells, each asking for its
// own state — so without the window every distinct key is its own
// round trip and the batch the BatchFunc promises never forms. A paint
// pass or a warm loop finishes well inside it.
const batchWindow = 10 * time.Millisecond

type cacheEntry[V any] struct {
	value    V
	hasValue bool      // value came from a successful fetch
	at       time.Time // when the last fetch for this key finished
	failed   bool      // the last fetch failed
	fails    int       // consecutive failed fetches
}

// retryFloor and retryCeiling bound the backoff for failed keys: the
// first retry waits retryFloor, each further failure doubles the wait,
// up to retryCeiling. The TTL plays no part — a transient outage (a
// laptop waking with no DNS yet) recovers within seconds, not one full
// TTL later, while a dead backend still costs one fetch a minute, not
// one per frame.
const (
	retryFloor   = 5 * time.Second
	retryCeiling = time.Minute
)

// retryWindow is how long a key that has failed fails times in a row
// waits before Ensure fetches it again.
func retryWindow(fails int) time.Duration {
	w := retryFloor
	for i := 1; i < fails && w < retryCeiling; i++ {
		w *= 2
	}
	if w > retryCeiling {
		w = retryCeiling
	}
	return w
}

// NewComputedCache builds a cache over fetch with per-entry TTL. A zero
// TTL disables expiry (entries live until replaced by a fresher fetch);
// callers that need revalidation pass a real duration.
func NewComputedCache[K comparable, V any](fetch BatchFunc[K, V], ttl time.Duration) *ComputedCache[K, V] {
	return &ComputedCache[K, V]{
		fetch:     fetch,
		ttl:       ttl,
		values:    map[K]cacheEntry[V]{},
		inflight:  map[K]bool{},
		forgotten: map[K]struct{}{},
		now:       time.Now,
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
	if !ok || e.failed || !e.hasValue {
		var zero V
		return zero, false
	}
	if c.ttl > 0 && c.now().Sub(e.at) >= c.ttl {
		var zero V
		return zero, false
	}
	return e.value, true
}

// GetStale serves the last successfully fetched value regardless of TTL
// or of later failed refreshes (a failure has no value of its own): the
// stale-while-revalidate half of Get. Callers that must stay usable
// during refresh — or through an outage — pair it with Ensure: serve the
// stale list now, repaint when Drain fires.
func (c *ComputedCache[K, V]) GetStale(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.values[key]
	if !ok || !e.hasValue {
		var zero V
		return zero, false
	}
	return e.value, true
}

// Ensure queues every missing-or-stale key for a background fetch; keys
// queued by every Ensure within batchWindow go out in one call, so fifty
// rows each asking for their own key cause one fetch, not fifty. Keys
// already inflight (queued or fetching), or failed within their retry
// window (see retryWindow), are skipped, so rows sharing a key never
// refetch it and a dead backend costs one attempt per window, not one
// per frame.
// Hit-only sets do nothing. The fetch runs with a background context:
// callers pass cancellation through Drain polling lifetimes, not through
// Ensure.
func (c *ComputedCache[K, V]) Ensure(keys []K) {
	c.mu.Lock()
	for _, k := range keys {
		if c.inflight[k] {
			continue
		}
		if e, ok := c.values[k]; ok {
			if e.failed {
				if c.now().Sub(e.at) < retryWindow(e.fails) {
					continue
				}
			} else if c.ttl <= 0 || c.now().Sub(e.at) < c.ttl {
				continue
			}
		}
		c.inflight[k] = true
		c.pending = append(c.pending, k)
	}
	if len(c.pending) == 0 || c.queued {
		c.mu.Unlock()
		return
	}
	c.queued = true
	c.mu.Unlock()
	go c.fetchQueued()
}

// fetchQueued waits out batchWindow, then fetches every key queued by
// then in one call. Keys queued after it takes the set start the next
// window.
func (c *ComputedCache[K, V]) fetchQueued() {
	time.Sleep(batchWindow)
	c.mu.Lock()
	keys := c.pending
	c.pending = nil
	c.queued = false
	c.mu.Unlock()
	c.fetchMissing(keys)
}

func (c *ComputedCache[K, V]) fetchMissing(keys []K) {
	values, err := c.fetch(context.Background(), keys)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		for _, k := range keys {
			if _, forgotten := c.forgotten[k]; forgotten {
				continue
			}
			if v, ok := values[k]; ok {
				c.values[k] = cacheEntry[V]{value: v, hasValue: true, at: c.now()}
			} else {
				c.values[k] = cacheEntry[V]{hasValue: false, at: c.now()}
			}
		}
	} else {
		// Failed outcomes cache as failures: Get keeps missing (the
		// caller degrades), GetStale keeps serving the last good value,
		// and Ensure backs off instead of hammering a dead backend
		// every frame.
		for _, k := range keys {
			if _, forgotten := c.forgotten[k]; forgotten {
				continue
			}
			e := c.values[k]
			e.at = c.now()
			e.failed = true
			e.fails++
			c.values[k] = e
		}
	}
	for _, k := range keys {
		delete(c.inflight, k)
		delete(c.forgotten, k)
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
	if c.inflight[key] {
		c.forgotten[key] = struct{}{}
	}
}
