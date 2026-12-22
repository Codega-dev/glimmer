package gpu

import (
	"image"
	"testing"
)

// TestSourceTextureCacheEvictsOne: a full source texture cache evicts exactly
// one entry when a new source arrives — the least recently used — and keeps
// the 512 most recently used ones.
func TestSourceTextureCacheEvictsOne(t *testing.T) {
	for _, e := range sourceTextures {
		e.img.Deallocate()
	}
	clear(sourceTextures)
	sourceTextureClock = 0
	t.Cleanup(func() {
		for _, e := range sourceTextures {
			e.img.Deallocate()
		}
		clear(sourceTextures)
		sourceTextureClock = 0
	})

	imgs := make([]*image.RGBA, maxSourceTextures+1)
	for i := range imgs {
		imgs[i] = image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	for i := 0; i < maxSourceTextures; i++ {
		sourceTexture(imgs[i])
	}
	if len(sourceTextures) != maxSourceTextures {
		t.Fatalf("cache holds %d entries after filling, want %d", len(sourceTextures), maxSourceTextures)
	}

	// Touch entry 0 so entry 1 becomes the least recently used.
	first := sourceTextures[imgs[0]].img
	if got := sourceTexture(imgs[0]); got != first {
		t.Fatal("cache hit built a second texture for the same source")
	}

	// The 513th insertion evicts entry 1 alone.
	sourceTexture(imgs[maxSourceTextures])
	if len(sourceTextures) != maxSourceTextures {
		t.Fatalf("cache holds %d entries after inserting one past full, want %d",
			len(sourceTextures), maxSourceTextures)
	}
	if _, ok := sourceTextures[imgs[1]]; ok {
		t.Error("the least recently used entry (1) was not evicted")
	}
	if e, ok := sourceTextures[imgs[0]]; !ok || e.img != first {
		t.Error("the most recently used entry (0) was evicted")
	}
	for i := 2; i <= maxSourceTextures; i++ {
		if _, ok := sourceTextures[imgs[i]]; !ok {
			t.Errorf("entry %d was evicted; only entry 1 should be", i)
		}
	}
}
