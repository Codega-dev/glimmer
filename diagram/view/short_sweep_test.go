package view

import (
	"testing"
)

func TestShortSweepsRunASubset(t *testing.T) {
	if !testing.Short() {
		t.Skip("short-mode assertions")
	}
	t.Setenv("ROUTE_SEEDS", "")
	got := sweepSeeds(0, 200)
	if len(got) != 50 {
		t.Fatalf("len = %d, want 50", len(got))
	}
	if len(got) < 3 || got[0] != 0 || got[1] != 4 || got[2] != 8 {
		t.Fatalf("prefix = %v, want 0, 4, 8", got[:min(3, len(got))])
	}
	for _, s := range got {
		if s < 0 || s >= 200 {
			t.Fatalf("seed %d outside [0, 200)", s)
		}
	}
	small := sweepSeeds(0, 3)
	if len(small) != 3 || small[0] != 0 || small[1] != 1 || small[2] != 2 {
		t.Fatalf("sweepSeeds(0, 3) = %v, want [0 1 2]", small)
	}
	t.Setenv("ROUTE_SEEDS", "0-200")
	full := sweepSeeds(0, 200)
	if len(full) != 200 {
		t.Fatalf("with ROUTE_SEEDS set len = %d, want 200", len(full))
	}
}
