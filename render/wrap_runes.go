package render

// wrapEstimateSlack is the half-width of the band around the wrap width in
// which a prefix-offset estimate is not trusted to decide a line break on its
// own. Two cumulative offsets are each rounded to a whole pixel independently,
// and shaping a span in isolation can kern its edges differently than the same
// span inside its paragraph — so the estimate can sit a pixel or two either
// side of the true advance. Outside the band that cannot flip the comparison;
// inside it, the break is decided by a real measurement. The band makes the
// fast path exact rather than merely close, which is what lets a wrapped line
// stay a fixed point of its own measured width.
const wrapEstimateSlack = 8

// WrapRunes splits runes into display lines. It applies these rules:
//   - a hard break at every '\n';
//   - greedy wrapping to maxW when maxW > 0, and no wrapping (only hard breaks)
//     when maxW <= 0;
//   - a soft break at the last space that fits; the break space is consumed
//     between the two lines and never charged against the width, so a space
//     never triggers a break and the measured width is a fixed point of the wrap;
//   - a word wider than maxW breaks mid-word, but never inside a character: a
//     grapheme cluster wider than maxW has a line of its own;
//   - when offsets is non-nil it supplies cumulative prefix widths for a whole
//     paragraph from one shaping pass, used as an estimate; inside an 8 px band
//     around maxW the break is decided by an exact measurement instead;
//   - offsets whose length does not match the paragraph's rune count are ignored.
//
// Every other rune is preserved and starts[i] is the source rune offset where
// line i begins, so a (line, column) pair maps back to an exact index in the
// text.
func WrapRunes(runes []rune, maxW int, measure func(string) int, offsets func(string) []int) (lines []string, starts []int) {
	return wrapRunesCore(runes, maxW, func(pStart, pEnd int) func(lo, hi int) int {
		exactWidth := func(lo, hi int) int { return measure(string(runes[lo:hi])) }
		if maxW <= 0 || offsets == nil {
			return exactWidth
		}
		// A face that normalises (tab expansion, line collapsing) returns a
		// different rune count than it was handed; its offsets can't be
		// indexed by our rune positions, so fall back rather than mis-wrap.
		off := offsets(string(runes[pStart:pEnd]))
		if len(off) != pEnd-pStart+1 {
			return exactWidth
		}
		return func(lo, hi int) int {
			est := off[hi-pStart] - off[lo-pStart]
			if est > maxW-wrapEstimateSlack && est < maxW+wrapEstimateSlack {
				return exactWidth(lo, hi)
			}
			return est
		}
	})
}

// WrapRunesWidth splits runes into display lines using the same breaking rules
// as WrapRunes, but with the span width supplied by the caller. lo and hi are
// rune indexes into runes, a span never crosses a '\n', and the caller's width
// is taken as exact (no estimate band).
func WrapRunesWidth(runes []rune, maxW int, width func(lo, hi int) int) (lines []string, starts []int) {
	return wrapRunesCore(runes, maxW, func(pStart, pEnd int) func(lo, hi int) int {
		return width
	})
}

// wrapRunesCore is the shared breaking loop. widthFor returns the span-width
// function to use for the paragraph [pStart, pEnd).
func wrapRunesCore(runes []rune, maxW int, widthFor func(pStart, pEnd int) func(lo, hi int) int) (lines []string, starts []int) {
	flush := func(lo, hi int) {
		lines = append(lines, string(runes[lo:hi]))
		starts = append(starts, lo)
	}
	emitPara := func(pStart, pEnd int) {
		if maxW <= 0 || pEnd <= pStart {
			flush(pStart, pEnd)
			return
		}
		widthOf := widthFor(pStart, pEnd)
		lineBegin := pStart
		lastSpace := -1
		for j := pStart; j < pEnd; {
			// A break space is consumed between the two lines, so it must not
			// be what pushes the line over: charging the line for a space it
			// will never paint makes the emitted width smaller than the width
			// it was tested at. That gap matters because the natural width
			// Measure reports is the widest emitted line — a caller that lays
			// the label out at that width (shrink-to-fit, as Tree does for a
			// cell) would re-wrap one word earlier and paint more lines than
			// the height it was given accounts for. Skipping the test on a
			// space makes the reported width a fixed point of the wrap.
			if j > lineBegin && runes[j] != ' ' && widthOf(lineBegin, j+1) > maxW {
				if lastSpace > lineBegin {
					flush(lineBegin, lastSpace) // drop the break space from the line
					lineBegin = lastSpace + 1
					lastSpace = -1
					continue // retest j against the new line start
				}
				// Unbreakable word: hard break, between two characters.
				cut := clusterCut(runes[:pEnd], lineBegin, j)
				if cut > j { // the line's first character is wider than the line
					j = cut
					continue
				}
				flush(lineBegin, cut)
				lineBegin, j = cut, cut
				lastSpace = -1
				continue
			}
			if runes[j] == ' ' {
				lastSpace = j
			}
			j++
		}
		flush(lineBegin, pEnd)
	}
	paraStart := 0
	for i := 0; i <= len(runes); i++ {
		if i == len(runes) || runes[i] == '\n' {
			emitPara(paraStart, i)
			paraStart = i + 1
		}
	}
	return lines, starts
}
