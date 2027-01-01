package editors

import (
	"slices"
	"testing"
)

// shortCount returns short under -short and full otherwise, so the
// seeded sweeps in this package shrink under -short without skipping.
func shortCount(full, short int) int {
	if testing.Short() {
		return short
	}
	return full
}

// Named short sizes, shared by the sweeps that shrink under -short so
// TestEditorsShortSweepsRunASubset can pin each one.
const (
	// coEditActionsShort is the short iteration count for co-edit turns.
	coEditActionsShort = 30
	// coEditConvergeActionsShort is the short action count for convergence.
	coEditConvergeActionsShort = 30
	// coEditConcurrentShort is the short loop for concurrent typing.
	coEditConcurrentShort = 20
	// coEditAloneStepsShort is the short step count for alone-vs-shared.
	coEditAloneStepsShort = 60
	// coEditKeepsOrderLongShort is the short long-session count.
	coEditKeepsOrderLongShort = 10
	// mergeReviewLawsShort is the short iteration count for merge laws.
	mergeReviewLawsShort = 1000
	// incomingTakesAnyShort is the short seed count for incoming changes.
	incomingTakesAnyShort = 200
	// incomingPlainTextShort is the short seed count for plain-text merges.
	incomingPlainTextShort = 125
	// discussionStepShort is the short width step for discussion bodies.
	discussionStepShort = 8
	// caretFullLineStepShort is the short width step for caret tests.
	caretFullLineStepShort = 4
	// caretTabStepShort is the short width step for tab caret tests.
	caretTabStepShort = 8
)

var (
	// tableBreaksShortWidths is the short width set for table breaks.
	tableBreaksShortWidths = []int{1100, 420, 320}
	// widePictureScale2ShortWidths is the short width set at scale 2.
	widePictureScale2ShortWidths = []int{480, 360}
	// blankCellShortWidths is the short width set for blank cells.
	blankCellShortWidths = []int{500, 1}
	// tableCellPictureShortWidths is the short width set for cell pictures.
	tableCellPictureShortWidths = []int{900, 300}
)

func TestEditorsShortSweepsRunASubset(t *testing.T) {
	if testing.Short() {
		if got := shortCount(3000, 400); got != 400 {
			t.Fatalf("shortCount(3000, 400) under -short = %d, want 400", got)
		}
		t.Setenv("GLIMMER_COEDIT_SEEDS", "")
		var got []uint64
		for seed := range coSeeds(t) {
			got = append(got, seed)
		}
		want := []uint64{0, 1, 2, 3, 10679, 11865, 16533, 18257, 21270, 30269, 37073, 6485, 8677}
		if !slices.Equal(got, want) {
			t.Fatalf("coSeeds under -short with empty GLIMMER_COEDIT_SEEDS = %v, want %v", got, want)
		}
		t.Setenv("GLIMMER_COEDIT_SEEDS", "2")
		got = got[:0]
		for seed := range coSeeds(t) {
			got = append(got, seed)
		}
		if want := []uint64{0, 1}; !slices.Equal(got, want) {
			t.Fatalf("coSeeds with GLIMMER_COEDIT_SEEDS=2 = %v, want %v", got, want)
		}
		if shortCount(20000, mergeReviewLawsShort) != mergeReviewLawsShort {
			t.Fatalf("shortCount(20000, mergeReviewLawsShort) under -short = %d, want %d", shortCount(20000, mergeReviewLawsShort), mergeReviewLawsShort)
		}
		if shortCount(3000, incomingTakesAnyShort) != incomingTakesAnyShort {
			t.Fatalf("shortCount(3000, incomingTakesAnyShort) under -short = %d, want %d", shortCount(3000, incomingTakesAnyShort), incomingTakesAnyShort)
		}
		if shortCount(1000, incomingPlainTextShort) != incomingPlainTextShort {
			t.Fatalf("shortCount(1000, incomingPlainTextShort) under -short = %d, want %d", shortCount(1000, incomingPlainTextShort), incomingPlainTextShort)
		}
		for _, v := range []int{coEditActionsShort, coEditConvergeActionsShort, coEditConcurrentShort, coEditAloneStepsShort, coEditKeepsOrderLongShort, discussionStepShort, caretFullLineStepShort, caretTabStepShort} {
			if v <= 0 {
				t.Fatalf("short size %d is not above zero", v)
			}
		}
		for _, ws := range [][]int{tableBreaksShortWidths, widePictureScale2ShortWidths, blankCellShortWidths, tableCellPictureShortWidths} {
			if len(ws) == 0 {
				t.Fatalf("short width set %v is empty", ws)
			}
		}
		return
	}
	if got := shortCount(3000, 400); got != 3000 {
		t.Fatalf("shortCount(3000, 400) without -short = %d, want 3000", got)
	}
}
