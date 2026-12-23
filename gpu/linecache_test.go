package gpu

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestMixedLineCacheHits: laying out the same string and face twice returns
// the same cached *mixedLine, and the cache's dimensions each key a different
// line: a different weight, slant, oblique flag or size lays the string out
// again, because the fallback cut and the glyphs differ.
func TestMixedLineCacheHits(t *testing.T) {
	f := NewEbitenFace(canvas.FamilySans, 14, 400, false).(*ebitenFace)
	const s = "a κ b"
	first := f.layout(s)
	if first == nil {
		t.Fatal("layout returned nil for a line with a Greek letter")
	}
	if second := f.layout(s); second != first {
		t.Error("the same string and face laid out twice returned different *mixedLine pointers")
	}

	same := func(other *ebitenFace, what string) {
		if other.layout(s) == first {
			t.Errorf("a %s line reused the cached layout", what)
		}
	}
	same(NewEbitenFace(canvas.FamilySans, 14, 700, false).(*ebitenFace), "heavier weight")
	same(NewEbitenFace(canvas.FamilySans, 14, 400, true).(*ebitenFace), "italic flag")
	same(NewEbitenFace(canvas.FamilySans, 14.5, 400, false).(*ebitenFace), "other size")
	same(NewEbitenFace(canvas.FamilySerif, 14, 400, false).(*ebitenFace), "other family")
	// The oblique flag is part of the key, but a face built with it shears its
	// own runs too, so the layout differs in more than the flag.
	obl := &ebitenFace{f: gotextFace(canvas.FamilySans, 14, 400, false), oblique: true}
	if obl.layout(s) == first {
		t.Error("an oblique flag line reused the cached layout")
	}
}

// TestMixedLineCacheEvictsOne: a full line cache evicts exactly one line when
// a new one arrives — the least recently used — and keeps the 512 most
// recently used ones, as the face cache does.
func TestMixedLineCacheEvictsOne(t *testing.T) {
	lineCache.mu.Lock()
	clear(lineCache.m)
	lineCache.clock = 0
	lineCache.mu.Unlock()

	// 513 distinct lines in one face: insert the first 512. Plain letters in
	// front keep the key short enough to stay under the length cap.
	f := NewEbitenFace(canvas.FamilySans, 14, 400, false).(*ebitenFace)
	name := func(i int) string { return fmt.Sprintf("κ word %04d", i) }
	lines := make([]*mixedLine, lineCacheMax+1)
	for i := 0; i < lineCacheMax; i++ {
		lines[i] = f.layout(name(i))
		if lines[i] == nil {
			t.Fatalf("layout returned nil for line %d", i)
		}
	}

	// Touch entry 0 so entry 1 becomes the least recently used.
	if again := f.layout(name(0)); again != lines[0] {
		t.Fatal("the cache missed the line it had just stored")
	}

	// The 513th insertion evicts entry 1 alone.
	lines[lineCacheMax] = f.layout(name(lineCacheMax))

	lineCache.mu.Lock()
	defer lineCache.mu.Unlock()
	if len(lineCache.m) != lineCacheMax {
		t.Fatalf("cache holds %d lines after inserting one past full, want %d",
			len(lineCache.m), lineCacheMax)
	}
	key := func(i int) lineKey { return lineKey{face: f.f, weight: 400, text: name(i)} }
	if _, ok := lineCache.m[key(1)]; ok {
		t.Error("the least recently used line (1) was not evicted")
	}
	if _, ok := lineCache.m[key(0)]; !ok {
		t.Error("the most recently used line (0) was evicted")
	}
	if _, ok := lineCache.m[key(lineCacheMax)]; !ok {
		t.Error("the newly inserted line was not cached")
	}
	for i := 2; i < lineCacheMax; i++ {
		if _, ok := lineCache.m[key(i)]; !ok {
			t.Errorf("line %d was evicted; only line 1 should be", i)
		}
	}
}

// TestMixedLineCacheSkipsLongLines: a line longer than maxCachedLineBytes is
// laid out on every call — the split runs, but nothing is stored, so the
// cache never holds it.
func TestMixedLineCacheSkipsLongLines(t *testing.T) {
	long := strings.Repeat("κ ", maxCachedLineBytes)
	if len(long) <= maxCachedLineBytes {
		t.Fatalf("guard: %d bytes is not over the limit", len(long))
	}
	f := NewEbitenFace(canvas.FamilySans, 14, 400, false).(*ebitenFace)
	if f.layout(long) == nil {
		t.Fatal("layout returned nil for a long Greek line")
	}
	lineCache.mu.Lock()
	_, stored := lineCache.m[lineKey{face: f.f, weight: 400, text: long}]
	lineCache.mu.Unlock()
	if stored {
		t.Error("a line longer than the cache limit was stored")
	}
}

// TestMixedLineCacheSameMetrics: Advance and CaretOffsets give the same
// numbers with a cold and a warm cache — every string and face pairing
// TestFallbackMeasuresAsOnTheCPU already checks, measured twice from the same
// face, the first pass cold and the second warm from the line cache.
func TestMixedLineCacheSameMetrics(t *testing.T) {
	lines := []string{
		"ΔE ≤ 2.0", "α-synuclein at 10 µm", "μορφή Ωμέγα", "λ\u0301έ κϕ", "a ⚠\ufe0f b ✔",
		"a\u200eb\u200b\ufeffΔ\u2009c", "→ ≤ ∑", "plain words", "Δ\nκ",
	}
	for _, fam := range []canvas.Family{canvas.FamilySans, canvas.FamilySerif, canvas.FamilyMono} {
		for _, size := range []float64{11, 14.5, 33} {
			for _, weight := range []int{400, 600, 700} {
				for _, italic := range []bool{false, true} {
					g := NewEbitenFace(fam, size, weight, italic)
					at := fmt.Sprintf("%s %v/%d italic=%v", fam.TypefaceName(), size, weight, italic)
					coldAdv, coldCarets := map[string]int{}, map[string][]int{}
					for _, s := range lines {
						coldAdv[s], coldCarets[s] = g.Advance(s), g.CaretOffsets(s)
					}
					// Every line has now been laid out at least once:
					// the cache is warm for the fallback ones.
					for _, s := range lines {
						if a, b := g.Advance(s), coldAdv[s]; a != b {
							t.Errorf("%s %q: warm cache Advance %d, cold %d", at, s, a, b)
						}
						if a, b := g.CaretOffsets(s), coldCarets[s]; !slices.Equal(a, b) {
							t.Errorf("%s %q: warm cache carets %v, cold %v", at, s, a, b)
						}
					}
				}
			}
		}
	}
}

// TestMixedLineCacheNoFallbackTakesNoLock: a line the face draws alone never
// reaches the memo table, on its first layout or on any later one. layout
// asks canvas.SplitFallback before it builds a key, so the plain path builds
// no key, allocates nothing and takes lineCache.mu on no call at all: a
// layout run here must not deadlock, and the table must stay as small as it
// was.
func TestMixedLineCacheNoFallbackTakesNoLock(t *testing.T) {
	before := len(lineCache.m)
	f := NewEbitenFace(canvas.FamilySans, 14, 400, false).(*ebitenFace)
	done := make(chan int, 1)
	go func() {
		n := 0
		for _, s := range []string{"plain words", "12345 67890", "", " ", "a b\tc"} {
			if got := f.layout(s); got != nil {
				t.Errorf("layout(%q) returned a mixed line for a line the face draws alone", s)
			}
			n++
		}
		done <- n
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("a plain line took the line cache lock: layout consults the table before the no-fallback return")
	}
	lineCache.mu.Lock()
	defer lineCache.mu.Unlock()
	if n := len(lineCache.m); n != before {
		t.Errorf("the table holds %d lines after laying out plain lines, %d before", n, before)
	}
}
