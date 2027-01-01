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
		return
	}
	if got := shortCount(3000, 400); got != 3000 {
		t.Fatalf("shortCount(3000, 400) without -short = %d, want 3000", got)
	}
}
