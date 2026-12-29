package render

import (
	"image"
	"slices"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

type blankEmojis struct{}

func (blankEmojis) HasEmoji(string) bool { return true }
func (blankEmojis) EmojiPicture(string) image.Image {
	return image.NewRGBA(image.Rect(0, 0, 8, 8))
}

// TestEmojiAreNeverCut: a line that runs full, an ellipsis and a click all keep
// to the sides of an emoji of several code points.
func TestEmojiAreNeverCut(t *testing.T) {
	canvas.SetEmojiSource(blankEmojis{})
	t.Cleanup(func() { canvas.SetEmojiSource(nil) })
	const (
		family = "👨\u200d👩\u200d👧"
		flag   = "🇳🇴"
		thumb  = "👍🏿"
	)
	word := strings.Repeat(family+flag+thumb+"e\u0301", 4)
	runes := []rune(word)
	whole := func(what string, lo, hi int) {
		t.Helper()
		if SnapGrapheme(runes, lo) != lo || SnapGrapheme(runes, hi) != hi || lo >= hi {
			t.Errorf("%s: runes %d to %d do not hold whole characters", what, lo, hi)
		}
	}
	em := MeasureUITextWidth(flag)
	offs := UITextCaretOffsets(word)
	widths := make([]int, len(runes))
	for i := range runes {
		widths[i] = offs[i+1] - offs[i]
	}
	for _, maxW := range []int{1, em - 1, em, em + 3, 3*em - 1, 5 * em} {
		lines, starts := WrapRunes(runes, maxW, MeasureUITextWidth, UITextPrefixOffsets)
		if strings.Join(lines, "") != word {
			t.Errorf("WrapRunes in %d loses text: %+q", maxW, lines)
		}
		for i, l := range lines {
			whole("WrapRunes", starts[i], starts[i]+len([]rune(l)))
			if maxW >= em && MeasureUITextWidth(l) > maxW {
				t.Errorf("WrapRunes: %+q is wider than %d", l, maxW)
			}
		}
		at := 0
		for _, l := range WrapTextWidths(runes, widths, maxW) {
			whole("WrapTextWidths", l.RuneStart, l.RuneEnd)
			if sum := offs[l.RuneEnd] - offs[l.RuneStart]; l.RuneStart != at || l.Width != sum {
				t.Errorf("WrapTextWidths in %d: line %+v, want it from %d and %d wide", maxW, l, at, sum)
			}
			at = l.RuneEnd
		}
		if at != len(runes) {
			t.Errorf("WrapTextWidths in %d ends at %d of %d", maxW, at, len(runes))
		}
	}
	for w := 1; w < MeasureUITextWidth(word); w += 3 {
		attr := TextAttr{Proportional: true}
		for _, fit := range []string{FitUITextWithEllipsis(word, w), FitRichTextWithEllipsis(word, w, attr)} {
			kept := []rune(strings.TrimSuffix(fit, "…"))
			if len(kept) > 0 && (!slices.Equal(kept, runes[:len(kept)]) || SnapGrapheme(runes, len(kept)) != len(kept)) {
				t.Errorf("in %d pixels the text is cut to %+q", w, fit)
			}
		}
		if col := UITextColumnAt(word, w); SnapGrapheme(runes, col) != col {
			t.Errorf("a click at %d lands inside a character, at rune %d", w, col)
		}
	}
}
