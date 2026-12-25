package view

import (
	"fmt"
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

// TestShortCorpusPassesRunASubset: sweepCorpus steps over files of a large
// corpus directory under -short with ROUTE_SEEDS unset, and keeps all of them
// otherwise; corpusLeastOf shrinks the floor only where a glob was stepped over.
func TestShortCorpusPassesRunASubset(t *testing.T) {
	if !testing.Short() {
		t.Skip("short-mode assertions")
	}
	names := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = fmt.Sprintf("%03d.mmd", i)
		}
		return out
	}
	t.Setenv("ROUTE_SEEDS", "")
	got, stepped := sweepCorpus(names(100))
	want := make([]string, 0, 13)
	for i := 0; i < 100; i += corpusStride {
		want = append(want, fmt.Sprintf("%03d.mmd", i))
	}
	if len(got) != len(want) {
		t.Fatalf("sweepCorpus of 100 files = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("sweepCorpus of 100 files = %v, want %v", got, want)
		}
	}
	if !stepped {
		t.Fatal("sweepCorpus of 100 files did not report stepping over them")
	}
	if got, s := sweepCorpus(names(corpusSmall - 1)); len(got) != corpusSmall-1 || s {
		t.Fatalf("a directory of %d files kept %d and reported stepping %v, want all of them and none stepped", corpusSmall-1, len(got), s)
	}
	if got, _ := sweepCorpus(names(corpusSmall)); len(got) != corpusSmall/corpusStride {
		t.Fatalf("a directory of %d files kept %d, want %d", corpusSmall, len(got), corpusSmall/corpusStride)
	}
	if got := corpusLeastOf(300, true); got != 25 {
		t.Fatalf("corpusLeastOf(300, true) = %d, want 25", got)
	}
	if got := corpusLeastOf(300, false); got != 300 {
		t.Fatalf("corpusLeastOf(300, false) = %d, want 300: a glob read whole keeps its floor", got)
	}
	for _, least := range []int{1, 10, 11} {
		if got := corpusLeastOf(least, true); got != 1 {
			t.Fatalf("corpusLeastOf(%d, true) = %d, want 1: the floor is never less than one", least, got)
		}
	}
	t.Setenv("ROUTE_SEEDS", "0-200")
	if got, s := sweepCorpus(names(100)); len(got) != 100 || s {
		t.Fatalf("with ROUTE_SEEDS set sweepCorpus kept %d of 100 files, stepped %v", len(got), s)
	}
	if got := corpusLeastOf(300, true); got != 300 {
		t.Fatalf("with ROUTE_SEEDS set corpusLeastOf(300, true) = %d, want 300", got)
	}
	// corpusFloor: the full floor without -short (unreachable here, the
	// reduced/short pair is what -short can see), the -short floor while
	// ROUTE_SEEDS is set, and the reduced floor only with ROUTE_SEEDS empty.
	for _, c := range []struct{ full, short, reduced, want int }{
		{800, 249, 32, 249}, {400, 277, 36, 277}, {200, 145, 20, 145},
	} {
		if got := corpusFloor(c.full, c.short, c.reduced); got != c.want {
			t.Fatalf("with ROUTE_SEEDS set corpusFloor(%d, %d, %d) = %d, want %d", c.full, c.short, c.reduced, got, c.want)
		}
	}
	t.Setenv("ROUTE_SEEDS", "")
	for _, c := range []struct{ full, short, reduced, want int }{
		{800, 249, 32, 32}, {400, 277, 36, 36}, {200, 145, 20, 20},
	} {
		if got := corpusFloor(c.full, c.short, c.reduced); got != c.want {
			t.Fatalf("with ROUTE_SEEDS empty corpusFloor(%d, %d, %d) = %d, want %d", c.full, c.short, c.reduced, got, c.want)
		}
	}
}

// TestWikiFlowchartsAreBuiltOnce: the fixture three tests share is built once
// however many of them ask, and holds the flowcharts of the corpus by name.
func TestWikiFlowchartsAreBuiltOnce(t *testing.T) {
	a, namesA := wikiFlowcharts(t)
	b, namesB := wikiFlowcharts(t)
	if wikiBuilds != 1 {
		t.Fatalf("the fixture was built %d times, want once", wikiBuilds)
	}
	if len(a) < 20 || len(a) != len(b) || len(namesA) != len(a) || len(namesB) != len(a) {
		t.Fatalf("%d and %d flowcharts, %d and %d names", len(a), len(b), len(namesA), len(namesB))
	}
	for _, n := range namesA {
		if a[n] != b[n] {
			t.Fatalf("%s: the two answers differ", n)
		}
	}
}
