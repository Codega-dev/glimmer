package canvas

import "testing"

// Measuring text is the hot path under layout: a wrapping Label measures one
// prefix per rune on every Measure, and anything that reflows the tree — a
// drag opening a drop gap, a resize — re-runs that on every mouse move. Two
// properties keep that affordable, and both are easy to lose in a refactor of
// the shaping walk, so they are pinned here. The bug they come from: dragging
// a row between two trees stalled ~400 ms per frame because each reflow
// re-shaped every label prefix AND pulled each glyph's outline to do it.

// TestMeasureSkipsGlyphOutlines: the measuring walk must not fetch and scale
// glyph contours. Only the drawing walk needs them, and building them costs
// more than the shaping that produced the glyph.
func TestMeasureSkipsGlyphOutlines(t *testing.T) {
	f := cpuFaceFor(FamilySans, 14, 400, false)

	drawn := 0
	f.shapeGlyphs("Hg", true, func(g glyphInstance) {
		if len(g.segs) > 0 {
			drawn++
		}
	})
	if drawn == 0 {
		t.Fatal("drawing walk produced no glyph outlines — the fixture text should have visible glyphs")
	}

	glyphs := 0
	f.shapeGlyphs("Hg", false, func(g glyphInstance) {
		glyphs++
		if len(g.segs) != 0 {
			t.Errorf("measuring walk carried %d outline segments; measuring reads advances only", len(g.segs))
		}
		if g.xAdv == 0 {
			t.Error("measuring walk produced a zero advance — it still has to shape")
		}
	})
	if glyphs != drawn {
		t.Errorf("measuring walk saw %d glyphs, drawing walk saw %d — both must shape the same run", glyphs, drawn)
	}
}

// TestAdvanceIsMemoized: repeat measurements of the same string are served
// from the per-face memo rather than re-shaped, and the memo returns what a
// cold shape returns.
func TestAdvanceIsMemoized(t *testing.T) {
	// A private face, so a warm process-wide cache can't mask a broken memo.
	f := newGoTextFace(bundledSource(FamilySans, false), 14, 400, false)
	const s = "drag to reorder · drop a field to add"

	cold := f.Advance(s)
	if cold <= 0 {
		t.Fatalf("Advance(%q) = %d, want a positive width", s, cold)
	}
	if _, cached := f.cachedAdvance(s); !cached {
		t.Fatal("measuring a string did not populate the advance memo — every relayout would re-shape it")
	}
	if warm := f.Advance(s); warm != cold {
		t.Errorf("memoized Advance = %d, cold = %d — the memo must not change the metric", warm, cold)
	}

	// The memo is per (face, string): a heavier cut of the same text is its own
	// entry, not a stale hit on the regular one.
	bold := newGoTextFace(bundledSource(FamilySans, false), 14, 700, false)
	if bold.Advance(s) <= cold {
		t.Errorf("bold Advance = %d, regular = %d — a heavier weight must measure wider", bold.Advance(s), cold)
	}
}

// TestAdvanceMemoStaysBounded: the memo must not grow without limit — an
// editor retyping a paragraph feeds it a new string per keystroke.
func TestAdvanceMemoStaysBounded(t *testing.T) {
	f := newGoTextFace(bundledSource(FamilySans, false), 14, 400, false)
	for i := 0; i < advanceCacheMax+50; i++ {
		f.putAdvance(string(rune('a'+i%26))+string(rune(i)), i)
	}
	if len(f.advCache) > advanceCacheMax {
		t.Errorf("advance memo holds %d entries, cap is %d", len(f.advCache), advanceCacheMax)
	}
}
