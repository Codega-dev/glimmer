package render

import (
	"image/color"
)

// StyledRun is one run of text in a single face/colour/link.
type StyledRun struct {
	Text  string
	Attr  TextAttr   // the run's face; the layout applies EnsureAttrDefaults
	Color color.RGBA // carried to pieces, never read; zero means the caller's default colour
	Link  any        // opaque, carried to pieces, never read
}

// RunPiece is one contiguous slice of a run on one line.
type RunPiece struct {
	Run                int        // index into the runs slice
	RuneStart, RuneEnd int        // rune range within runs[Run].Text
	X, Width           int        // from the line's left edge, in px
	Color              color.RGBA // runs[Run].Color
	Link               any        // runs[Run].Link
}

// RunLine is one visual line made of pieces.
type RunLine struct {
	Start, End int // rune offsets into the concatenation of every run's Text; End excludes a consumed break space or '\n'
	Width      int // sum of the pieces' widths
	Pieces     []RunPiece
}

// LayoutStyledRuns lays out runs into wrapped lines.
//
// The runs' text is concatenated and broken with WrapRunesWidth, so every rule
// of WrapRunes holds across run boundaries (maxW <= 0 breaks only at '\n').
// Each run is shaped once with RichTextPrefixOffsets in its own face; if a
// run's offsets do not have one entry per rune plus one (a normalising face),
// that run's spans are measured with MeasureRichText instead. Prefix offsets
// are kept across run boundaries by shifting each run's offsets by the total
// width of the runs before it. A span's width is that estimate, except inside
// the same 8 px band around maxW that WrapRunes uses, where it is exact: the
// sum, over the runs the span touches, of MeasureRichText of that run's part in
// that run's face (no kerning across a run boundary). The width callback only
// ever gets spans within one '\n'-free paragraph. Its lo and hi are indexes
// into the concatenated runes, so they are mapped back to runs. Fall back to
// MeasureRichText for any run whose RichTextPrefixOffsets length is not its
// rune count plus one.
//
// Each line is cut into one piece per run it touches; a piece's Width is
// MeasureRichText of its text in its run's face, X is the sum of the earlier
// pieces' widths on the line, and the line's Width is the sum of its pieces.
// Pieces carry no vertical metrics; line height is the caller's.
//
// Edge cases: no runs, or only empty runs, give one line with Start 0, End 0,
// Width 0 and no pieces. An empty run contributes no runes and no piece. A run
// of only spaces: its spaces are ordinary break opportunities; the space a line
// breaks at is consumed and in no piece; its other spaces stay in its piece and
// count toward the width. A run boundary inside a word is not a break
// opportunity; that word breaks only where WrapRunes would break it (mid-word
// only when wider than maxW). A run broken across lines gives one piece on each
// line it reaches, each with the run's Color and Link, so a coloured run keeps
// its colour on both lines and a link run's pieces share one Link value (the
// caller treats every piece with the same Run index as one link). A '\n'
// inside a run is a hard break, consumed, in no piece; the run continues on the
// next line. An empty line (two '\n' in a row) has no pieces and Width 0. A
// zero Color is carried unchanged. Right-to-left text is out of scope: runs are
// laid out left to right in logical order with no bidi reordering, as Label
// does today.
func LayoutStyledRuns(runs []StyledRun, maxW int) []RunLine {
	// Prepare per-run data.
	n := len(runs)
	attrs := make([]TextAttr, n)
	runStarts := make([]int, n)
	runEnds := make([]int, n)
	offsets := make([][]int, n)
	offsetsValid := make([]bool, n)

	var allRunes []rune
	for i := range runs {
		attrs[i] = EnsureAttrDefaults(runs[i].Attr)
		rs := len(allRunes)
		runStarts[i] = rs
		runes := []rune(runs[i].Text)
		allRunes = append(allRunes, runes...)
		runEnds[i] = rs + len(runes)
		off := RichTextPrefixOffsets(runs[i].Text, attrs[i])
		offsets[i] = off
		valid := off != nil && len(off) == len(runes)+1
		offsetsValid[i] = valid
	}

	width := func(lo, hi int) int {
		// First pass: touched runs and their estimate contribution.
		type touched struct {
			r   int
			ls  int
			le  int
		}
		var ts []touched
		est := 0
		allValid := true
		for r := 0; r < n; r++ {
			rs, re := runStarts[r], runEnds[r]
			oStart := lo
			if oStart < rs {
				oStart = rs
			}
			oEnd := hi
			if oEnd > re {
				oEnd = re
			}
			if oStart >= oEnd {
				continue
			}
			ls := oStart - rs
			le := oEnd - rs
			ts = append(ts, touched{r: r, ls: ls, le: le})
			if !offsetsValid[r] {
				allValid = false
				continue
			}
			est += offsets[r][le] - offsets[r][ls]
		}
		// If any touched run lacks a normalising face, measure exactly.
		if !allValid {
			exact := 0
			for _, t := range ts {
				runes := []rune(runs[t.r].Text)
				part := string(runes[t.ls:t.le])
				exact += MeasureRichText(part, attrs[t.r])
			}
			return exact
		}
		if maxW <= 0 {
			exact := 0
			for _, t := range ts {
				runes := []rune(runs[t.r].Text)
				part := string(runes[t.ls:t.le])
				exact += MeasureRichText(part, attrs[t.r])
			}
			return exact
		}
		if est > maxW-wrapEstimateSlack && est < maxW+wrapEstimateSlack {
			exact := 0
			for _, t := range ts {
				runes := []rune(runs[t.r].Text)
				part := string(runes[t.ls:t.le])
				exact += MeasureRichText(part, attrs[t.r])
			}
			return exact
		}
		return est
	}

	lines, starts := WrapRunesWidth(allRunes, maxW, width)

	out := make([]RunLine, 0, len(lines))
	for li := range lines {
		start := starts[li]
		end := start + len([]rune(lines[li]))
		rl := RunLine{Start: start, End: end}
		// pieces
		var pieces []RunPiece
		x := 0
		for r := 0; r < n; r++ {
			rs, re := runStarts[r], runEnds[r]
			is := start
			if is < rs {
				is = rs
			}
			ie := end
			if ie > re {
				ie = re
			}
			if is >= ie {
				continue
			}
			ls := is - rs
			le := ie - rs
			runes := []rune(runs[r].Text)
			part := string(runes[ls:le])
			w := MeasureRichText(part, attrs[r])
			pieces = append(pieces, RunPiece{
				Run:       r,
				RuneStart: ls,
				RuneEnd:   le,
				X:         x,
				Width:     w,
				Color:     runs[r].Color,
				Link:      runs[r].Link,
			})
			x += w
		}
		rl.Pieces = pieces
		rl.Width = x
		out = append(out, rl)
	}
	// Ensure at least one line for empty input (WrapRunesWidth already does).
	if len(out) == 0 {
		out = append(out, RunLine{Start: 0, End: 0, Width: 0})
	}
	return out
}
