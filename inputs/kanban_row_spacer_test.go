package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestKanbanRowEmptySpacerGivesItsGapBeforeTheBadge: a row that is narrower
// than its pieces by less than one gap takes the gap beside the empty spacer,
// not width from the badge. The badge is a shrink-to-fit chip (it can give
// way down to its floor) yet must keep its natural width while a spacer's gap
// is still there to take; this is the lane-minimum row a text engine that
// measures the badge one pixel wider used to squeeze.
func TestKanbanRowEmptySpacerGivesItsGapBeforeTheBadge(t *testing.T) {
	const gap = 4
	badge := newFixed("badge", 97, 24)
	badge.Hints.Min.W = 24
	chip := newFixed("chip", 60, 24)
	chip.Hints.Min.W = 24
	spacer := newFixed("spacer", 0, 0)
	avatar := newFixed("avatar", 20, 20)
	avatar.Hints.Min.W = 20
	children := []core.Widget{badge, chip, spacer, avatar}

	l := newKanbanRowLayout(gap)
	l.add(kanbanRowBadge)
	l.add(kanbanRowChip)
	l.add(kanbanRowSpacer)
	l.add(kanbanRowFixed)

	// Everything at its floor except the badge, with the spacer's gap: 97+24+0+20
	// plus three gaps. One gap fewer fits exactly.
	innerW := 97 + 24 + 20 + 2*gap + 1
	widths, _ := l.plan(children, innerW, 24)
	if widths[0] != 97 {
		t.Fatalf("badge width = %d, want its natural 97 (widths %v, spacer dropped %v)", widths[0], widths, l.dropped)
	}
	if widths[1] < 24 {
		t.Fatalf("chip width = %d, below its floor 24", widths[1])
	}
	if !l.dropped[2] {
		t.Fatalf("the empty spacer's gap was not taken back: dropped = %v", l.dropped)
	}

	// With room to spare the spacer stays and grows, so the avatar keeps the
	// trailing edge.
	l2 := newKanbanRowLayout(gap)
	l2.add(kanbanRowBadge)
	l2.add(kanbanRowChip)
	l2.add(kanbanRowSpacer)
	l2.add(kanbanRowFixed)
	widths, _ = l2.plan(children, 300, 24)
	if l2.dropped[2] || widths[2] <= 0 {
		t.Fatalf("a roomy row dropped or starved its spacer: widths %v dropped %v", widths, l2.dropped)
	}
}
