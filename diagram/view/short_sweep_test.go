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
	if len(got) != 13 {
		t.Fatalf("len = %d, want 13", len(got))
	}
	if len(got) < 3 || got[0] != 0 || got[1] != 16 || got[2] != 32 {
		t.Fatalf("prefix = %v, want 0, 16, 32", got[:min(3, len(got))])
	}
	for _, s := range got {
		if s < 0 || s >= 200 {
			t.Fatalf("seed %d outside [0, 200)", s)
		}
	}
	for _, c := range []struct {
		first, last int64
		want        int
	}{{0, 1500, 94}, {0, 150, 10}, {0, 20, 2}, {0, 200, 13}, {200, 800, 38}} {
		if got := len(sweepSeeds(c.first, c.last)); got != c.want {
			t.Fatalf("len(sweepSeeds(%d, %d)) = %d, want %d", c.first, c.last, got, c.want)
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
