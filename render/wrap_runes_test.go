package render

import (
	"strings"
	"testing"
)

func fixedMeasure(s string) int {
	return len([]rune(s)) * 10
}

func fixedOffsets(s string) []int {
	r := []rune(s)
	off := make([]int, len(r)+1)
	for i := range r {
		off[i+1] = (i + 1) * 10
	}
	return off
}

func assertLines(t *testing.T, gotLines []string, gotStarts []int, wantLines []string, wantStarts []int) {
	t.Helper()
	if len(gotLines) != len(wantLines) {
		t.Fatalf("lines=%q starts=%v, want lines=%q starts=%v", gotLines, gotStarts, wantLines, wantStarts)
	}
	for i := range wantLines {
		if gotLines[i] != wantLines[i] || gotStarts[i] != wantStarts[i] {
			t.Fatalf("lines=%q starts=%v, want lines=%q starts=%v", gotLines, gotStarts, wantLines, wantStarts)
		}
	}
}

func TestWrapRunesRules(t *testing.T) {
	t.Run("empty input gives one empty line starting at 0", func(t *testing.T) {
		lines, starts := WrapRunes([]rune(""), 50, fixedMeasure, fixedOffsets)
		assertLines(t, lines, starts, []string{""}, []int{0})
	})
	t.Run("newline gives two empty lines starting at 0 and 1", func(t *testing.T) {
		lines, starts := WrapRunes([]rune("\n"), 50, fixedMeasure, fixedOffsets)
		assertLines(t, lines, starts, []string{"", ""}, []int{0, 1})
	})
	t.Run("a hard break splits with maxW 0", func(t *testing.T) {
		lines, starts := WrapRunes([]rune("a\nb"), 0, fixedMeasure, fixedOffsets)
		assertLines(t, lines, starts, []string{"a", "b"}, []int{0, 2})
	})
	t.Run("maxW <= 0 breaks only at newline", func(t *testing.T) {
		text := "alpha bravo charlie\ndelta echo"
		for _, maxW := range []int{0, -1, -100} {
			lines, starts := WrapRunes([]rune(text), maxW, fixedMeasure, fixedOffsets)
			assertLines(t, lines, starts, []string{"alpha bravo charlie", "delta echo"}, []int{0, 20})
		}
	})
	t.Run("break space is consumed and spaces before stay on the line", func(t *testing.T) {
		// "abcd ef gh" = 10 runes. maxW 50px = 5 runes.
		// "abcd " would be 5 chars but the space is the break candidate; it must
		// not trigger a break by its own width. The break happens at the space
		// after "abcd" (index 4): consumed, next line starts at 5. "ef gh" then
		// breaks at the space before "gh": "ef" keeps its trailing? no, "ef gh"
		// is "ef", space, "gh" -> break at space index 7 overall, line "ef" and "gh".
		lines, starts := WrapRunes([]rune("abcd ef gh"), 50, fixedMeasure, fixedOffsets)
		assertLines(t, lines, starts, []string{"abcd", "ef gh"}, []int{0, 5})
		// The consumed break space is gone: rejoining with a single space gives words.
		if got := strings.Join(lines, " "); got != "abcd ef gh" {
			t.Fatalf("joined=%q", got)
		}
		// Spaces before the break space remain on the line.
		lines2, starts2 := WrapRunes([]rune("a  b c"), 40, fixedMeasure, fixedOffsets)
		assertLines(t, lines2, starts2, []string{"a  b", "c"}, []int{0, 5})
	})
	t.Run("a word wider than maxW breaks mid-word", func(t *testing.T) {
		lines, starts := WrapRunes([]rune("abcdefgh"), 30, fixedMeasure, fixedOffsets)
		assertLines(t, lines, starts, []string{"abc", "def", "gh"}, []int{0, 3, 6})
	})
	t.Run("a line never measures more than maxW unless it is one rune", func(t *testing.T) {
		text := "alpha bravo charlie delta echo foxtrot golf hotel"
		runes := []rune(text)
		for _, maxW := range []int{30, 50, 70, 120} {
			lines, _ := WrapRunes(runes, maxW, fixedMeasure, fixedOffsets)
			for i, ln := range lines {
				w := fixedMeasure(ln)
				n := len([]rune(ln))
				if w > maxW && n > 1 {
					t.Fatalf("maxW=%d line %d %q width=%d (>maxW and not a single rune)", maxW, i, ln, w)
				}
			}
		}
		// Single rune wider than maxW is emitted as its own line.
		lines, starts := WrapRunes([]rune("Z"), 5, fixedMeasure, fixedOffsets)
		assertLines(t, lines, starts, []string{"Z"}, []int{0})
	})
}

func TestWrapRunesWidthMatchesWrapRunes(t *testing.T) {
	paragraphs := []string{
		"hello world\nthis is a test",
		"alpha  beta   gamma\n\ndelta",
		"supercalifragilisticexpialidocious word",
		"runs  of   spaces and longwordsthatmustbreak",
		"a b c d e f g h i j k l m n o p",
		"\nleading and trailing\n",
		"oneverylongword",
	}
	for _, text := range paragraphs {
		runes := []rune(text)
		for maxW := 30; maxW <= 200; maxW += 10 {
			wantLines, wantStarts := WrapRunes(runes, maxW, fixedMeasure, fixedOffsets)
			gotLines, gotStarts := WrapRunesWidth(runes, maxW, func(lo, hi int) int {
				return fixedMeasure(string(runes[lo:hi]))
			})
			if len(gotLines) != len(wantLines) {
				t.Fatalf("maxW=%d text=%q lines=%q want=%q", maxW, text, gotLines, wantLines)
			}
			for i := range wantLines {
				if gotLines[i] != wantLines[i] || gotStarts[i] != wantStarts[i] {
					t.Fatalf("maxW=%d text=%q i=%d got=(%q,%d) want=(%q,%d)", maxW, text, i, gotLines[i], gotStarts[i], wantLines[i], wantStarts[i])
				}
			}
		}
	}
}
