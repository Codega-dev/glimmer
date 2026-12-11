package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// wrapSamples are strings whose greedy break lands near a boundary — the case
// that exposed the bug. The last of them carries hard newlines so the
// paragraph splitter is exercised too.
var wrapSamples = []string{
	"conformance: raw-color at pages/wiki.glimmer.go:40",
	"conformance: hand-drawing at widgets/colorramp.go:644",
	"conformance: raw-color at glimmer/inputs/zzdemo_rawcolor.go:8",
	"page: clipping in pages/configure_data.glimmer.go",
	"a bb ccc dddd eeeee ffffff ggggggg hhhhhhhh",
	"supercalifragilisticexpialidocious and some ordinary words after it",
	"The conformance rule `raw-color` reports a violation:\n\n" +
		"pages/wiki.glimmer.go:40 — raw color literal color.RGBA{R: 0x..} — " +
		"pull from theme.Active().Tokens.* or a per-widget Style table (CLAUDE.md §5)",
}

// TestLabel_NaturalWidthIsAFixedPointOfTheWrap pins the invariant a
// shrink-to-fit caller depends on. Measure reports the widest line it wrapped
// to; a parent that lays the label out at exactly that width (Tree does, for
// every cell) makes Draw re-wrap at it. If a second wrap at the reported width
// breaks anywhere the first didn't, the label paints more lines than the height
// that came back with the width — and the extra lines fall outside whatever the
// parent reserved.
//
// The break space is what made the two disagree: it was charged to the line
// during the fit test but dropped from the emitted line, so a line that filled
// the width exactly came back measuring narrower than the width it passed at.
func TestLabel_NaturalWidthIsAFixedPointOfTheWrap(t *testing.T) {
	for _, text := range wrapSamples {
		for _, availW := range []int{80, 120, 145, 170, 206, 230, 280, 420, 690} {
			l := NewLabel("l", text)
			l.Wrap = true

			natural := l.Measure(render.Constraints{MaxW: availW, MaxH: 4096})
			l.Layout(render.Rect{X: 0, Y: 0, W: natural.W, H: natural.H})

			st := l.themedStyle()
			lineH, measure, offsets := l.lineMetrics()
			measured, _ := l.wrapLayoutLines(availW-st.Padding.Left-st.Padding.Right, measure, offsets)
			painted, _ := l.wrapLayoutLines(l.wrapInnerW(st), measure, offsets)

			if len(painted) != len(measured) {
				t.Errorf("width %d, %q:\n  measured %d lines %q\n  painted  %d lines %q\n"+
					"  re-wrapping at the reported natural width (%d) changed the line count",
					availW, truncForMsg(text), len(measured), measured, len(painted), painted, natural.W)
				continue
			}
			// The reported height must cover what actually gets painted.
			if want := len(painted)*lineH + st.Padding.Top + st.Padding.Bottom; natural.H < want {
				t.Errorf("width %d, %q: measured H %d but paints %d lines needing %d",
					availW, truncForMsg(text), natural.H, len(painted), want)
			}
		}
	}
}

// TestLabel_WrapNeverExceedsTheWidthItWasGiven is the companion floor: no
// emitted line may be wider than the width it wrapped inside (a single
// unbreakable word excepted — it hard-breaks, and a word narrower than one
// character can't be split further).
func TestLabel_WrapNeverExceedsTheWidthItWasGiven(t *testing.T) {
	for _, text := range wrapSamples {
		for _, availW := range []int{80, 145, 230, 420} {
			l := NewLabel("l", text)
			l.Wrap = true
			_, measure, offsets := l.lineMetrics()
			lines, _ := l.wrapLayoutLines(availW, measure, offsets)
			for _, ln := range lines {
				if strings.ContainsRune(strings.TrimSpace(ln), ' ') && measure(ln) > availW {
					t.Errorf("width %d: line %q measures %d, wider than the wrap width",
						availW, ln, measure(ln))
				}
			}
		}
	}
}

func truncForMsg(s string) string {
	s = strings.ReplaceAll(s, "\n", "\\n")
	if len(s) > 48 {
		return s[:48] + "…"
	}
	return s
}
