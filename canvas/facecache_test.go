package canvas

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// drawWith paints one line in f and returns the pixels.
func drawWith(f Face) []byte {
	s := NewCPUSurface(220, 40)
	s.DrawText("Request Enqueue 0123", f, image.Pt(4, 26), color.Black)
	return append([]byte(nil), s.Image().Pix...)
}

// TestCPUFace_SizeNeverDependsOnEarlierRequests asks for two sizes closer
// together than a quarter of a pixel, in both orders: each draws and measures
// as a face built at that size with no cache, whichever came first.
func TestCPUFace_SizeNeverDependsOnEarlierRequests(t *testing.T) {
	sizes := [2]float64{13.02, 13.11}
	for _, order := range [][2]int{{0, 1}, {1, 0}} {
		faceCache.mu.Lock()
		clear(faceCache.m)
		faceCache.mu.Unlock()
		for _, i := range order {
			got := CPUFace(FamilySans, sizes[i], 400, false)
			want := newGoTextFace(bundledSource(FamilySans, false), sizes[i], 400, false)
			if !bytes.Equal(drawWith(got), drawWith(want)) {
				t.Errorf("order %v: size %v draws as another size", order, sizes[i])
			}
		}
	}
	if CPUFace(FamilySans, sizes[0], 400, false) != CPUFace(FamilySans, sizes[0], 400, false) {
		t.Error("the same request built two faces: the cache is not used")
	}
}

// TestCPUFace_CacheIsBounded: a zoom that asks for a new size every frame must
// not grow the cache without end.
func TestCPUFace_CacheIsBounded(t *testing.T) {
	for i := 0; i < 3*faceCacheMax; i++ {
		CPUFace(FamilySans, 10+float64(i)/1000, 400, false)
	}
	faceCache.mu.Lock()
	n := len(faceCache.m)
	faceCache.mu.Unlock()
	if n > faceCacheMax {
		t.Errorf("the cache holds %d faces, want at most %d", n, faceCacheMax)
	}
}

// TestFaceCacheEvictsOne: a full face cache evicts exactly one face when a new
// size is asked for — the least recently used — and keeps the 512 most
// recently used ones.
func TestFaceCacheEvictsOne(t *testing.T) {
	faceCache.mu.Lock()
	clear(faceCache.m)
	faceCache.clock = 0
	faceCache.mu.Unlock()

	size := func(i int) float64 { return 20 + float64(i)/1000 }
	key := func(i int) cpuFaceKey {
		return cpuFaceKey{fam: FamilySans, sizePx: size(i), weight: 400}
	}
	for i := 0; i < faceCacheMax; i++ {
		cpuFaceFor(FamilySans, size(i), 400, false)
	}

	// Touch entry 0 so entry 1 becomes the least recently used.
	first := cpuFaceFor(FamilySans, size(0), 400, false)
	if first == nil {
		t.Fatal("cpuFaceFor returned nil")
	}

	// The 513th insertion evicts entry 1 alone.
	cpuFaceFor(FamilySans, size(faceCacheMax), 400, false)

	faceCache.mu.Lock()
	defer faceCache.mu.Unlock()
	if len(faceCache.m) != faceCacheMax {
		t.Fatalf("cache holds %d faces after inserting one past full, want %d",
			len(faceCache.m), faceCacheMax)
	}
	if _, ok := faceCache.m[key(1)]; ok {
		t.Error("the least recently used face (1) was not evicted")
	}
	if _, ok := faceCache.m[key(0)]; !ok {
		t.Error("the most recently used face (0) was evicted")
	}
	if _, ok := faceCache.m[key(faceCacheMax)]; !ok {
		t.Error("the newly inserted face was not cached")
	}
	for i := 2; i < faceCacheMax; i++ {
		if _, ok := faceCache.m[key(i)]; !ok {
			t.Errorf("face %d was evicted; only face 1 should be", i)
		}
	}
}
