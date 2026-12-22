package gpu

import (
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestFaceCacheEvictsOne: a full face cache evicts exactly one face when a new
// size is asked for — the least recently used — and keeps the 512 most
// recently used ones.
func TestFaceCacheEvictsOne(t *testing.T) {
	faceCache.mu.Lock()
	clear(faceCache.m)
	faceCache.clock = 0
	faceCache.mu.Unlock()

	size := func(i int) float64 { return 20 + float64(i)/1000 }
	key := func(i int) faceKey {
		return faceKey{fam: canvas.FamilySans, sizePx: size(i), weight: 400}
	}
	for i := 0; i < faceCacheMax; i++ {
		gotextFace(canvas.FamilySans, size(i), 400, false)
	}

	// Touch entry 0 so entry 1 becomes the least recently used.
	first := gotextFace(canvas.FamilySans, size(0), 400, false)
	if first == nil {
		t.Fatal("gotextFace returned nil")
	}

	// The 513th insertion evicts entry 1 alone.
	gotextFace(canvas.FamilySans, size(faceCacheMax), 400, false)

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
