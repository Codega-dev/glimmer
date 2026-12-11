package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var (
	_ print.Splitter = (*Label)(nil)
	_ print.Splitter = (*Tree)(nil)
)

// longProse builds a wrapping label tall enough to split: many words at a
// narrow width under the body preset.
func longProse(id string) *Label {
	l := NewLabel(id, strings.Repeat("lorem ipsum dolor sit amet ", 40))
	l.Wrap = true
	l.Typography = theme.UITextStyleBody
	return l
}

// TestLabelSplitPrint_DividesProse: a long wrapping label splits into a
// head that fits and a tail carrying the rest, with no word lost or
// repeated across the join.
func TestLabelSplitPrint_DividesProse(t *testing.T) {
	l := longProse("prose")
	full := l.Measure(render.Constraints{MaxW: 200}).H
	if full <= 100 {
		t.Fatalf("premise: prose height %d must exceed 100px to need a split", full)
	}
	head, tail, ok := l.SplitPrint(200, 100)
	if !ok {
		t.Fatal("SplitPrint declined splittable prose")
	}
	hl, ok := head.(*Label)
	if !ok {
		t.Fatalf("head is %T, want *Label", head)
	}
	tl, ok := tail.(*Label)
	if !ok {
		t.Fatalf("tail is %T, want *Label", tail)
	}
	if got := hl.Measure(render.Constraints{MaxW: 200}).H; got > 100 {
		t.Errorf("head height %d exceeds availH 100", got)
	}
	if hl.Text == "" || tl.Text == "" {
		t.Fatal("split produced an empty half")
	}
	// Join integrity: every source word appears exactly once across head+tail.
	src := strings.Fields(l.Text)
	got := append(strings.Fields(hl.Text), strings.Fields(tl.Text)...)
	if len(got) != len(src) {
		t.Fatalf("words across split = %d, want %d", len(got), len(src))
	}
	for i := range src {
		if got[i] != src[i] {
			t.Fatalf("word %d = %q, want %q (order/content changed)", i, got[i], src[i])
		}
	}
	// Presentation carries over; truncation stays off on both halves.
	if !hl.Wrap || !tl.Wrap || hl.Typography != l.Typography {
		t.Error("split halves lost Wrap/Typography")
	}
	if hl.Truncate != TruncateNone || tl.Truncate != TruncateNone {
		t.Error("split halves must not truncate")
	}
	// The screen label is untouched.
	if l.Text != strings.Repeat("lorem ipsum dolor sit amet ", 40) {
		t.Error("SplitPrint mutated the receiver's text")
	}
}

// TestLabelSplitPrint_Declines: non-wrapping, icon-bearing, single-word,
// and tiny-budget labels have no safe split.
func TestLabelSplitPrint_Declines(t *testing.T) {
	plain := NewLabel("plain", "short text")
	if _, _, ok := plain.SplitPrint(200, 100); ok {
		t.Error("non-wrapping label must decline")
	}
	single := NewLabel("single", "word")
	single.Wrap = true
	if _, _, ok := single.SplitPrint(200, 100); ok {
		t.Error("single-word label must decline")
	}
	iconed := longProse("iconed")
	iconed.IconName = "search"
	if _, _, ok := iconed.SplitPrint(200, 100); ok {
		t.Error("icon-bearing label must decline")
	}
	tiny := longProse("tiny")
	if _, _, ok := tiny.SplitPrint(200, 1); ok {
		t.Error("1px budget must decline")
	}
	selecting := longProse("selecting")
	selecting.selAnchor, selecting.selHead = 0, 5
	if _, _, ok := selecting.SplitPrint(200, 100); ok {
		t.Error("an active selection must decline, or the split forks live state")
	}
	selecting.selDragging = true
	selecting.selAnchor, selecting.selHead = 0, 0
	if _, _, ok := selecting.SplitPrint(200, 100); ok {
		t.Error("an active drag must decline, or the split forks live state")
	}
}

// TestLabelSplitPrint_PaginatesEndToEnd: a prose block taller than the
// sheet divides across sheets through the real paginator instead of
// overflowing alone.
func TestLabelSplitPrint_PaginatesEndToEnd(t *testing.T) {
	l := longProse("prose")
	full := l.Measure(render.Constraints{MaxW: 200}).H
	if full <= 200 {
		t.Fatalf("premise: prose height %d must exceed one 200px sheet", full)
	}
	spec := print.PageSpec{PageW: 200, PageH: 200, DPI: 96}
	res := print.RenderPages(l, spec, func(w core.Widget) print.BreakHint {
		return print.BreakHint{} // splittable
	})
	if len(res.Images) < 2 {
		t.Fatalf("pages = %d, want >= 2 (prose flows across sheets)", len(res.Images))
	}
	if len(res.Overflow) != 0 {
		t.Errorf("overflow = %+v, want none (split, not overflowed)", res.Overflow)
	}
}
