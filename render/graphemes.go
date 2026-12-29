package render

import "github.com/go-text/typesetting/segmenter"

// Invariant: every index returned by NextGrapheme, PrevGrapheme and
// SnapGrapheme is a code point index into runes (0 <= index <= len(runes))
// and lies on a grapheme cluster boundary of the text.
//
// The three functions walk the boundaries of Unicode grapheme clusters
// (UAX #29). Inputs are rune slices and indices are code point indices, so a
// caller can use them for caret movement and position snapping without
// converting to bytes.

// NextGrapheme returns the nearest grapheme cluster boundary strictly after
// i, or len(runes) at the end of the text. An out-of-range i is clamped.
func NextGrapheme(runes []rune, i int) int {
	n := len(runes)
	if i < 0 {
		i = 0
	}
	if i >= n {
		return n
	}
	// Adjacent ASCII runes only fail to form a boundary for CR LF. If the
	// character at i and the one after it are both ASCII, the cluster is
	// decided locally without building a segmenter.
	if isASCIIRune(runes[i]) && (i+1 >= n || isASCIIRune(runes[i+1])) {
		if runes[i] == '\r' && i+1 < n && runes[i+1] == '\n' {
			return i + 2
		}
		return i + 1
	}
	_, next, _ := graphemeNeighbours(runes, i)
	return next
}

// PrevGrapheme returns the nearest grapheme cluster boundary strictly before
// i, or 0 at the start of the text. An out-of-range i is clamped.
func PrevGrapheme(runes []rune, i int) int {
	n := len(runes)
	if i <= 0 {
		return 0
	}
	if i > n {
		i = n
	}
	if i == 0 {
		return 0
	}
	if isASCIIRune(runes[i-1]) && (i < 2 || isASCIIRune(runes[i-2])) {
		if i >= 2 && runes[i-2] == '\r' && runes[i-1] == '\n' {
			return i - 2
		}
		return i - 1
	}
	prev, _, _ := graphemeNeighbours(runes, i)
	return prev
}

// SnapGrapheme returns i when it is a grapheme cluster boundary, otherwise
// the nearest boundary before it. An out-of-range i is clamped.
func SnapGrapheme(runes []rune, i int) int {
	n := len(runes)
	if i <= 0 {
		return 0
	}
	if i >= n {
		return n
	}
	if isASCIIRune(runes[i-1]) && isASCIIRune(runes[i]) {
		if runes[i-1] == '\r' && runes[i] == '\n' {
			return i - 1
		}
		return i
	}
	prev, _, isBoundary := graphemeNeighbours(runes, i)
	if isBoundary {
		return i
	}
	return prev
}

func isASCIIRune(r rune) bool {
	return r >= 0 && r < 0x80
}

// graphemeNeighbours returns the nearest boundary strictly before i, the
// nearest boundary strictly after i, and whether i itself is a boundary.
//
// It segments only the line around i: the window starts after the newline
// before i and ends after the newline following i (or at the end of the
// text). Both ends of the window are boundaries, so segmentation inside it
// matches the whole text and a caret step in a longer document does not pay
// for the lines around it.
func graphemeNeighbours(runes []rune, i int) (prev, next int, isBoundary bool) {
	start := 0
	for j := i - 2; j >= 0; j-- {
		if runes[j] == '\n' {
			start = j + 1
			break
		}
	}
	end := len(runes)
	for j := i; j < len(runes); j++ {
		if runes[j] == '\n' {
			end = j + 1
			break
		}
	}

	window := runes[start:end]
	target := i - start

	var seg segmenter.Segmenter
	seg.Init(window)
	it := seg.GraphemeIterator()

	prevRel := 0
	nextRel := -1
	isBoundary = target == 0

	for it.Next() {
		g := it.Grapheme()
		s := g.Offset
		e := s + len(g.Text)
		if e < target {
			prevRel = e
			continue
		}
		if e == target {
			isBoundary = true
			prevRel = s
			continue
		}
		// e > target, and s <= target because clusters are contiguous.
		if target > s {
			isBoundary = false
			prevRel = s
		}
		nextRel = e
		break
	}
	if nextRel < 0 {
		nextRel = len(window)
	}
	return start + prevRel, start + nextRel, isBoundary
}

// clusterCut is where a line that starts at rune start and has no room from rune
// i on is cut: i, or the boundary before it when i is inside a grapheme cluster.
// When that cluster starts the line, the cut is after it, so a line is never
// empty.
//
// **Requires:** start is a cluster boundary and start < i < len(runes).
func clusterCut(runes []rune, start, i int) int {
	if isASCIIRune(runes[i]) && isASCIIRune(runes[i-1]) {
		return i
	}
	// Only the line itself is segmented, so a long paragraph costs no more per
	// line than a short one.
	if cut := SnapGrapheme(runes[start:i+1], i-start); cut > 0 {
		return start + cut
	}
	return start + NextGrapheme(runes[start:], 0)
}
