package gpu

import (
	"sync"

	text "github.com/hajimehoshi/ebiten/v2/text/v2"
)

// This file holds the memo table behind (*ebitenFace).layout. A line the
// fallback font has a part in is split into runs, shaped and fitted into
// cells on every Advance, every caret computation and every frame that draws
// it; the table lays such a line out once and shares the result. Lines the
// face draws alone are not part of it: layout returns nil for them before the
// table is consulted, so the common path gains no lock and no allocation.

// lineCacheMax bounds the mixed-line cache. Past it the least recently used
// line is evicted, as the face cache in text.go is, so the lines in current
// use survive instead of the whole cache rebuilding in one frame.
const lineCacheMax = 512

// maxCachedLineBytes is the longest line the cache stores. A very long line
// would hold its runs, cells and glyph lists for the cache's lifetime while
// paying for a map scan to evict around it, and the split is cheap relative
// to the memory a handful of them ties up.
const maxCachedLineBytes = 4096

// lineKey names one laid-out line: the face it is laid out in (its size and
// glyphs are part of the face's identity), the weight and italic that pick
// the fallback cut, the oblique flag that shears the fallback runs, and the
// line itself. emoji is the canvas.EmojiGeneration it was laid out in.
type lineKey struct {
	face    *text.GoTextFace
	weight  int
	italic  bool
	oblique bool
	text    string
	emoji   uint64
}

// mixedLineEntry is one cached line and the tick it was last used. The entry
// is allocated only on insert, so a cache hit updates lastUsed without
// allocating.
type mixedLineEntry struct {
	line     *mixedLine
	lastUsed uint64
}

var lineCache = struct {
	mu    sync.Mutex
	clock uint64
	m     map[lineKey]*mixedLineEntry
}{m: map[lineKey]*mixedLineEntry{}}

// lookupMixedLine returns the cached line for key, marking it most recently
// used. ok is false when key is not in the cache.
func lookupMixedLine(key lineKey) (line *mixedLine, ok bool) {
	lineCache.mu.Lock()
	defer lineCache.mu.Unlock()
	if e, ok := lineCache.m[key]; ok {
		lineCache.clock++
		e.lastUsed = lineCache.clock
		return e.line, true
	}
	return nil, false
}

// storeMixedLine caches line under key, evicting the least recently used
// line when the cache is full. Lines longer than maxCachedLineBytes are not
// stored.
func storeMixedLine(key lineKey, line *mixedLine) {
	if len(key.text) > maxCachedLineBytes {
		return
	}
	lineCache.mu.Lock()
	defer lineCache.mu.Unlock()
	if len(lineCache.m) >= lineCacheMax {
		var (
			victim     lineKey
			oldest     uint64
			haveVictim bool
		)
		for k, e := range lineCache.m {
			if !haveVictim || e.lastUsed < oldest {
				victim, oldest, haveVictim = k, e.lastUsed, true
			}
		}
		if haveVictim {
			delete(lineCache.m, victim)
		}
	}
	lineCache.clock++
	lineCache.m[key] = &mixedLineEntry{line: line, lastUsed: lineCache.clock}
}
