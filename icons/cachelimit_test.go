package icons

import (
	"image"
	"sync"
	"testing"
)

// limitTestSet returns a Set with a package-private byte limit the test
// lowers, restored when the test ends, so every case here runs in a few
// milliseconds instead of building 16 MiB of rasters.
func limitTestSet(t *testing.T, limit int) *Set {
	t.Helper()
	old := rasterCacheBytesMax
	rasterCacheBytesMax = limit
	t.Cleanup(func() { rasterCacheBytesMax = old })
	s := NewSet("test")
	if err := s.RegisterImage("square", testMask()); err != nil {
		t.Fatalf("RegisterImage: %v", err)
	}
	return s
}

// cachedBytes returns the total byte cost the Set currently holds, summed
// from the entries themselves so the test does not trust totalBytes.
func cachedBytes(s *Set) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	total := 0
	for _, e := range s.cache {
		total += e.bytes
	}
	return total
}

// TestCacheTotalWithinLimit asks for one icon at 2000 sizes: a continuous
// zoom. Every step must stay under the byte limit, and totalBytes must track
// what the entries really cost. The sizes stay small — the fallback mask is
// 96px, and upscaling it to thousands of pixels is what makes a real zoom slow,
// not the bookkeeping under test — so the loop cycles a small range and still
// asks 2000 times.
func TestCacheTotalWithinLimit(t *testing.T) {
	const asks = 2000
	const minSize, maxSize = 8, 32 // 256 .. 4096 bytes each
	s := limitTestSet(t, 4096)     // room for one 32px raster, or one small run of them
	for i := 0; i < asks; i++ {
		size := minSize + i%(maxSize-minSize+1)
		if img := s.Get("square", size); img == nil {
			t.Fatalf("Get(square, %d) returned nil", size)
		}
		got := cachedBytes(s)
		if got > rasterCacheBytesMax {
			t.Fatalf("after ask %d (size %d): cached %d bytes, limit %d", i, size, got, rasterCacheBytesMax)
		}
		if s.totalBytes != got {
			t.Fatalf("after ask %d: totalBytes %d, entries %d", i, s.totalBytes, got)
		}
	}
}

// TestCacheEvictsLeastRecentlyUsed: an icon asked for between inserts
// survives while older ones go. The limit (6400 bytes) fits one 32px and one
// 24px raster exactly. Touching the 24px raster after the 32px insert makes
// the 32px one the least recently used, so a 25px insert (2500 bytes, which
// overflows the limit by 2500) evicts exactly that one entry.
func TestCacheEvictsLeastRecentlyUsed(t *testing.T) {
	s := limitTestSet(t, 6400) // 4096 + 2304
	older32 := cacheGet(t, s, 32)
	_ = cacheGet(t, s, 24) // asked for between the inserts
	_ = cacheGet(t, s, 24) // touched last: the 32px raster is now the LRU one

	_ = cacheGet(t, s, 25) // 2500 bytes: one eviction brings the total under the limit

	if got := cachedBytes(s); got > rasterCacheBytesMax {
		t.Fatalf("cached %d bytes after eviction, limit %d", got, rasterCacheBytesMax)
	}
	if hasEntry(t, s, 32) {
		t.Error("the least recently used entry was not evicted first: the untouched 32px raster survived")
	}
	if !hasEntry(t, s, 24) {
		t.Error("the 24px raster asked for between inserts was evicted instead of the older 32px one")
	}
	// Re-asking for the evicted size rasterises afresh: a new instance, so the
	// old one really left the cache rather than being overwritten in place.
	if fresh := cacheGet(t, s, 32); fresh == older32 {
		t.Error("the evicted 32px raster came back as the same instance")
	}
}

// cacheGet fetches a raster through Get, failing the test on nil.
func cacheGet(t *testing.T, s *Set, size int) image.Image {
	t.Helper()
	img := s.Get("square", size)
	if img == nil {
		t.Fatalf("Get(square, %d) returned nil", size)
	}
	return img
}

// hasEntry reports whether the Set still caches a raster at size.
func hasEntry(t *testing.T, s *Set, size int) bool {
	t.Helper()
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.cache[cacheKey{name: "square", size: size}]
	return ok
}

// TestCacheHitReturnsSameImageUnlocked pins that two Get calls for a cached
// key return the same image instance, and that a hit needs no write lock: it
// runs concurrently with goroutines that hold the write lock to insert.
func TestCacheHitReturnsSameImageUnlocked(t *testing.T) {
	s := limitTestSet(t, 1<<20)
	first := cacheGet(t, s, 24)
	// Writers insert and evict under the write lock while the hits below read
	// under the read lock; a hit that upgraded to a write lock would deadlock
	// (or race) instead of returning.
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for size := 25; size <= 40; size++ {
				s.Get("square", size)
			}
		}()
	}
	for i := 0; i < 64; i++ {
		if got := s.Get("square", 24); got != first {
			t.Fatalf("Get for a cached key returned a different image instance (%d)", i)
		}
	}
	wg.Wait()
	if got := s.Get("square", 24); got != first {
		t.Error("Get for a cached key returned a different image instance after the writers finished")
	}
}

// TestCacheReRegisterLowersTotal: re-registering a name still evicts its
// rasters and lowers the total the Set accounts for.
func TestCacheReRegisterLowersTotal(t *testing.T) {
	s := limitTestSet(t, 1<<20)
	_ = s.Get("square", 24)
	_ = s.Get("square", 32)
	before := cachedBytes(s)
	if before == 0 {
		t.Fatal("no rasters cached before re-registering")
	}
	if err := s.RegisterImage("square", testMask()); err != nil {
		t.Fatalf("RegisterImage: %v", err)
	}
	if got := cachedBytes(s); got != 0 {
		t.Errorf("re-registering left %d cached bytes, want 0", got)
	}
	if s.totalBytes != 0 {
		t.Errorf("totalBytes after re-register = %d, want 0", s.totalBytes)
	}
}

// TestCacheHitDoesNotAllocate: a hit allocates nothing — the tick lives in an
// atomic, so no entry is allocated and no map write happens on the read path.
func TestCacheHitDoesNotAllocate(t *testing.T) {
	s := limitTestSet(t, 1<<20)
	if s.Get("square", 24) == nil {
		t.Fatal("first Get returned nil")
	}
	if n := testing.AllocsPerRun(100, func() { s.Get("square", 24) }); n != 0 {
		t.Errorf("cache hit allocated %.1f times per run, want 0", n)
	}
}

// TestCacheConcurrentGetReturnsCachedInstance keeps the existing behaviour
// under eviction pressure: a racing Get returns the instance already cached,
// never a second raster of the same key.
func TestCacheConcurrentGetReturnsCachedInstance(t *testing.T) {
	s := limitTestSet(t, 1<<20)
	want := s.Get("square", 24)
	if want == nil {
		t.Fatal("first Get returned nil")
	}
	const n = 16
	var wg sync.WaitGroup
	results := make([]image.Image, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			results[idx] = s.Get("square", 24)
		}(i)
	}
	wg.Wait()
	for i := 1; i < n; i++ {
		if results[i] != want {
			t.Fatalf("concurrent Get(%d) returned a different image instance", i)
		}
	}
}
