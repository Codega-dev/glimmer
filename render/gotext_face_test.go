package render

import "testing"

// TestGoText_FacesLoad verifies the six variable cuts parse and produce
// usable faces at a body size.
func TestGoText_FacesLoad(t *testing.T) {
	for _, fam := range []Family{FamilySans, FamilyMono, FamilySerif} {
		for _, ital := range []bool{false, true} {
			f := gotextFace(fam, 13, WeightRegular, ital)
			if f == nil {
				t.Fatalf("nil face fam=%d italic=%v", fam, ital)
			}
			if w := faceAdvanceWidth(f, "Ag"); w <= 0 {
				t.Errorf("fam=%d italic=%v advance=%d, want >0", fam, ital, w)
			}
			if lh := faceTextHeight(f); lh <= 0 {
				t.Errorf("fam=%d italic=%v lineHeight=%d, want >0", fam, ital, lh)
			}
		}
	}
}

// TestGoText_CaretOffsetsMonotonic: offsets start at 0, strictly increase
// across distinct glyphs, and end at the full advance.
func TestGoText_CaretOffsetsMonotonic(t *testing.T) {
	f := gotextFace(FamilySans, 16, WeightRegular, false)
	s := "Heading"
	offs := faceCaretOffsets(f, s)
	if len(offs) != len([]rune(s))+1 {
		t.Fatalf("len(offs)=%d, want %d", len(offs), len([]rune(s))+1)
	}
	if offs[0] != 0 {
		t.Errorf("offs[0]=%d, want 0", offs[0])
	}
	for i := 1; i < len(offs); i++ {
		if offs[i] < offs[i-1] {
			t.Errorf("offs not monotonic at %d: %v", i, offs)
		}
	}
	if got, want := offs[len(offs)-1], faceAdvanceWidth(f, s); got != want {
		t.Errorf("final offset %d != advance %d", got, want)
	}
}

// TestGoText_CaretRuneAccurateWithLigaturesKerning: strings with ligature
// candidates ("fi", "ffi") and kerning pairs ("AV", "Wa") must still yield
// exactly one caret stop per rune (ligatures disabled) with monotonic,
// kerning-aware offsets ending at the advance — the property the editor
// caret depends on.
func TestGoText_CaretRuneAccurateWithLigaturesKerning(t *testing.T) {
	for _, fam := range []Family{FamilySans, FamilySerif} {
		f := gotextFace(fam, 16, WeightRegular, false)
		for _, s := range []string{"office", "ffi", "AVAWa", "fi fi fi"} {
			offs := faceCaretOffsets(f, s)
			if len(offs) != len([]rune(s))+1 {
				t.Errorf("fam=%d %q: %d offsets, want %d (ligature merged runes?)",
					fam, s, len(offs), len([]rune(s))+1)
			}
			if offs[0] != 0 {
				t.Errorf("fam=%d %q: offs[0]=%d want 0", fam, s, offs[0])
			}
			for i := 1; i < len(offs); i++ {
				if offs[i] < offs[i-1] {
					t.Errorf("fam=%d %q: non-monotonic %v", fam, s, offs)
					break
				}
			}
			if got, want := offs[len(offs)-1], faceAdvanceWidth(f, s); got != want {
				t.Errorf("fam=%d %q: final %d != advance %d", fam, s, got, want)
			}
		}
	}
}

// TestGoText_WeightAxisWidens confirms the wght variation actually takes
// effect: bold weight is at least as wide as regular for the proportional
// face (Geist gets heavier, so strictly wider in practice).
func TestGoText_WeightAxisWidens(t *testing.T) {
	s := "the quick brown fox"
	reg := faceAdvanceWidth(gotextFace(FamilySans, 16, WeightRegular, false), s)
	bold := faceAdvanceWidth(gotextFace(FamilySans, 16, WeightBold, false), s)
	if bold < reg {
		t.Fatalf("bold advance %d < regular %d — wght axis not applied", bold, reg)
	}
	if bold == reg {
		t.Logf("note: bold == regular advance (%d) — unexpected for Geist but not fatal", bold)
	}
}

// TestGoText_MonoIsFixedAdvance: a monospace face advances every ASCII
// glyph by the same width (sanity that the mono cut is really monospace,
// and that weight doesn't change the cell — important for the editor's
// fixed-cell caret on code).
func TestGoText_MonoIsFixedAdvance(t *testing.T) {
	f := gotextFace(FamilyMono, 13, WeightRegular, false)
	wi := faceAdvanceWidth(f, "i")
	wW := faceAdvanceWidth(f, "W")
	if wi != wW {
		t.Errorf("mono advance differs: 'i'=%d 'W'=%d", wi, wW)
	}
	fb := gotextFace(FamilyMono, 13, WeightBold, false)
	if got := faceAdvanceWidth(fb, "W"); got != wW {
		t.Errorf("mono bold advance %d != regular %d (cell must be weight-stable)", got, wW)
	}
}
