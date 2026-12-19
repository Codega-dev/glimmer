package inputs

import (
	"strings"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// SplitPrint implements the print Splitter contract for wrapping prose: a
// long label divides at a word boundary so the head fits availW x availH
// and the tail carries the rest for the following sheet. The split point
// is found by binary search using the label's own Measure, so the head is
// correct by construction at whatever width the paginator grants — no
// line metrics leak across the seam.
//
// Only wrapping, icon-free labels split: a non-wrapping label has no
// interior break, and icons belong to the whole. Live interaction state
// (an edit in progress, an active drag, or a non-empty selection) also
// declines — a print split must not fork live state. Head and tail
// inherit the text presentation (TextAttr/Typography, TextColor, Align);
// truncation is forced off on both halves, since an ellipsis on a
// non-final piece would lie about the text ending there. Mere
// selectability does not decline: every label is selectable by default,
// and idle selection state (empty anchor/head) forks nothing.
func (l *Label) SplitPrint(availW, availH int) (head, tail core.Widget, ok bool) {
	if len(l.Runs) > 0 {
		return nil, nil, false
	}
	if !l.Wrap || l.Text == "" || availW <= 0 || availH <= 0 {
		return nil, nil, false
	}
	if l.Icon != nil || l.EndIcon != nil || l.IconName != "" || l.EndIconName != "" {
		return nil, nil, false
	}
	if l.Editable || l.editing || l.selDragging || l.selAnchor != l.selHead {
		return nil, nil, false
	}
	words := strings.Fields(l.Text)
	if len(words) < 2 {
		return nil, nil, false
	}
	fits := func(n int) bool {
		probe := l.splitPiece(l.ID()+"-split-head", strings.Join(words[:n], " "))
		return probe.Measure(render.Constraints{MaxW: availW}).H <= availH
	}
	if !fits(1) {
		return nil, nil, false // even one word overflows: nothing to save
	}
	// Binary search the largest fitting prefix; the full text is known not
	// to fit (the paginator only asks when it doesn't), so lo < len(words).
	lo, hi := 1, len(words)
	for lo+1 < hi {
		mid := (lo + hi) / 2
		if fits(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	head = l.splitPiece(l.ID()+"-split-head", strings.Join(words[:lo], " "))
	tail = l.splitPiece(l.ID()+"-split-tail", strings.Join(words[lo:], " "))
	return head, tail, true
}

// splitPiece builds one half of a print split: the same presentation as
// the receiver, unwrapped-state-free, never truncating.
func (l *Label) splitPiece(id, text string) *Label {
	out := NewLabel(id, text)
	out.Wrap = true
	out.Truncate = TruncateNone
	out.Align = l.Align
	out.Typography = l.Typography
	out.TextAttr = l.TextAttr
	out.TextColor = l.TextColor
	return out
}

// Note: the *print.Splitter* interface this satisfies lives in
// print and is asserted in label_print_test.go (a test-only
// import), so inputs never depends on print — the engine stays importable
// from headless consumers without pulling widget packages.
