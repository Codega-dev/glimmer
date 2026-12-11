package inputs

import "testing"

func sum(xs []int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

func eq(t *testing.T, got, want []int) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("width count = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("widths = %v, want %v", got, want)
		}
	}
}

func TestResolveFixedColumnsAreNotInflated(t *testing.T) {
	// No grower means the grid stops short of its bounds. Nothing silently
	// stretches the last column to swallow the gap.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnFixed, width: 100},
		{sizing: ColumnFixed, width: 50},
	}, 400)
	eq(t, got, []int{100, 50})
}

func TestResolveContentColumnsFitContentAndDoNotGrow(t *testing.T) {
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnContent, content: 80},
		{sizing: ColumnContent, content: 40},
	}, 400)
	eq(t, got, []int{80, 40})
}

func TestResolveAutoFitsContentThenSharesLeftoverEvenly(t *testing.T) {
	// The default: content first, then the slack split evenly. 300 - 180 = 120
	// free, two growers, 60 each.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnAuto, content: 100},
		{sizing: ColumnAuto, content: 80},
	}, 300)
	eq(t, got, []int{160, 140})
	if sum(got) != 300 {
		t.Fatalf("sum = %d, want exactly 300", sum(got))
	}
}

func TestResolveFlexWeightSplitsLeftoverProportionally(t *testing.T) {
	// 300 - 100 = 200 free, weights 3:1 → 150 / 50.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnAuto, content: 50, flex: 3},
		{sizing: ColumnAuto, content: 50, flex: 1},
	}, 300)
	eq(t, got, []int{200, 100})
}

func TestResolveStretchIgnoresContent(t *testing.T) {
	// Stretch columns start from a zero basis, so the whole 300 splits by
	// weight regardless of how wide their content is.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnStretch, content: 500},
		{sizing: ColumnStretch, content: 10},
	}, 300)
	eq(t, got, []int{150, 150})
}

func TestResolveFixedTakesPrecedenceOverGrowers(t *testing.T) {
	// 400 - 120 fixed = 280 free split between two Auto columns after they
	// take their content (40 each): 280 - 80 = 200 → 100 each.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnFixed, width: 120},
		{sizing: ColumnAuto, content: 40},
		{sizing: ColumnAuto, content: 40},
	}, 400)
	eq(t, got, []int{120, 140, 140})
	if sum(got) != 400 {
		t.Fatalf("sum = %d, want exactly 400", sum(got))
	}
}

func TestResolveGrowerHittingMaxRedistributesToTheRest(t *testing.T) {
	// This is the freeze-and-redo case a single-pass split gets wrong. 300 free
	// over three equal growers is 100 each, but col 0 caps at 50 — the 50 it
	// cannot take must go back to cols 1 and 2, not vanish.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnStretch, max: 50},
		{sizing: ColumnStretch},
		{sizing: ColumnStretch},
	}, 300)
	eq(t, got, []int{50, 125, 125})
	if sum(got) != 300 {
		t.Fatalf("sum = %d, want exactly 300", sum(got))
	}
}

func TestResolveMinFloorDoesNotStealFromUnrelatedColumns(t *testing.T) {
	// Col 0's floor exceeds its even share. The old single-pass code let the
	// total overshoot and then clawed it back from whichever column had the
	// most slack; here the floor is respected and the rest still sum to bounds.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnStretch, min: 200},
		{sizing: ColumnStretch},
		{sizing: ColumnStretch},
	}, 300)
	if got[0] != 200 {
		t.Fatalf("floored column = %d, want 200 (widths %v)", got[0], got)
	}
	if sum(got) != 300 {
		t.Fatalf("sum = %d, want exactly 300 (widths %v)", sum(got), got)
	}
	if got[1] != got[2] {
		t.Fatalf("remaining columns should split evenly, got %v", got)
	}
}

func TestResolveOverflowShrinksProportionallyToSlack(t *testing.T) {
	// 300 of content into 200: 100 over. Slack is 150 and 50 (total 200), so
	// the wide column yields 75 and the narrow one 25 — it ellipsizes before
	// the narrow column is crushed.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnContent, content: 200, min: 50},
		{sizing: ColumnContent, content: 100, min: 50},
	}, 200)
	eq(t, got, []int{125, 75})
}

func TestResolveFixedColumnsDoNotShrink(t *testing.T) {
	// ColumnFixed is flex: 0 0 Width -- shrink factor zero. Three 200px pinned
	// columns in a 300px viewport overflow to 600 so the host can scroll,
	// rather than being quietly rendered at a third of the width asked for.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnFixed, width: 200},
		{sizing: ColumnFixed, width: 200},
		{sizing: ColumnFixed, width: 200},
	}, 300)
	eq(t, got, []int{200, 200, 200})
}

func TestResolveContentYieldsBeforeFixedOverflows(t *testing.T) {
	// A soft column next to a pinned one absorbs the whole squeeze: Content
	// ellipsizes down to its floor and the pinned column keeps its width, so
	// the grid fits without scrolling at all.
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnContent, content: 300, min: 40},
		{sizing: ColumnFixed, width: 120},
	}, 300)
	eq(t, got, []int{180, 120})
}

func TestResolveOverflowNeverBreachesAFloor(t *testing.T) {
	got := resolveColumnWidths([]columnSpec{
		{sizing: ColumnContent, content: 200, min: 80},
		{sizing: ColumnContent, content: 200, min: 80},
	}, 100)
	eq(t, got, []int{80, 80})
	if sum(got) <= 100 {
		t.Fatal("expected the grid to overflow rather than crush a cell below its floor")
	}
}

func TestResolveEmptyColumns(t *testing.T) {
	if got := resolveColumnWidths(nil, 400); len(got) != 0 {
		t.Fatalf("want no widths, got %v", got)
	}
}
